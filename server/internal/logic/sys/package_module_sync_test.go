package sys

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var errPackageModuleSyncRollback = errors.New("package module sync test rollback")

func requirePackageModuleSyncVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("套餐模块同步写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func packageModuleSyncCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func roleGrantCount(ctx context.Context, roleIds []int64) int {
	if len(roleIds) == 0 {
		return 0
	}
	count, _ := g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", roleIds).Count()
	return count
}

func roleHasMenu(ctx context.Context, roleId, menuId int64) bool {
	count, _ := g.DB().Model("hg_admin_role_menu").Ctx(ctx).Where("role_id", roleId).Where("menu_id", menuId).Count()
	return count == 1
}

func TestPackageModuleGroupsAndSync(t *testing.T) {
	requirePackageModuleSyncVerifyDB(t)
	platform := pkgCtx()
	service.AdminMember().LoadSuperAdmin(platform)
	tenant := addonsModuleIdentityCtx(8, consts.DeptTypeTenant, 0)
	impersonating := addonsModuleIdentityCtx(0, consts.DeptTypeCompany, 8)
	_, tenantGroupErr := service.SysPackage().ModuleGroups(tenant)
	packageModuleSyncCheck(t, "PS01 租户读取模块分组被拒", tenantGroupErr != nil, fmt.Sprint(tenantGroupErr))
	_, tenantSyncErr := service.SysPackage().SyncToTenants(tenant, &sysin.PackageSyncTenantsInp{Id: 1})
	packageModuleSyncCheck(t, "PS02 租户同步存量租户被拒", tenantSyncErr != nil, fmt.Sprint(tenantSyncErr))
	_, impersonatingSyncErr := service.SysPackage().SyncToTenants(impersonating, &sysin.PackageSyncTenantsInp{Id: 1})
	packageModuleSyncCheck(t, "PS03 平台只读代管同步被拒", impersonatingSyncErr != nil, fmt.Sprint(impersonatingSyncErr))

	if _, ok := addons.TryGetModule("package_platform_guard"); !ok {
		addons.RegisterModule(&platformConfigGuardTestModule{
			skeleton: &addons.Skeleton{Name: "package_platform_guard", Label: "套餐平台守卫", Scope: consts.ModuleScopePlatform, MenuRoot: "System"},
			ctx:      context.Background(),
		})
	}

	transactionErr := g.DB().Transaction(platform, func(ctx context.Context, tx gdb.TX) error {
		groups, groupErr := service.SysPackage().ModuleGroups(ctx)
		hgexampleFound := false
		platformExcluded := true
		menuIdsSafe := true
		for _, group := range groups {
			if group.Name == "hgexample" && group.RootMenuId > 0 && len(group.MenuIds) > 0 {
				hgexampleFound = true
			}
			if group.Scope == consts.ModuleScopePlatform || group.Name == "package_platform_guard" {
				platformExcluded = false
			}
			for _, menuId := range group.MenuIds {
				var row struct {
					Name        string
					Permissions string
				}
				if err := tx.Model("hg_admin_menu").Ctx(ctx).Fields("name", "permissions").Where("id", menuId).Scan(&row); err == nil {
					if consts.IsPlatformOnlyMenuName(row.Name) || consts.IsPlatformOnlyPermission(row.Permissions) {
						menuIdsSafe = false
					}
				}
			}
		}
		packageModuleSyncCheck(t, "PS04 返回非平台域模块菜单分组", groupErr == nil && hgexampleFound && platformExcluded, fmt.Sprintf("groups=%d err=%v", len(groups), groupErr))
		packageModuleSyncCheck(t, "PS05 模块分组不含平台专属菜单", menuIdsSafe, fmt.Sprintf("safe=%v", menuIdsSafe))

		menuValues, menuErr := tx.Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("type", 2).WhereLike("permissions", "/member/%").OrderAsc("id").Limit(3).Array()
		menuIds := g.NewVar(menuValues).Int64s()
		if len(menuIds) < 3 {
			menuValues, menuErr = tx.Model("hg_admin_menu").Ctx(ctx).Fields("id").WhereLike("permissions", "/dept/%").OrderAsc("id").Limit(3).Array()
			menuIds = g.NewVar(menuValues).Int64s()
		}
		if menuErr != nil || len(menuIds) < 3 {
			t.Errorf("普通菜单夹具不足: ids=%v err=%v", menuIds, menuErr)
			return errPackageModuleSyncRollback
		}
		platformMenuValue, platformMenuErr := tx.Model("hg_admin_menu").Ctx(ctx).Fields("id").WhereLike("permissions", "/tenant/%").OrderAsc("id").Value()
		platformMenuId := platformMenuValue.Int64()
		if platformMenuErr != nil || platformMenuId == 0 {
			t.Errorf("平台菜单夹具不存在: id=%d err=%v", platformMenuId, platformMenuErr)
			return errPackageModuleSyncRollback
		}

		prefix := "psync_" + strings.ToLower(grand.Letters(8))
		createPackage := func(code string, status int) int64 {
			id, err := tx.Model("hg_sys_package").Ctx(ctx).Data(g.Map{
				"name": "套餐同步测试", "code": code, "price": 0, "duration_days": 30, "member_limit": 5,
				"sort": 1, "status": status,
			}).InsertAndGetId()
			if err != nil {
				t.Errorf("创建套餐夹具失败: %v", err)
				return 0
			}
			return id
		}
		packageId := createPackage(prefix, consts.StatusEnabled)
		disabledPackageId := createPackage(prefix+"_off", consts.StatusDisable)
		if packageId == 0 || disabledPackageId == 0 {
			return errPackageModuleSyncRollback
		}
		for _, menuId := range []int64{menuIds[0], menuIds[1], platformMenuId} {
			if _, err := tx.Model("hg_sys_package_menu").Ctx(ctx).Data(g.Map{"package_id": packageId, "menu_id": menuId}).Insert(); err != nil {
				t.Errorf("创建套餐授权夹具失败: %v", err)
				return errPackageModuleSyncRollback
			}
		}

		tenantIds := make([]int64, 0, 3)
		for i, suffix := range []string{"a", "b", "c"} {
			id, err := tx.Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
				"name": "套餐同步租户" + suffix, "code": fmt.Sprintf("%s_%d", prefix, i), "status": consts.TenantStatusEnabled, "package_id": packageId,
			}).InsertAndGetId()
			if err != nil {
				t.Errorf("创建租户夹具失败: %v", err)
				return errPackageModuleSyncRollback
			}
			tenantIds = append(tenantIds, id)
		}
		roleIds := make([]int64, 0, 2)
		for i, tenantId := range tenantIds[:2] {
			id, err := tx.Model("hg_admin_role").Ctx(ctx).Data(g.Map{
				"name": "自定义租户根角色", "key": fmt.Sprintf("custom_root_%d", i), "data_scope": 1,
				"pid": 0, "level": 1, "tree": "", "sort": 1, "status": consts.StatusEnabled, "tenant_id": tenantId,
			}).InsertAndGetId()
			if err != nil {
				t.Errorf("创建根角色夹具失败: %v", err)
				return errPackageModuleSyncRollback
			}
			roleIds = append(roleIds, id)
		}
		// A 已有一个套餐内菜单和一个自定义菜单；B 无任何授权；C 刻意没有 pid=0 根角色。
		for _, menuId := range []int64{menuIds[0], menuIds[2]} {
			if _, err := tx.Model("hg_admin_role_menu").Ctx(ctx).Data(g.Map{"role_id": roleIds[0], "menu_id": menuId}).Insert(); err != nil {
				t.Errorf("创建既有授权夹具失败: %v", err)
				return errPackageModuleSyncRollback
			}
		}

		_, disabledErr := service.SysPackage().SyncToTenants(ctx, &sysin.PackageSyncTenantsInp{Id: disabledPackageId, DryRun: true})
		packageModuleSyncCheck(t, "PS06 停用套餐拒绝同步", disabledErr != nil, fmt.Sprint(disabledErr))
		_, missingErr := service.SysPackage().SyncToTenants(ctx, &sysin.PackageSyncTenantsInp{Id: 99999999, DryRun: true})
		packageModuleSyncCheck(t, "PS07 不存在套餐拒绝同步", missingErr != nil, fmt.Sprint(missingErr))

		before := roleGrantCount(ctx, roleIds)
		dryRun, dryRunErr := service.SysPackage().SyncToTenants(ctx, &sysin.PackageSyncTenantsInp{Id: packageId, DryRun: true})
		dryRunOK := dryRunErr == nil && dryRun != nil && dryRun.TenantCount == 3 && dryRun.RoleCount == 2 && dryRun.SkippedTenantCount == 1 && dryRun.AddedGrantCount == 3 && dryRun.DryRun
		packageModuleSyncCheck(t, "PS08 DryRun 统计精准", dryRunOK, fmt.Sprintf("res=%+v err=%v", dryRun, dryRunErr))
		packageModuleSyncCheck(t, "PS09 DryRun 授权行零变化", roleGrantCount(ctx, roleIds) == before, fmt.Sprintf("before=%d after=%d", before, roleGrantCount(ctx, roleIds)))

		actual, actualErr := service.SysPackage().SyncToTenants(ctx, &sysin.PackageSyncTenantsInp{Id: packageId})
		actualOK := actualErr == nil && actual != nil && actual.TenantCount == 3 && actual.RoleCount == 2 && actual.SkippedTenantCount == 1 && actual.AddedGrantCount == 3 && !actual.DryRun
		packageModuleSyncCheck(t, "PS10 精准 pid=0 根角色增量同步", actualOK, fmt.Sprintf("res=%+v err=%v", actual, actualErr))
		packageModuleSyncCheck(t, "PS11 自定义 RoleKey 根角色获得新菜单", roleHasMenu(ctx, roleIds[0], menuIds[1]), fmt.Sprintf("role=%d menu=%d", roleIds[0], menuIds[1]))
		packageModuleSyncCheck(t, "PS12 原有自定义授权只增不减", roleHasMenu(ctx, roleIds[0], menuIds[2]), fmt.Sprintf("role=%d customMenu=%d", roleIds[0], menuIds[2]))
		packageModuleSyncCheck(t, "PS13 第二租户根角色获得套餐菜单", roleHasMenu(ctx, roleIds[1], menuIds[0]) && roleHasMenu(ctx, roleIds[1], menuIds[1]), fmt.Sprintf("role=%d", roleIds[1]))
		packageModuleSyncCheck(t, "PS14 缺失根角色不阻断其他租户", actual != nil && actual.SkippedTenantCount == 1 && roleGrantCount(ctx, roleIds) == before+3, fmt.Sprintf("before=%d after=%d", before, roleGrantCount(ctx, roleIds)))
		platformBlocked := !roleHasMenu(ctx, roleIds[0], platformMenuId) && !roleHasMenu(ctx, roleIds[1], platformMenuId)
		packageModuleSyncCheck(t, "PS15 手工塞入的平台菜单绝不落入租户", platformBlocked, fmt.Sprintf("platformMenu=%d", platformMenuId))

		beforeSecond := roleGrantCount(ctx, roleIds)
		second, secondErr := service.SysPackage().SyncToTenants(ctx, &sysin.PackageSyncTenantsInp{Id: packageId})
		packageModuleSyncCheck(t, "PS16 重复同步完全幂等", secondErr == nil && second != nil && second.AddedGrantCount == 0 && roleGrantCount(ctx, roleIds) == beforeSecond, fmt.Sprintf("res=%+v err=%v", second, secondErr))
		return errPackageModuleSyncRollback
	})
	packageModuleSyncCheck(t, "PS17 套餐同步集成夹具事务回滚", errors.Is(transactionErr, errPackageModuleSyncRollback), fmt.Sprint(transactionErr))
}

