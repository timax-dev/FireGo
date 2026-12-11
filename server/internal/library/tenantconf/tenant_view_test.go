// 平台超管代管租户测试（G-07 验收，对应 DoD-3「可防越权」与 DoD-4「可运营」）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestViewTenant -v
//
// 核心命题：
//  1. 代管只收敛「读视图」，真实身份不变 —— 故鉴权与写入归属口径不受影响；
//  2. 非平台/非超管/无效租户携带切换请求一律拒绝（fail-closed），不静默忽略；
//  3. 未代管的平台身份仍跨租户（正向对照，证明不是把平台一律降权）。
//
// 夹具使用 960 段 + p7view_ 前缀，与既有 900/910/920/930/940/950 段错开；用完即删。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/dao"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	p7TenantOK       = int64(960) // 有效租户
	p7TenantDisabled = int64(961) // 停用租户
	p7TenantExpired  = int64(962) // 已到期租户
	p7Missing        = int64(963) // 不存在
)

func p7Cleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", "p7view_%").Delete()
	_, _ = g.DB().Model("hg_sys_config").Ctx(ctx).WhereIn("tenant_id", []int64{p7TenantOK}).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		WhereIn("id", []int64{p7TenantOK, p7TenantDisabled, p7TenantExpired}).Delete()
	tenantconf.Invalidate(ctx, p7TenantOK)
}

func p7Seed(t *testing.T, ctx context.Context) {
	t.Helper()
	p7Cleanup(ctx)

	tenants := g.List{
		g.Map{"id": p7TenantOK, "name": "p7view_ok", "code": "p7view_ok", "status": 1},
		g.Map{"id": p7TenantDisabled, "name": "p7view_off", "code": "p7view_off", "status": 2},
		g.Map{"id": p7TenantExpired, "name": "p7view_exp", "code": "p7view_exp", "status": 1,
			"expire_at": gtime.Now().AddDate(0, 0, -1)},
	}
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(tenants).Insert(); err != nil {
		t.Fatalf("建夹具租户失败: %+v", err)
	}
	// 目标租户内放一名成员，用于验证读视图确实收敛到该租户
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"username": "p7view_u1", "salt": "p7salt", "pid": 0,
		"tenant_id": p7TenantOK, "dept_id": 100, "role_id": 200, "status": 1,
	}).Insert(); err != nil {
		t.Fatalf("建夹具成员失败: %+v", err)
	}
}

// p7MemberCount 走统一隔离入口统计成员数，用于验证读视图范围
func p7MemberCount(ctx context.Context, where ...any) int {
	m := handler.Model(dao.AdminMember.Ctx(ctx))
	if len(where) > 0 {
		m = m.Where(where[0], where[1:]...)
	}
	n, err := m.Count()
	if err != nil {
		return -1
	}
	return n
}

// p7MemberCountOps 走平台运维跨租户入口统计成员数（P0-03）
func p7MemberCountOps(ctx context.Context) int {
	n, err := handler.Model(dao.AdminMember.Ctx(ctx), handler.PlatformOpsOption()).Count()
	if err != nil {
		return -1
	}
	return n
}

