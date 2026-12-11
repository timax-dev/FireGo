// UPG-IA1 菜单信息架构与安全/多租户回归。
//
// 运行：bash scripts/test-tenant.sh --fresh
// 所有写库步骤只允许 verify/test 数据库，并通过事务回滚隔离夹具。
package sys

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gmode"

	"hotgo/internal/consts"
	"hotgo/internal/library/migrate"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/aikit"
)

var errMenuIAReorgRollback = errors.New("menu ia reorg test rollback")

func requireVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("菜单 IA 集成测试只允许 verify/test 数据库，当前 db=%q；请使用 scripts/test-tenant.sh --fresh", name)
	}
}

func menuIACheck(t *testing.T, name string, ok bool, detail any) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-58s %v", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-58s %v", name, detail)
}

func iaFindMenu(list []*adminin.MenuRoute, name string) *adminin.MenuRoute {
	for _, item := range list {
		if item == nil {
			continue
		}
		if item.Name == name {
			return item
		}
		if found := iaFindMenu(item.Children, name); found != nil {
			return found
		}
	}
	return nil
}

func iaChildMenuNames(node *adminin.MenuRoute) map[string]bool {
	out := map[string]bool{}
	if node == nil {
		return out
	}
	for _, child := range node.Children {
		if child != nil {
			out[child.Name] = true
		}
	}
	return out
}

func iaHasChildren(node *adminin.MenuRoute, required []string) bool {
	children := iaChildMenuNames(node)
	for _, name := range required {
		if !children[name] {
			return false
		}
	}
	return true
}

func iaAllMenuNames(list []*adminin.MenuRoute) map[string]bool {
	out := map[string]bool{}
	var walk func(items []*adminin.MenuRoute)
	walk = func(items []*adminin.MenuRoute) {
		for _, item := range items {
			if item == nil {
				continue
			}
			out[item.Name] = true
			walk(item.Children)
		}
	}
	walk(list)
	return out
}

