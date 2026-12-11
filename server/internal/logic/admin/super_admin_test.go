// 超管平台条件测试（P0-05 验收，对应测试矩阵 MT-05）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestSuperAdminPlatformCondition -v
//
// 覆盖：
//   - 平台 super 正常识别（种子 admin=1）；
//   - 他租户若存在同名 super 角色，其成员不被识别为超管（角色侧平台条件）；
//   - 平台成员若被调到租户部门，即使角色仍是 super 也不被识别（成员侧 company 条件）；
//   - 平台成员被停用后不再识别（激活关系校验）；
//   - 重新加载后缓存不被他租户污染。
//
// 夹具使用 985 租户 + p11sup_ 前缀，与既有 admin 包用例错开。

package admin

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/service"
)

const (
	supPrefix       = "p11sup_"
	supTenant       = int64(985)
	supRole         = int64(9851) // 他租户的假 super 角色
	supMember       = int64(9852) // 他租户假 super 成员
	supDept         = int64(9850) // 他租户部门
	supPlatformRole = int64(9854) // 平台 super 角色夹具（复用真实 super 语义？不：用真实 super 角色 id）
	supDept2        = int64(9855) // 平台 company 部门夹具
)

func realSuperRoleId(ctx context.Context) int64 {
	v, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Fields("id").
		Where("key", consts.SuperRoleKey).Where("tenant_id", 0).Value()
	return v.Int64()
}

func supCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func supCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("id", []int64{supMember}).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).WhereIn("id", []int64{supDept}).Delete()
	_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).WhereIn("id", []int64{supRole}).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{supTenant}).Delete()
}

func TestSuperAdminPlatformCondition(t *testing.T) {
	ctx := supCtx()
	c := &trChecker{t: t}

	// 种子必须就绪：平台 admin=1 为 super
	if n, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", 1).Count(); n != 1 {
		t.Fatal("标准种子数据未就绪，跳过超管平台条件基线")
	}
	if n, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Where("key", consts.SuperRoleKey).Where("tenant_id", 0).Count(); n < 1 {
		t.Fatal("平台 super 角色未配置，跳过")
	}

	supCleanup(ctx)
	t.Cleanup(func() { supCleanup(ctx) })

	// 夹具：他租户 + 同名 super 角色 + 归属于该租户的成员（模拟绕过 Edit 的存量异常数据）
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": supTenant, "name": "P11超管条件租户", "code": "p11sup_tenant", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		t.Fatalf("创建租户夹具失败: %+v", err)
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": supDept, "pid": 100, "type": consts.DeptTypeTenant, "name": "P11租户部门",
		"level": 2, "tree": "tr_100", "tenant_id": supTenant, "status": 1,
	}).Save(); err != nil {
		t.Fatalf("创建部门夹具失败: %+v", err)
	}
	if _, err := g.DB().Model("hg_admin_role").Ctx(ctx).Data(g.Map{
		"id": supRole, "name": "P11他租户super", "key": consts.SuperRoleKey,
		"tenant_id": supTenant, "level": 1, "tree": "tr_" + fmt.Sprint(supRole), "status": 1,
		"data_scope": 1, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Save(); err != nil {
		t.Fatalf("创建角色夹具失败: %+v", err)
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": supMember, "username": supPrefix + "fake_super", "real_name": "他租户super",
		"dept_id": supDept, "role_id": supRole, "tenant_id": supTenant,
		"pid": 1, "level": 2, "tree": "tr_1", "salt": "x", "password_hash": "x", "status": 1,
		"created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Save(); err != nil {
		t.Fatalf("创建成员夹具失败: %+v", err)
	}

	// ---------------- 重新加载超管缓存 ----------------
	service.AdminMember().LoadSuperAdmin(ctx)

	c.check("S01 平台 admin(1) 被识别为超管", service.AdminMember().VerifySuperId(ctx, 1), "")

	// 他租户 super 角色成员不得被识别（角色侧 tenant_id=0 条件 + 成员侧 tenant_id=0 条件）
	if service.AdminMember().VerifySuperId(ctx, supMember) {
		t.Errorf("S02 他租户 super 成员被误识别为超管!!")
	}
	c.check("S02 他租户 super 成员不被识别为超管", !service.AdminMember().VerifySuperId(ctx, supMember), "")

	// 缓存内也不应包含他租户成员
	service.AdminMember().LoadSuperAdmin(ctx)
	// 通过公开接口再次确认（避免直接读私有字段）
	c.check("S03 重新加载后他租户成员仍非超管",
		!service.AdminMember().VerifySuperId(ctx, supMember), "")

	// ---------------- 平台成员被调到租户部门后不再识别 ----------------
	// 使用专用夹具成员（平台 company + super 角色），避免改动共享种子 admin(1)/部门100，
	// 以防与其他包的并行用例互相干扰。夹具 dept 9850 临时改为 tenant 类型。
	fixtureMember := int64(9853)
	// 平台 company 部门夹具（供该成员归属）
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": supDept2, "pid": 0, "type": consts.DeptTypeCompany, "name": "P11平台超管夹具部门",
		"level": 1, "tree": "tr_" + fmt.Sprint(supDept2), "tenant_id": 0, "status": 1,
	}).Save(); err != nil {
		t.Fatalf("创建平台部门夹具失败: %+v", err)
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": fixtureMember, "username": supPrefix + "plat_super", "real_name": "平台超管夹具",
		"dept_id": supDept2, "role_id": realSuperRoleId(ctx), "tenant_id": 0,
		"pid": 0, "level": 1, "tree": "tr_1", "salt": "x", "password_hash": "x", "status": 1,
		"created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Save(); err != nil {
		t.Fatalf("创建平台超管夹具失败: %+v", err)
	}
	service.AdminMember().LoadSuperAdmin(ctx)
	c.check("S04a 平台超管夹具初始被识别", service.AdminMember().VerifySuperId(ctx, fixtureMember), "")

	origType, _ := g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", supDept2).Value("type")
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", supDept2).Data(g.Map{"type": consts.DeptTypeTenant}).Update()
	notSuper := !service.AdminMember().VerifySuperId(ctx, fixtureMember)
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", supDept2).Data(g.Map{"type": origType.String()}).Update()
	c.check("S04 平台部门类型被改后不再识别为超管", notSuper, "fixture dept.type 临时改为 tenant")

	// ---------------- 平台成员停用后不再识别 ----------------
	origStatus, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", fixtureMember).Value("status")
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", fixtureMember).Data(g.Map{"status": consts.StatusDisable}).Update()
	notSuper2 := !service.AdminMember().VerifySuperId(ctx, fixtureMember)
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", fixtureMember).Data(g.Map{"status": origStatus.Int()}).Update()
	c.check("S05 平台成员停用后不再识别为超管", notSuper2, "fixture member.status 临时改为停用")

	// ---------------- 恢复后仍正常 ----------------
	service.AdminMember().LoadSuperAdmin(ctx)
	c.check("S06 恢复后平台超管夹具仍为超管", service.AdminMember().VerifySuperId(ctx, fixtureMember), "")
	c.check("S07 种子 admin(1) 始终为超管（未被夹具影响）", service.AdminMember().VerifySuperId(ctx, 1), "")

	t.Logf("==== 超管平台条件：PASS=%d FAIL=%d ====", c.pass, c.fail)
}