func flattenDynamicMenuNames(routes []*adminin.MenuRoute) map[string]bool {
	out := make(map[string]bool)
	var walk func([]*adminin.MenuRoute)
	walk = func(items []*adminin.MenuRoute) {
		for _, item := range items {
			out[item.Name] = true
			walk(item.Children)
		}
	}
	walk(routes)
	return out
}

func TestModuleCenterMenuVisibility(t *testing.T) {
	requirePackageModuleSyncVerifyDB(t)
	platform := pkgCtx()
	service.AdminMember().LoadSuperAdmin(platform)
	transactionErr := g.DB().Transaction(platform, func(ctx context.Context, tx gdb.TX) error {
		moduleMenuValue, moduleMenuErr := tx.Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("name", "system_module").Value()
		moduleMenuId := moduleMenuValue.Int64()
		packageModuleSyncCheck(t, "MC01 模块中心页面已注册并启用", moduleMenuErr == nil && moduleMenuId > 0, fmt.Sprintf("id=%d err=%v", moduleMenuId, moduleMenuErr))
		if moduleMenuId == 0 {
			return errPackageModuleSyncRollback
		}

		permissionCount, _ := tx.Model("hg_admin_menu").Ctx(ctx).WhereIn("permissions", []string{"/addons/list", "/addons/status", "/package/moduleGroups", "/package/syncToTenants"}).Where("status", consts.StatusEnabled).Count()
		packageModuleSyncCheck(t, "MC02 模块与套餐按钮权限已注册", permissionCount == 4, fmt.Sprintf("count=%d", permissionCount))
		grantCount, _ := tx.Model("hg_admin_role_menu rm").Ctx(ctx).
			LeftJoin("hg_admin_role r", "r.id=rm.role_id").LeftJoin("hg_admin_menu m", "m.id=rm.menu_id").
			Where("r.key", "super").Where("r.tenant_id", 0).
			WhereIn("m.permissions", []string{"/addons/list", "/addons/status", "/package/moduleGroups", "/package/syncToTenants"}).Count()
		packageModuleSyncCheck(t, "MC03 新按钮已授予平台 super", grantCount == 4, fmt.Sprintf("count=%d", grantCount))
		legacyDisabled, _ := tx.Model("hg_admin_menu").Ctx(ctx).WhereIn("name", []string{"addons", "develop_addons"}).Where("status", consts.StatusDisable).Count()
		packageModuleSyncCheck(t, "MC04 旧插件菜单停用而非删除", legacyDisabled == 2, fmt.Sprintf("count=%d", legacyDisabled))

		dynamic, dynamicErr := service.AdminMenu().GetMenuList(ctx, 1)
		if dynamicErr != nil || dynamic == nil {
			packageModuleSyncCheck(t, "MC05 Org 下展示模块中心", false, fmt.Sprintf("err=%v", dynamicErr))
			return errPackageModuleSyncRollback
		}
		allNames := flattenDynamicMenuNames(dynamic.List)
		systemModuleVisible := false
		for _, route := range dynamic.List {
			if route.Name == "Org" {
				systemModuleVisible = flattenDynamicMenuNames(route.Children)["system_module"]
			}
		}
		packageModuleSyncCheck(t, "MC05 Org 下展示模块中心", dynamicErr == nil && systemModuleVisible, fmt.Sprintf("err=%v", dynamicErr))
		packageModuleSyncCheck(t, "MC06 旧顶级插件应用不展示", !allNames["addons"], fmt.Sprintf("names=%v", allNames))
		packageModuleSyncCheck(t, "MC07 旧开发插件管理不展示", !allNames["develop_addons"], fmt.Sprintf("names=%v", allNames))
		packageModuleSyncCheck(t, "MC08 旧插件子页面无孤立暴露", !allNames["hgexample"] && !allNames["hgexample_table_index"], fmt.Sprintf("names=%v", allNames))

		packageId, createErr := tx.Model("hg_sys_package").Ctx(ctx).Data(g.Map{
			"name": "模块中心防泄漏套餐", "code": "mc_" + strings.ToLower(grand.Letters(8)), "status": consts.StatusEnabled,
		}).InsertAndGetId()
		if createErr != nil {
			t.Errorf("创建菜单防泄漏套餐夹具失败: %v", createErr)
			return errPackageModuleSyncRollback
		}
		updateErr := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: packageId, MenuIds: []int64{moduleMenuId}})
		packageModuleSyncCheck(t, "MC09 UpdateMenuIds 拒绝模块中心入套餐", updateErr != nil, fmt.Sprint(updateErr))
		resolved, resolveErr := new(sSysTenant).resolveOpenMenuIds(ctx, &sysin.TenantOpenInp{MenuIds: []int64{moduleMenuId}})
		packageModuleSyncCheck(t, "MC10 resolveOpenMenuIds 过滤模块中心", resolveErr == nil && len(resolved) == 0, fmt.Sprintf("ids=%v err=%v", resolved, resolveErr))
		return errPackageModuleSyncRollback
	})
	packageModuleSyncCheck(t, "MC11 菜单可见性集成夹具事务回滚", errors.Is(transactionErr, errPackageModuleSyncRollback), fmt.Sprint(transactionErr))
}