func TestViewTenant(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过代管租户基线")
	}
	service.AdminMember().LoadSuperAdmin(ctx)
	casbin.InitEnforcer(ctx)
	p7Seed(t, ctx)
	t.Cleanup(func() { p7Cleanup(context.Background()) })

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)        // 平台超管
	platformOrdinary := tcMustBind(t, "test(3)", 3) // 平台非超管
	tenant := tcMustBind(t, "ameng(8)", tcTenantA)  // 租户身份
	noIdentity := tcCtx()

	// ---------------- 正向：平台超管代管有效租户 ----------------
	errApply := service.AdminSite().ApplyViewTenant(platform, p7TenantOK)
	c.check("V01 平台超管代管有效租户成功", errApply == nil, fmt.Sprintf("err=%v", errApply))
	c.check("V02 ViewTenantId 已设置", contexts.GetViewTenantId(platform) == p7TenantOK,
		fmt.Sprintf("got=%d", contexts.GetViewTenantId(platform)))
	c.check("V03 真实 TenantId 仍为平台0（身份未被改写）", contexts.GetTenantId(platform) == 0,
		fmt.Sprintf("got=%d", contexts.GetTenantId(platform)))
	c.check("V04 DeptType 仍为 company", contexts.IsCompanyDept(platform), contexts.GetDeptType(platform))
	c.check("V05 IsImpersonating 为真", contexts.IsImpersonating(platform), "")
	c.check("V06 有效租户ID为目标租户", contexts.GetEffectiveTenantId(platform) == p7TenantOK,
		fmt.Sprintf("got=%d", contexts.GetEffectiveTenantId(platform)))

	// ---------------- 核心：读视图收敛 ----------------
	nAll := p7MemberCount(platform)
	nTarget := p7MemberCount(platform, "tenant_id", p7TenantOK)
	nOther := p7MemberCount(platform, "tenant_id", tcTenantA)
	nPlatform := p7MemberCount(platform, "tenant_id", 0)
	c.check("V07 代管态仅见目标租户成员", nAll == 1 && nTarget == 1,
		fmt.Sprintf("all=%d target=%d", nAll, nTarget))
	c.check("V08 代管态看不到其他租户成员", nOther == 0, fmt.Sprintf("n=%d", nOther))
	c.check("V09 代管态看不到平台成员", nPlatform == 0, fmt.Sprintf("n=%d", nPlatform))

	// 切换到种子租户8：应只见其4名成员
	if err := service.AdminSite().ApplyViewTenant(platform, tcTenantA); err != nil {
		t.Fatalf("代管租户8失败: %+v", err)
	}
	c.check("V10 代管租户8仅见其4名成员", p7MemberCount(platform) == 4,
		fmt.Sprintf("n=%d", p7MemberCount(platform)))

	// ---------------- 鉴权与写入归属不受代管影响 ----------------
	c.check("V11 代管态 casbin subject 仍用真实平台租户",
		casbin.Subject(contexts.GetTenantId(platform), contexts.GetRoleKey(platform)) == "0:super",
		casbin.Subject(contexts.GetTenantId(platform), contexts.GetRoleKey(platform)))

	_, _, errTenantList := service.SysTenant().List(platform, &sysin.TenantListInp{})
	c.check("V12 代管态租户管理仍可用(assertPlatform 认真实身份)", errTenantList == nil,
		fmt.Sprintf("err=%v", errTenantList))

	// 写入行为（P0-04）：代管态为只读模式，任何业务写入一律拒绝，
	// 且数据不被改动。代管代写必须走独立的显式授权接口。
	_, errUpd := handler.Model(dao.AdminMember.Ctx(platform)).
		Where("username", "p7view_u1").Data(g.Map{"real_name": "p7view_cross"}).Update()
	crossApplied := tcCount(ctx, "hg_admin_member", gdbMap("username", "p7view_u1", "real_name", "p7view_cross"))
	c.check("V13 代管态写入被拒绝(P0-04)", errUpd != nil && crossApplied == 0,
		fmt.Sprintf("err=%v applied=%d", errUpd, crossApplied))

	// 即使代管目标就是该行所属租户，写入同样被拒绝（只读代管无例外）
	_ = service.AdminSite().ApplyViewTenant(platform, p7TenantOK)
	_, errOwn := handler.Model(dao.AdminMember.Ctx(platform)).
		Where("username", "p7view_u1").Data(g.Map{"real_name": "p7view_renamed"}).Update()
	ownApplied := tcCount(ctx, "hg_admin_member", gdbMap("username", "p7view_u1", "real_name", "p7view_renamed"))
	c.check("V14 代管本租户写入也被拒绝(P0-04)", errOwn != nil && ownApplied == 0,
		fmt.Sprintf("err=%v applied=%d", errOwn, ownApplied))

	// ---------------- 租户级配置随代管视图解析 ----------------
	if _, err := tenantconf.EnsureTenantOverride(ctx, p7TenantOK, []string{"basicName"}); err != nil {
		t.Fatalf("建租户配置覆盖失败: %+v", err)
	}
	tenantconf.Invalidate(ctx, p7TenantOK)
	rows, errRows := tenantconf.EffectiveRows(platform, "basic")
	hit := false
	for _, r := range rows {
		if r.TenantId == p7TenantOK {
			hit = true
		}
	}
	c.check("V15 代管态配置按目标租户解析", errRows == nil && hit,
		fmt.Sprintf("err=%v hitTenant960=%v", errRows, hit))

	// ---------------- 退出代管：恢复平台默认范围 ----------------
	contexts.SetViewTenant(platform, 0)
	c.check("V16 退出代管后 IsImpersonating 为假", !contexts.IsImpersonating(platform), "")
	// P0-03：平台默认只读 tenant_id=0，不再隐式跨租户；跨租户需显式运维选项。
	c.check("V17 退出代管后恢复平台默认范围（仅 tenant_id=0）",
		p7MemberCount(platform) == tcCount(ctx, "hg_admin_member", "tenant_id", 0),
		fmt.Sprintf("default=%d platform=%d", tcCount(ctx, "hg_admin_member", "tenant_id", 0), p7MemberCount(platform)))
	// 运维视图（平台超管显式跨租户）仍可看到全部
	c.check("V17b 平台超管显式跨租户可见全部成员", p7MemberCountOps(platform) >= 7,
		fmt.Sprintf("n=%d", p7MemberCountOps(platform)))
	c.check("V18 未代管平台有效租户ID为0", contexts.GetEffectiveTenantId(platform) == 0,
		fmt.Sprintf("got=%d", contexts.GetEffectiveTenantId(platform)))

	// ---------------- 反向：越权与无效目标一律拒绝 ----------------
	errTenant := service.AdminSite().ApplyViewTenant(tenant, p7TenantOK)
	c.check("V19 租户身份携带切换被拒", errTenant != nil, fmt.Sprintf("err=%v", errTenant))
	c.check("V20 租户身份被拒后未进入代管", !contexts.IsImpersonating(tenant), "")

	errOrdinary := service.AdminSite().ApplyViewTenant(platformOrdinary, p7TenantOK)
	c.check("V21 平台非超管切换被拒", errOrdinary != nil, fmt.Sprintf("err=%v", errOrdinary))
	c.check("V22 非超管被拒后未进入代管", !contexts.IsImpersonating(platformOrdinary), "")

	errNoId := service.AdminSite().ApplyViewTenant(noIdentity, p7TenantOK)
	c.check("V23 无身份切换被拒(fail-closed)", errNoId != nil, fmt.Sprintf("err=%v", errNoId))

	errMissing := service.AdminSite().ApplyViewTenant(platform, p7Missing)
	c.check("V24 不存在租户被拒", errMissing != nil, fmt.Sprintf("err=%v", errMissing))

	errDisabled := service.AdminSite().ApplyViewTenant(platform, p7TenantDisabled)
	c.check("V25 停用租户被拒", errDisabled != nil, fmt.Sprintf("err=%v", errDisabled))

	errExpired := service.AdminSite().ApplyViewTenant(platform, p7TenantExpired)
	c.check("V26 到期租户被拒", errExpired != nil, fmt.Sprintf("err=%v", errExpired))

	errZero := service.AdminSite().ApplyViewTenant(platform, 0)
	c.check("V27 目标租户0被拒", errZero != nil, fmt.Sprintf("err=%v", errZero))

	c.check("V28 全部拒绝后平台仍未进入代管", !contexts.IsImpersonating(platform), "")

	// 无身份上下文不得被设置代管（防止系统任务被污染）
	c.check("V29 无身份 SetViewTenant 拒绝", !contexts.SetViewTenant(noIdentity, p7TenantOK), "")

	// ---------------- 自我数据解析不受代管视图影响 ----------------
	// 运行态 smoke S05 曾暴露真实缺陷：代管租户8 时 /member/info 报「用户不存在」，
	// 因为平台超管自身 tenant_id=0 被读视图过滤掉，前端重载即丢身份并退出代管态。
	// 修复口径：登录者自身数据一律以真实身份解析（contexts.WithRealIdentity）。
	// 此处验证修复机制本身；完整 LoginMemberInfo 依赖 HTTP 请求上下文（取 openid），
	// 其端到端行为由运行态 smoke S05 覆盖。
	_ = service.AdminSite().ApplyViewTenant(platform, tcTenantA)
	cntView, errView := handler.Model(dao.AdminMember.Ctx(platform)).Where("id", 1).Count()
	c.check("V30 代管读视图下平台超管自身查不到(缺陷前提)", errView == nil && cntView == 0,
		fmt.Sprintf("err=%v count=%d", errView, cntView))

	realCtx := contexts.WithRealIdentity(platform)
	cntReal, errReal := handler.Model(dao.AdminMember.Ctx(realCtx)).Where("id", 1).Count()
	c.check("V31 WithRealIdentity 后自身可查且归属仍为平台0",
		errReal == nil && cntReal == 1 &&
			tcCount(realCtx, "hg_admin_member", gdbMap("id", 1, "tenant_id", 0)) == 1,
		fmt.Sprintf("err=%v count=%d", errReal, cntReal))

	// WithRealIdentity 只解除「派生上下文」的视图，绝不能污染原上下文的业务隔离
	c.check("V32 WithRealIdentity 不污染原上下文业务隔离",
		contexts.IsImpersonating(platform) && p7MemberCount(platform) == 4 &&
			!contexts.IsImpersonating(realCtx) && contexts.GetUserId(realCtx) == 1,
		fmt.Sprintf("originImp=%v originCount=%d derivedImp=%v",
			contexts.IsImpersonating(platform), p7MemberCount(platform), contexts.IsImpersonating(realCtx)))

	// 未代管/无身份上下文应原样返回，避免无谓的副本与语义漂移
	c.check("V33 未代管与无身份上下文 WithRealIdentity 不产生代管态",
		!contexts.IsImpersonating(contexts.WithRealIdentity(tenant)) &&
			contexts.GetUser(contexts.WithRealIdentity(noIdentity)) == nil,
		"")

	if c.fail > 0 {
		t.Errorf("代管租户断言失败 %d 项（通过 %d 项）", c.fail, c.pass)
	}
}
