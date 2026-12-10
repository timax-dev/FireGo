package middleware

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"

	hgexamplecrons "hotgo/addons/hgexample/crons"
	hgexampleglobal "hotgo/addons/hgexample/global"
	hgexamplequeues "hotgo/addons/hgexample/queues"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/model"
)

const addonRuntimeHTTPModule = "mw_runtime_guard"

type addonRuntimeHTTPTestModule struct {
	skeleton *addons.Skeleton
	ctx      context.Context
}

func (m *addonRuntimeHTTPTestModule) Start(option *addons.Option) error { return nil }
func (m *addonRuntimeHTTPTestModule) Stop() error                       { return nil }
func (m *addonRuntimeHTTPTestModule) Ctx() context.Context              { return m.ctx }
func (m *addonRuntimeHTTPTestModule) GetSkeleton() *addons.Skeleton     { return m.skeleton }
func (m *addonRuntimeHTTPTestModule) Install(context.Context) error     { return nil }
func (m *addonRuntimeHTTPTestModule) Upgrade(context.Context) error     { return nil }
func (m *addonRuntimeHTTPTestModule) UnInstall(context.Context) error   { return nil }

func requireAddonRuntimeHTTPVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("HTTP/Cron/Queue 运行期写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func addonRuntimeHTTPCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func TestAddonRuntimeHTTPAndWorkerGuard(t *testing.T) {
	requireAddonRuntimeHTTPVerifyDB(t)
	ctx := context.Background()
	module := &addonRuntimeHTTPTestModule{
		skeleton: &addons.Skeleton{Name: addonRuntimeHTTPModule, Label: "HTTP运行期守卫", Scope: consts.ModuleScopeTenant},
		ctx:      ctx,
	}
	addons.RegisterModule(module)
	cleanup := func() {
		_, _ = addons.GetModel(context.Background()).Where("name", addonRuntimeHTTPModule).Delete()
		addons.InvalidateModuleEnabledCache(context.Background(), addonRuntimeHTTPModule)
	}
	cleanup()
	t.Cleanup(cleanup)

	server := ghttp.GetServer("addon-runtime-http-guard")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(func(r *ghttp.Request) {
			r.SetCtxVar(consts.ContextHTTPKey, &model.Context{Data: g.Map{}, Module: consts.AppAdmin})
			r.Middleware.Next()
		}, NewMiddleware().Addon)
		group.GET("/admin/"+addonRuntimeHTTPModule+"/test", func(r *ghttp.Request) {
			r.Response.Write("allowed")
		})
		group.GET("/admin/not_exists/test", func(r *ghttp.Request) {
			r.Response.Write("should-not-run")
		})
	})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 HTTP 测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	request := func(moduleName string) string {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest("GET", "/admin/"+moduleName+"/test", nil))
		return recorder.Body.String()
	}

	body := request(addonRuntimeHTTPModule)
	addonRuntimeHTTPCheck(t, "RG01 HTTP 默认放行", strings.Contains(body, "allowed"), body)
	if err := addons.SetRuntimeStatus(ctx, module, consts.AddonsInstallStatusUn); err != nil {
		t.Fatalf("停用模块夹具失败: %v", err)
	}
	addons.InvalidateModuleEnabledCache(ctx, addonRuntimeHTTPModule)
	body = request(addonRuntimeHTTPModule)
	addonRuntimeHTTPCheck(t, "RG02 HTTP 停用后免重启拦截", strings.Contains(body, "已停用或维护中") && !strings.Contains(body, "allowed"), body)

	hgexampleglobal.Init(ctx, module.GetSkeleton())
	cronCalls := 0
	queueCalls := 0
	cronErr := hgexamplecrons.Execute(ctx, func(context.Context) error { cronCalls++; return nil })
	queueErr := hgexamplequeues.Execute(ctx, func(context.Context) error { queueCalls++; return nil })
	addonRuntimeHTTPCheck(t, "RG03 Cron 停用守卫跳过执行", cronErr == nil && cronCalls == 0, fmt.Sprintf("calls=%d err=%v", cronCalls, cronErr))
	addonRuntimeHTTPCheck(t, "RG04 Queue 停用守卫跳过执行", queueErr == nil && queueCalls == 0, fmt.Sprintf("calls=%d err=%v", queueCalls, queueErr))

	if err := addons.SetRuntimeStatus(ctx, module, consts.AddonsInstallStatusOk); err != nil {
		t.Fatalf("启用模块夹具失败: %v", err)
	}
	body = request(addonRuntimeHTTPModule)
	addonRuntimeHTTPCheck(t, "RG05 缓存未失效时仍按旧状态拦截", strings.Contains(body, "已停用或维护中"), body)
	addons.InvalidateModuleEnabledCache(ctx, addonRuntimeHTTPModule)
	body = request(addonRuntimeHTTPModule)
	addonRuntimeHTTPCheck(t, "RG06 HTTP 启用并失效后立即放行", strings.Contains(body, "allowed"), body)
	cronErr = hgexamplecrons.Execute(ctx, func(context.Context) error { cronCalls++; return nil })
	queueErr = hgexamplequeues.Execute(ctx, func(context.Context) error { queueCalls++; return nil })
	addonRuntimeHTTPCheck(t, "RG07 Cron 启用后恢复执行", cronErr == nil && cronCalls == 1, fmt.Sprintf("calls=%d err=%v", cronCalls, cronErr))
	addonRuntimeHTTPCheck(t, "RG08 Queue 启用后恢复执行", queueErr == nil && queueCalls == 1, fmt.Sprintf("calls=%d err=%v", queueCalls, queueErr))

	body = request("not_exists")
	addonRuntimeHTTPCheck(t, "RG09 未知模块不 panic 且拒绝", strings.Contains(body, "未注册") && !strings.Contains(body, "should-not-run"), body)
}
