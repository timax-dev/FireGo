// UPG-UX1 平台运营租户用户/角色运维 API 回归（UX1-06）
//
// 锁定：
//
//	T1 租户身份调用 /tenant/role/* 与 /tenant/member/* 全部被拒（CodeSecurityReason）；
//	T2 跨租户防篡改：roleId/deptId/memberId/customDept 归属不匹配全部被拒；
//	T3 平台对租户角色提交平台专属菜单被拒并提示原因；
//	T4 端到端闭环：新增角色 → 授予合法租户菜单 → 新增用户绑定角色 → 重置密码 →
//	   账号与成员一致且不污染其他租户/平台数据（测试后自动清理夹具）。
//	T5 租户列表批量统计 memberCount / roleCount 正确。
package sys

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	ux16TenantA    = int64(8)
	ux16TenantB    = int64(9860)
	ux16DeptB      = int64(9861)
	ux16RoleB      = int64(9862)
	ux16MemberB    = int64(9863)
	ux16MemberAm   = int64(8)
	ux16MemberAdm  = int64(1)
	ux16FixtureTag = "ux16_tenant_b"
	ux16UserPrefix = "ux16_user_"
	ux16RolePrefix = "ux16_role_"
)

func ux16Ctx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定身份 %d 失败: %v", memberId, err)
	}
	return ctx
}

func ux16Cleanup(ctx context.Context) {
	// 清理 E2E 夹具（账号/成员/岗位/角色/角色菜单）与租户 B 夹具
	usernames, _ := handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields("username").WhereLike("username", ux16UserPrefix+"%").Array()
	userList := gconv.Strings(usernames)
	if len(userList) > 0 {
		memberIds, _ := handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
			Fields("id").WhereIn("username", userList).Array()
		for _, v := range memberIds {
			_, _ = g.DB().Model("hg_admin_member_post").Ctx(ctx).Where("member_id", v.Int64()).Delete()
		}
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("username", userList).Delete()
		_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereIn("username", userList).Delete()
	}
	roleIds, _ := handler.Model(g.DB().Model("hg_admin_role").Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields("id").Where("tenant_id", ux16TenantA).WhereLike("key", ux16RolePrefix+"%").Array()
	for _, v := range roleIds {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).Where("role_id", v.Int64()).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).Where("id", v.Int64()).Delete()
	}
	_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).Where("role_id", ux16RoleB).Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", ux16MemberB).Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", ux16RoleB).Delete()
	_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).Where("id", ux16RoleB).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", ux16DeptB).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", ux16TenantB).Delete()
}

func ux16SetupTenantB(t *testing.T, ctx context.Context) {
	t.Helper()
	ux16Cleanup(ctx)
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": ux16TenantB, "name": "UX16 租户B", "code": ux16FixtureTag, "status": consts.TenantStatusEnabled,
		"created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Save(); err != nil {
		t.Fatalf("创建租户B夹具失败: %v", err)
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": ux16DeptB, "pid": 100, "type": consts.DeptTypeTenant, "name": "UX16 租户B部门",
		"level": 2, "tree": "tr_100 ", "tenant_id": ux16TenantB, "status": 1,
	}).Save(); err != nil {
		t.Fatalf("创建租户B部门失败: %v", err)
	}
	if _, err := g.DB().Model("hg_admin_role").Ctx(ctx).Data(g.Map{
		"id": ux16RoleB, "name": "UX16 租户B角色", "key": "ux16_b_role",
		"tenant_id": ux16TenantB, "level": 1, "tree": "", "status": 1, "data_scope": 7,
	}).Save(); err != nil {
		t.Fatalf("创建租户B角色失败: %v", err)
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": ux16MemberB, "dept_id": ux16DeptB, "role_id": ux16RoleB, "username": "ux16_b_member",
		"real_name": "UX16租户B成员", "tenant_id": ux16TenantB, "status": 1,
		"pid": 0, "level": 1, "tree": "",
		"password_hash": "x", "salt": "y", "invite_code": "ux16b",
	}).Save(); err != nil {
		t.Fatalf("创建租户B成员失败: %v", err)
	}
}

