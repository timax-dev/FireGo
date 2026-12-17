// UPG-AUTH1 租户功能授权天花板全链路回归（AUTH1-06）。
//
// 覆盖：
//
//	T1 迁移与菜单权限：hg_sys_tenant_menu/唯一索引、hg_sys_tenant 新列、/package 隐藏、
//	   /tenant/auth 按钮与 super 授权、全部菜单 permissions <= 512；
//	T2 存量租户 tenant_id=8 回填与 auth_initialized=1；
//	T3 平台身份守卫：租户身份调用全部被拒；平台代管写被拒；
//	T4 两层天花板正向 & 回收闭环：模块卡片/菜单树裁剪、越权写拒绝、模块回收级联裁剪全部角色并刷新 Casbin；
//	T5 开通复制授权 + 成员上限硬校验（平台与租户新增均拦截，编辑既有成员放行）；
//	T6 拒绝平台专属菜单（/tenant/*、/package/*、system_tenant）。
//
// 运行：bash scripts/test-tenant.sh --fresh
package sys

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	_ "hotgo/addons/modules"
	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
)

const (
	taFixturePrefix = "auth1_t_"
	taUserPrefix    = "auth1_u_"
)

func taRequireVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("AUTH1 写库集成测试只允许 verify/test 数据库，当前 db=%q；请使用 scripts/test-tenant.sh --fresh", name)
	}
}

func taPlatformCtx(t *testing.T) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: 1, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定平台超管身份失败: %v", err)
	}
	return ctx
}

func taMemberCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定成员身份 %d 失败: %v", memberId, err)
	}
	return ctx
}

func taCleanup(ctx context.Context) {
	tenantVals, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		Fields("id").WhereLike("code", taFixturePrefix+"%").Array()
	tenantIds := g.NewVar(tenantVals).Int64s()
	if len(tenantIds) > 0 {
		roleVals, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Unscoped().
			Fields("id").WhereIn("tenant_id", tenantIds).Array()
		roleIds := g.NewVar(roleVals).Int64s()
		if len(roleIds) > 0 {
			_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", roleIds).Delete()
		}
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).Unscoped().WhereIn("tenant_id", tenantIds).Delete()
		_, _ = g.DB().Model("hg_sys_tenant_menu").Ctx(ctx).WhereIn("tenant_id", tenantIds).Delete()
		memberVals, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().
			Fields("id").WhereIn("tenant_id", tenantIds).Array()
		memberIds := g.NewVar(memberVals).Int64s()
		if len(memberIds) > 0 {
			_, _ = g.DB().Model("hg_admin_member_post").Ctx(ctx).WhereIn("member_id", memberIds).Delete()
		}
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("tenant_id", tenantIds).Delete()
		_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Unscoped().WhereIn("tenant_id", tenantIds).Delete()
		_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", tenantIds).Delete()
	}
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", taUserPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", taUserPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_tenant_invite").Ctx(ctx).WhereLike("username", taUserPrefix+"%").Delete()
	opRoleVals, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Unscoped().
		Fields("id").WhereLike("key", taFixturePrefix+"%").Array()
	if opRoleIds := g.NewVar(opRoleVals).Int64s(); len(opRoleIds) > 0 {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", opRoleIds).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).Unscoped().WhereIn("id", opRoleIds).Delete()
	}
}

func taCheck(t *testing.T, name string, ok bool, detail any) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-58s %v", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-58s %v", name, detail)
}

func taUniqueIds(ids ...[]int64) []int64 {
	all := make([]int64, 0)
	for _, list := range ids {
		all = append(all, list...)
	}
	return convert.UniqueSlice(all)
}

func taWalkMenuNames(nodes []*adminin.MenuTree) map[string]bool {
	names := map[string]bool{}
	var walk func(list []*adminin.MenuTree)
	walk = func(list []*adminin.MenuTree) {
		for _, n := range list {
			if n == nil {
				continue
			}
			names[n.Name] = true
			walk(n.Children)
		}
	}
	walk(nodes)
	return names
}

func taMenuIdByName(t *testing.T, ctx context.Context, name string) int64 {
	t.Helper()
	v, err := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("name", name).Value()
	if err != nil || v.IsEmpty() {
		t.Fatalf("未找到菜单 %s: err=%v", name, err)
	}
	return v.Int64()
}

func taTenantMenuIds(ctx context.Context, tenantId int64) []int64 {
	vals, _ := g.DB().Model("hg_sys_tenant_menu").Ctx(ctx).Fields("menu_id").
		Where("tenant_id", tenantId).OrderAsc("menu_id").Array()
	return g.NewVar(vals).Int64s()
}

func taRoleMenuIds(ctx context.Context, roleId int64) []int64 {
	vals, _ := g.DB().Model("hg_admin_role_menu").Ctx(ctx).Fields("menu_id").
		Where("role_id", roleId).OrderAsc("menu_id").Array()
	return g.NewVar(vals).Int64s()
}

func taSameIdSet(a, b []int64) bool {
	as := convert.UniqueSlice(a)
	bs := convert.UniqueSlice(b)
	if len(as) != len(bs) {
		return false
	}
	set := make(map[int64]struct{}, len(as))
	for _, v := range as {
		set[v] = struct{}{}
	}
	for _, v := range bs {
		if _, ok := set[v]; !ok {
			return false
		}
	}
	return true
}

