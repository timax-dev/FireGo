// Package middleware
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package middleware

import (
	"bytes"
	"context"
	"fmt"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gmode"
	"go.opentelemetry.io/otel/attribute"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/response"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/service"
	"hotgo/utility/simple"
	"hotgo/utility/validate"
	"io"
	"net/http"
	"strings"
)

type sMiddleware struct {
	LoginUrl         string // 登录路由地址
	DemoWhiteList    g.Map  // 演示模式放行的路由白名单
	NotRecordRequest g.Map  // 不记录请求数据的路由（当前请求数据过大时会影响响应效率，可以将路径放到该选项中改善）
}

func init() {
	service.RegisterMiddleware(NewMiddleware())
}

func NewMiddleware() *sMiddleware {
	return &sMiddleware{
		LoginUrl: "/common",
		DemoWhiteList: g.Map{
			"/admin/site/accountLogin": struct{}{}, // 账号登录
			"/admin/site/mobileLogin":  struct{}{}, // 手机号登录
			"/admin/genCodes/preview":  struct{}{}, // 预览代码
		},
		NotRecordRequest: g.Map{
			"/admin/upload/file":       struct{}{}, // 上传文件
			"/admin/upload/uploadPart": struct{}{}, // 上传分片
		},
	}
}

// Ctx 初始化请求上下文
func (s *sMiddleware) Ctx(r *ghttp.Request) {
	// 国际化
	r.SetCtx(gi18n.WithLanguage(r.Context(), simple.GetHeaderLocale(r.Context())))

	data := make(g.Map)
	data["request.body"] = gjson.New(nil)
	if shouldCaptureRequestBody(r.Method, r.URL.Path, r.ContentLength, s.NotRecordRequest) {
		data["request.body"] = readCaptureRequestBody(r)
	}

	contexts.Init(r, &model.Context{
		Data:   data,
		Module: getModule(r.URL.Path),
	})

	if len(r.Cookie.GetSessionId()) == 0 {
		r.Cookie.SetSessionId(gctx.CtxId(r.Context()))
	}

	// 主请求保留取消信号；仅需要脱离生命周期的异步任务显式使用 SafeGoDetached。
	r.Middleware.Next()
}

const maxCaptureBodyBytes = 64 * 1024

func shouldCaptureRequestBody(method, path string, contentLength int64, notRecord map[string]any) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	if _, ok := notRecord[path]; ok {
		return false
	}
	return contentLength != 0 && contentLength <= maxCaptureBodyBytes
}

func readCaptureRequestBody(r *ghttp.Request) *gjson.Json {
	if r == nil || r.Request == nil || r.Request.Body == nil {
		return gjson.New(nil)
	}
	original := r.Request.Body
	body, err := io.ReadAll(io.LimitReader(original, maxCaptureBodyBytes+1))
	// 无论是否采集都恢复请求体，避免访问日志破坏正常业务参数解析。
	r.Request.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(body), original), original}
	if err != nil || len(body) == 0 || len(body) > maxCaptureBodyBytes {
		return gjson.New(nil)
	}
	return gjson.New(body)
}

func getModule(path string) (module string) {
	slice := strings.Split(path, "/")
	if len(slice) < 2 {
		module = consts.AppDefault
		return
	}

	if slice[1] == "" {
		module = consts.AppDefault
		return
	}
	return slice[1]
}

// CORS allows Cross-origin resource sharing.
func (s *sMiddleware) CORS(r *ghttp.Request) {
	opts, allow := resolveCORSOptions(
		gmode.IsProduct(),
		g.Cfg().MustGet(r.Context(), "server.cors.allowedOrigins").Strings(),
		r.Header.Get("Origin"),
	)
	if allow {
		opts.AllowHeaders = mergeCORSAllowHeaders(opts.AllowHeaders, r.Header.Get("Access-Control-Request-Headers"))
		r.Response.CORS(opts)
	}
	r.Middleware.Next()
}

