// Package global
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package global

import (
	"context"
	"fmt"
	"github.com/gogf/gf/contrib/trace/jaeger/v2"
	"github.com/gogf/gf/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gmode"
	"hotgo/internal/consts"
	"hotgo/internal/library/authmode"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/migrate"
	"hotgo/internal/library/queue"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
	"hotgo/utility/charset"
	"hotgo/utility/simple"
	"hotgo/utility/validate"
	"runtime"
	"strings"
)

func Init(ctx context.Context) {
	// 设置gf运行模式
	SetGFMode(ctx)

	// 设置服务日志处理
	glog.SetDefaultHandler(LoggingServeLogHandler)

	// 默认上海时区
	if err := gtime.SetTimeZone("Asia/Shanghai"); err != nil {
		g.Log().Fatalf(ctx, "时区设置异常 err：%+v", err)
		return
	}

	fmt.Printf("欢迎使用%s（%s）！\r\n当前运行环境：%v, 运行根路径为：%v \r\n%s版本：v%v, gf版本：%v \n",
		consts.BrandAppName, consts.BrandNameCN, runtime.GOOS, gfile.Pwd(), consts.BrandName, consts.VersionApp, gf.VERSION)

	// 初始化链路追踪
	InitTrace(ctx)

	// 设置缓存适配器
	cache.SetAdapter(ctx)

	// 执行数据库结构迁移
	// 必须早于 InitConfig / LoadSuperAdmin：它们会读取 hg_sys_config、hg_admin_member 等表，
	// 而全新环境的租户字段与租户主数据表由迁移脚本建立，缺失会导致启动即失败。
	if err := migrate.Run(ctx); err != nil {
		g.Log().Fatalf(ctx, "数据库迁移失败，已中止启动：%+v", err)
		return
	}

	// 初始化功能库配置
	service.SysConfig().InitConfig(ctx)

	// 加载超管数据
	service.AdminMember().LoadSuperAdmin(ctx)

	// P0-11：多租户部署启动校验——自助注册必须关闭，否则会出现无归属（平台）账号。
	ValidateRegisterSwitch(ctx)

	// P1-05：账号模型回滚守卫——多成员/P3 schema 存在时禁止 member 模式静默启动。
	if err := authmode.AssertCurrent(ctx); err != nil {
		g.Log().Fatalf(ctx, "账号模型回滚守卫失败，已中止启动：%+v", err)
		return
	}

	// 订阅集群同步
	SubscribeClusterSync(ctx)
}

// ValidateRegisterSwitch 多租户环境启动校验（P0-11）。
//
// 多租户部署（multiTenant.enable=true）下，如果把 basicRegisterSwitch 打开，
// 自助注册会创建无租户归属的账号（落 tenant_id=0），并与「邀请加入租户」的目标
// 架构冲突。此处记录明确告警提示运维关闭；即便运维忽略，运行时 Register 也会拒绝。
func ValidateRegisterSwitch(ctx context.Context) {
	if !hgorm.GetTenantConfig(ctx).Enable {
		return
	}
	conf, err := service.SysConfig().GetLogin(ctx)
	if err != nil {
		g.Log().Warningf(ctx, "启动校验：读取登录配置失败，跳过注册开关检查 err:%v", err)
		return
	}
	if conf != nil && conf.RegisterSwitch == 1 {
		g.Log().Warning(ctx,
			"启动校验：多租户部署已开启自助注册(basicRegisterSwitch=1)，该入口在运行时会被拒绝；"+
				"请到「系统设置-登录配置」关闭注册，避免误导用户")
	}
}

type serveLogWriteCtxKey struct{}

// MarkServeLogWrite 写库失败的日志若写回服务日志表会死循环，写之前打标记跳过
func MarkServeLogWrite(ctx context.Context) context.Context {
	return context.WithValue(ctx, serveLogWriteCtxKey{}, true)
}