func ux16AssertSecurityReject(t *testing.T, name string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s 必须被拒绝", name)
	}
	if gerror.Code(err).Code() != gcode.CodeSecurityReason.Code() {
		t.Fatalf("%s 应以 CodeSecurityReason 拒绝，实际 code=%d err=%v", name, gerror.Code(err).Code(), err)
	}
}

// T1 租户身份调用全部租户运维接口均被拒
func TestUx16TenantOpsRejectTenantIdentity(t *testing.T) {
	ctx := ux16Ctx(t, ux16MemberAm)
	in := int64(ux16TenantA)

	checks := []struct {
		name string
		fn   func() error
	}{
		{"TenantRoleList", func() error {
			_, e := service.SysTenant().TenantRoleList(ctx, &sysin.TenantRoleListInp{TenantId: in})
			return e
		}},
		{"TenantRoleEdit", func() error {
			return service.SysTenant().TenantRoleEdit(ctx, &sysin.TenantRoleEditInp{TenantId: in, Name: "x", Key: "x"})
		}},
		{"TenantRoleDelete", func() error {
			return service.SysTenant().TenantRoleDelete(ctx, &sysin.TenantRoleDeleteInp{TenantId: in, Id: 1})
		}},
		{"TenantRolePermissions", func() error {
			_, e := service.SysTenant().TenantRolePermissions(ctx, &sysin.TenantRolePermissionsInp{TenantId: in, RoleId: 1})
			return e
		}},
		{"TenantRoleUpdatePermissions", func() error {
			return service.SysTenant().TenantRoleUpdatePermissions(ctx, &sysin.TenantRoleUpdatePermissionsInp{TenantId: in, RoleId: 1})
		}},
		{"TenantRoleDataScopeEdit", func() error {
			return service.SysTenant().TenantRoleDataScopeEdit(ctx, &sysin.TenantRoleDataScopeEditInp{TenantId: in, Id: 1, DataScope: 1})
		}},
		{"TenantMemberList", func() error {
			_, _, e := service.SysTenant().TenantMemberList(ctx, &sysin.TenantMemberListInp{TenantId: in})
			return e
		}},
		{"TenantMemberOptions", func() error {
			_, e := service.SysTenant().TenantMemberOptions(ctx, &sysin.TenantMemberOptionsInp{TenantId: in})
			return e
		}},
		{"TenantMemberEdit", func() error {
			return service.SysTenant().TenantMemberEdit(ctx, &sysin.TenantMemberEditInp{TenantId: in})
		}},
		{"TenantMemberStatus", func() error {
			return service.SysTenant().TenantMemberStatus(ctx, &sysin.TenantMemberStatusInp{TenantId: in, Id: 1, Status: 1})
		}},
		{"TenantMemberResetPwd", func() error {
			return service.SysTenant().TenantMemberResetPwd(ctx, &sysin.TenantMemberResetPwdInp{TenantId: in, Id: 1, Password: "Passw0rd123"})
		}},
		{"TenantMemberDelete", func() error {
			return service.SysTenant().TenantMemberDelete(ctx, &sysin.TenantMemberDeleteInp{TenantId: in, Id: 1})
		}},
	}
	for _, c := range checks {
		ux16AssertSecurityReject(t, c.name, c.fn())
	}
	t.Logf("[PASS] T1 租户身份调用 %d 个租户运维接口全部以 CodeSecurityReason 拒绝", len(checks))
}

