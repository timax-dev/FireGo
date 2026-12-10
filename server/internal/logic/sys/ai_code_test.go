// AI 代码工作台（/aiCode/*）后端测试
//
// 运行：scripts/test-tenant.sh --fresh
//
// 覆盖：
//   AIC01 租户身份调用 Inspect 被平台守卫拒绝（无 DB 依赖）
//   AIC02 租户身份调用 Doctor 被平台守卫拒绝（无 DB 依赖）
//   AIC03 无身份调用被拒（无 DB 依赖）
//   AIC04 平台身份 Inspect 返回模块/共享表/字典/CLI/表清单，迁移号 >= 18
//   AIC05 平台身份 Doctor 返回 passed=true
//   AIC06 p18 迁移双次执行幂等
//   AIC07 套餐授权拒绝 develop_ai_code / /aiCode/*
//   AIC08 resolveOpenMenuIds 自动裁剪 develop_ai_code 子树
//   AIC09 GetMenuList 在非生产模式下 Monitors 下同时可见 代码生成 与 AI 代码，顶层无 Develops

package sys

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gmeta"

	"hotgo/api/admin/aicode"

	"hotgo/internal/consts"
	"hotgo/internal/library/migrate"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/aikit"
)

func requireAiCodeVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("AI 代码工作台集成测试只允许 verify/test 数据库，当前 db=%q；请使用 scripts/test-tenant.sh --fresh", name)
	}
}

func aiCodeIdentityCtx(tenantId int64, deptType string, roleId, viewTenantId int64) context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: &model.Identity{
			Id:           1,
			App:          consts.AppAdmin,
			TenantId:     tenantId,
			DeptType:     deptType,
			RoleId:       roleId,
			ViewTenantId: viewTenantId,
		},
	})
}

func aiCodeCheck(t *testing.T, name string, ok bool, detail any) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-56s %v", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-56s %v", name, detail)
}

// TestAiCodeRequiresPlatformIdentity 负向安全：租户/无身份必须被拒。
func TestAiCodeRequiresPlatformIdentity(t *testing.T) {
	tenantCtx := aiCodeIdentityCtx(13, consts.DeptTypeTenant, 0, 0)

	_, errInspect := service.SysAiCode().Inspect(tenantCtx)
	aiCodeCheck(t, "AIC01 租户身份 Inspect 被拒",
		errInspect != nil && strings.Contains(errInspect.Error(), "仅限平台身份"), errStr(errInspect))

	_, errDoctor := service.SysAiCode().Doctor(tenantCtx)
	aiCodeCheck(t, "AIC02 租户身份 Doctor 被拒",
		errDoctor != nil && strings.Contains(errDoctor.Error(), "仅限平台身份"), errStr(errDoctor))

	_, errAnon := service.SysAiCode().Inspect(context.Background())
	aiCodeCheck(t, "AIC03 无身份 Inspect 被拒", errAnon != nil, errStr(errAnon))
}

// TestAiCodePlatformInspect 正向：平台身份返回与 CLI 同源的实时数据。
func TestAiCodePlatformInspect(t *testing.T) {
	requireAiCodeVerifyDB(t)
	ctx := aiCodeIdentityCtx(0, consts.DeptTypeCompany, 0, 0)

	res, err := service.SysAiCode().Inspect(ctx)
	if err != nil {
		t.Fatalf("AIC04 Inspect 失败: %+v", err)
	}
	if res.InspectReport == nil {
		t.Fatal("AIC04 InspectReport 为空")
	}

	aiCodeCheck(t, "AIC04a modules 非空", len(res.Modules) > 0, g.Map{"count": len(res.Modules)})
	aiCodeCheck(t, "AIC04b sharedTables 非空", len(res.SharedTables) > 0, g.Map{"count": len(res.SharedTables)})
	aiCodeCheck(t, "AIC04c cliCommands 非空", len(res.CLICommands) > 0, g.Map{"count": len(res.CLICommands)})
	aiCodeCheck(t, "AIC04d hardRules=8", len(res.HardRules) == 8, g.Map{"count": len(res.HardRules)})
	aiCodeCheck(t, "AIC04e tables 非空", len(res.Tables) > 0, g.Map{"count": len(res.Tables)})
	aiCodeCheck(t, "AIC04f migrations.latestNumber>=18", res.Migrations.LatestNumber >= 18,
		g.Map{"latest": res.Migrations.LatestNumber, "next": res.Migrations.NextPrefix})

	hasAiCode := false
	for _, m := range res.PlatformOnlyModules {
		if m.PermissionPrefix == "/aiCode/" {
			hasAiCode = true
		}
	}
	aiCodeCheck(t, "AIC04g PlatformOnlyModules 含 /aiCode/", hasAiCode, "")

	hasDicts := len(res.Dicts) > 0
	aiCodeCheck(t, "AIC04h dicts 非空", hasDicts, g.Map{"count": len(res.Dicts)})

	doc, err := service.SysAiCode().Doctor(ctx)
	if err != nil {
		t.Fatalf("AIC05 Doctor 失败: %+v", err)
	}
	aiCodeCheck(t, "AIC05 Doctor passed=true / 0 ERROR",
		doc.DoctorReport != nil && doc.Passed && doc.ErrorCount == 0 && doc.RuleCount == 8,
		g.Map{"passed": doc.Passed, "errors": doc.ErrorCount, "rules": doc.RuleCount})
}

