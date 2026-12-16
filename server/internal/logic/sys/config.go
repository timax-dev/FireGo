// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/payment"
	"hotgo/internal/library/sms"
	"hotgo/internal/library/storager"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/library/token"
	"hotgo/internal/library/wechat"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/simple"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysConfig struct{}

func NewSysConfig() *sSysConfig {
	return &sSysConfig{}
}

func init() {
	service.RegisterSysConfig(NewSysConfig())
}

// Model 统一入口，自动带上租户过滤与写入归属维护。
func (s *sSysConfig) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysConfig.Ctx(ctx), option...)
}

// InitConfig 初始化系统配置
func (s *sSysConfig) InitConfig(ctx context.Context) {
	if err := s.LoadConfig(ctx); err != nil {
		g.Log().Fatalf(ctx, "InitConfig fail：%+v", err)
	}
}

// LoadConfig 加载系统配置
func (s *sSysConfig) LoadConfig(ctx context.Context) (err error) {
	wx, err := s.GetWechat(ctx)
	if err != nil {
		return
	}
	wechat.SetConfig(wx)

	pay, err := s.GetPay(ctx)
	if err != nil {
		return
	}
	payment.SetConfig(pay)

	upload, err := s.GetUpload(ctx)
	if err != nil {
		return
	}
	storager.SetConfig(upload)

	sm, err := s.GetSms(ctx)
	if err != nil {
		return
	}
	sms.SetConfig(sm)

	tk, err := s.GetLoadToken(ctx)
	if err != nil {
		return
	}
	token.SetConfig(tk)

	// 更多
	// ...
	return
}

// GetLogin 获取登录配置
func (s *sSysConfig) GetLogin(ctx context.Context) (conf *model.LoginConfig, err error) {
	models, err := s.GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "login"})
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetWechat 获取微信配置
// 微信配置会灌入进程级全局单例，必须只读平台值，避免租户请求污染其他租户。
func (s *sSysConfig) GetWechat(ctx context.Context) (conf *model.WechatConfig, err error) {
	models, err := s.getPlatformConfigByGroup(ctx, "wechat")
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetPay 获取支付配置
// 同 GetWechat：进程级全局单例，只读平台值。
func (s *sSysConfig) GetPay(ctx context.Context) (conf *model.PayConfig, err error) {
	models, err := s.getPlatformConfigByGroup(ctx, "pay")
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetSms 获取短信配置
// 同 GetWechat：进程级全局单例，只读平台值。
func (s *sSysConfig) GetSms(ctx context.Context) (conf *model.SmsConfig, err error) {
	models, err := s.getPlatformConfigByGroup(ctx, "sms")
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetGeo 获取地理配置
func (s *sSysConfig) GetGeo(ctx context.Context) (conf *model.GeoConfig, err error) {
	models, err := s.GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "geo"})
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetUpload 获取上传配置
// 同 GetWechat：进程级全局单例，只读平台值。
func (s *sSysConfig) GetUpload(ctx context.Context) (conf *model.UploadConfig, err error) {
	models, err := s.getPlatformConfigByGroup(ctx, "upload")
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetSmtp 获取邮件配置
func (s *sSysConfig) GetSmtp(ctx context.Context) (conf *model.EmailConfig, err error) {
	models, err := s.GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "smtp"})
	if err != nil {
		return
	}
	if err = gconv.Scan(models.List, &conf); err != nil {
		return
	}

	conf.Addr = fmt.Sprintf("%s:%d", conf.Host, conf.Port)

	return
}

// GetBasic 获取基础配置
func (s *sSysConfig) GetBasic(ctx context.Context) (conf *model.BasicConfig, err error) {
	models, err := s.GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		return
	}
	err = gconv.Scan(models.List, &conf)
	return
}

// GetLoadTCP 获取本地tcp配置
func (s *sSysConfig) GetLoadTCP(ctx context.Context) (conf *model.TCPConfig, err error) {
	err = g.Cfg().MustGet(ctx, "tcp").Scan(&conf)
	return
}