// T2+T3 跨租户防篡改与平台专属菜单拒绝
func TestUx16TenantOpsCrossTenantTamperAndPlatformMenu(t *testing.T) {
	ctxAdm := ux16Ctx(t, ux16MemberAdm)
	service.AdminMember().LoadSuperAdmin(ctxAdm)
	ux16SetupTenantB(t, ctxAdm)
	t.Cleanup(func() { ux16Cleanup(context.Background()) })

	// 目标租户 A=8 下提交租户 B 的 roleId /deptId /memberId /customDept
	var tenantARoleId, tenantADeptId int64
	v, _ := g.DB().Model("hg_admin_role").Ctx(ctxAdm).Fields("id").Where("tenant_id", ux16TenantA).OrderAsc("id").Value()
	tenantARoleId = v.Int64()
	v, _ = g.DB().Model("hg_admin_dept").Ctx(ctxAdm).Fields("id").Where("tenant_id", ux16TenantA).OrderAsc("id").Value()
	tenantADeptId = v.Int64()
	if tenantARoleId <= 0 || tenantADeptId <= 0 {
		t.Fatalf("种子租户 A 角色/部门缺失 role=%d dept=%d", tenantARoleId, tenantADeptId)
	}

	if err := service.SysTenant().TenantRoleDelete(ctxAdm, &sysin.TenantRoleDeleteInp{TenantId: ux16TenantA, Id: ux16RoleB}); err == nil {
		t.Fatal("跨租户删除角色必须被拒绝")
	}
	if _, err := service.SysTenant().TenantRolePermissions(ctxAdm, &sysin.TenantRolePermissionsInp{TenantId: ux16TenantA, RoleId: ux16RoleB}); err == nil {
		t.Fatal("跨租户读取角色权限必须被拒绝")
	}
	if err := service.SysTenant().TenantRoleUpdatePermissions(ctxAdm, &sysin.TenantRoleUpdatePermissionsInp{TenantId: ux16TenantA, RoleId: ux16RoleB}); err == nil {
		t.Fatal("跨租户更新角色权限必须被拒绝")
	}
	if err := service.SysTenant().TenantRoleEdit(ctxAdm, &sysin.TenantRoleEditInp{
		TenantId: ux16TenantA, Id: ux16RoleB, Name: "篡改", Key: "hack",
	}); err == nil {
		t.Fatal("跨租户编辑角色必须被拒绝")
	}
	if err := service.SysTenant().TenantRoleDataScopeEdit(ctxAdm, &sysin.TenantRoleDataScopeEditInp{
		TenantId: ux16TenantA, Id: tenantARoleId, DataScope: consts.RoleDataDeptCustom, CustomDept: []int64{ux16DeptB},
	}); err == nil {
		t.Fatal("自定义部门归属他租户必须被拒绝")
	}
	if err := service.SysTenant().TenantMemberEdit(ctxAdm, &sysin.TenantMemberEditInp{
		TenantId: ux16TenantA, Username: ux16UserPrefix + "tamper", Password: "Passw0rd123",
		DeptId: ux16DeptB, RoleId: tenantARoleId,
	}); err == nil {
		t.Fatal("新增成员挂他租户部门必须被拒绝")
	}
	if err := service.SysTenant().TenantMemberEdit(ctxAdm, &sysin.TenantMemberEditInp{
		TenantId: ux16TenantA, Username: ux16UserPrefix + "tamper", Password: "Passw0rd123",
		DeptId: tenantADeptId, RoleId: ux16RoleB,
	}); err == nil {
		t.Fatal("新增成员绑定他租户角色必须被拒绝")
	}
	if err := service.SysTenant().TenantMemberStatus(ctxAdm, &sysin.TenantMemberStatusInp{
		TenantId: ux16TenantA, Id: ux16MemberB, Status: consts.StatusDisable,
	}); err == nil {
		t.Fatal("跨租户修改成员状态必须被拒绝")
	}
	if err := service.SysTenant().TenantMemberResetPwd(ctxAdm, &sysin.TenantMemberResetPwdInp{
		TenantId: ux16TenantA, Id: ux16MemberB, Password: "Passw0rd123",
	}); err == nil {
		t.Fatal("跨租户重置成员密码必须被拒绝")
	}
	if err := service.SysTenant().TenantMemberDelete(ctxAdm, &sysin.TenantMemberDeleteInp{
		TenantId: ux16TenantA, Id: ux16MemberB,
	}); err == nil {
		t.Fatal("跨租户删除成员必须被拒绝")
	}
	t.Logf("[PASS] T2 跨租户 roleId/deptId/memberId/customDept 篡改全部被拒绝")

	// T3 平台对租户角色提交平台专属菜单
	menuId := func(name string) int64 {
		val, _ := g.DB().Model("hg_admin_menu").Ctx(ctxAdm).Fields("id").Where("name", name).Value()
		return val.Int64()
	}
	for _, item := range []struct {
		label string
		id    int64
	}{
		{"system_tenant", menuId("system_tenant")},
		{"permission_menu", menuId("permission_menu")},
		{"/package", menuId("/package")},
	} {
		if item.id <= 0 {
			t.Fatalf("菜单夹具缺失: %s", item.label)
		}
		err := service.SysTenant().TenantRoleUpdatePermissions(ctxAdm, &sysin.TenantRoleUpdatePermissionsInp{
			TenantId: ux16TenantA, RoleId: tenantARoleId, MenuIds: []int64{item.id},
		})
		if err == nil {
			t.Fatalf("向租户角色授予平台专属菜单 %s 必须被拒绝", item.label)
		}
		if !strings.Contains(err.Error(), "平台专属") && !strings.Contains(err.Error(), item.label) {
			t.Fatalf("拒绝原因应提示平台专属/菜单名，实际: %v", err)
		}
	}
	// /cron/ 权限按钮
	cronMenuId, _ := g.DB().Model("hg_admin_menu").Ctx(ctxAdm).Fields("id").
		WhereLike("permissions", "/cron/%").Value()
	if err := service.SysTenant().TenantRoleUpdatePermissions(ctxAdm, &sysin.TenantRoleUpdatePermissionsInp{
		TenantId: ux16TenantA, RoleId: tenantARoleId, MenuIds: []int64{cronMenuId.Int64()},
	}); err == nil {
		t.Fatal("向租户角色授予 /cron/ 权限必须被拒绝")
	}
	t.Logf("[PASS] T3 平台向租户角色提交 system_tenant/permission_menu//package//cron/ 均被拒绝")
}

