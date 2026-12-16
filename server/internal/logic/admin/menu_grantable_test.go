// UPG-UX1 菜单归属分类、平台专属权限过滤与双面可授权菜单树回归（UX1-03）
//
// 锁定：
//
//	G1 scope=tenant 可授权菜单树零平台专属菜单、无空目录、无停用菜单；
//	G2 租户身份 ameng 调用仅返回其角色已授权且非平台专属的子树（传 scope=platform 也不越权）；
//	G3 UpdatePermissions 拒绝给租户角色写入 system_tenant / permission_menu 等平台专属菜单；
//	G4 sAdminMenu.List 为节点标记 planeScope 并支持按 planeScope 过滤保留祖先路径。
//
// 运行：在 fresh/verify 副本库执行。
package admin

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

const (
	grantTenantId  = int64(8)
	grantMemberAm  = int64(8)
	grantMemberAdm = int64(1)
)

func grantMemberCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定身份 %d 失败: %v", memberId, err)
	}
	return ctx
}

func grantWalkMenus(nodes []*adminin.MenuTree, fn func(node *adminin.MenuTree)) {
	for _, n := range nodes {
		if n == nil {
			continue
		}
		fn(n)
		grantWalkMenus(n.Children, fn)
	}
}

func grantMenuIdByName(t *testing.T, ctx context.Context, name string) int64 {
	t.Helper()
	v, err := g.DB().Model("hg_admin_menu").Ctx(ctx).Where("name", name).Value("id")
	if err != nil || v.IsEmpty() {
		t.Fatalf("未找到菜单 %s: err=%v", name, err)
	}
	return v.Int64()
}

// G1 平台身份 scope=tenant 返回纯净租户可授权树
func TestUx1GrantableMenuTreeTenantScope(t *testing.T) {
	ctx := grantMemberCtx(t, grantMemberAdm)
	res, err := service.AdminMenu().GrantableMenuTree(ctx, &adminin.GrantableMenusInp{Scope: "tenant"})
	if err != nil {
		t.Fatalf("GrantableMenuTree(scope=tenant) 失败: %v", err)
	}
	if len(res.List) == 0 {
		t.Fatal("租户可授权菜单树不应为空")
	}
	forbidden := map[string]bool{
		"system_tenant": true, "/package": true, "system_module": true,
		"permission_menu": true, "Monitors": true, "system_cron": true,
		"system_blacklist": true, "develop_code": true, "develop_ai_code": true,
		"apply_provinces": true, "provincesEdit": true, "provincesDelete": true,
		"Develops": true, "doc": true,
	}
	names := make(map[string]bool)
	errs := make([]string, 0)
	grantWalkMenus(res.List, func(n *adminin.MenuTree) {
		names[n.Name] = true
		if forbidden[n.Name] {
			errs = append(errs, fmt.Sprintf("出现平台专属菜单 %s", n.Name))
		}
		if consts.IsPlatformOnlyMenuName(n.Name) || menuPermissionsPlatformOnly(n.Permissions) {
			errs = append(errs, fmt.Sprintf("节点 %s 命中平台专属判定", n.Name))
		}
		if n.Status != consts.StatusEnabled {
			errs = append(errs, fmt.Sprintf("节点 %s 非启用状态 %d", n.Name, n.Status))
		}
		if n.Type == 1 && len(n.Children) == 0 {
			errs = append(errs, fmt.Sprintf("出现空目录 %s", n.Name))
		}
	})
	if len(errs) > 0 {
		t.Fatalf("租户可授权树不纯净: %s", strings.Join(errs, "; "))
	}
	for _, want := range []string{"dashboard_console", "system_config", "org_dept", "permission_role"} {
		if !names[want] {
			t.Errorf("租户可授权树缺少通用业务菜单 %s", want)
		}
	}
	t.Logf("[PASS] G1 scope=tenant 树零平台专属、无空目录、无停用菜单（节点数=%d）", len(names))
}

// G2 租户身份仅返回角色已授权且非平台专属子树（尝试 scope=platform 不越权）
func TestUx1GrantableMenuTreeTenantIdentity(t *testing.T) {
	ctx := grantMemberCtx(t, grantMemberAm)
	// 即使客户端传 scope=platform，租户身份也必须锁定 tenant
	res, err := service.AdminMenu().GrantableMenuTree(ctx, &adminin.GrantableMenusInp{Scope: "platform"})
	if err != nil {
		t.Fatalf("租户身份 GrantableMenuTree 失败: %v", err)
	}
	roleId := contexts.GetRoleId(ctx)
	if roleId <= 0 {
		t.Fatalf("ameng 角色ID异常: %d", roleId)
	}
	// 计算角色已授权菜单 + 全部祖先
	var allMenus []*struct {
		Id, Pid int64
		Name    string
	}
	if err := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id", "pid", "name").Scan(&allMenus); err != nil {
		t.Fatalf("读取全部菜单失败: %v", err)
	}
	byId := make(map[int64]int64)
	for _, m := range allMenus {
		byId[m.Id] = m.Pid
	}
	allowed := make(map[int64]bool)
	values, err := g.DB().Model("hg_admin_role_menu").Ctx(ctx).Fields("menu_id").Where("role_id", roleId).Array()
	if err != nil {
		t.Fatalf("读取角色菜单授权失败: %v", err)
	}
	for _, v := range values {
		id := v.Int64()
		allowed[id] = true
		for cur := id; cur > 0; {
			pid := byId[cur]
			if pid <= 0 {
				break
			}
			allowed[pid] = true
			cur = pid
		}
	}
	count := 0
	bad := make([]string, 0)
	grantWalkMenus(res.List, func(n *adminin.MenuTree) {
		count++
		if !allowed[n.Id] {
			bad = append(bad, fmt.Sprintf("未授权菜单 %s(#%d)", n.Name, n.Id))
		}
		if consts.IsPlatformOnlyMenuName(n.Name) || menuPermissionsPlatformOnly(n.Permissions) {
			bad = append(bad, fmt.Sprintf("平台专属菜单 %s(#%d)", n.Name, n.Id))
		}
	})
	if count == 0 {
		t.Fatal("租户身份可授权树不应为空（应包含其角色已授权子树）")
	}
	if len(bad) > 0 {
		t.Fatalf("租户身份可授权树越权: %s", strings.Join(bad, "; "))
	}
	t.Logf("[PASS] G2 租户 ameng 可授权树仅含角色授权子树（节点数=%d，传 scope=platform 未越权）", count)
}

