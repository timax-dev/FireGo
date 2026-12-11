package router

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"

	_ "hotgo/addons/hgexample"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	_ "hotgo/internal/logic/middleware"
)

func dualPlaneTestConfig(t *testing.T, legacy bool) context.Context {
	t.Helper()
	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`{"router":{"admin":{"legacyCompat":%t}}}`, legacy))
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