func taOpenFixtureTenant(t *testing.T, ctx context.Context, code, username string, inp *sysin.TenantOpenInp) *sysin.TenantOpenModel {
	t.Helper()
	inp.Name = "AUTH1测试租户" + code
	inp.Code = code
	inp.Username = username
	inp.Password = "123456"
	inp.RealName = "AUTH1负责人"
	if err := inp.Filter(ctx); err != nil {
		t.Fatalf("开通入参 Filter 失败: %v", err)
	}
	res, err := service.SysTenant().Open(ctx, inp)
	if err != nil {
		t.Fatalf("开通测试租户失败(%s): %v", code, err)
	}
	if res == nil || res.TenantId <= 0 || res.RoleId <= 0 || res.DeptId <= 0 || res.MemberId <= 0 {
		t.Fatalf("开通返回不完整: %+v", res)
	}
	return res
}

// T1 迁移与菜单权限验证
func TestTenantAuthMigrationAndMenuSeed(t *testing.T) {
	taRequireVerifyDB(t)
	ctx := taPlatformCtx(t)
	service.AdminMember().LoadSuperAdmin(ctx)

	// 表可访问
	cnt, err := g.DB().Model("hg_sys_tenant_menu").Ctx(ctx).Count()
	taCheck(t, "T1.01 hg_sys_tenant_menu 表存在且可查询", err == nil, fmt.Sprintf("count=%d err=%v", cnt, err))

	// 唯一索引存在（PG / MySQL 双端元数据查询）
	var idxSQL string
	switch g.DB().GetConfig().Type {
	case consts.DBPgsql:
		idxSQL = "SELECT COUNT(*) FROM pg_indexes WHERE tablename = 'hg_sys_tenant_menu' AND indexname = 'uk_hg_sys_tenant_menu_tid_mid'"
	default:
		idxSQL = "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'hg_sys_tenant_menu' AND index_name = 'uk_hg_sys_tenant_menu_tid_mid'"
	}
	idxVal, idxErr := g.DB().GetValue(ctx, idxSQL)
	taCheck(t, "T1.02 唯一索引 uk_hg_sys_tenant_menu_tid_mid 存在", idxErr == nil && idxVal.Int() > 0, fmt.Sprintf("idx=%v err=%v", idxVal, idxErr))

	// hg_sys_tenant 新列存在
	var tenantCols struct {
		MemberLimit     int `orm:"member_limit"`
		AuthInitialized int `orm:"auth_initialized"`
	}
	colErr := g.DB().Model("hg_sys_tenant").Ctx(ctx).Fields("member_limit", "auth_initialized").
		WherePri(8).Scan(&tenantCols)
	taCheck(t, "T1.03 hg_sys_tenant.member_limit/auth_initialized 列存在", colErr == nil, fmt.Sprintf("cols=%+v err=%v", tenantCols, colErr))

	// /package 菜单 hidden=1 且 status=1（历史单测兼容）
	var pkg struct {
		Hidden int
		Status int
	}
	pkgErr := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("hidden", "status").Where("name", "/package").Scan(&pkg)
	taCheck(t, "T1.04 /package 菜单 hidden=1 且 status=1", pkgErr == nil && pkg.Hidden == 1 && pkg.Status == 1, fmt.Sprintf("hidden=%d status=%d err=%v", pkg.Hidden, pkg.Status, pkgErr))

	// /tenant/auth 按钮存在、权限串正确且授予平台 super
	var authMenu struct {
		Id          int64
		Type        int
		Status      int
		Permissions string
	}
	authErr := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id", "type", "status", "permissions").
		Where("name", "/tenant/auth").Scan(&authMenu)
	wantPerm := "/tenant/auth/get,/tenant/auth/update,/tenant/auth/moduleGroups"
	taCheck(t, "T1.05 /tenant/auth 按钮已创建且权限串正确",
		authErr == nil && authMenu.Id > 0 && authMenu.Type == 3 && authMenu.Status == 1 && authMenu.Permissions == wantPerm,
		fmt.Sprintf("id=%d type=%d status=%d perm=%s", authMenu.Id, authMenu.Type, authMenu.Status, authMenu.Permissions))
	superGrant, _ := g.DB().Model("hg_admin_role_menu rm").Ctx(ctx).
		LeftJoin("hg_admin_role r", "r.id=rm.role_id").
		Where("r.key", consts.SuperRoleKey).Where("r.tenant_id", 0).Where("rm.menu_id", authMenu.Id).Count()
	taCheck(t, "T1.06 /tenant/auth 已授予平台 super 角色", superGrant == 1, fmt.Sprintf("grant=%d", superGrant))

	// 全部菜单 permissions <= 512
	overCnt, overErr := g.DB().Model("hg_admin_menu").Ctx(ctx).Where("CHAR_LENGTH(permissions) > 512").Count()
	taCheck(t, "T1.07 全部菜单 permissions <= 512", overErr == nil && overCnt == 0, fmt.Sprintf("over=%d err=%v", overCnt, overErr))
}

// T2 存量租户平滑回填
func TestTenantAuthBackfillSeedTenant(t *testing.T) {
	taRequireVerifyDB(t)
	ctx := taPlatformCtx(t)

	var row struct {
		MemberLimit     int `orm:"member_limit"`
		AuthInitialized int `orm:"auth_initialized"`
	}
	err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Fields("member_limit", "auth_initialized").WherePri(8).Scan(&row)
	taCheck(t, "T2.01 种子租户 8 已初始化 auth_initialized=1", err == nil && row.AuthInitialized == 1, fmt.Sprintf("row=%+v err=%v", row, err))

	ids := taTenantMenuIds(ctx, 8)
	taCheck(t, "T2.02 种子租户 8 自动回填 hg_sys_tenant_menu", len(ids) > 0, fmt.Sprintf("menus=%d", len(ids)))

	leakCnt, leakErr := g.DB().Model("hg_sys_tenant_menu tm").Ctx(ctx).
		LeftJoin("hg_admin_menu m", "m.id=tm.menu_id").
		Where("tm.tenant_id", 8).
		Where("m.name = 'system_tenant' OR m.permissions LIKE '/tenant/%' OR m.permissions LIKE '/package/%'").Count()
	taCheck(t, "T2.03 种子租户回填不包含平台专属菜单", leakErr == nil && leakCnt == 0, fmt.Sprintf("leak=%d err=%v", leakCnt, leakErr))
}