// DemoLimit 演示系统操作限制
func (s *sMiddleware) DemoLimit(r *ghttp.Request) {
	if !simple.IsDemo(r.Context()) {
		r.Middleware.Next()
		return
	}

	if r.Method == http.MethodPost {
		if _, ok := s.DemoWhiteList[r.URL.Path]; ok {
			r.Middleware.Next()
			return
		}
		response.JsonExit(r, gcode.CodeNotSupported.Code(), "演示系统禁止操作！")
		return
	}

	r.Middleware.Next()
}

// Addon 模块中间件：识别编译注册模块并执行运行期熔断。
func (s *sMiddleware) Addon(r *ghttp.Request) {
	var ctx = r.Context()
	customCtx := contexts.Get(ctx)
	if customCtx == nil || customCtx.Module == "" {
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "应用模块未初始化")
		return
	}

	// 替换掉应用模块前缀
	path := gstr.Replace(r.URL.Path, "/"+customCtx.Module+"/", "", 1)
	ss := gstr.Explode("/", path)
	if len(ss) == 0 || ss[0] == "" {
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "模块未识别")
		return
	}

	module, ok := addons.TryGetModule(ss[0])
	if !ok || module == nil {
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "模块「"+ss[0]+"」未注册")
		return
	}
	sk := module.GetSkeleton()
	if sk == nil {
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "模块「"+ss[0]+"」骨架未初始化")
		return
	}
	if err := addons.RequireModuleEnabled(ctx, sk.Name); err != nil {
		response.JsonExit(r, gcode.CodeNotSupported.Code(), err.Error())
		return
	}

	contexts.SetAddonName(ctx, sk.Name)
	r.Middleware.Next()
}

// DeliverUserContext 将用户信息传递到上下文中
func (s *sMiddleware) DeliverUserContext(r *ghttp.Request) (err error) {
	user, err := token.ParseLoginUser(r)
	if err != nil {
		return
	}

	switch user.App {
	case consts.AppAdmin:
		if err = service.AdminSite().BindUserContext(r.Context(), user); err != nil {
			return
		}
	default:
		contexts.SetUser(r.Context(), user)
	}
	// 链路附加真实租户身份（G-10）；代管视图在 AdminAuth 应用后另行记录
	s.traceTenant(r, "middleware.tenant")
	return
}

// traceTenant 为请求链路附加租户身份属性（G-10）。
// 沿用 middleware.ctx 的既有模式：创建子 span、写入属性后立即结束。
// tenant_id 记真实身份（平台 0），view_tenant_id 记代管目标（未代管为 0），
// 与审计日志口径（G-08）一致，使链路可按租户检索。
// jaeger.switch 关闭时直接返回，不产生 span。
func (s *sMiddleware) traceTenant(r *ghttp.Request, name string) {
	ctx := r.Context()
	if !g.Cfg().MustGet(ctx, "jaeger.switch").Bool() {
		return
	}
	_, span := gtrace.NewSpan(ctx, name)
	span.SetAttributes(
		attribute.Int64("tenant_id", contexts.GetTenantId(ctx)),
		attribute.Int64("view_tenant_id", contexts.GetViewTenantId(ctx)),
		attribute.Int64("member_id", contexts.GetUserId(ctx)),
	)
	span.End()
}

// IsExceptAuth 是否是不需要验证权限的路由地址
func (s *sMiddleware) IsExceptAuth(ctx context.Context, appName, path string) bool {
	pathList := g.Cfg().MustGet(ctx, fmt.Sprintf("router.%v.exceptAuth", appName)).Strings()

	for i := 0; i < len(pathList); i++ {
		if validate.InSliceExistStr(pathList[i], path) {
			return true
		}
	}
	return false
}

// IsExceptLogin 是否是不需要登录的路由地址
func (s *sMiddleware) IsExceptLogin(ctx context.Context, appName, path string) bool {
	pathList := g.Cfg().MustGet(ctx, fmt.Sprintf("router.%v.exceptLogin", appName)).Strings()

	for i := 0; i < len(pathList); i++ {
		if validate.InSliceExistStr(pathList[i], path) {
			return true
		}
	}
	return false
}
