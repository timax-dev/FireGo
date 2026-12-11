package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"hotgo/internal/consts"
	_ "hotgo/internal/logic/admin"
	"hotgo/internal/model"
)

func assertDualPlaneCode(t *testing.T, err error, code int) {
	t.Helper()
	if code == 0 {
		if err != nil {
			t.Fatalf("期望放行，实际错误: %v", err)
		}
		return
	}
	if gerror.Code(err).Code() != code {
		t.Fatalf("期望 code=%d，实际 code=%d err=%v", code, gerror.Code(err).Code(), err)
	}
}

func TestPlatformAuthIdentityPolicy(t *testing.T) {
	tests := []struct {
		name string
		user *model.Identity
		code int
	}{
		{name: "平台公司管理员放行", user: &model.Identity{App: consts.AppAdmin, TenantId: 0, DeptType: consts.DeptTypeCompany}},
		{name: "真实租户拒绝进入平台", user: &model.Identity{App: consts.AppAdmin, TenantId: 8, DeptType: consts.DeptTypeTenant}, code: gcode.CodeSecurityReason.Code()},
		{name: "平台租户ID但非公司部门拒绝", user: &model.Identity{App: consts.AppAdmin, TenantId: 0, DeptType: consts.DeptTypeTenant}, code: gcode.CodeSecurityReason.Code()},
		{name: "空身份未认证", code: gcode.CodeNotAuthorized.Code()},
		{name: "非后台Token未认证", user: &model.Identity{App: consts.AppApi, TenantId: 0, DeptType: consts.DeptTypeCompany}, code: gcode.CodeNotAuthorized.Code()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertDualPlaneCode(t, validatePlatformPlaneUser(tt.user), tt.code)
		})
	}
}

func TestTenantAuthRequestPolicy(t *testing.T) {
	tenant := &model.Identity{App: consts.AppAdmin, TenantId: 8, DeptType: consts.DeptTypeTenant}
	readonly := &model.Identity{App: consts.AppAdmin, TenantId: 8, DeptType: consts.DeptTypeTenant, ImpersonatedBy: 1, ImpersonateMode: consts.HandoffModeReadonly}
	super := &model.Identity{App: consts.AppAdmin, TenantId: 8, DeptType: consts.DeptTypeTenant, ImpersonatedBy: 1, ImpersonateMode: consts.HandoffModeSuper}
	tests := []struct {
		name   string
		user   *model.Identity
		path   string
		method string
		code   int
	}{
		{name: "租户读取业务", user: tenant, path: "/member/list", method: http.MethodGet},
		{name: "租户写入业务", user: tenant, path: "/member/edit", method: http.MethodPost},
		{name: "平台身份拒绝进入租户", user: &model.Identity{App: consts.AppAdmin, TenantId: 0, DeptType: consts.DeptTypeCompany}, path: "/member/list", method: http.MethodGet, code: gcode.CodeSecurityReason.Code()},
		{name: "负租户ID拒绝", user: &model.Identity{App: consts.AppAdmin, TenantId: -1}, path: "/member/list", method: http.MethodGet, code: gcode.CodeSecurityReason.Code()},
		{name: "租户读取本租户只读信息", user: tenant, path: "/tenant/info", method: http.MethodGet},
		{name: "只读代理读取本租户只读信息", user: readonly, path: "/tenant/info", method: http.MethodGet},
		{name: "租户写tenantInfo仍拒绝", user: tenant, path: "/tenant/info", method: http.MethodPost, code: gcode.CodeSecurityReason.Code()},
		{name: "平台专属路径拒绝", user: tenant, path: "/tenant/list", method: http.MethodGet, code: gcode.CodeSecurityReason.Code()},
		{name: "只读代理可读", user: readonly, path: "/member/list", method: http.MethodGet},
		{name: "只读代理允许注销服务端会话", user: readonly, path: "/site/logout", method: http.MethodPost},
		{name: "只读代理POST拒绝", user: readonly, path: "/member/edit", method: http.MethodPost, code: gcode.CodeSecurityReason.Code()},
		{name: "只读代理PUT拒绝", user: readonly, path: "/member/edit", method: http.MethodPut, code: gcode.CodeSecurityReason.Code()},
		{name: "只读代理PATCH拒绝", user: readonly, path: "/member/edit", method: http.MethodPatch, code: gcode.CodeSecurityReason.Code()},
		{name: "只读代理DELETE拒绝", user: readonly, path: "/member/delete", method: http.MethodDelete, code: gcode.CodeSecurityReason.Code()},
		{name: "超管代理写入放行策略", user: super, path: "/member/edit", method: http.MethodPost},
		{name: "空身份未认证", path: "/member/list", method: http.MethodGet, code: gcode.CodeNotAuthorized.Code()},
		{name: "非后台Token未认证", user: &model.Identity{App: consts.AppApi, TenantId: 8}, path: "/member/list", method: http.MethodGet, code: gcode.CodeNotAuthorized.Code()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertDualPlaneCode(t, validateTenantPlaneRequest(tt.user, tt.path, tt.method), tt.code)
		})
	}
}

