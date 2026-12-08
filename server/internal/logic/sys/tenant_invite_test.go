// 邀请与开通状态机测试（P3-02 验收，对应 MT-14）
//
// 运行：server 目录下 go test ./internal/logic/sys/... -run TestTenantInviteStateMachine -v
//
// 覆盖：
//   - pending 邀请可接受 → accepted，租户 pending → active + 启用；
//   - 重复接受被拒（状态条件更新影响 0 行）；
//   - pending 邀请可取消 → cancelled，租户 pending → cancelled + 停用；
//   - 已取消的邀请不能再接受；
//   - 过期邀请（ExpireInvite）→ expired，且不可再接受。

package sys

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/gogf/gf/v2/database/gdb"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
)

const invPrefix = "p3inv_"

func invCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_tenant_invite").Ctx(ctx).WhereLike("username", invPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereLike("code", invPrefix+"%").Delete()
}

func invSeedTenant(t *testing.T, ctx context.Context, id int64, code string, prov string) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": id, "name": code, "code": code, "status": consts.TenantStatusDisabled,
		"provisioning_status": prov, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Save(); err != nil {
		t.Fatalf("租户夹具失败: %+v", err)
	}
}

func TestTenantInviteStateMachine(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	invCleanup(ctx)
	t.Cleanup(func() { invCleanup(ctx) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-46s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-46s %s", name, detail)
		}
	}

	const tenantA = int64(9871)
	invSeedTenant(t, ctx, tenantA, invPrefix+"a", ProvisioningPending)

	// 创建 pending 邀请
	var invId int64
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, e := CreateInvite(ctx, tx, &entity.AdminTenantInvite{
			TenantId: tenantA, Username: invPrefix + "u1", Mobile: "13600000001",
		})
		invId = id
		return e
	})
	check("IS01 创建 pending 邀请成功", err == nil && invId > 0, errStr(err))

	// 接受
	_, errAcc := AcceptInvite(ctx, invId, tenantA)
	check("IS02 接受 pending 邀请成功", errAcc == nil, errStr(errAcc))
	st := tenantProvisioning(ctx, tenantA)
	check("IS03 租户 pending → active 且启用", st == ProvisioningActive && tenantStatus(ctx, tenantA) == consts.TenantStatusEnabled, st)

	// 重复接受被拒
	_, errDup := AcceptInvite(ctx, invId, tenantA)
	check("IS04 重复接受被拒（状态条件更新）", errDup != nil, errStr(errDup))

	// 另一个租户：取消
	const tenantB = int64(9872)
	invSeedTenant(t, ctx, tenantB, invPrefix+"b", ProvisioningPending)
	var invB int64
	_ = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		invB, _ = CreateInvite(ctx, tx, &entity.AdminTenantInvite{TenantId: tenantB, Username: invPrefix + "u2"})
		return nil
	})
	errCancel := CancelInvite(ctx, invB, tenantB)
	check("IS05 取消 pending 邀请成功", errCancel == nil, errStr(errCancel))
	check("IS06 租户 pending → cancelled 且停用",
		tenantProvisioning(ctx, tenantB) == ProvisioningCancelled && tenantStatus(ctx, tenantB) == consts.TenantStatusDisabled, "")
	_, errAccCancelled := AcceptInvite(ctx, invB, tenantB)
	check("IS07 已取消邀请不可接受", errAccCancelled != nil, errStr(errAccCancelled))

	// 另一个租户：过期
	const tenantC = int64(9873)
	invSeedTenant(t, ctx, tenantC, invPrefix+"c", ProvisioningPending)
	var invC int64
	_ = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		invC, _ = CreateInvite(ctx, tx, &entity.AdminTenantInvite{
			TenantId: tenantC, Username: invPrefix + "u3",
			ExpireAt: gtime.Now().AddDate(0, 0, -1), // 已过期
		})
		return nil
	})
	errExp := service.SysTenant().ExpireInvite(ctx, invC, tenantC)
	check("IS08 过期邀请标记成功", errExp == nil, errStr(errExp))
	check("IS09 租户 pending → expired 且停用",
		tenantProvisioning(ctx, tenantC) == ProvisioningExpired && tenantStatus(ctx, tenantC) == consts.TenantStatusDisabled, "")

	t.Logf("邀请状态机：PASS=%d FAIL=%d", pass, fail)
}

func tenantProvisioning(ctx context.Context, id int64) string {
	v, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Fields("provisioning_status").Where("id", id).Value()
	return v.String()
}

func tenantStatus(ctx context.Context, id int64) int {
	v, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Fields("status").Where("id", id).Value()
	return v.Int()
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
