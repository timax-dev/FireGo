package sys

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/gogf/gf/v2/os/gtime"

	_ "hotgo/addons/hgexample"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var errAddonsModuleCenterRollback = errors.New("addons module center test rollback")

func requireAddonsModuleVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("写库集成测试只允许 verify/test 数据库，当前 db=%q；请使用 scripts/test-tenant.sh --fresh", name)
	}
}

func addonsModuleIdentityCtx(tenantId int64, deptType string, viewTenantId int64) context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: &model.Identity{Id: 1, App: consts.AppAdmin, TenantId: tenantId, DeptType: deptType, ViewTenantId: viewTenantId},
	})
}

func addonsModuleCenterCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func findAddonsModule(list []*sysin.AddonsListModel, name string) *sysin.AddonsListModel {
	for _, row := range list {
		if row.Name == name {
			return row
		}
	}
	return nil
}

func TestAddonsModuleCenterSecurity(t *testing.T) {
	requireAddonsModuleVerifyDB(t)
	tenantCtx := addonsModuleIdentityCtx(8, consts.DeptTypeTenant, 0)
	_, _, err := service.SysAddons().List(tenantCtx, &sysin.AddonsListInp{})
	addonsModuleCenterCheck(t, "AM01 租户读取模块中心被拒", err != nil, fmt.Sprint(err))
	err = service.SysAddons().Status(tenantCtx, &sysin.AddonsStatusInp{Name: "hgexample", Status: consts.AddonsInstallStatusUn})
	addonsModuleCenterCheck(t, "AM02 租户修改模块状态被拒", err != nil, fmt.Sprint(err))
	err = service.SysAddons().Build(tenantCtx, &sysin.AddonsBuildInp{})
	addonsModuleCenterCheck(t, "AM03 租户调用在线构建被拒", err != nil, fmt.Sprint(err))

	ordinaryCtx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if bindErr := service.AdminSite().BindUserContext(ordinaryCtx, &model.Identity{Id: 3, App: consts.AppAdmin, LoginAt: gtime.Now()}); bindErr != nil {
		t.Fatalf("绑定普通平台管理员失败: %v", bindErr)
	}
	err = service.SysAddons().Status(ordinaryCtx, &sysin.AddonsStatusInp{Name: "hgexample", Status: consts.AddonsInstallStatusUn})
	addonsModuleCenterCheck(t, "AM04a 平台普通管理员不得修改模块状态", err != nil, fmt.Sprint(err))

	impersonating := addonsModuleIdentityCtx(0, consts.DeptTypeCompany, 8)
	if !contexts.IsImpersonating(impersonating) {
		t.Fatal("代管测试上下文未生效")
	}
	err = service.SysAddons().Status(impersonating, &sysin.AddonsStatusInp{Name: "hgexample", Status: consts.AddonsInstallStatusUn})
	addonsModuleCenterCheck(t, "AM04 平台只读代管修改状态被拒", err != nil, fmt.Sprint(err))

	platform := addonsModuleIdentityCtx(0, consts.DeptTypeCompany, 0)
	tempDir := t.TempDir()
	oldWd, wdErr := os.Getwd()
	if wdErr != nil {
		t.Fatalf("读取工作目录失败: %v", wdErr)
	}
	if chdirErr := os.Chdir(tempDir); chdirErr != nil {
		t.Fatalf("切换临时工作目录失败: %v", chdirErr)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })
	err = service.SysAddons().Build(platform, &sysin.AddonsBuildInp{})
	entries, readErr := os.ReadDir(tempDir)
	addonsModuleCenterCheck(t, "AM05 在线构建明确停用", err != nil && strings.Contains(err.Error(), "在线构建插件脚手架已停用"), fmt.Sprint(err))
	addonsModuleCenterCheck(t, "AM06 在线构建不写文件", readErr == nil && len(entries) == 0, fmt.Sprintf("entries=%d err=%v", len(entries), readErr))

	for _, tc := range []struct {
		name   string
		module string
		status int
	}{
		{name: "AM07 未注册模块状态校验", module: "not_exists", status: consts.AddonsInstallStatusOk},
		{name: "AM08 非法运行状态校验", module: "hgexample", status: consts.AddonsInstallStatusNo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := &sysin.AddonsStatusInp{Name: tc.module, Status: tc.status}
			filterErr := in.Filter(context.Background())
			addonsModuleCenterCheck(t, tc.name, filterErr != nil, fmt.Sprint(filterErr))
		})
	}
}

