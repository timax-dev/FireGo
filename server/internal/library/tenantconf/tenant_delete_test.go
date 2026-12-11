// 租户删除生命周期测试（G-12 验收，决策 D3：软删除 + 停用）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantDelete -v
//
// 覆盖 logic/sys/tenant.go 的 Delete 与配套编码预检：
//   - 权限门槛：仅平台身份可删；租户身份一律拒
//   - 软删除语义：deleted_at 置位 + status 停用，两步同事务
//   - 孤儿数据（DoD 核心）：租户/成员/部门/角色行数一律不减，数据完整保留
//   - 可见性：列表、详情看不到已删租户；重复删除被拒
//   - 访问阻断：已删租户成员无法解析身份（等价登录失败）；平台不可代管已删租户
//   - 编码保留：已软删租户仍占有编码，Open/Edit 复用该编码被拒且提示可操作
//   - 批量：多个一起软删；含不存在 ID 时整体拒绝，不出现部分成功
//   - 入参守卫：非法 ID（0/负数）被拒
//   - 可恢复性：清 deleted_at + 恢复状态后成员身份可再次解析，证明无孤儿数据
//
// 夹具用 p6del_ 前缀，租户经 Open 编排真实创建（连带成员/部门/角色），
// ID 由序列生成，按前缀清理并硬删，不触碰种子数据，
// 也不与 900/910/920/930/940/950/960 系列冲突。

package tenantconf_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const tdelPrefix = "p6del_"

// tdelCleanup 按前缀硬删夹具（含子表）。软删行也要清掉，故一律 Unscoped。
func tdelCleanup(ctx context.Context) {
	tenantIds, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		Fields("id").Where("code like ?", tdelPrefix+"%").Array()
	tids := g.NewVar(tenantIds).Int64s()

	memberIds, _ := g.DB().Model("hg_admin_member").Ctx(ctx).
		Fields("id").Where("username like ?", tdelPrefix+"%").Array()
	mids := g.NewVar(memberIds).Int64s()
	if len(mids) > 0 {
		_, _ = g.DB().Model("hg_admin_member_post").Ctx(ctx).WhereIn("member_id", mids).Delete()
		_, _ = g.DB().Model("hg_admin_member_role").Ctx(ctx).WhereIn("member_id", mids).Delete()
		_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", tdelPrefix+"%").Delete()
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("id", mids).Delete()
	}

	roleIds, _ := g.DB().Model("hg_admin_role").Ctx(ctx).
		Fields("id").Where("key like ?", tdelPrefix+"%").Array()
	rids := g.NewVar(roleIds).Int64s()
	if len(tids) > 0 {
		more, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Fields("id").WhereIn("tenant_id", tids).Array()
		rids = append(rids, g.NewVar(more).Int64s()...)
		_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).WhereIn("tenant_id", tids).Delete()
		_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", tids).Delete()
	}
	if len(rids) > 0 {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", rids).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).WhereIn("id", rids).Delete()
	}
}

func tdelFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_admin_member", "username like ?", tdelPrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_role", "key like ?", tdelPrefix+"%") == 0 &&
		tdelRawTenantCount(ctx, "code like ?", tdelPrefix+"%") == 0
}

// tdelRawTenantCount 绕过软删过滤统计租户行，用于断言「数据保留」。
func tdelRawTenantCount(ctx context.Context, where ...any) int {
	m := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped()
	if len(where) > 0 {
		m = m.Where(where[0], where[1:]...)
	}
	n, err := m.Count()
	if err != nil {
		return -1
	}
	return n
}

// tdelTenantRow 读原始行（含软删），返回 status 与 deleted_at 是否为空。
func tdelTenantRow(ctx context.Context, id int64) (status int, deleted bool) {
	v, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		Fields("status, deleted_at").Where("id", id).One()
	if err != nil || v.IsEmpty() {
		return -1, false
	}
	return v["status"].Int(), !v["deleted_at"].IsNil() && v["deleted_at"].String() != ""
}

func tdelOpenInp(suffix string) *sysin.TenantOpenInp {
	return &sysin.TenantOpenInp{
		Name:     "G12删除测试租户" + suffix,
		Code:     tdelPrefix + suffix,
		RoleKey:  tdelPrefix + suffix,
		Username: tdelPrefix + suffix,
		Password: "123456",
		RealName: "G12负责人" + suffix,
	}
}