// GetLoadGenerate 获取本地生成配置
func (s *sSysConfig) GetLoadGenerate(ctx context.Context) (conf *model.GenerateConfig, err error) {
	err = g.Cfg().MustGet(ctx, "hggen").Scan(&conf)
	return
}

// GetLoadToken 获取本地token配置
func (s *sSysConfig) GetLoadToken(ctx context.Context) (conf *model.TokenConfig, err error) {
	err = g.Cfg().MustGet(ctx, "token").Scan(&conf)
	return
}

// GetLoadLog 获取本地日志配置
func (s *sSysConfig) GetLoadLog(ctx context.Context) (conf *model.LogConfig, err error) {
	err = g.Cfg().MustGet(ctx, "system.log").Scan(&conf)
	return
}

// GetLoadServeLog 获取本地服务日志配置
func (s *sSysConfig) GetLoadServeLog(ctx context.Context) (conf *model.ServeLogConfig, err error) {
	err = g.Cfg().MustGet(ctx, "system.serveLog").Scan(&conf)
	return
}

// GetConfigByGroup 获取指定分组的配置
// 返回当前身份的生效配置：平台默认 + 本租户覆盖（仅白名单内的展示类键可被覆盖）。
func (s *sSysConfig) GetConfigByGroup(ctx context.Context, in *sysin.GetConfigInp) (res *sysin.GetConfigModel, err error) {
	if in.Group == "" {
		err = gerror.New("分组不能为空")
		return
	}

	rows, err := tenantconf.EffectiveRows(ctx, in.Group)
	if err != nil {
		err = gerror.Wrapf(err, "获取配置分组[ %v ]失败，请稍后重试！", in.Group)
		return
	}
	return s.buildConfigModel(ctx, rows)
}

// GetConfigForBackstage 后台配置页读取入口（HTTP /config/get，DP3-01）。
//
// 与 GetConfigByGroup（内部能力读取：登录/发信/提现等按请求读配置）显式分离：
//   - 租户身份（含 Handoff 目标租户身份）：仅可读取含租户可覆盖键的分组（basic/theme），
//     且仅返回 tenantconf.IsOverridable 白名单键；分组内不含任何可覆盖键
//     （smtp/sms/pay/wechat/upload/geo/login/cash 等纯平台分组）时直接拒绝，绝不返回密钥；
//   - 平台身份：完整读取全部分组。
//
// 内部 GetBasic/GetLogin/GetSmtp/GetGeo/GetConfigByGroup(cash) 等系统运行时能力
// 不经过本入口，租户请求上下文下的发信/登录/提现不受影响。
func (s *sSysConfig) GetConfigForBackstage(ctx context.Context, in *sysin.GetConfigInp) (res *sysin.GetConfigModel, err error) {
	if in.Group == "" {
		return nil, gerror.New("分组不能为空")
	}

	if contexts.GetUser(ctx) != nil && !contexts.IsCompanyDept(ctx) {
		rows, err := tenantconf.EffectiveRows(ctx, in.Group)
		if err != nil {
			return nil, gerror.Wrapf(err, "获取配置分组[ %v ]失败，请稍后重试！", in.Group)
		}
		overridable := make([]*entity.SysConfig, 0, len(rows))
		for _, row := range rows {
			if row != nil && tenantconf.IsOverridable(row.Key) {
				overridable = append(overridable, row)
			}
		}
		if len(overridable) == 0 {
			return nil, gerror.Newf("配置分组[%v]属于平台统一配置，不支持租户查看或修改", in.Group)
		}
		return s.buildConfigModel(ctx, overridable)
	}

	return s.GetConfigByGroup(ctx, in)
}