func TestAddonsModuleCenterIntegration(t *testing.T) {
	requireAddonsModuleVerifyDB(t)
	platform := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if bindErr := service.AdminSite().BindUserContext(platform, &model.Identity{Id: 1, App: consts.AppAdmin, LoginAt: gtime.Now()}); bindErr != nil {
		t.Fatalf("绑定平台超管失败: %v", bindErr)
	}
	service.AdminMember().LoadSuperAdmin(platform)
	transactionErr := g.DB().Transaction(platform, func(ctx context.Context, tx gdb.TX) error {
		prefix := "amc_" + strings.ToLower(grand.Letters(8))
		packageId, insertErr := tx.Model("hg_sys_package").Ctx(ctx).Data(g.Map{
			"name": "模块中心测试套餐", "code": prefix, "price": 0, "duration_days": 30,
			"member_limit": 5, "sort": 1, "status": consts.StatusEnabled,
		}).InsertAndGetId()
		if insertErr != nil {
			t.Errorf("创建套餐夹具失败: %v", insertErr)
			return errAddonsModuleCenterRollback
		}
		rootValue, rootErr := tx.Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("name", "hgexample").OrderAsc("id").Value()
		if rootErr != nil || rootValue.Int64() == 0 {
			t.Errorf("读取 hgexample 菜单根失败: id=%d err=%v", rootValue.Int64(), rootErr)
			return errAddonsModuleCenterRollback
		}
		rootId := rootValue.Int64()
		if _, insertErr = tx.Model("hg_sys_package_menu").Ctx(ctx).Data(g.Map{
			"package_id": packageId, "menu_id": rootId,
		}).Insert(); insertErr != nil {
			t.Errorf("创建套餐菜单夹具失败: %v", insertErr)
			return errAddonsModuleCenterRollback
		}
		if _, insertErr = tx.Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
			"name": "模块中心测试租户", "code": prefix, "status": consts.TenantStatusEnabled, "package_id": packageId,
		}).Insert(); insertErr != nil {
			t.Errorf("创建租户夹具失败: %v", insertErr)
			return errAddonsModuleCenterRollback
		}
		ceilingTenantId, insertErr := tx.Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
			"name": "模块中心授权租户", "code": prefix + "_c", "status": consts.TenantStatusEnabled,
			"package_id": packageId, "auth_initialized": 1,
		}).InsertAndGetId()
		if insertErr != nil {
			t.Errorf("创建已初始化租户夹具失败: %v", insertErr)
			return errAddonsModuleCenterRollback
		}
		if _, insertErr = tx.Model("hg_sys_tenant_menu").Ctx(ctx).Data(g.Map{
			"tenant_id": ceilingTenantId, "menu_id": rootId,
		}).Insert(); insertErr != nil {
			t.Errorf("创建租户功能授权夹具失败: %v", insertErr)
			return errAddonsModuleCenterRollback
		}

		list, total, listErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 1}, Name: "hgex",
		})
		row := findAddonsModule(list, "hgexample")
		addonsModuleCenterCheck(t, "AM09 名称模糊筛选与计数", listErr == nil && total == 1 && row != nil, fmt.Sprintf("total=%d len=%d err=%v", total, len(list), listErr))

		_, scopeTotal, scopeErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Scope: consts.ModuleScopeTenant})
		addonsModuleCenterCheck(t, "AM10 归属域筛选", scopeErr == nil && scopeTotal == 1, fmt.Sprintf("total=%d err=%v", scopeTotal, scopeErr))
		_, groupTotal, groupErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Group: 4})
		addonsModuleCenterCheck(t, "AM11 分类筛选", groupErr == nil && groupTotal == 1, fmt.Sprintf("total=%d err=%v", groupTotal, groupErr))
		if _, enableErr := tx.Model("hg_sys_addons_install").Ctx(ctx).Data(g.Map{"status": consts.AddonsInstallStatusOk}).Where("name", "hgexample").Update(); enableErr != nil {
			t.Fatalf("恢复模块启用夹具失败: %v", enableErr)
		}
		addons.InvalidateModuleEnabledCache(ctx, "hgexample")
		enabledInitialList, enabledTotal, enabledErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Enabled: 1})
		enabledInitialRow := findAddonsModule(enabledInitialList, "hgexample")
		addonsModuleCenterCheck(t, "AM12 默认运行状态为启用", enabledErr == nil && enabledTotal == 1 && enabledInitialRow != nil && enabledInitialRow.Enabled, fmt.Sprintf("total=%d err=%v", enabledTotal, enabledErr))

		allList, allTotal, allErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 1}})
		addonsModuleCenterCheck(t, "AM13 先筛选再分页计数", allErr == nil && len(allList) == 1 && allTotal >= len(allList), fmt.Sprintf("total=%d len=%d err=%v", allTotal, len(allList), allErr))

		if row == nil {
			return errAddonsModuleCenterRollback
		}
		packageFound := false
		for _, ref := range row.Packages {
			if ref.Id == packageId && ref.Code == prefix {
				packageFound = true
			}
		}
		addonsModuleCenterCheck(t, "AM14 模块反查关联套餐", packageFound, fmt.Sprintf("packages=%v", row.Packages))
		addonsModuleCenterCheck(t, "AM15 模块反查活跃租户", row.TenantCount >= 1, fmt.Sprintf("tenantCount=%d", row.TenantCount))
		addonsModuleCenterCheck(t, "AM15b 已初始化租户按功能授权天花板计入覆盖租户数", row.TenantCount == 2, fmt.Sprintf("tenantCount=%d", row.TenantCount))
		addonsModuleCenterCheck(t, "AM16 模块菜单树聚合", row.MenuId == rootId && row.MenuCount > 0 && row.RoutePrefix != "" && row.ScopeName != "", fmt.Sprintf("menuId=%d menuCount=%d route=%s scope=%s", row.MenuId, row.MenuCount, row.RoutePrefix, row.ScopeName))

		statusInp := &sysin.AddonsStatusInp{Name: "hgexample", Status: consts.AddonsInstallStatusUn}
		statusErr := service.SysAddons().Status(ctx, statusInp)
		disabledList, disabledTotal, disabledErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Enabled: 2})
		disabledRow := findAddonsModule(disabledList, "hgexample")
		disabledNames := make([]string, 0, len(disabledList))
		for _, item := range disabledList {
			disabledNames = append(disabledNames, item.Name)
		}
		disabledState := "row=nil"
		if disabledRow != nil {
			disabledState = fmt.Sprintf("enabled=%v installStatus=%d", disabledRow.Enabled, disabledRow.InstallStatus)
		}
		addonsModuleCenterCheck(t, "AM17 停用立即持久化并可筛选", statusErr == nil && disabledErr == nil && disabledTotal == 1 && disabledRow != nil && !disabledRow.Enabled, fmt.Sprintf("statusErr=%v listErr=%v total=%d names=%v %s", statusErr, disabledErr, disabledTotal, disabledNames, disabledState))
		_, enabledWhileDisabled, enabledFilterErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Enabled: 1})
		addonsModuleCenterCheck(t, "AM17b 停用模块不出现在启用筛选", enabledFilterErr == nil && enabledWhileDisabled == 0, fmt.Sprintf("total=%d err=%v", enabledWhileDisabled, enabledFilterErr))

		statusInp.Status = consts.AddonsInstallStatusOk
		statusErr = service.SysAddons().Status(ctx, statusInp)
		enabledList, enabledTotal, enabledErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Enabled: 1})
		enabledRow := findAddonsModule(enabledList, "hgexample")
		enabledNames := make([]string, 0, len(enabledList))
		for _, item := range enabledList {
			enabledNames = append(enabledNames, item.Name)
		}
		enabledState := "row=nil"
		if enabledRow != nil {
			enabledState = fmt.Sprintf("enabled=%v installStatus=%d", enabledRow.Enabled, enabledRow.InstallStatus)
		}
		addonsModuleCenterCheck(t, "AM18 重新启用恢复运行状态", statusErr == nil && enabledErr == nil && enabledTotal == 1 && enabledRow != nil && enabledRow.Enabled, fmt.Sprintf("statusErr=%v listErr=%v total=%d names=%v %s", statusErr, enabledErr, enabledTotal, enabledNames, enabledState))
		_, disabledWhileEnabled, disabledFilterErr := service.SysAddons().List(ctx, &sysin.AddonsListInp{PageReq: form.PageReq{Page: 1, PerPage: 10}, Name: "hgexample", Enabled: 2})
		addonsModuleCenterCheck(t, "AM18b 启用模块不出现在停用筛选", disabledFilterErr == nil && disabledWhileEnabled == 0, fmt.Sprintf("total=%d err=%v", disabledWhileEnabled, disabledFilterErr))

		return errAddonsModuleCenterRollback
	})
	addonsModuleCenterCheck(t, "AM19 集成夹具事务已回滚", errors.Is(transactionErr, errAddonsModuleCenterRollback), fmt.Sprint(transactionErr))
}