func tdelOpen(ctx context.Context, in *sysin.TenantOpenInp) (*sysin.TenantOpenModel, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	return service.SysTenant().Open(ctx, in)
}

func tdelDelete(ctx context.Context, id interface{}) error {
	in := &sysin.TenantDeleteInp{Id: id}
	if err := in.Filter(ctx); err != nil {
		return err
	}
	return service.SysTenant().Delete(ctx, in)
}

func TestTenantDelete(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过删除生命周期基线")
	}
	if !tdelFixtureFree(ctx) {
		t.Fatal("夹具 p6del_ 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() {
		bg := context.Background()
		tdelCleanup(bg)
		if casbin.Enforcer != nil {
			if err := casbin.Refresh(bg); err != nil {
				t.Errorf("清理删除夹具后重建 casbin 策略失败: %+v", err)
			}
		}
	})

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	service.AdminMember().LoadSuperAdmin(ctx)
	casbin.InitEnforcer(ctx)

	// ---------------- 建夹具：真实开通两个租户 ----------------
	openA, err := tdelOpen(platform, tdelOpenInp("a"))
	if err != nil {
		t.Fatalf("开通夹具租户 a 失败: %+v", err)
	}
	openB, err := tdelOpen(platform, tdelOpenInp("b"))
	if err != nil {
		t.Fatalf("开通夹具租户 b 失败: %+v", err)
	}
	tidA, tidB := openA.TenantId, openB.TenantId
	midA := openA.MemberId

	// 删除前的关联数据基线（孤儿数据断言的比对基准）
	memberBefore := tcCount(ctx, "hg_admin_member", "tenant_id", tidA)
	deptBefore := tcCount(ctx, "hg_admin_dept", "tenant_id", tidA)
	roleBefore := tcCount(ctx, "hg_admin_role", "tenant_id", tidA)
	c.check("D01 夹具就绪：租户a有成员/部门/角色",
		memberBefore > 0 && deptBefore > 0 && roleBefore > 0,
		g.NewVar(memberBefore).String()+"/"+g.NewVar(deptBefore).String()+"/"+g.NewVar(roleBefore).String())

	// ---------------- 权限门槛 ----------------
	err = tdelDelete(aLeader, tidA)
	c.check("D02 租户身份删除被拒", err != nil && strings.Contains(err.Error(), "平台"),
		fmt.Sprintf("err=%v", err))
	c.check("D03 被拒后租户a未被软删", tdelRawTenantCount(ctx, "id", tidA) == 1 && !tdelDeleted(ctx, tidA),
		"deleted_at 应为 NULL")

	// ---------------- 入参守卫 ----------------
	err = tdelDelete(platform, 0)
	c.check("D04 非法ID(0)被拒", err != nil, fmt.Sprintf("err=%v", err))
	err = tdelDelete(platform, -1)
	c.check("D05 非法ID(负数)被拒", err != nil, fmt.Sprintf("err=%v", err))

	// ---------------- 软删除 + 停用 ----------------
	err = tdelDelete(platform, tidA)
	c.check("D06 平台删除成功（租户下有成员也允许）", err == nil, fmt.Sprintf("err=%v", err))

	status, deleted := tdelTenantRow(ctx, tidA)
	c.check("D07 deleted_at 已置位（软删除）", deleted, "deleted_at 非空")
	c.check("D08 status 同步置为停用", status == consts.TenantStatusDisabled,
		"status="+g.NewVar(status).String())

	// ---------------- 孤儿数据（DoD 核心）----------------
	c.check("D09 租户行仍物理存在（未硬删）", tdelRawTenantCount(ctx, "id", tidA) == 1, "Unscoped 可见")
	c.check("D10 成员数据零丢失",
		tcCount(ctx, "hg_admin_member", "tenant_id", tidA) == memberBefore, "行数不变")
	c.check("D11 部门数据零丢失",
		tcCount(ctx, "hg_admin_dept", "tenant_id", tidA) == deptBefore, "行数不变")
	c.check("D12 角色数据零丢失",
		tcCount(ctx, "hg_admin_role", "tenant_id", tidA) == roleBefore, "行数不变")

	// ---------------- 可见性 ----------------
	list, _, err := service.SysTenant().List(platform, &sysin.TenantListInp{})
	c.check("D13 列表查询成功", err == nil, fmt.Sprintf("err=%v", err))
	found := false
	for _, v := range list {
		if v.Id == tidA {
			found = true
		}
	}
	c.check("D14 列表不含已删租户", !found, "软删过滤生效")

	_, err = service.SysTenant().View(platform, &sysin.TenantViewInp{Id: tidA})
	c.check("D15 详情查不到已删租户", err != nil, fmt.Sprintf("err=%v", err))

	err = tdelDelete(platform, tidA)
	c.check("D16 重复删除被拒", err != nil && strings.Contains(err.Error(), "已被删除"), fmt.Sprintf("err=%v", err))

	// ---------------- 访问阻断 ----------------
	ctxDeleted := tcCtx()
	errBind := service.AdminSite().BindUserContext(ctxDeleted, modelIdentity(midA))
	c.check("D17 已删租户成员无法解析身份（等价登录失败）", errBind != nil, fmt.Sprintf("err=%v", errBind))

	err = service.AdminSite().ApplyViewTenant(platform, tidA)
	c.check("D18 平台不可代管已删租户", err != nil, fmt.Sprintf("err=%v", err))

	// ---------------- 编码保留 ----------------
	_, err = tdelOpen(platform, tdelOpenInp("a"))
	c.check("D19 开通复用已删租户编码被拒", err != nil, fmt.Sprintf("err=%v", err))
	c.check("D20 拒绝提示可操作（说明编码被已删租户占用）",
		err != nil && strings.Contains(err.Error(), "已删除"), fmt.Sprintf("err=%v", err))

	editInp := &sysin.TenantEditInp{}
	editInp.Code = tdelPrefix + "a"
	editInp.Name = "改名尝试"
	err = service.SysTenant().Edit(platform, editInp)
	c.check("D21 新增复用已删租户编码被拒", err != nil, fmt.Sprintf("err=%v", err))

	// ---------------- 批量 ----------------
	err = tdelDelete(platform, []int64{tidB, 99999999})
	c.check("D22 批量含不存在ID时整体拒绝", err != nil, fmt.Sprintf("err=%v", err))
	c.check("D23 拒绝后租户b未被部分删除", !tdelDeleted(ctx, tidB), "无部分成功")

	err = tdelDelete(platform, []int64{tidB})
	c.check("D24 批量删除成功", err == nil, fmt.Sprintf("err=%v", err))
	stB, delB := tdelTenantRow(ctx, tidB)
	c.check("D25 批量删除同样软删+停用",
		delB && stB == consts.TenantStatusDisabled, "deleted_at 非空且 status=2")

	// ---------------- 不影响其他租户 ----------------
	c.check("D26 种子租户8未受影响",
		tdelRawTenantCount(ctx, "id", tcTenantA) == 1 && !tdelDeleted(ctx, tcTenantA), "未软删")
	ctxA := tcCtx()
	err = service.AdminSite().BindUserContext(ctxA, modelIdentity(8))
	c.check("D27 种子租户成员仍可解析身份", err == nil, fmt.Sprintf("err=%v", err))

	// ---------------- 可恢复性（证明软删而非破坏）----------------
	_, err = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", tidA).
		Data(g.Map{"deleted_at": nil, "status": consts.TenantStatusEnabled}).Update()
	c.check("D28 恢复操作可执行", err == nil, fmt.Sprintf("err=%v", err))
	ctxRestore := tcCtx()
	err = service.AdminSite().BindUserContext(ctxRestore, modelIdentity(midA))
	c.check("D29 恢复后成员身份可再次解析（关系完整、无孤儿）", err == nil, fmt.Sprintf("err=%v", err))
	c.check("D30 恢复后租户归属正确", err == nil && tcTenantOf(ctxRestore) == tidA,
		"tenant_id 回到 "+g.NewVar(tidA).String())

	t.Logf("G-12 删除生命周期断言：通过 %d，失败 %d", c.pass, c.fail)
}

// tdelDeleted 判断租户是否已软删。
func tdelDeleted(ctx context.Context, id int64) bool {
	_, deleted := tdelTenantRow(ctx, id)
	return deleted
}
