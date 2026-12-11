package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
	"hotgo/internal/model"
	"hotgo/internal/service"
)

func tcMustBindForQA(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定租户成员 %d 失败: %v", memberId, err)
	}
	return ctx
}

func TestQA1PlaneMenuAndRoleAuthorization(t *testing.T) {
	requireVerifyDB(t)
	ctx := pkgCtx()
	service.AdminMember().LoadSuperAdmin(ctx)
	check := func(name string, ok bool, detail any) {
		t.Helper()
		if ok {
			t.Logf("  [PASS] %-58s %v", name, detail)
		} else {
			t.Errorf("  [FAIL] %-58s %v", name, detail)
		}
	}

	platformMenus, err := service.AdminMenu().GetMenuList(ctx, 1)
	check("QA101 平台超管动态菜单可读取", err == nil && platformMenus != nil, err)
	check("QA102 平台不再显示生成演示", iaFindMenu(platformMenus.List, "generateDemo") == nil, "平台不再产生 /platform/*Demo 404")

	for _, tc := range []struct {
		roleKey       string
		memberId      int64
		required      []string
		forbidden     []string
		expectedCount int
	}{
		{roleKey: "tenant", memberId: 8, required: []string{"user", "org_dept", "org_post", "permission_role", "system_config", "system_dict", "apply_notice", "apply_attachment", "apply_provinces", "log", "login_log"}, forbidden: []string{"Monitors", "apidocs", "monitor_serve_log", "sms_log", "permission_menu", "generateDemo"}},
		{roleKey: "merchant", memberId: 11, required: []string{"dashboard_console", "dashboard_workplace", "apply_attachment", "home_message", "home_account"}, forbidden: []string{"Monitors", "user", "permission_role", "system_config", "apidocs"}},
		{roleKey: "user", memberId: 12, required: []string{"dashboard_console", "dashboard_workplace", "home_message", "home_account"}, forbidden: []string{"Monitors", "apply_attachment", "uploadFile", "user", "permission_role", "apidocs"}},
	} {
		t.Run(tc.roleKey, func(t *testing.T) {
			bindCtx := tcMustBindForQA(t, tc.memberId)
			menus, menuErr := service.AdminMenu().GetMenuList(bindCtx, tc.memberId)
			check("QA110 "+tc.roleKey+" 动态菜单可读取", menuErr == nil && menus != nil, menuErr)
			for _, name := range tc.required {
				check("QA111 "+tc.roleKey+" 业务菜单 "+name, iaFindMenu(menus.List, name) != nil, "应有真实业务入口")
			}
			for _, name := range tc.forbidden {
				check("QA112 "+tc.roleKey+" 平台/越权菜单剔除 "+name, iaFindMenu(menus.List, name) == nil, "不得显示平台或管理入口")
			}
			grantCount, _ := g.DB().Model("hg_admin_role_menu rm").Ctx(ctx).
				LeftJoin("hg_admin_role r", "r.id=rm.role_id").
				Where("r.tenant_id", 8).Where("r.key", tc.roleKey).Count()
			check("QA113 "+tc.roleKey+" 授权按角色收窄", grantCount > 0 && grantCount < 60, fmt.Sprintf("grants=%d", grantCount))
		})
	}

	casbin.InitEnforcer(ctx)
	if err = casbin.Refresh(ctx); err != nil {
		t.Fatalf("刷新 Casbin 失败: %v", err)
	}
	for _, path := range []string{"/dept/treeOption", "/dept/view", "/provinces/maxSort", "/monitor/netOnlineList", "/serveLicense/view"} {
		allowed, enforceErr := casbin.Enforcer.Enforce(casbin.Subject(0, "manage"), path, "GET")
		check("QA120 manage 可见页面辅助接口放行 "+path, enforceErr == nil && allowed, fmt.Sprintf("err=%v allow=%v", enforceErr, allowed))
	}
	for _, path := range []string{"/cron/dispatchLog"} {
		allowed, enforceErr := casbin.Enforcer.Enforce(casbin.Subject(0, "manage"), path, "POST")
		check("QA120 manage 可见任务日志接口放行 "+path, enforceErr == nil && allowed, fmt.Sprintf("err=%v allow=%v", enforceErr, allowed))
	}
	for _, path := range []string{"/monitor/netOnlineList", "/apidocs", "/serveLog/list", "/smsLog/list"} {
		allowed, enforceErr := casbin.Enforcer.Enforce(casbin.Subject(8, "user"), path, "GET")
		check("QA121 普通租户不得调用平台接口 "+path, enforceErr == nil && !allowed, fmt.Sprintf("err=%v allow=%v", enforceErr, allowed))
	}
}