// T3 平台身份与代管写守卫
func TestTenantAuthPlatformGuards(t *testing.T) {
	taRequireVerifyDB(t)
	tenantCtx := taMemberCtx(t, 8)

	var modErr, getErr, updErr error
	_, modErr = service.SysTenant().TenantAuthModuleGroups(tenantCtx)
	_, getErr = service.SysTenant().TenantAuthGet(tenantCtx, &sysin.TenantAuthGetInp{TenantId: 8})
	_, updErr = service.SysTenant().TenantAuthUpdate(tenantCtx, &sysin.TenantAuthUpdateInp{TenantId: 8})
	for name, err := range map[string]error{
		"TenantAuthModuleGroups": modErr,
		"TenantAuthGet":          getErr,
		"TenantAuthUpdate":       updErr,
	} {
		ok := err != nil && gerror.Code(err).Code() == gcode.CodeSecurityReason.Code()
		taCheck(t, "T3.01 租户身份调用 "+name+" 被拒(CodeSecurityReason)", ok, err)
	}

	// 平台只读/代管状态写拦截
	impCtx := taPlatformCtx(t)
	if !contexts.SetViewTenant(impCtx, 8) {
		t.Fatalf("设置代管目标租户失败")
	}
	baseCtx := taPlatformCtx(t)
	_, impErr := service.SysTenant().TenantAuthUpdate(impCtx, &sysin.TenantAuthUpdateInp{
		TenantId: 8, MenuIds: taTenantMenuIds(baseCtx, 8), SyncRootRole: false,
	})
	taCheck(t, "T3.02 平台代管态调用 TenantAuthUpdate 被拒", impErr != nil && strings.Contains(impErr.Error(), "代管"), impErr)
}