// getPlatformConfigByGroup 只读平台默认配置，供进程级全局单例加载器使用。
func (s *sSysConfig) getPlatformConfigByGroup(ctx context.Context, group string) (res *sysin.GetConfigModel, err error) {
	rows, err := tenantconf.PlatformRows(ctx, group)
	if err != nil {
		err = gerror.Wrapf(err, "获取平台配置分组[ %v ]失败，请稍后重试！", group)
		return
	}
	return s.buildConfigModel(ctx, rows)
}

// buildConfigModel 将配置行按类型转换为分组键值结果。
func (s *sSysConfig) buildConfigModel(ctx context.Context, rows []*entity.SysConfig) (res *sysin.GetConfigModel, err error) {
	res = new(sysin.GetConfigModel)
	if len(rows) > 0 {
		res.List = make(g.Map, len(rows))
		for _, v := range rows {
			val, err := s.ConversionType(ctx, v)
			if err != nil {
				return nil, err
			}
			res.List[v.Key] = val
		}
	}

	res.List = simple.FilterMaskDemo(ctx, res.List)
	return
}

// ConversionType 转换类型
func (s *sSysConfig) ConversionType(ctx context.Context, models *entity.SysConfig) (value interface{}, err error) {
	if models == nil {
		err = gerror.New("数据不存在")
		return
	}
	return consts.ConvType(models.Value, models.Type), nil
}

// UpdateConfigByGroup 更新指定分组的配置
//
// 平台身份修改平台默认行（tenant_id=0）；租户身份只允许修改白名单内的展示类键，
// 首次修改时从平台默认复制出本租户的覆盖行，不触碰平台默认值。
func (s *sSysConfig) UpdateConfigByGroup(ctx context.Context, in *sysin.UpdateConfigInp) (err error) {
	if in.Group == "" {
		err = gerror.New("分组不能为空")
		return
	}
	if len(in.List) == 0 {
		return
	}

	// UPG-UX1：theme 分组枚举/色值合法性校验与导航风格联动规范化
	if in.Group == "theme" {
		if err = validateThemeConfig(in.List); err != nil {
			return
		}
	}

	tenantId := int64(0)
	if contexts.GetUser(ctx) != nil && !contexts.IsCompanyDept(ctx) {
		tenantId = contexts.GetTenantId(ctx)
		if tenantId <= 0 {
			return gerror.New("当前身份缺少租户信息，无法保存配置")
		}
		for k := range in.List {
			if !tenantconf.IsOverridable(k) {
				return gerror.Newf("配置项[%v]属于平台统一配置，不支持租户单独设置", k)
			}
		}
	}

	cols := dao.SysConfig.Columns()
	err = dao.SysConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		var targets map[string]int64
		if tenantId > 0 {
			keys := make([]string, 0, len(in.List))
			for k := range in.List {
				keys = append(keys, k)
			}
			targets, err = tenantconf.EnsureTenantOverride(ctx, tenantId, keys)
			if err != nil {
				return
			}
		} else {
			var models []*entity.SysConfig
			if err = s.Model(ctx).Where(cols.Group, in.Group).Where(cols.TenantId, 0).Scan(&models); err != nil {
				return
			}
			targets = make(map[string]int64, len(models))
			for k := range in.List {
				row := s.getConfigByKey(k, models)
				if row == nil {
					return gerror.Newf("暂不支持从前台添加变量，请先在数据库表[%v]中配置变量：%v", dao.SysConfig.Table(), k)
				}
				targets[k] = row.Id
			}
		}

		for k, v := range in.List {
			if _, err = s.Model(ctx).
				Where(cols.Id, targets[k]).
				Where(cols.TenantId, tenantId).
				Data(g.Map{cols.Value: v, cols.UpdatedAt: gtime.Now()}).
				Update(); err != nil {
				return
			}
		}

		// 只有平台默认值变更才刷新进程级全局单例；
		// 租户覆盖只影响自己的展示，绝不能写进共享单例。
		if tenantId == 0 {
			return s.syncUpdate(ctx, in)
		}
		return nil
	})

	if err != nil {
		return
	}

	tenantconf.Invalidate(ctx, tenantId)
	global.PublishClusterSync(ctx, consts.ClusterSyncSysconfig, nil)
	return
}