// T4+T5 端到端闭环 + 列表统计
func TestUx16TenantOpsEndToEnd(t *testing.T) {
	ctxAdm := ux16Ctx(t, ux16MemberAdm)
	service.AdminMember().LoadSuperAdmin(ctxAdm)
	ux16Cleanup(ctxAdm)
	t.Cleanup(func() { ux16Cleanup(context.Background()) })

	// 选择种子租户 A 的部门
	deptVal, _ := g.DB().Model("hg_admin_dept").Ctx(ctxAdm).Fields("id").
		Where("tenant_id", ux16TenantA).OrderAsc("id").Value()
	deptId := deptVal.Int64()
	if deptId <= 0 {
		t.Fatal("租户 A 根部门缺失")
	}
	// 合法租户业务菜单
	var menuIds []int64
	for _, name := range []string{"Dashboard", "dashboard_console", "system_config"} {
		v, _ := g.DB().Model("hg_admin_menu").Ctx(ctxAdm).Fields("id").Where("name", name).Value()
		if v.Int64() > 0 {
			menuIds = append(menuIds, v.Int64())
		}
	}
	if len(menuIds) < 2 {
		t.Fatalf("合法租户业务菜单夹具不足: %v", menuIds)
	}

	roleKey := ux16RolePrefix + gtime.Now().Format("His")
	roleName := "UX16测试角色" + gtime.Now().Format("His")
	if err := service.SysTenant().TenantRoleEdit(ctxAdm, &sysin.TenantRoleEditInp{
		TenantId: ux16TenantA, Name: roleName, Key: roleKey, DataScope: consts.RoleDataSelfAndAllSub, Status: consts.StatusEnabled,
	}); err != nil {
		t.Fatalf("新增租户角色失败: %v", err)
	}
	roleVal, _ := g.DB().Model("hg_admin_role").Ctx(ctxAdm).Fields("id").
		Where("tenant_id", ux16TenantA).Where("key", roleKey).Value()
	roleId := roleVal.Int64()
	if roleId <= 0 {
		t.Fatal("新增角色未落库")
	}
	if err := service.SysTenant().TenantRoleUpdatePermissions(ctxAdm, &sysin.TenantRoleUpdatePermissionsInp{
		TenantId: ux16TenantA, RoleId: roleId, MenuIds: menuIds,
	}); err != nil {
		t.Fatalf("授予合法租户业务菜单失败: %v", err)
	}
	permRes, err := service.SysTenant().TenantRolePermissions(ctxAdm, &sysin.TenantRolePermissionsInp{TenantId: ux16TenantA, RoleId: roleId})
	if err != nil || len(permRes.MenuIds) != len(menuIds) {
		t.Fatalf("读取角色权限不匹配: err=%v got=%v want=%v", err, permRes, menuIds)
	}

	username := ux16UserPrefix + gtime.Now().Format("His")
	if err := service.SysTenant().TenantMemberEdit(ctxAdm, &sysin.TenantMemberEditInp{
		TenantId: ux16TenantA, Username: username, Password: "Passw0rd123", RealName: "UX16成员",
		DeptId: deptId, RoleId: roleId, Status: consts.StatusEnabled, Avatar: "",
		Mobile: "", Email: "", PostIds: []int64{},
	}); err != nil {
		t.Fatalf("新增租户成员失败: %v", err)
	}
	memberVal, _ := g.DB().Model("hg_admin_member").Ctx(ctxAdm).Fields("id").
		Where("username", username).Value()
	memberId := memberVal.Int64()
	if memberId <= 0 {
		t.Fatal("新增成员未落库")
	}
	// 校验成员归属与账号双写一致（兼容 C 架构）
	var memberRow struct {
		Id        int64
		TenantId  int64
		AccountId int64
		DeptId    int64
		RoleId    int64
		Avatar    string
	}
	if err := handler.Model(g.DB().Model("hg_admin_member").Ctx(ctxAdm), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields("id", "tenant_id", "account_id", "dept_id", "role_id", "avatar").
		WherePri(memberId).Scan(&memberRow); err != nil {
		t.Fatalf("读取新成员失败: %v", err)
	}
	if memberRow.TenantId != ux16TenantA || memberRow.DeptId != deptId || memberRow.RoleId != roleId || memberRow.AccountId <= 0 {
		t.Fatalf("新成员归属/账号关联不正确: %+v", memberRow)
	}
	var accountBefore struct {
		Id          int64
		Username    string
		AuthVersion int64
	}
	if err := handler.Model(g.DB().Model("hg_admin_account").Ctx(ctxAdm), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields("id", "username", "auth_version").WherePri(memberRow.AccountId).Scan(&accountBefore); err != nil {
		t.Fatalf("读取全局账号失败: %v", err)
	}
	if accountBefore.Username != username {
		t.Fatalf("全局账号用户名不一致: %q != %q", accountBefore.Username, username)
	}

	// 重置密码 → auth_version 递增
	if err := service.SysTenant().TenantMemberResetPwd(ctxAdm, &sysin.TenantMemberResetPwdInp{
		TenantId: ux16TenantA, Id: memberId, Password: "Passw0rd123",
	}); err != nil {
		t.Fatalf("重置密码失败: %v", err)
	}
	var authAfter int64
	v, _ := g.DB().Model("hg_admin_account").Ctx(ctxAdm).Fields("auth_version").WherePri(memberRow.AccountId).Value()
	authAfter = v.Int64()
	if authAfter != accountBefore.AuthVersion+1 {
		t.Fatalf("重置密码后账号 auth_version 未递增: before=%d after=%d", accountBefore.AuthVersion, authAfter)
	}

	// 成员列表脱敏 + 关键词筛选 + 角色/部门名补齐
	list, total, err := service.SysTenant().TenantMemberList(ctxAdm, &sysin.TenantMemberListInp{
		TenantId: ux16TenantA, Keyword: username,
	})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("成员列表按关键词查询失败: total=%d len=%d err=%v", total, len(list), err)
	}
	if list[0].Id != memberId || list[0].RoleId != roleId || list[0].RoleName != roleName || list[0].DeptName == "" {
		t.Fatalf("成员列表字段补齐不正确: %+v", list[0])
	}
	encoded := gjson.MustEncodeString(list)
	if strings.Contains(encoded, "passwordHash") || strings.Contains(encoded, "salt") {
		t.Fatalf("成员列表不应泄露 passwordHash/salt: %s", encoded)
	}

	// 成员选项：部门树/角色树/岗位列表
	opts, err := service.SysTenant().TenantMemberOptions(ctxAdm, &sysin.TenantMemberOptionsInp{TenantId: ux16TenantA})
	if err != nil || opts == nil || len(opts.DeptTree) == 0 || len(opts.RoleTree) == 0 || len(opts.PostList) == 0 {
		t.Fatalf("成员选项不完整: err=%v opts=%+v", err, opts)
	}

	// 状态切换同步账号
	if err := service.SysTenant().TenantMemberStatus(ctxAdm, &sysin.TenantMemberStatusInp{
		TenantId: ux16TenantA, Id: memberId, Status: consts.StatusDisable,
	}); err != nil {
		t.Fatalf("停用成员失败: %v", err)
	}
	if v, _ := g.DB().Model("hg_admin_account").Ctx(ctxAdm).Fields("status").WherePri(memberRow.AccountId).Value(); v.Int() != consts.StatusDisable {
		t.Fatalf("停用成员未同步账号状态: %v", v.Int())
	}

	// 清理成员后可删除角色
	if err := service.SysTenant().TenantMemberDelete(ctxAdm, &sysin.TenantMemberDeleteInp{
		TenantId: ux16TenantA, Id: memberId,
	}); err != nil {
		t.Fatalf("删除成员失败: %v", err)
	}
	if err := service.SysTenant().TenantRoleDelete(ctxAdm, &sysin.TenantRoleDeleteInp{
		TenantId: ux16TenantA, Id: roleId,
	}); err != nil {
		t.Fatalf("删除角色失败: %v", err)
	}

	// T5 租户列表批量统计 memberCount/roleCount
	listRes, _, err := service.SysTenant().List(ctxAdm, &sysin.TenantListInp{})
	if err != nil {
		t.Fatalf("租户列表查询失败: %v", err)
	}
	var dbMemberCount, dbRoleCount int64
	mv, _ := g.DB().Model("hg_admin_member").Ctx(ctxAdm).Fields("COUNT(*)").Where("tenant_id", ux16TenantA).WhereNull("deleted_at").Value()
	dbMemberCount = mv.Int64()
	rv, _ := g.DB().Model("hg_admin_role").Ctx(ctxAdm).Fields("COUNT(*)").Where("tenant_id", ux16TenantA).Value()
	dbRoleCount = rv.Int64()
	found := false
	for _, row := range listRes {
		if row.Id == ux16TenantA {
			found = true
			if row.MemberCount != dbMemberCount || row.RoleCount != dbRoleCount {
				t.Fatalf("租户列表统计不一致: member=%d/%d role=%d/%d", row.MemberCount, dbMemberCount, row.RoleCount, dbRoleCount)
			}
		}
	}
	if !found {
		t.Fatal("租户列表缺少种子租户 A")
	}
	t.Logf("[PASS] T4+T5 角色→授权→成员→改密→状态→删除闭环与列表统计通过（memberCount=%d roleCount=%d）", dbMemberCount, dbRoleCount)
}

var _ = fmt.Sprintf