func TestDualPlanePublicPaths(t *testing.T) {
	for _, path := range []string{"/site/ping", "/site/config", "/site/loginConfig", "/site/accountLogin", "/site/mobileLogin", "/site/captcha"} {
		if !isDualPlanePublicPath(path, consts.AppPlatform) || !isDualPlanePublicPath(path, consts.AppTenant) {
			t.Fatalf("登录前公共路径未在双面放行: %s", path)
		}
	}
	if !isDualPlanePublicPath("/site/handoffLogin", consts.AppTenant) {
		t.Fatal("租户票据兑换必须免登录")
	}
	if isDualPlanePublicPath("/site/handoffLogin", consts.AppPlatform) {
		t.Fatal("平台面不得暴露票据兑换")
	}
	if isDualPlanePublicPath("/tenant/handoff", consts.AppPlatform) || isDualPlanePublicPath("/member/list", consts.AppTenant) {
		t.Fatal("受保护路径不得进入免登录白名单")
	}
	for _, path := range []string{"/site/myTenants", "/site/switchTenant"} {
		if isDualPlanePublicPath(path, consts.AppPlatform) || isDualPlanePublicPath(path, consts.AppTenant) {
			t.Fatalf("账号基础服务不得免登录: %s", path)
		}
	}
}

func TestDualPlaneAccountServicesSkipOnlyRoleAuthorization(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent(`{"router":{"admin":{"exceptAuth":[]},"platform":{"exceptAuth":[]},"tenant":{"exceptAuth":[]}}}`)
	if err != nil {
		t.Fatal(err)
	}
	g.Cfg().SetAdapter(adapter)
	t.Cleanup(func() {
		fileAdapter, fileErr := gcfg.NewAdapterFile()
		if fileErr != nil {
			t.Errorf("恢复文件配置失败: %v", fileErr)
			return
		}
		g.Cfg().SetAdapter(fileAdapter)
	})

	for _, path := range []string{"/site/myTenants", "/site/switchTenant"} {
		t.Run(path, func(t *testing.T) {
			server := ghttp.GetServer(fmt.Sprintf("dual-plane-account-service-%d", time.Now().UnixNano()))
			server.SetAddr("127.0.0.1:0")
			server.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(func(r *ghttp.Request) {
					NewMiddleware().verifyDualPlanePermission(r, consts.AppTenant, path)
				})
				group.ALL("/tenant/*", func(r *ghttp.Request) { r.Response.Write("account-service-ok") })
			})
			if err = server.Start(); err != nil {
				t.Fatal(err)
			}
			defer server.Shutdown()
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tenant"+path, nil))
			if recorder.Body.String() != "account-service-ok" {
				t.Fatalf("自身账号服务仍被角色鉴权阻断: status=%d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}

	server := ghttp.GetServer(fmt.Sprintf("dual-plane-role-protected-%d", time.Now().UnixNano()))
	server.SetAddr("127.0.0.1:0")
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(func(r *ghttp.Request) {
			NewMiddleware().verifyDualPlanePermission(r, consts.AppTenant, "/member/list")
		})
		group.ALL("/tenant/*", func(r *ghttp.Request) { r.Response.Write("unexpected") })
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/tenant/member/list", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() == "unexpected" {
		t.Fatalf("普通业务路径不应绕过角色鉴权: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