// G3 租户角色写入口拒绝平台专属菜单
func TestUx1UpdatePermissionsRejectsPlatformOnlyForTenantRole(t *testing.T) {
	ctxAdm := grantMemberCtx(t, grantMemberAdm)
	ctxAm := grantMemberCtx(t, grantMemberAm)
	service.AdminMember().LoadSuperAdmin(ctxAdm)

	var roleId int64
	v, err := g.DB().Model("hg_admin_role").Ctx(ctxAdm).Fields("id").
		Where("tenant_id", grantTenantId).Where("key", "tenant").Value()
	if err != nil || v.IsEmpty() {
		t.Fatalf("未找到租户角色: err=%v", err)
	}
	roleId = v.Int64()
	tenantMenu := grantMenuIdByName(t, ctxAdm, "system_tenant")
	menuPermMenu := grantMenuIdByName(t, ctxAdm, "permission_menu")

	if err := service.AdminRole().UpdatePermissions(ctxAdm, &adminin.UpdatePermissionsInp{
		RoleId: roleId, MenuIds: []int64{tenantMenu},
	}); err == nil {
		t.Fatal("平台向租户角色写入 system_tenant 必须被拒绝")
	} else if !strings.Contains(err.Error(), "平台专属") || !strings.Contains(err.Error(), "system_tenant") {
		t.Fatalf("拒绝信息应指明平台专属与菜单名，实际: %v", err)
	}
	if err := service.AdminRole().UpdatePermissions(ctxAdm, &adminin.UpdatePermissionsInp{
		RoleId: roleId, MenuIds: []int64{menuPermMenu},
	}); err == nil {
		t.Fatal("平台向租户角色写入 permission_menu 必须被拒绝")
	} else if !strings.Contains(err.Error(), "permission_menu") {
		t.Fatalf("拒绝信息应指明菜单名 permission_menu，实际: %v", err)
	}
	if err := service.AdminRole().UpdatePermissions(ctxAm, &adminin.UpdatePermissionsInp{
		RoleId: roleId, MenuIds: []int64{tenantMenu},
	}); err == nil {
		t.Fatal("租户管理员向自身角色写入 system_tenant 必须被拒绝")
	}
	t.Logf("[PASS] G3 UpdatePermissions 拒绝向租户角色授予平台专属菜单（含菜单名提示）")
}

// G4 sAdminMenu.List 标记 planeScope 并支持按归属面过滤保留祖先
func TestUx1MenuListPlaneScope(t *testing.T) {
	ctx := grantMemberCtx(t, grantMemberAdm)
	res, err := service.AdminMenu().List(ctx, &adminin.MenuListInp{})
	if err != nil {
		t.Fatalf("sAdminMenu.List 失败: %v", err)
	}
	scopes := make(map[string]string)
	grantWalkMenus(res.List, func(n *adminin.MenuTree) {
		scopes[n.Name] = n.PlaneScope
		if n.PlaneScope == "" {
			t.Errorf("菜单 %s 缺少 planeScope", n.Name)
		}
	})
	expect := map[string]string{
		"system_tenant":   "platform",
		"Monitors":        "platform",
		"permission_menu": "platform",
		"generateDemo":    "tenant",
		"Dashboard":       "shared",
		"system_config":   "shared",
		"org_dept":        "shared",
		"permission_role": "shared",
	}
	for name, want := range expect {
		if got, ok := scopes[name]; !ok {
			t.Errorf("List 返回缺少菜单 %s", name)
		} else if got != want {
			t.Errorf("菜单 %s planeScope=%s want=%s", name, got, want)
		}
	}

	// 按 planeScope=platform 过滤：保留祖先路径，且不含共享叶子 dashboard_console
	platRes, err := service.AdminMenu().List(ctx, &adminin.MenuListInp{PlaneScope: "platform"})
	if err != nil {
		t.Fatalf("按 planeScope 过滤失败: %v", err)
	}
	platNames := make(map[string]bool)
	grantWalkMenus(platRes.List, func(n *adminin.MenuTree) {
		platNames[n.Name] = true
		if n.PlaneScope != "platform" && len(n.Children) == 0 {
			t.Errorf("planeScope=platform 结果包含非平台叶子 %s(%s)", n.Name, n.PlaneScope)
		}
	})
	if !platNames["system_tenant"] {
		t.Error("planeScope=platform 结果缺少 system_tenant")
	}
	if platNames["dashboard_console"] {
		t.Error("planeScope=platform 结果不应包含共享叶子 dashboard_console")
	}
	t.Logf("[PASS] G4 List planeScope 分类与过滤正确（全量 %d 节点，platform 过滤 %d 节点）", len(scopes), len(platNames))
}