func (s *sSysConfig) getConfigByKey(key string, models []*entity.SysConfig) *entity.SysConfig {
	if len(models) == 0 {
		return nil
	}

	for _, v := range models {
		if key == v.Key {
			return v
		}
	}
	return nil
}

// syncUpdate 同步更新一些加载配置
func (s *sSysConfig) syncUpdate(ctx context.Context, in *sysin.UpdateConfigInp) (err error) {
	var cfg any
	switch in.Group {
	case "wechat":
		cfg, err = s.GetWechat(ctx)
		if err == nil {
			wechat.SetConfig(cfg.(*model.WechatConfig))
		}
	case "pay":
		cfg, err = s.GetPay(ctx)
		if err == nil {
			payment.SetConfig(cfg.(*model.PayConfig))
		}
	case "upload":
		cfg, err = s.GetUpload(ctx)
		if err == nil {
			storager.SetConfig(cfg.(*model.UploadConfig))
		}
	case "sms":
		cfg, err = s.GetSms(ctx)
		if err == nil {
			sms.SetConfig(cfg.(*model.SmsConfig))
		}
	}

	if err != nil {
		err = gerror.Newf("syncUpdate %v conifg fail：%+v", in.Group, err.Error())
	}
	return
}

// ClusterSync 集群同步
func (s *sSysConfig) ClusterSync(ctx context.Context, message *gredis.Message) {
	// 配置可能来自平台默认值变更或租户覆盖变更，统一清空全部租户的生效配置缓存，
	// 保证集群各节点读到一致结果。
	tenantconf.Invalidate(ctx, 0)
	if err := s.LoadConfig(ctx); err != nil {
		g.Log().Errorf(ctx, "ClusterSync fail：%+v", err)
	}
}


// themeNavModes / themeNavThemes / themeDarkThemes / themePageAnimateTypes 主题配置合法值白名单。
var (
	themeDarkThemes       = []string{"light", "dark"}
	themeNavModes         = []string{"vertical", "horizontal", "horizontal-mix", "double-column"}
	themeNavThemes        = []string{"dark", "light", "header-dark"}
	themePageAnimateTypes = []string{"zoom-fade", "zoom-out", "fade-slide", "fade", "fade-bottom", "fade-scale"}
)

// themeAppThemePattern 合法 #RRGGBB 十六进制色值。
var themeAppThemePattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// validateThemeConfig 校验 theme 分组提交值，并在必要时就地规范化。
//   - themeDarkTheme ∈ {light, dark}
//   - themeNavMode ∈ {vertical, horizontal, horizontal-mix, double-column}
//   - themeNavTheme ∈ {dark, light, header-dark}
//   - themeAppTheme 为合法 #RRGGBB
//   - themePageAnimateType 非空且在支持的动画类型集合内
//   - horizontal + light 规范化为 dark（与前端顶栏模式一致）
func validateThemeConfig(list g.Map) error {
	if v, ok := list["themeDarkTheme"]; ok {
		val := gconv.String(v)
		if !validate.InSlice(themeDarkThemes, val) {
			return gerror.Newf("默认主题[themeDarkTheme]取值不正确，可选值：%v", strings.Join(themeDarkThemes, "、"))
		}
	}
	if v, ok := list["themeNavMode"]; ok {
		val := gconv.String(v)
		if !validate.InSlice(themeNavModes, val) {
			return gerror.Newf("导航模式[themeNavMode]取值不正确，可选值：%v", strings.Join(themeNavModes, "、"))
		}
	}
	if v, ok := list["themeNavTheme"]; ok {
		val := gconv.String(v)
		if !validate.InSlice(themeNavThemes, val) {
			return gerror.Newf("导航风格[themeNavTheme]取值不正确，可选值：%v", strings.Join(themeNavThemes, "、"))
		}
	}
	if v, ok := list["themeAppTheme"]; ok {
		val := gconv.String(v)
		if !themeAppThemePattern.MatchString(val) {
			return gerror.Newf("系统主题色[themeAppTheme]必须为 #RRGGBB 十六进制色值，当前：%v", val)
		}
	}
	if v, ok := list["themePageAnimateType"]; ok {
		val := gconv.String(v)
		if val == "" || !validate.InSlice(themePageAnimateTypes, val) {
			return gerror.Newf("路由动画类型[themePageAnimateType]取值不正确，可选值：%v", strings.Join(themePageAnimateTypes, "、"))
		}
	}

	// 导航模式联动：顶部菜单（horizontal）不支持白色侧边栏，规范化为暗色
	if mode, ok := list["themeNavMode"]; ok && gconv.String(mode) == "horizontal" {
		if theme, ok2 := list["themeNavTheme"]; ok2 && gconv.String(theme) == "light" {
			list["themeNavTheme"] = "dark"
		}
	}
	return nil
}