// T4 两层天花板正向 & 回收闭环（核心）
func TestTenantAuthCeilingEndToEnd(t *testing.T) {
	taRequireVerifyDB(t)
	platform := taPlatformCtx(t)
	service.AdminMember().LoadSuperAdmin(platform)
	taCleanup(platform)
	t.Cleanup(func() { taCleanup(context.Background()) })
	casbin.InitEnforcer(platform)

	groupsRes, err := service.SysTenant().TenantAuthModuleGroups(platform)
	if err != nil {
		t.Fatalf("TenantAuthModuleGroups 失败: %v", err)
	}
	var approval, cms *sysin.TenantAuthModuleGroup
	for _, group := range groupsRes.List {
		if group.Name == "approval" {
			approval = group
		}
		if group.Name == "cms" {
			cms = group
		}
		if group.Scope == consts.ModuleScopePlatform {
			t.Fatalf("模块分组不应包含平台模块: %s", group.Name)
		}
	}
	taCheck(t, "T4.01 ModuleGroups 返回审批中心与政务CMS 模块", approval != nil && cms != nil && len(approval.MenuIds) > 0 && len(cms.MenuIds) > 0,
		fmt.Sprintf("groups=%d approval=%d cms=%d", len(groupsRes.List), len(approvalIds(approval)), len(approvalIds(cms))))
	if approval == nil || cms == nil {
		t.Fatal("缺少业务模块分组夹具")
	}
	taCheck(t, "T4.02 ModuleGroups 返回基础系统能力 BaseMenuIds", len(groupsRes.BaseMenuIds) > 0, fmt.Sprintf("base=%d", len(groupsRes.BaseMenuIds)))
	if len(groupsRes.BaseMenuIds) == 0 {
		t.Fatal("缺少基础菜单夹具")
	}

	suffix := gtime.Now().Format("His") + fmt.Sprint(gtime.Now().Nanosecond()%1000)
	code := taFixturePrefix + suffix
	uname := taUserPrefix + suffix
	wantMenus := taUniqueIds(groupsRes.BaseMenuIds, approval.MenuIds)
	openRes := taOpenFixtureTenant(t, platform, code, uname, &sysin.TenantOpenInp{
		MenuIds:     wantMenus,
		MemberLimit: 5,
	})
	tenantId := openRes.TenantId

	// 开通已写入 hg_sys_tenant_menu 与根角色
	taCheck(t, "T4.03 开通租户同步写入 hg_sys_tenant_menu",
		taSameIdSet(taTenantMenuIds(platform, tenantId), wantMenus),
		fmt.Sprintf("got=%d want=%d", len(taTenantMenuIds(platform, tenantId)), len(wantMenus)))
	taCheck(t, "T4.04 开通租户根角色菜单与功能区一致",
		taSameIdSet(taRoleMenuIds(platform, openRes.RoleId), wantMenus),
		fmt.Sprintf("roleMenus=%d", len(taRoleMenuIds(platform, openRes.RoleId))))

	// TenantAuthGet 正向断言
	authGet, err := service.SysTenant().TenantAuthGet(platform, &sysin.TenantAuthGetInp{TenantId: tenantId})
	hasApproval, hasCMS := false, false
	for _, name := range authGet.EnabledModules {
		if name == "approval" {
			hasApproval = true
		}
		if name == "cms" {
			hasCMS = true
		}
	}
	taCheck(t, "T4.05 TenantAuthGet 返回准确菜单数/成员上限/命中模块",
		err == nil && taSameIdSet(authGet.MenuIds, wantMenus) && authGet.MemberLimit == 5 && authGet.MemberCount == 1 && hasApproval && !hasCMS,
		fmt.Sprintf("err=%v menus=%d limit=%d count=%d modules=%v", err, len(authGet.MenuIds), authGet.MemberLimit, authGet.MemberCount, authGet.EnabledModules))

	// TenantList / TenantView 聚合 ModuleNames / MenuCount
	list, _, listErr := service.SysTenant().List(platform, &sysin.TenantListInp{
		PageReq: form.PageReq{Page: 1, PerPage: 10},
		Code:    code,
	})
	listHit := false
	if listErr == nil && len(list) == 1 {
		row := list[0]
		listHit = row.MemberLimit == 5 && row.ModuleCount == 1 && row.MenuCount == len(wantMenus) &&
			len(row.ModuleNames) == 1 && row.ModuleNames[0] == "审批中心"
	}
	taCheck(t, "T4.06 TenantList 聚合 ModuleNames/MenuCount 准确", listHit,
		fmt.Sprintf("err=%v rows=%d", listErr, len(list)))
	viewRow, viewErr := service.SysTenant().View(platform, &sysin.TenantViewInp{Id: tenantId})
	taCheck(t, "T4.07 TenantView 聚合 ModuleNames/MenuCount 准确",
		viewErr == nil && viewRow != nil && viewRow.MemberLimit == 5 && viewRow.ModuleCount == 1 && viewRow.MenuCount == len(wantMenus) &&
			len(viewRow.ModuleNames) == 1 && viewRow.ModuleNames[0] == "审批中心",
		fmt.Sprintf("err=%v view=%+v", viewErr, viewRow))

	// 平台可授权菜单树按目标租户天花板裁剪
	platTree, err := service.AdminMenu().GrantableMenuTree(platform, &adminin.GrantableMenusInp{Scope: "tenant", TargetTenantId: tenantId})
	if err != nil {
		t.Fatalf("平台 GrantableMenuTree 失败: %v", err)
	}
	platNames := taWalkMenuNames(platTree.List)
	taCheck(t, "T4.08 平台可授权树仅含审批中心、看不到 CMS",
		platNames["addon_approval"] && platNames["approval_task"] && !platNames["addon_cms"] && !platNames["cms_menu"],
		fmt.Sprintf("approval=%v cms=%v nodes=%d", platNames["addon_approval"], platNames["addon_cms"], len(platNames)))

	// 租户管理员可授权菜单树同样受天花板约束（且忽略客户端伪造 targetTenantId）
	ownerCtx := taMemberCtx(t, openRes.MemberId)
	tenantTree, err := service.AdminMenu().GrantableMenuTree(ownerCtx, &adminin.GrantableMenusInp{Scope: "tenant", TargetTenantId: 8})
	if err != nil {
		t.Fatalf("租户管理员 GrantableMenuTree 失败: %v", err)
	}
	tenantNames := taWalkMenuNames(tenantTree.List)
	taCheck(t, "T4.09 租户管理员可授权树仅含审批中心、看不到 CMS",
		tenantNames["addon_approval"] && !tenantNames["addon_cms"] && !tenantNames["cms_menu"],
		fmt.Sprintf("approval=%v cms=%v nodes=%d", tenantNames["addon_approval"], tenantNames["addon_cms"], len(tenantNames)))

	// 双写入口越权拒绝（平台端与租户端）
	cmsMenuId := cms.MenuIds[0]
	platGrantErr := service.SysTenant().TenantRoleUpdatePermissions(platform, &sysin.TenantRoleUpdatePermissionsInp{
		TenantId: tenantId, RoleId: openRes.RoleId, MenuIds: []int64{cmsMenuId},
	})
	taCheck(t, "T4.10 平台端租户角色越权授予 CMS 被拒",
		platGrantErr != nil && strings.Contains(platGrantErr.Error(), "功能授权"), platGrantErr)
	tenantGrantErr := service.AdminRole().UpdatePermissions(ownerCtx, &adminin.UpdatePermissionsInp{
		RoleId: openRes.RoleId, MenuIds: []int64{cmsMenuId},
	})
	taCheck(t, "T4.11 租户端管理者越权授予 CMS 被拒",
		tenantGrantErr != nil && strings.Contains(tenantGrantErr.Error(), "功能授权"), tenantGrantErr)

	// 创建该租户下的第 2 个子角色并授予审批菜单，验证回收时多角色级联裁剪
	subRoleKey := taFixturePrefix + "sub_" + suffix
	subRoleErr := service.SysTenant().TenantRoleEdit(platform, &sysin.TenantRoleEditInp{
		TenantId: tenantId,
		Pid:      openRes.RoleId,
		Name:     "AUTH1子角色",
		Key:      subRoleKey,
		Status:   consts.StatusEnabled,
		Sort:     20,
	})
	if subRoleErr != nil {
		t.Fatalf("创建租户子角色失败: %v", subRoleErr)
	}
	subRoleVal, _ := g.DB().Model("hg_admin_role").Ctx(platform).Fields("id").
		Where("tenant_id", tenantId).Where("key", subRoleKey).Value()
	subRoleId := subRoleVal.Int64()
	if subRoleId <= 0 {
		t.Fatalf("子角色未落库")
	}
	if err = service.SysTenant().TenantRoleUpdatePermissions(platform, &sysin.TenantRoleUpdatePermissionsInp{
		TenantId: tenantId,
		RoleId:   subRoleId,
		MenuIds:  approval.MenuIds,
	}); err != nil {
		t.Fatalf("为子角色授予审批菜单失败: %v", err)
	}

	// Casbin 回收前：审批接口权限生效
	taCheck(t, "T4.12 回收前审批接口 Casbin 放行",
		service.AdminRole().Verify(ownerCtx, "/approval/task/inbox", "POST"),
		"approval/task/inbox")

	// 平台回收审批中心（仅保留基础菜单）
	updRes, err := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
		TenantId:     tenantId,
		MenuIds:      groupsRes.BaseMenuIds,
		SyncRootRole: true,
	})
	taCheck(t, "T4.13 回收审批中心成功且多角色裁剪计数准确",
		err == nil && updRes != nil && updRes.MenuCount == len(convert.UniqueSlice(groupsRes.BaseMenuIds)) &&
			updRes.PrunedMenuCount > 0 && updRes.PrunedRoleCount == 2,
		fmt.Sprintf("err=%v res=%+v", err, updRes))

	// 该租户全部角色 role_menu 中不再包含审批菜单
	var roleIds []int64
	roleVals, _ := g.DB().Model("hg_admin_role").Ctx(platform).Fields("id").Where("tenant_id", tenantId).Array()
	roleIds = g.NewVar(roleVals).Int64s()
	leftApprovalCnt := 0
	if len(roleIds) > 0 && len(approval.MenuIds) > 0 {
		leftApprovalCnt, _ = g.DB().Model("hg_admin_role_menu").Ctx(platform).
			WhereIn("role_id", roleIds).WhereIn("menu_id", approval.MenuIds).Count()
	}
	taCheck(t, "T4.14 级联裁剪该租户全部角色的审批菜单授权", leftApprovalCnt == 0, fmt.Sprintf("left=%d roles=%d", leftApprovalCnt, len(roleIds)))

	// tenant_menu 与根角色同步为仅基础菜单
	taCheck(t, "T4.15 hg_sys_tenant_menu 已替换为仅基础菜单",
		taSameIdSet(taTenantMenuIds(platform, tenantId), groupsRes.BaseMenuIds),
		fmt.Sprintf("menus=%d base=%d", len(taTenantMenuIds(platform, tenantId)), len(groupsRes.BaseMenuIds)))
	taCheck(t, "T4.16 根角色菜单已同步为仅基础菜单",
		taSameIdSet(taRoleMenuIds(platform, openRes.RoleId), groupsRes.BaseMenuIds),
		fmt.Sprintf("roleMenus=%d base=%d", len(taRoleMenuIds(platform, openRes.RoleId)), len(groupsRes.BaseMenuIds)))

	// Casbin 与动态菜单/接口权限立即不再包含审批中心（递归扫描完整菜单树）
	taCheck(t, "T4.17 回收后审批接口 Casbin 立即拒绝",
		!service.AdminRole().Verify(ownerCtx, "/approval/task/inbox", "POST"),
		"approval/task/inbox")
	ownCtx := taMemberCtx(t, openRes.MemberId)
	dynMenus, dynErr := service.AdminMenu().GetMenuList(ownCtx, openRes.MemberId)
	dynNames := map[string]bool{}
	var walkDyn func(nodes []*adminin.MenuRoute)
	walkDyn = func(nodes []*adminin.MenuRoute) {
		for _, item := range nodes {
			if item == nil {
				continue
			}
			dynNames[item.Name] = true
			walkDyn(item.Children)
		}
	}
	if dynErr == nil && dynMenus != nil {
		walkDyn(dynMenus.List)
	}
	taCheck(t, "T4.18 回收后租户动态菜单（含子树）不再包含审批中心",
		dynErr == nil && !dynNames["addon_approval"] && !dynNames["approval_task"],
		fmt.Sprintf("err=%v hasApproval=%v hasTask=%v", dynErr, dynNames["addon_approval"], dynNames["approval_task"]))
	perms, permErr := service.AdminMenu().LoginPermissions(ownCtx, openRes.MemberId)
	hasApprovalPerm := false
	for _, p := range perms {
		if strings.Contains(p, "/approval/") {
			hasApprovalPerm = true
			break
		}
	}
	taCheck(t, "T4.19 回收后租户接口权限不再包含审批权限", permErr == nil && !hasApprovalPerm,
		fmt.Sprintf("err=%v perms=%d hasApproval=%v", permErr, len(perms), hasApprovalPerm))

	// T4.20 SyncRootRole 差量语义：根角色主动去掉一项基础菜单后，再次新增模块不得把已取消菜单复活
	removedBaseId := groupsRes.BaseMenuIds[0]
	_, _ = g.DB().Model("hg_admin_role_menu").Ctx(platform).
		Where("role_id", openRes.RoleId).Where("menu_id", removedBaseId).Delete()
	// SyncRootRole=false 新增 CMS 时根角色不追加
	noSyncRes, noSyncErr := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
		TenantId:     tenantId,
		MenuIds:      taUniqueIds(groupsRes.BaseMenuIds, cms.MenuIds),
		SyncRootRole: false,
	})
	rootAfterNoSync := taRoleMenuIds(platform, openRes.RoleId)
	rootHas := func(ids []int64, target int64) bool {
		for _, v := range ids {
			if v == target {
				return true
			}
		}
		return false
	}
	taCheck(t, "T4.20 SyncRootRole=false 不向根角色追加新增模块",
		noSyncErr == nil && noSyncRes != nil && noSyncRes.AddedToRootCount == 0 &&
			!rootHas(rootAfterNoSync, cms.MenuIds[0]) && !rootHas(rootAfterNoSync, removedBaseId),
		fmt.Sprintf("err=%v res=%+v", noSyncErr, noSyncRes))

	// SyncRootRole=true 新增审批中心时仅追加新增的审批菜单，不复活根角色已取消的 removedBaseId
	diffSyncRes, diffSyncErr := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
		TenantId:     tenantId,
		MenuIds:      taUniqueIds(groupsRes.BaseMenuIds, cms.MenuIds, approval.MenuIds),
		SyncRootRole: true,
	})
	rootAfterDiffSync := taRoleMenuIds(platform, openRes.RoleId)
	taCheck(t, "T4.21 SyncRootRole=true 仅追加本次新增天花板菜单、不复活根角色已取消项",
		diffSyncErr == nil && diffSyncRes != nil && diffSyncRes.AddedToRootCount == len(approval.MenuIds) &&
			rootHas(rootAfterDiffSync, approval.MenuIds[0]) && !rootHas(rootAfterDiffSync, removedBaseId),
		fmt.Sprintf("err=%v res=%+v wantAdded=%d", diffSyncErr, diffSyncRes, len(approval.MenuIds)))

	// T4.22 空天花板（auth_initialized=1 且 0 行）严格拦截任何基础菜单授予并返回空可授权树
	emptyRes, emptyErr := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
		TenantId:     tenantId,
		MenuIds:      []int64{},
		SyncRootRole: false,
	})
	taCheck(t, "T4.22 清空租户功能授权天花板成功", emptyErr == nil && emptyRes != nil && emptyRes.MenuCount == 0,
		fmt.Sprintf("err=%v res=%+v", emptyErr, emptyRes))
	emptyPlatGrantErr := service.SysTenant().TenantRoleUpdatePermissions(platform, &sysin.TenantRoleUpdatePermissionsInp{
		TenantId: tenantId, RoleId: openRes.RoleId, MenuIds: []int64{groupsRes.BaseMenuIds[0]},
	})
	emptyTenantGrantErr := service.AdminRole().UpdatePermissions(ownerCtx, &adminin.UpdatePermissionsInp{
		RoleId: openRes.RoleId, MenuIds: []int64{groupsRes.BaseMenuIds[0]},
	})
	emptyPlatTree, _ := service.AdminMenu().GrantableMenuTree(platform, &adminin.GrantableMenusInp{Scope: "tenant", TargetTenantId: tenantId})
	emptyTenantTree, _ := service.AdminMenu().GrantableMenuTree(ownerCtx, &adminin.GrantableMenusInp{Scope: "tenant"})
	taCheck(t, "T4.23 空天花板拦截普通基础菜单授权且可授权树为空",
		emptyPlatGrantErr != nil && strings.Contains(emptyPlatGrantErr.Error(), "功能授权") &&
			emptyTenantGrantErr != nil && strings.Contains(emptyTenantGrantErr.Error(), "功能授权") &&
			emptyPlatTree != nil && len(emptyPlatTree.List) == 0 &&
			emptyTenantTree != nil && len(emptyTenantTree.List) == 0,
		fmt.Sprintf("platErr=%v tenantErr=%v platTree=%d tenantTree=%d",
			emptyPlatGrantErr, emptyTenantGrantErr, len(emptyPlatTree.List), len(emptyTenantTree.List)))
}