// execMigrationSQL 按语句切分执行迁移脚本（避免多语句被驱动拒绝）。
func execMigrationSQL(t *testing.T, ctx context.Context, script string) {
	t.Helper()
	for _, stmt := range migrate.SplitStatements(script) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := g.DB().Exec(ctx, stmt); err != nil {
			t.Fatalf("执行迁移语句失败: %v\nSQL: %s", err, stmt)
		}
	}
}

// TestAiCodeMenuMigrationIdempotent p18 双次执行幂等，且菜单/按钮/super 授权齐备。
func TestAiCodeMenuMigrationIdempotent(t *testing.T) {
	requireAiCodeVerifyDB(t)
	ctx := aiCodeIdentityCtx(0, consts.DeptTypeCompany, 0, 0)

	serverRoot, err := aikit.ResolveServerRoot(gfile.Pwd())
	if err != nil {
		t.Fatalf("定位 server 根失败: %v", err)
	}
	p18, err := os.ReadFile(filepath.Join(serverRoot, aikit.MigrationDir, "p18_ai_code_menu_pgsql.sql"))
	if err != nil {
		t.Fatalf("读取 p18 迁移失败: %v", err)
	}
	p19, err := os.ReadFile(filepath.Join(serverRoot, aikit.MigrationDir, "p19_menu_ia_reorg_pgsql.sql"))
	if err != nil {
		t.Fatalf("读取 p19 迁移失败: %v", err)
	}
	p21, err := os.ReadFile(filepath.Join(serverRoot, aikit.MigrationDir, "p21_menu_icons_pgsql.sql"))
	if err != nil {
		t.Fatalf("读取 p21 迁移失败: %v", err)
	}

	// 清理夹具：先撤授权再删菜单（仅测试库；空集合时跳过，避免无谓全表删除）
	aiMenuIds := func() []int64 {
		v, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").
			Where("name", "develop_ai_code").WhereOrLike("permissions", "/aiCode/%").Array()
		return g.NewVar(v).Int64s()
	}
	cleanup := func() {
		if ids := aiMenuIds(); len(ids) > 0 {
			_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("menu_id", ids).Delete()
		}
		_, _ = g.DB().Model("hg_admin_menu").Ctx(ctx).Where("name", "develop_ai_code").Delete()
		_, _ = g.DB().Model("hg_admin_menu").Ctx(ctx).WhereLike("permissions", "/aiCode/%").Delete()
	}
	cleanup()
	// p18 是已发布基线而非临时夹具；无论断言成败都恢复页面，并按 p19 回到 Monitors。
	t.Cleanup(func() {
		cleanup()
		execMigrationSQL(t, ctx, string(p18))
		execMigrationSQL(t, ctx, string(p19))
		execMigrationSQL(t, ctx, string(p21))
	})

	for i := 0; i < 2; i++ {
		execMigrationSQL(t, ctx, string(p18))
	}

	pageCount, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Where("name", "develop_ai_code").Count()
	btnCount, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).WhereIn("permissions", []string{"/aiCode/inspect", "/aiCode/doctor"}).Count()
	grantCount := 0
	if ids := aiMenuIds(); len(ids) > 0 {
		grantCount, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("menu_id", ids).Count()
	}

	aiCodeCheck(t, "AIC06a p18 双次执行页面菜单唯一", pageCount == 1, g.Map{"count": pageCount})
	aiCodeCheck(t, "AIC06b 按钮权限 2 条", btnCount == 2, g.Map{"count": btnCount})
	aiCodeCheck(t, "AIC06c super 授权全覆盖", grantCount >= 3, g.Map{"count": grantCount})

	// AIC07 套餐授权拒绝平台专属 AI 菜单
	code := "aicodepkg_test"
	_, _ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().Where("code", code).Delete()
	t.Cleanup(func() {
		_, _ = g.DB().Model("hg_sys_package_menu").Ctx(ctx).WhereIn("package_id", func() interface{} {
			v, _ := g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().Fields("id").Where("code", code).Array()
			return g.NewVar(v).Int64s()
		}()).Delete()
		_, _ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().Where("code", code).Delete()
	})

	pkgCtxBound := pkgCtx()
	if err = service.SysPackage().Edit(pkgCtxBound, &sysin.PackageEditInp{
		SysPackage: entity.SysPackage{Name: "AI 工作台套餐测试", Code: code, Price: 0, DurationDays: 30, MemberLimit: 5, Sort: 0, Status: consts.StatusEnabled},
	}); err != nil {
		t.Fatalf("AIC07 套餐夹具失败: %v", err)
	}
	var pkgId int64
	if v, _ := g.DB().Model("hg_sys_package").Ctx(ctx).Fields("id").Where("code", code).Value(); true {
		pkgId = v.Int64()
	}
	if pkgId <= 0 {
		t.Fatal("AIC07 套餐夹具未落库")
	}

	var pageMenuId int64
	if v, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("name", "develop_ai_code").Value(); true {
		pageMenuId = v.Int64()
	}
	var btnMenuId int64
	if v, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("permissions", "/aiCode/inspect").Value(); true {
		btnMenuId = v.Int64()
	}
	aiCodeCheck(t, "AIC07a 菜单夹具就绪", pageMenuId > 0 && btnMenuId > 0, g.Map{"page": pageMenuId, "btn": btnMenuId})

	errPage := service.SysPackage().UpdateMenuIds(pkgCtxBound, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: []int64{pageMenuId}})
	aiCodeCheck(t, "AIC07b 套餐拒绝 develop_ai_code", errPage != nil, errStr(errPage))

	errBtn := service.SysPackage().UpdateMenuIds(pkgCtxBound, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: []int64{btnMenuId}})
	aiCodeCheck(t, "AIC07c 套餐拒绝 /aiCode/inspect", errBtn != nil, errStr(errBtn))

	// AIC08 开通裁剪：resolveOpenMenuIds 必须剔除 AI 工作台菜单
	resolved, errResolve := new(sSysTenant).resolveOpenMenuIds(ctx, &sysin.TenantOpenInp{MenuIds: []int64{pageMenuId, btnMenuId}})
	if errResolve != nil {
		t.Fatalf("AIC08 resolveOpenMenuIds 失败: %v", errResolve)
	}
	aiCodeCheck(t, "AIC08 开通裁剪剔除 AI 工作台", len(resolved) == 0, g.Map{"resolved": resolved})

	// p18 的单测会从 Develops 重建页面；按最新 IA 迁移恢复到 Monitors 并补回菜单 icon 后再验证动态菜单。
	execMigrationSQL(t, ctx, string(p19))
	execMigrationSQL(t, ctx, string(p21))

	// AIC09 GetMenuList：非生产模式下 Monitors 下同时可见 代码生成 与 AI 代码，顶层无 Develops。
	service.AdminMember().LoadSuperAdmin(ctx)
	menuRes, err := service.AdminMenu().GetMenuList(pkgCtxBound, 1)
	if err != nil {
		t.Fatalf("AIC09 GetMenuList 失败: %v", err)
	}
	names := collectMenuNames(menuRes.List)
	monitors := findMenuNode(menuRes.List, "Monitors")
	children := childMenuNames(monitors)
	aiCodeCheck(t, "AIC09a Monitors 可见且顶层无 Develops", monitors != nil && !names["Develops"], g.Map{"menus": names})
	aiCodeCheck(t, "AIC09b Monitors 下同时可见 代码生成 与 AI 代码",
		children["develop_code"] && children["develop_ai_code"], g.Map{"children": children})
}