// GetThemeDefault 读取当前身份生效的全局默认菜单与外观配置。
// 平台身份读平台默认（tenant_id=0），租户身份读租户覆盖合并后的生效值；
// 缺失项按代码默认值兜底（不返回空字段，避免前端出现 undefined）。
func (s *sSysConfig) GetThemeDefault(ctx context.Context) (conf *model.ThemeConfig, err error) {
	conf = model.DefaultThemeConfig()
	rows, err := tenantconf.EffectiveRows(ctx, "theme")
	if err != nil {
		return nil, gerror.Wrap(err, "获取默认菜单与外观配置失败，请稍后重试！")
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		val, convErr := s.ConversionType(ctx, row)
		if convErr != nil {
			continue
		}
		switch row.Key {
		case "themeDarkTheme":
			if v := gconv.String(val); v != "" {
				conf.DarkTheme = v
			}
		case "themeAppTheme":
			if v := gconv.String(val); v != "" {
				conf.AppTheme = v
			}
		case "themeNavTheme":
			if v := gconv.String(val); v != "" {
				conf.NavTheme = v
			}
		case "themeNavMode":
			if v := gconv.String(val); v != "" {
				conf.NavMode = v
			}
		case "themeHeaderFixed":
			conf.HeaderFixed = gconv.Bool(val)
		case "themeHeaderReload":
			conf.HeaderReload = gconv.Bool(val)
		case "themeMultiTabsShow":
			conf.MultiTabsShow = gconv.Bool(val)
		case "themeMultiTabsFixed":
			conf.MultiTabsFixed = gconv.Bool(val)
		case "themeCrumbsShow":
			conf.CrumbsShow = gconv.Bool(val)
		case "themeCrumbsShowIcon":
			conf.CrumbsShowIcon = gconv.Bool(val)
		case "themeIsPageAnimate":
			conf.IsPageAnimate = gconv.Bool(val)
		case "themePageAnimateType":
			if v := gconv.String(val); v != "" {
				conf.PageAnimateType = v
			}
		}
	}
	// 兜底校验：非法/缺失值回落代码基线，保证与前端合并引擎同口径
	if !validate.InSlice(themeDarkThemes, conf.DarkTheme) {
		conf.DarkTheme = "light"
	}
	if !validate.InSlice(themeNavModes, conf.NavMode) {
		conf.NavMode = "double-column"
	}
	if !validate.InSlice(themeNavThemes, conf.NavTheme) {
		conf.NavTheme = "light"
	}
	if !themeAppThemePattern.MatchString(conf.AppTheme) {
		conf.AppTheme = "#2d8cf0"
	}
	if !validate.InSlice(themePageAnimateTypes, conf.PageAnimateType) {
		conf.PageAnimateType = "zoom-fade"
	}
	if conf.NavMode == "horizontal" && conf.NavTheme == "light" {
		conf.NavTheme = "dark"
	}
	return conf, nil
}