// IsServeLogWrite 见 MarkServeLogWrite
func IsServeLogWrite(ctx context.Context) bool {
	v, _ := ctx.Value(serveLogWriteCtxKey{}).(bool)
	return v
}

// LoggingServeLogHandler 服务日志处理
// 需要将异常日志保存到服务日志时可以通过SetHandlers设置此方法
func LoggingServeLogHandler(ctx context.Context, in *glog.HandlerInput) {
	in.Next(ctx)

	if IsServeLogWrite(ctx) {
		return
	}

	err := g.Try(ctx, func(ctx context.Context) {
		var err error
		defer func() {
			if err != nil {
				panic(err)
			}
		}()

		// web服务日志不做记录，因为会导致重复记录
		r := g.RequestFromCtx(ctx)
		if r != nil && r.Server != nil && in.Logger.GetConfig().Path == r.Server.Logger().GetConfig().Path {
			return
		}

		conf, err := service.SysConfig().GetLoadServeLog(ctx)
		if err != nil {
			return
		}

		if conf == nil {
			return
		}

		if !conf.Switch {
			return
		}

		if in.LevelFormat == "" || !gstr.InArray(conf.LevelFormat, in.LevelFormat) {
			return
		}

		if in.Stack == "" {
			in.Stack = in.Logger.GetStack()
		}

		if len(in.Content) == 0 {
			in.Content = gstr.StrLimit(gvar.New(in.Values).String(), consts.MaxServeLogContentLen)
		}

		var data entity.SysServeLog
		data.TraceId = gctx.CtxId(ctx)
		data.LevelFormat = in.LevelFormat
		data.Content = in.Content
		data.Stack = gjson.New(charset.ParseStack(in.Stack))
		data.Line = strings.TrimRight(in.CallerPath, ":")
		data.TriggerNs = in.Time.UnixNano()
		data.Status = consts.StatusEnabled
		// 租户归属在入队/写库前固化（与 P3-6 访问/登录/短信/邮件日志一致）：
		// 队列消费者落库时无请求身份，故此处以当前上下文租户为准写入载荷，避免落成平台。
		// 无身份（队列/定时/登录前）与平台身份解析为 0，保持平台归属。
		data.TenantId = contexts.GetTenantId(ctx)

		if gstr.Contains(in.Content, `exception recovered`) {
			data.LevelFormat = "PANI"
		}

		if data.Stack.IsNil() {
			data.Stack = gjson.New(consts.NilJsonToString)
		}

		if conf.Queue {
			err = queue.Push(consts.QueueServeLogTopic, data)
		} else {
			err = service.SysServeLog().RealWrite(ctx, data)
		}
	})

	if err != nil {
		g.Dump("LoggingServeLogHandler err:", err)
	}
}

// InitTrace 初始化链路追踪
func InitTrace(ctx context.Context) {
	if !g.Cfg().MustGet(ctx, "jaeger.switch").Bool() {
		return
	}

	tp, err := jaeger.Init(simple.AppName(ctx), g.Cfg().MustGet(ctx, "jaeger.endpoint").String())
	if err != nil {
		g.Log().Fatal(ctx, err)
	}

	simple.Event().Register(consts.EventServerClose, func(ctx context.Context, args ...interface{}) {
		_ = tp.Shutdown(ctx)
		g.Log().Debug(ctx, "jaeger closed ..")
	})
}

// SetGFMode 设置gf运行模式
func SetGFMode(ctx context.Context) {
	mode := g.Cfg().MustGet(ctx, "system.mode").String()

	var modes = []string{gmode.DEVELOP, gmode.TESTING, gmode.STAGING, gmode.PRODUCT}

	// 未配置时 GoFrame 会按程序目录自动判断,源码目录会被判成 develop,开发功能会跟着打开
	if validate.InSlice(modes, mode) {
		gmode.Set(mode)
		return
	}

	g.Log().Warningf(ctx, "system.mode 未配置或无效(%q)，按 product 处理", mode)
	gmode.Set(gmode.PRODUCT)
}