// findMenuNode 在动态路由树中按 name 查找节点。
func findMenuNode(list []*adminin.MenuRoute, name string) *adminin.MenuRoute {
	for _, item := range list {
		if item == nil {
			continue
		}
		if item.Name == name {
			return item
		}
		if found := findMenuNode(item.Children, name); found != nil {
			return found
		}
	}
	return nil
}

// childMenuNames 收集指定节点的直接子路由名称。
func childMenuNames(node *adminin.MenuRoute) map[string]bool {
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

// collectMenuNames 递归收集动态路由名称。
func collectMenuNames(list []*adminin.MenuRoute) map[string]bool {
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

// TestAiCodeRouteContract 路由契约：仅 GET、平台工作台路径固定，防止误改成写接口。
func TestAiCodeRouteContract(t *testing.T) {
	cases := []struct {
		req    any
		path   string
		method string
	}{
		{&aicode.InspectReq{}, "/aiCode/inspect", "get"},
		{&aicode.DoctorReq{}, "/aiCode/doctor", "get"},
	}
	for _, tc := range cases {
		if got := gmeta.Get(tc.req, "path").String(); got != tc.path {
			t.Errorf("路由 path 期望 %q，实际 %q", tc.path, got)
		}
		if got := gmeta.Get(tc.req, "method").String(); got != tc.method {
			t.Errorf("%s method 期望 %q，实际 %q（AI 工作台必须只读）", tc.path, tc.method, got)
		}
	}
	// 控制器必须实现两个只读方法（编译期保证接口存在）
	var controller = service.SysAiCode()
	if controller == nil {
		t.Fatal("SysAiCode 未注册")
	}
}
