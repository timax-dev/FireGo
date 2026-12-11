// MemberInfo/MemberSummary 钩子串联租户守卫回归（P0-06 验收，对应 MT-06）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestMemberHookPreservesTenantGuard -v
//
// 目的：锁定「手工链式钩子不得丢失共享表守卫与租户审计」。
// 若业务方挂载 MemberInfo/MemberSummary 时覆盖了 TenantHooks，未登记共享表
// （hg_admin_role_menu）的读取会放行；测试要求它仍被拒绝。
package tenantconf_test

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
)

func TestMemberHookPreservesTenantGuard(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过")
	}
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)

	c := &tcChecker{t: t}

	// 含 tenant_id 的表：MemberInfo 应正常读取
	_, errMember := handler.Model(g.DB().Model("hg_admin_member").Ctx(aLeader).Safe()).
		Hook(hook.MemberInfo).Where("id", 8).All()
	c.check("MH01 MemberInfo 读取成员表成功", errMember == nil, errStringTest(errMember))

	// 未登记且无 tenant_id 的表：MemberInfo 仍应触发守卫拒绝
	_, errGuardInfo := handler.Model(g.DB().Model("hg_admin_role_menu").Ctx(aLeader).Safe()).
		Hook(hook.MemberInfo).Limit(1).All()
	c.check("MH02 MemberInfo 未覆盖共享表守卫", errGuardInfo != nil, errStringTest(errGuardInfo))

	// MemberSummary 同理
	_, errGuardSummary := handler.Model(g.DB().Model("hg_admin_role_menu").Ctx(aLeader).Safe()).
		Hook(hook.MemberSummary).Limit(1).All()
	c.check("MH03 MemberSummary 未覆盖共享表守卫", errGuardSummary != nil, errStringTest(errGuardSummary))

	t.Logf("MemberInfo/MemberSummary 租户守卫串联：PASS=%d FAIL=%d", c.pass, c.fail)
}

func errStringTest(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
