package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"

	_ "hotgo/addons/hgexample"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	_ "hotgo/internal/logic/middleware"
	"hotgo/internal/router/genrouter"
)

func dualPlaneTestConfig(t *testing.T, legacy bool) context.Context {
	t.Helper()
	return dualPlaneTestConfigRaw(t, fmt.Sprintf(`{"router":{"admin":{"legacyCompat":%t}}}`, legacy))
}

// dualPlaneTestConfigWithGenIPs 构造带 hggen.allowedIPs 的内存配置，用于开发白名单行为验证。
func dualPlaneTestConfigWithGenIPs(t *testing.T, legacy bool, ips []string) context.Context {
	t.Helper()
	raw, err := json.Marshal(map[string]interface{}{
		"router": map[string]interface{}{"admin": map[string]interface{}{"legacyCompat": legacy}},
		"hggen":  map[string]interface{}{"allowedIPs": ips},
	})
	if err != nil {
		t.Fatalf("序列化内存路由配置失败: %v", err)
	}
	return dualPlaneTestConfigRaw(t, string(raw))
}

func dualPlaneTestConfigRaw(t *testing.T, content string) context.Context {
	t.Helper()
	adapter, err := gcfg.NewAdapterContent(content)
	if err != nil {
		t.Fatalf("创建内存路由配置失败: %v", err)
	}
	g.Cfg().SetAdapter(adapter)
	return context.Background()
}