func approvalIds(group *sysin.TenantAuthModuleGroup) []int64 {
	if group == nil {
		return nil
	}
	return group.MenuIds
}

// T5 开通租户复制授权 + 成员上限硬校验
func TestTenantAuthCopyAndMemberLimit(t *testing.T) {
	taRequireVerifyDB(t)
	platform := taPlatformCtx(t)
	service.AdminMember().LoadSuperAdmin(platform)
	taCleanup(platform)
	t.Cleanup(func() { taCleanup(context.Background()) })

	groupsRes, err := service.SysTenant().TenantAuthModuleGroups(platform)
	if err != nil {
		t.Fatalf("TenantAuthModuleGroups 失败: %v", err)
	}
	var approval *sysin.TenantAuthModuleGroup
	for _, group := range groupsRes.List {
		if group.Name == "approval" {
			approval = group
			break
		}
	}
	if approval == nil || len(approval.MenuIds) == 0 || len(groupsRes.BaseMenuIds) == 0 {
		t.Fatalf("缺少 approval/base 菜单夹具")
	}

	suffix := gtime.Now().Format("His") + fmt.Sprint(gtime.Now().Nanosecond()%1000)
	srcCode := taFixturePrefix + "src_" + suffix
	srcUser := taUserPrefix + "src_" + suffix
	srcMenus := taUniqueIds(groupsRes.BaseMenuIds[:1], approval.MenuIds)
	srcRes := taOpenFixtureTenant(t, platform, srcCode, srcUser, &sysin.TenantOpenInp{MenuIds: srcMenus})

	dstCode := taFixturePrefix + "dst_" + suffix
	dstUser := taUserPrefix + "dst_" + suffix
	dstRes := taOpenFixtureTenant(t, platform, dstCode, dstUser, &sysin.TenantOpenInp{
		CopyFromTenantId: srcRes.TenantId,
		MemberLimit:      2,
	})

	taCheck(t, "T5.01 CopyFromTenantId 开通后 hg_sys_tenant_menu 与源租户一致",
		taSameIdSet(taTenantMenuIds(platform, dstRes.TenantId), taTenantMenuIds(platform, srcRes.TenantId)) &&
			len(taTenantMenuIds(platform, dstRes.TenantId)) > 0,
		fmt.Sprintf("dst=%d src=%d", len(taTenantMenuIds(platform, dstRes.TenantId)), len(taTenantMenuIds(platform, srcRes.TenantId))))
	taCheck(t, "T5.02 CopyFromTenantId 开通后根角色菜单与源租户一致",
		taSameIdSet(taRoleMenuIds(platform, dstRes.RoleId), taRoleMenuIds(platform, srcRes.RoleId)),
		fmt.Sprintf("dst=%d src=%d", len(taRoleMenuIds(platform, dstRes.RoleId)), len(taRoleMenuIds(platform, srcRes.RoleId))))

	// TenantEdit 支持修改 MemberLimit，并通过 TenantAuthUpdate 以指针写回
	editErr := service.SysTenant().Edit(platform, &sysin.TenantEditInp{
		SysTenant: entity.SysTenant{
			Id: dstRes.TenantId, Name: "AUTH1测试租户" + dstCode, Code: dstCode,
			Status: consts.TenantStatusEnabled, MemberLimit: 3, PackageId: 0,
		},
	})
	limitAfterEdit := 0
	if v, _ := g.DB().Model("hg_sys_tenant").Ctx(platform).Fields("member_limit").WherePri(dstRes.TenantId).Value(); true {
		limitAfterEdit = v.Int()
	}
	taCheck(t, "T5.03 TenantEdit 支持修改 MemberLimit", editErr == nil && limitAfterEdit == 3, fmt.Sprintf("err=%v limit=%d", editErr, limitAfterEdit))

	limitTwo := 2
	updRes, updErr := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
		TenantId:     dstRes.TenantId,
		MenuIds:      taTenantMenuIds(platform, dstRes.TenantId),
		MemberLimit:  &limitTwo,
		SyncRootRole: false,
	})
	limitAfterUpdate := 0
	if v, _ := g.DB().Model("hg_sys_tenant").Ctx(platform).Fields("member_limit").WherePri(dstRes.TenantId).Value(); true {
		limitAfterUpdate = v.Int()
	}
	taCheck(t, "T5.04 TenantAuthUpdate 指针更新 MemberLimit", updErr == nil && updRes != nil && limitAfterUpdate == 2,
		fmt.Sprintf("err=%v limit=%d res=%+v", updErr, limitAfterUpdate, updRes))

	// 第 2 个成员允许（上限 2；经租户端新增，建立上下级关系以便后续租户端编辑）
	member2 := taUserPrefix + "m2_" + suffix
	ownerCtx := taMemberCtx(t, dstRes.MemberId)
	add2Err := service.AdminMember().Edit(ownerCtx, &adminin.MemberEditInp{
		Username: member2, Password: "123456", RealName: "AUTH1成员2",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.05 上限内新增第 2 个成员成功", add2Err == nil, add2Err)
	member2Val, _ := g.DB().Model("hg_admin_member").Ctx(platform).Fields("id").Where("username", member2).Value()
	member2Id := member2Val.Int64()
	if member2Id <= 0 {
		t.Fatalf("第 2 个成员未落库")
	}

	// 第 3 个成员平台端被拦截
	member3 := taUserPrefix + "m3_" + suffix
	platAddErr := service.SysTenant().TenantMemberEdit(platform, &sysin.TenantMemberEditInp{
		TenantId: dstRes.TenantId, Username: member3, Password: "123456", RealName: "AUTH1成员3",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.06 平台端新增第 3 个成员被成员上限拦截",
		platAddErr != nil && strings.Contains(platAddErr.Error(), "成员数已达上限"), platAddErr)

	// 第 3 个成员租户端被拦截
	tenantAddErr := service.AdminMember().Edit(ownerCtx, &adminin.MemberEditInp{
		Username: member3, Password: "123456", RealName: "AUTH1成员3",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.07 租户端新增第 3 个成员被成员上限拦截",
		tenantAddErr != nil && strings.Contains(tenantAddErr.Error(), "成员数已达上限"), tenantAddErr)

	// 编辑既有成员不受上限影响（平台端 + 租户端）
	platEditErr := service.SysTenant().TenantMemberEdit(platform, &sysin.TenantMemberEditInp{
		TenantId: dstRes.TenantId, Id: member2Id, Username: member2, RealName: "AUTH1成员2(改)",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.08 上限满时平台端编辑既有成员不受影响", platEditErr == nil, platEditErr)
	tenantEditErr := service.AdminMember().Edit(ownerCtx, &adminin.MemberEditInp{
		Id: member2Id, Username: member2, RealName: "AUTH1成员2(租户改)",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.09 上限满时租户端编辑既有成员不受影响", tenantEditErr == nil, tenantEditErr)

	// 软删 member2 后新增 member3 再次占满上限(2/2)，此时 Restore member2 必须被成员上限拦截
	delErr := service.AdminMember().Delete(ownerCtx, &adminin.MemberDeleteInp{Id: member2Id})
	taCheck(t, "T5.10 软删成员2释放配额成功", delErr == nil, delErr)
	add3Err := service.AdminMember().Edit(ownerCtx, &adminin.MemberEditInp{
		Username: member3, Password: "123456", RealName: "AUTH1成员3",
		DeptId: dstRes.DeptId, RoleId: dstRes.RoleId, Status: consts.StatusEnabled,
	})
	taCheck(t, "T5.11 释放配额后新增成员3成功(2/2)", add3Err == nil, add3Err)
	// 将租户根角色设为本租户全量数据权限（RoleDataAll），使租户管理员可见软删成员并触发 Restore 上限拦截
	_, _ = g.DB().Model("hg_admin_role").Ctx(platform).WherePri(dstRes.RoleId).Data(g.Map{"data_scope": consts.RoleDataAll}).Update()
	restoreErr := service.AdminMember().Restore(ownerCtx, &adminin.MemberRestoreInp{Id: member2Id})
	taCheck(t, "T5.12 上限已满时 Restore 软删成员被成员上限拦截",
		restoreErr != nil && strings.Contains(restoreErr.Error(), "成员数已达上限"), restoreErr)
}

// T6 拒绝平台专属菜单
func TestTenantAuthRejectsPlatformMenus(t *testing.T) {
	taRequireVerifyDB(t)
	platform := taPlatformCtx(t)
	service.AdminMember().LoadSuperAdmin(platform)
	taCleanup(platform)
	t.Cleanup(func() { taCleanup(context.Background()) })

	suffix := gtime.Now().Format("His") + fmt.Sprint(gtime.Now().Nanosecond()%1000)
	code := taFixturePrefix + suffix
	uname := taUserPrefix + suffix
	res := taOpenFixtureTenant(t, platform, code, uname, &sysin.TenantOpenInp{})

	blockedIds := []int64{
		taMenuIdByName(t, platform, "system_tenant"),
		taMenuIdByName(t, platform, "/package"),
		taMenuIdByName(t, platform, "/tenant/auth"),
	}
	for _, id := range blockedIds {
		_, err := service.SysTenant().TenantAuthUpdate(platform, &sysin.TenantAuthUpdateInp{
			TenantId: res.TenantId, MenuIds: []int64{id}, SyncRootRole: false,
		})
		ok := err != nil && strings.Contains(err.Error(), "平台专属")
		var menuName string
		if v, _ := g.DB().Model("hg_admin_menu").Ctx(platform).Fields("name").WherePri(id).Value(); true {
			menuName = v.String()
		}
		taCheck(t, "T6.01 拒绝平台专属菜单 "+menuName, ok, err)
	}
	// 被拒后租户授权仍保持为空（未误写）
	taCheck(t, "T6.02 越权保存被拒后租户授权未被污染", len(taTenantMenuIds(platform, res.TenantId)) == 0,
		fmt.Sprintf("menus=%d", len(taTenantMenuIds(platform, res.TenantId))))
}

// T7 非 super 平台运维员读写租户功能授权不得被 PlatformOpsOption 注入 tenant_id=0 致空
func TestTenantAuthNonSuperPlatformOperator(t *testing.T) {
	taRequireVerifyDB(t)
	platform := taPlatformCtx(t)
	service.AdminMember().LoadSuperAdmin(platform)
	taCleanup(platform)
	t.Cleanup(func() { taCleanup(context.Background()) })

	groupsRes, err := service.SysTenant().TenantAuthModuleGroups(platform)
	if err != nil || len(groupsRes.BaseMenuIds) == 0 {
		t.Fatalf("读取模块目录失败: err=%v", err)
	}
	suffix := gtime.Now().Format("His") + fmt.Sprint(gtime.Now().Nanosecond()%1000)
	tRes := taOpenFixtureTenant(t, platform, taFixturePrefix+"op_"+suffix, taUserPrefix+"top_"+suffix, &sysin.TenantOpenInp{
		MenuIds:     groupsRes.BaseMenuIds,
		MemberLimit: 5,
	})

	// 构造一个非 super 平台运维角色与平台运维成员（tenant_id=0, company 部门）
	platDeptVal, err := g.DB().Model("hg_admin_dept").Ctx(platform).Fields("id").
		Where("tenant_id", 0).Where("type", consts.DeptTypeCompany).OrderAsc("id").Value()
	if err != nil || platDeptVal.IsEmpty() {
		t.Fatalf("未找到平台 company 根部门: err=%v", err)
	}
	opRoleId, err := g.DB().Model("hg_admin_role").Ctx(platform).Data(g.Map{
		"tenant_id":  0,
		"pid":        1,
		"level":      2,
		"tree":       "tr_1 ",
		"name":       "AUTH1平台运维",
		"key":        taFixturePrefix + "platop_" + suffix,
		"data_scope": consts.RoleDataAll,
		"status":     consts.StatusEnabled,
		"sort":       99,
		"created_at": gtime.Now(),
		"updated_at": gtime.Now(),
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("创建平台运维测试角色失败: %v", err)
	}
	shortSuffix := suffix
	if len(shortSuffix) > 8 {
		shortSuffix = shortSuffix[:8]
	}
	opMemberName := taUserPrefix + "op_" + shortSuffix
	if err = service.AdminMember().Edit(platform, &adminin.MemberEditInp{
		Username: opMemberName,
		Password: "123456",
		RealName: "AUTH1平台运维员",
		DeptId:   platDeptVal.Int64(),
		RoleId:   opRoleId,
		Status:   consts.StatusEnabled,
	}); err != nil {
		t.Fatalf("创建平台运维测试成员失败: %v", err)
	}
	opMemberVal, err := g.DB().Model("hg_admin_member").Ctx(platform).Fields("id").Where("username", opMemberName).Value()
	if err != nil || opMemberVal.Int64() <= 0 {
		t.Fatalf("读取平台运维测试成员ID失败: err=%v id=%v", err, opMemberVal)
	}
	opMemberId := opMemberVal.Int64()

	opCtx := taMemberCtx(t, opMemberId)
	got, getErr := service.SysTenant().TenantAuthGet(opCtx, &sysin.TenantAuthGetInp{TenantId: tRes.TenantId})
	taCheck(t, "T7.01 非 super 平台运维员读取租户功能授权返回准确非空天花板",
		getErr == nil && got != nil && taSameIdSet(got.MenuIds, groupsRes.BaseMenuIds) && got.MemberLimit == 5,
		fmt.Sprintf("err=%v menus=%d want=%d limit=%d", getErr, len(got.MenuIds), len(groupsRes.BaseMenuIds), got.MemberLimit))

	newLimit := 8
	upd, updErr := service.SysTenant().TenantAuthUpdate(opCtx, &sysin.TenantAuthUpdateInp{
		TenantId:     tRes.TenantId,
		MenuIds:      got.MenuIds,
		MemberLimit:  &newLimit,
		SyncRootRole: false,
	})
	taCheck(t, "T7.02 非 super 平台运维员更新成员上限不误清租户功能授权",
		updErr == nil && upd != nil && upd.MenuCount == len(groupsRes.BaseMenuIds) && upd.PrunedMenuCount == 0 &&
			taSameIdSet(taTenantMenuIds(platform, tRes.TenantId), groupsRes.BaseMenuIds),
		fmt.Sprintf("err=%v upd=%+v", updErr, upd))
}