func TestMenuIAReorgAcceptance(t *testing.T) {
	requireVerifyDB(t)
	ctx := pkgCtx()
	service.AdminMember().LoadSuperAdmin(ctx)

	dynamic, err := service.AdminMenu().GetMenuList(ctx, 1)
	if err != nil || dynamic == nil {
		t.Fatalf("IA01 GetMenuList 失败: res=%+v err=%v", dynamic, err)
	}
	var menus []*entity.AdminMenu
	if err = g.DB().Model("hg_admin_menu").Ctx(ctx).OrderAsc("id").Scan(&menus); err != nil {
		t.Fatalf("读取菜单全表失败: %v", err)
	}
	byName := make(map[string]*entity.AdminMenu, len(menus))
	byId := make(map[int64]*entity.AdminMenu, len(menus))
	for _, menu := range menus {
		byName[menu.Name] = menu
		byId[menu.Id] = menu
	}

	// IA01：非生产平台超管的可见顶级菜单恰好四组，标题同步收敛。
	topNames := make([]string, 0, len(dynamic.List))
	for _, route := range dynamic.List {
		topNames = append(topNames, route.Name)
	}
	wantTop := []string{"Dashboard", "Org", "System", "Monitors"}
	org := iaFindMenu(dynamic.List, "Org")
	system := iaFindMenu(dynamic.List, "System")
	monitors := iaFindMenu(dynamic.List, "Monitors")
	titlesOK := org != nil && org.Meta != nil && org.Meta.Title == "组织权限" &&
		system != nil && system.Meta != nil && system.Meta.Title == "系统设置" &&
		monitors != nil && monitors.Meta != nil && monitors.Meta.Title == "系统运维"
	menuIACheck(t, "IA01 顶层菜单恰好四组且标题正确", !gmode.IsProduct() && reflect.DeepEqual(topNames, wantTop) && titlesOK,
		g.Map{"product": gmode.IsProduct(), "top": topNames, "titlesOK": titlesOK})

	// IA02：about/about_index 与固定种子 ID 的角色/套餐授权均物理清除。
	aboutRows, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).WhereIn("name", []string{"about", "about_index"}).Count()
	aboutRoleRefs, _ := g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("menu_id", []int64{2102, 2103}).Count()
	aboutPackageRefs, _ := g.DB().Model("hg_sys_package_menu").Ctx(ctx).WhereIn("menu_id", []int64{2102, 2103}).Count()
	menuIACheck(t, "IA02 关于菜单及角色/套餐关联彻底清除", aboutRows == 0 && aboutRoleRefs == 0 && aboutPackageRefs == 0,
		g.Map{"rows": aboutRows, "roleRefs": aboutRoleRefs, "packageRefs": aboutPackageRefs})

	// IA03：旧空壳目录与插件旧入口不再暴露，且仅停用未删除。
	allNames := iaAllMenuNames(dynamic.List)
	forbiddenNames := []string{"Permission", "Applys", "Develops", "doc", "addons", "develop_addons"}
	forbiddenVisible := make([]string, 0)
	for _, name := range forbiddenNames {
		if allNames[name] {
			forbiddenVisible = append(forbiddenVisible, name)
		}
	}
	legacyDisabled, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).WhereIn("name", forbiddenNames).Where("status", consts.StatusDisable).Count()
	menuIACheck(t, "IA03 旧空壳/插件菜单全隐藏且保留停用行", len(forbiddenVisible) == 0 && legacyDisabled == len(forbiddenNames),
		g.Map{"visible": forbiddenVisible, "disabled": legacyDisabled})

	// IA04：asset 独立一级默认隐藏，动态路由不可见，子树完整指向 asset。
	asset := byName["asset"]
	assetOK := asset != nil && asset.Pid == 0 && asset.Level == 1 && asset.Tree == "" &&
		asset.Component == "LAYOUT" && asset.Status == consts.StatusDisable && asset.Path == "/asset" &&
		asset.Redirect == "/asset/creditsLogIndex" && !allNames["asset"]
	assetChildrenOK := asset != nil
	assetChildCount := 0
	if asset != nil {
		label := fmt.Sprintf("tr_%d ", asset.Id)
		for _, menu := range menus {
			if menu.Id != asset.Id && strings.Contains(menu.Tree, label) {
				assetChildCount++
			}
		}
		for _, name := range []string{"asset_recharge", "creditsLogIndex", "asset_cash"} {
			child := byName[name]
			if child == nil || !strings.Contains(child.Tree, label) || child.Level < 2 {
				assetChildrenOK = false
			}
		}
	}
	menuIACheck(t, "IA04 资金管理一级默认隐藏且子树无断链", assetOK && assetChildrenOK && assetChildCount >= 3,
		g.Map{"assetOK": assetOK, "children": assetChildCount, "childrenOK": assetChildrenOK})

	// IA05：三组核心子菜单、隐藏 home/home_message 与开发子项齐全。
	orgRequired := []string{"system_tenant", "/package", "system_module", "user", "org_dept", "org_post", "permission_role", "permission_menu"}
	systemRequired := []string{"system_config", "system_dict", "apply_notice", "apply_attachment", "apply_provinces", "Logs", "home"}
	monitorRequired := []string{"monitor_online", "monitor_serve_monitor", "monitor_netconn", "system_cron", "system_blacklist", "develop_code", "develop_ai_code", "apidocs"}
	home := iaFindMenu(dynamic.List, "home")
	logs := iaFindMenu(dynamic.List, "Logs")
	deploy := iaFindMenu(dynamic.List, "develop_code_deploy")
	groupsOK := iaHasChildren(org, orgRequired) && iaHasChildren(system, systemRequired) && iaHasChildren(monitors, monitorRequired)
	hiddenOK := home != nil && home.Meta != nil && home.Meta.Hidden && iaHasChildren(home, []string{"home_message"}) &&
		logs != nil && logs.Redirect == "/system/log/log" && deploy != nil && deploy.Meta != nil && deploy.Meta.Hidden
	menuIACheck(t, "IA05 核心子菜单与隐藏路由齐全", groupsOK && hiddenOK,
		g.Map{"groupsOK": groupsOK, "hiddenOK": hiddenOK, "org": iaChildMenuNames(org), "system": iaChildMenuNames(system), "monitors": iaChildMenuNames(monitors)})

	// IA06：逐行验证父引用、精确 tree 前缀与 level，而非只验证动态路由可见性。
	broken := make([]string, 0)
	for _, menu := range menus {
		if menu.Pid == 0 {
			if menu.Level != 1 || menu.Tree != "" {
				broken = append(broken, fmt.Sprintf("root:%s(level=%d tree=%q)", menu.Name, menu.Level, menu.Tree))
			}
			continue
		}
		parent := byId[menu.Pid]
		if parent == nil {
			broken = append(broken, fmt.Sprintf("orphan:%s(pid=%d)", menu.Name, menu.Pid))
			continue
		}
		wantTree := parent.Tree + fmt.Sprintf("tr_%d ", parent.Id)
		if menu.Level != parent.Level+1 || menu.Tree != wantTree || !strings.Contains(menu.Tree, fmt.Sprintf("tr_%d ", menu.Pid)) {
			broken = append(broken, fmt.Sprintf("%s(level=%d/%d tree=%q/%q)", menu.Name, menu.Level, parent.Level+1, menu.Tree, wantTree))
		}
	}
	menuIACheck(t, "IA06 全表 tree/level 零断链", len(broken) == 0, g.Map{"broken": broken, "rows": len(menus)})

	// IA07：登记覆盖 Org 平台治理项；开通裁剪和套餐授权拒绝全部已登记平台菜单及其子树。
	requiredPlatformPages := []string{"system_tenant", "/package", "system_module", "permission_menu", "develop_ai_code"}
	missingPlatformPages := make([]string, 0)
	for _, name := range requiredPlatformPages {
		menu := byName[name]
		if menu == nil || (!consts.IsPlatformOnlyMenuName(menu.Name) && !consts.IsPlatformOnlyPermission(menu.Permissions)) {
			missingPlatformPages = append(missingPlatformPages, name)
		}
	}
	menuIACheck(t, "IA07a 平台专属页面登记完整", len(missingPlatformPages) == 0, g.Map{"missing": missingPlatformPages})

	directBlocked := make(map[int64]bool)
	for _, menu := range menus {
		if consts.IsPlatformOnlyMenuName(menu.Name) || consts.IsPlatformOnlyPermission(menu.Permissions) {
			directBlocked[menu.Id] = true
		}
	}
	blockedIds := make([]int64, 0)
	blockedNames := make(map[int64]string)
	for _, menu := range menus {
		// 已停用的演示不是可授权能力，不进入套餐安全校验集合。
		if menu.Status != consts.StatusEnabled {
			continue
		}
		blocked := directBlocked[menu.Id]
		if !blocked {
			for id := range directBlocked {
				if strings.Contains(menu.Tree, fmt.Sprintf("tr_%d ", id)) {
					blocked = true
					break
				}
			}
		}
		if blocked {
			blockedIds = append(blockedIds, menu.Id)
			blockedNames[menu.Id] = menu.Name
		}
	}
	transactionErr := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		resolved, resolveErr := new(sSysTenant).resolveOpenMenuIds(txCtx, &sysin.TenantOpenInp{MenuIds: blockedIds})
		menuIACheck(t, "IA07b resolveOpenMenuIds 剔除全部平台专属子树", resolveErr == nil && len(blockedIds) > 0 && len(resolved) == 0,
			g.Map{"blocked": len(blockedIds), "resolved": resolved, "err": resolveErr})

		packageId, insertErr := tx.Model("hg_sys_package").Ctx(txCtx).Data(g.Map{
			"name": "IA07 平台菜单防泄漏套餐", "code": "ia07_platform_guard", "price": 0,
			"duration_days": 30, "member_limit": 5, "sort": 1, "status": consts.StatusEnabled,
		}).InsertAndGetId()
		if insertErr != nil {
			return insertErr
		}
		allowed := make([]string, 0)
		for _, id := range blockedIds {
			updateErr := service.SysPackage().UpdateMenuIds(txCtx, &sysin.PackageMenuUpdateInp{Id: packageId, MenuIds: []int64{id}})
			if updateErr == nil {
				allowed = append(allowed, blockedNames[id])
			}
		}
		menuIACheck(t, "IA07c UpdateMenuIds 拒绝全部平台专属菜单", len(blockedIds) > 0 && len(allowed) == 0,
			g.Map{"blocked": len(blockedIds), "allowed": allowed})
		return errMenuIAReorgRollback
	})
	menuIACheck(t, "IA07d 多租户防泄漏夹具事务回滚", errors.Is(transactionErr, errMenuIAReorgRollback), transactionErr)
}

func TestMenuIAMigrationIdempotent(t *testing.T) {
	requireVerifyDB(t)
	ctx := pkgCtx()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("获取工作目录失败: %v", err)
	}
	serverRoot, err := aikit.ResolveServerRoot(wd)
	if err != nil {
		t.Fatalf("定位 server 根失败: %v", err)
	}
	script, err := os.ReadFile(filepath.Join(serverRoot, aikit.MigrationDir, "p19_menu_ia_reorg_pgsql.sql"))
	if err != nil {
		t.Fatalf("读取 p19 迁移失败: %v", err)
	}

	transactionErr := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		for _, statement := range migrate.SplitStatements(string(script)) {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, execErr := tx.Exec(statement); execErr != nil {
				return fmt.Errorf("IA08 p19 二次执行失败: %w\nSQL: %s", execErr, statement)
			}
		}
		return errMenuIAReorgRollback
	})
	menuIACheck(t, "IA08 p19 二次执行幂等且事务回滚", errors.Is(transactionErr, errMenuIAReorgRollback), transactionErr)
}