func startDualPlaneServer(t *testing.T, server *ghttp.Server) {
	t.Helper()
	server.SetAddr("127.0.0.1:0")
	if err := server.Start(); err != nil {
		t.Fatalf("启动隔离测试 HTTP Server 失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
}

func routeSet(t *testing.T, server *ghttp.Server) map[string]bool {
	startDualPlaneServer(t, server)
	set := make(map[string]bool)
	for _, item := range server.GetRoutes() {
		set[item.Method+" "+item.Route] = true
	}
	return set
}

func requireRoute(t *testing.T, routes map[string]bool, method, path string, want bool) {
	t.Helper()
	if got := routes[method+" "+path]; got != want {
		t.Fatalf("路由 %s %s 存在性=%t，期望=%t", method, path, got, want)
	}
}

func requireRouteHTTP(t *testing.T, server *ghttp.Server, method, path string, want bool) {
	t.Helper()
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	got := recorder.Code != http.StatusNotFound
	if got != want {
		t.Fatalf("路由 %s %s 存在性=%t（HTTP %d），期望=%t", method, path, got, recorder.Code, want)
	}
}

func TestDualPlaneRouterBoundaries(t *testing.T) {
	ctx := dualPlaneTestConfig(t, true)
	server := ghttp.GetServer(fmt.Sprintf("dual-plane-boundary-%d", time.Now().UnixNano()))
	server.Group("/", func(group *ghttp.RouterGroup) {
		Tenant(ctx, group)
		Platform(ctx, group)
	})
	routes := routeSet(t, server)
	requireRoute(t, routes, http.MethodGet, "/tenant/curdDemo/list", true)
	requireRoute(t, routes, http.MethodGet, "/platform/tenant/list", true)
	requireRoute(t, routes, http.MethodGet, "/tenant/tenant/list", false)
	requireRoute(t, routes, http.MethodGet, "/tenant/tenant/info", true)
	requireRoute(t, routes, http.MethodGet, "/tenant/package/list", false)
	requireRoute(t, routes, http.MethodGet, "/tenant/aiCode/inspect", false)
	requireRoute(t, routes, http.MethodGet, "/tenant/member/list", true)
	requireRoute(t, routes, http.MethodGet, "/platform/curdDemo/list", false)
	requireRoute(t, routes, http.MethodGet, "/platform/package/list", true)
	requireRoute(t, routes, http.MethodGet, "/platform/member/list", true)
	requireRoute(t, routes, http.MethodGet, "/platform/site/myTenants", true)
	requireRoute(t, routes, http.MethodPost, "/platform/site/switchTenant", true)
	requireRoute(t, routes, http.MethodGet, "/tenant/site/myTenants", true)
	requireRoute(t, routes, http.MethodPost, "/tenant/site/switchTenant", true)
}

func TestDualPlaneLegacyCompatibility(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(fmt.Sprintf("legacy=%t", legacy), func(t *testing.T) {
			ctx := dualPlaneTestConfig(t, legacy)
			for _, probe := range []struct {
				method string
				path   string
				want   bool
			}{
				{method: http.MethodGet, path: "/admin/curdDemo/list", want: legacy},
				{method: http.MethodPost, path: "/admin/site/accountLogin", want: legacy},
				{method: http.MethodPost, path: "/platform/site/accountLogin", want: true},
				{method: http.MethodGet, path: "/tenant/member/list", want: true},
			} {
				server := ghttp.GetServer(fmt.Sprintf("dual-plane-legacy-%d", time.Now().UnixNano()))
				server.Group("/", func(group *ghttp.RouterGroup) { Admin(ctx, group) })
				startDualPlaneServer(t, server)
				requireRouteHTTP(t, server, probe.method, probe.path, probe.want)
			}
		})
	}
}

func TestAddonPlaneRouterPrefix(t *testing.T) {
	ctx := dualPlaneTestConfig(t, true)
	for _, tt := range []struct {
		scope string
		want  string
	}{
		{scope: consts.ModuleScopePlatform, want: "/platform/demo"},
		{scope: consts.ModuleScopeTenant, want: "/tenant/demo"},
		{scope: consts.ModuleScopeAccount, want: "/tenant/demo"},
		{scope: "invalid", want: "/tenant/demo"},
	} {
		if got := addons.PlaneRouterPrefix(ctx, tt.scope, "demo"); got != tt.want {
			t.Fatalf("scope=%s 前缀=%s，期望=%s", tt.scope, got, tt.want)
		}
	}
	if got := addons.RouterPrefix(ctx, consts.AppAdmin, "demo"); got != "/admin/demo" {
		t.Fatalf("旧 RouterPrefix 签名/行为被破坏: %s", got)
	}
}

func TestDualPlaneAddonRouteScope(t *testing.T) {
	ctx := dualPlaneTestConfig(t, false)
	server := ghttp.GetServer(fmt.Sprintf("dual-plane-addon-%d", time.Now().UnixNano()))
	if err := addons.StartModules(ctx, &addons.Option{Server: server}); err != nil {
		t.Fatalf("启动示例插件失败: %v", err)
	}
	routes := routeSet(t, server)
	requireRoute(t, routes, http.MethodGet, "/tenant/hgexample/tenantOrder/list", true)
	requireRoute(t, routes, http.MethodGet, "/platform/hgexample/tenantOrder/list", false)
	requireRoute(t, routes, http.MethodGet, "/admin/hgexample/tenantOrder/list", false)
}

func TestDualPlaneEntryRedirects(t *testing.T) {
	ctx := dualPlaneTestConfig(t, true)
	server := ghttp.GetServer(fmt.Sprintf("dual-plane-entry-%d", time.Now().UnixNano()))
	server.Group("/", func(group *ghttp.RouterGroup) { Home(ctx, group) })
	startDualPlaneServer(t, server)
	for path, want := range map[string]string{
		"/ops": "/admin/?plane=platform#/login",
		"/app": "/admin/?plane=tenant#/login",
		"/":    "/admin/",
	} {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusFound || recorder.Header().Get("Location") != want {
			t.Fatalf("入口 %s 跳转 status=%d location=%q，期望 302 %q", path, recorder.Code, recorder.Header().Get("Location"), want)
		}
	}
}

// ---- DP2-01：genrouter 平台注册表动态分发与 Develop 白名单解耦 ----

// dp2ProbeController 测试探针控制器：验证 genrouter 平台注册表的动态分发与跨面排除。
type dp2ProbeController struct{}

type dp2ProbeReq struct {
	g.Meta `path:"/dp2Probe/list" method:"get" tags:"DP2测试" summary:"探针列表"`
}
type dp2ProbeRes struct{}

func (c *dp2ProbeController) List(ctx context.Context, req *dp2ProbeReq) (res *dp2ProbeRes, err error) {
	return
}

// appendProbeToBothRegistries 动态把探针控制器同时追加到平台与租户注册表（t.Cleanup 还原）。
// 平台域控制器误入 LoginRequiredRouter 时，RegisterTenant 必须按注册表去重排除。
func appendProbeToBothRegistries(t *testing.T) {
	t.Helper()
	savedPlatform := genrouter.PlatformLoginRequiredRouter
	savedLogin := genrouter.LoginRequiredRouter
	genrouter.PlatformLoginRequiredRouter = append(append([]interface{}{}, savedPlatform...), dp2ProbeController{})
	genrouter.LoginRequiredRouter = append(append([]interface{}{}, savedLogin...), dp2ProbeController{})
	t.Cleanup(func() {
		genrouter.PlatformLoginRequiredRouter = savedPlatform
		genrouter.LoginRequiredRouter = savedLogin
	})
}

// TestGenRouterPlatformDynamicDispatch 平台注册表控制器必须只进 /platform 与 legacy /admin，
// 且 RegisterTenant 按注册表自动排除（不再依赖硬编码 switch）。
func TestGenRouterPlatformDynamicDispatch(t *testing.T) {
	ctx := dualPlaneTestConfig(t, true)
	appendProbeToBothRegistries(t)

	server := ghttp.GetServer(fmt.Sprintf("dp2-dispatch-%d", time.Now().UnixNano()))
	server.Group("/", func(group *ghttp.RouterGroup) { Admin(ctx, group) })
	routes := routeSet(t, server)

	// /platform/<route> 必须命中
	requireRoute(t, routes, http.MethodGet, "/platform/dp2Probe/list", true)
	// /tenant/<route> 必须不存在（HTTP 层面 404）
	requireRouteHTTP(t, server, http.MethodGet, "/tenant/dp2Probe/list", false)
	// legacyCompat=true 时 /admin/<route> 必须命中
	requireRoute(t, routes, http.MethodGet, "/admin/dp2Probe/list", true)
}

// TestGenRouterPlatformNotBlockedByDevelopWhitelist 生产空开发白名单（hggen.allowedIPs=[]）
// 不得误拦平台生成路由：
//  1. 结构断言：genrouter 注册的平台路由（套餐/AI 工作台）不得绑定 Develop 中间件——
//     否则登录后的平台管理员在生产非白名单 IP 下会被「当前IP[...]没有配置生成白名单」误拦；
//  2. 行为断言：请求应被 PlatformAuth 的登录校验拦截，而非 Develop 的白名单提示。
func TestGenRouterPlatformNotBlockedByDevelopWhitelist(t *testing.T) {
	ctx := dualPlaneTestConfigWithGenIPs(t, true, []string{})
	server := ghttp.GetServer(fmt.Sprintf("dp2-whitelist-%d", time.Now().UnixNano()))
	server.Group("/", func(group *ghttp.RouterGroup) { Admin(ctx, group) })
	startDualPlaneServer(t, server)

	// 1. 结构断言：平台面生成路由的中间件链不含 Develop
	for _, item := range server.GetRoutes() {
		if !strings.HasPrefix(item.Route, "/platform/package/") && !strings.HasPrefix(item.Route, "/platform/aiCode/") {
			continue
		}
		if strings.Contains(item.Middleware, "Develop") {
			t.Fatalf("平台生成路由 %s 仍绑定 Develop 白名单中间件，middleware=%s", item.Route, item.Middleware)
		}
	}

	// 2. 行为断言：空白名单下未被 Develop 拦截
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/platform/package/list", nil))

	if recorder.Code == http.StatusNotFound {
		t.Fatalf("/platform/package/list 不应 404，实际 HTTP %d", recorder.Code)
	}
	body := recorder.Body.String()
	if strings.Contains(body, "白名单") {
		t.Fatalf("平台生成路由仍被 Develop 白名单拦截（RegisterPlatform 不应挂 Develop 中间件），响应：%s", body)
	}
	var decoded struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("响应体不是合法 JSON：%v，body=%s", err, body)
	}
	if decoded.Code != gcode.CodeNotAuthorized.Code() {
		t.Fatalf("未登录请求应返回未授权码 %d（PlatformAuth 拦截），实际 code=%d body=%s",
			gcode.CodeNotAuthorized.Code(), decoded.Code, body)
	}
}
