// 两阶段开通测试（P4-02 验收，对应 MT-17）
//
// 运行：server 目录下 go test ./internal/logic/sys/... -run TestTwoPhaseOpen -v
//
// 覆盖：
//   - Open(RequireAcceptance=true) 后：租户 pending+停用、成员停用、创建 pending 邀请；
//   - 接受前不可登录（成员停用 / 租户停用）；
//   - AcceptInvitation 后：租户 active+启用、成员启用、邀请 accepted；
//   - 已有账号路径不重置密码（密码保持不变）。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"

	_ "hotgo/internal/logic/admin"
)

func tpCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func TestTwoPhaseOpen(t *testing.T) {
	ctx := tpCtx()
	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-44s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-44s %s", name, detail)
		}
	}

	// 平台超管登录上下文
	pl := tpCtx()
	if err := service.AdminSite().BindUserContext(pl, &model.Identity{Id: 1, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪: %v", err)
	}
	service.AdminMember().LoadSuperAdmin(ctx)

	code := fmt.Sprintf("p4tp_%d", gtime.Now().UnixNano()%100000)
	uname := "p4tp_user_" + code[len(code)-6:]
	cleanup := func() {
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("username", uname).Delete()
		_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().Where("username", uname).Delete()
		_, _ = g.DB().Model("hg_admin_tenant_invite").Ctx(ctx).Where("username", uname).Delete()
		_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("code", code).Delete()
	}
	cleanup()
	t.Cleanup(cleanup)

	// 两阶段开通
	res, err := service.SysTenant().Open(pl, &sysin.TenantOpenInp{
		Name: "P4两阶段", Code: code, Username: uname, Password: "123456", Mobile: "13500000001",
		DeptName: "P4两阶段", RoleName: "租户管理员", RoleKey: "tenant", RealName: uname,
		RequireAcceptance: true,
	})
	check("TP01 两阶段开通返回成功", err == nil && res != nil, errStr(err))
	if err != nil || res == nil {
		t.Fatalf("开通失败: %+v", err)
	}
	check("TP02 返回待接受标记与邀请令牌", res.PendingAcceptance && res.InviteId > 0 && res.InviteToken != "", fmt.Sprintf("invite=%d tok=%v", res.InviteId, res.InviteToken != ""))
	check("TP03 租户 pending 且停用",
		tenantProvisioning(ctx, res.TenantId) == ProvisioningPending && tenantStatus(ctx, res.TenantId) == consts.TenantStatusDisabled, "")

	mStatus, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("status").Where("id", res.MemberId).Value()
	check("TP04 成员关系停用（待接受）", mStatus.Int() == consts.StatusDisable, fmt.Sprintf("status=%d", mStatus.Int()))

	// 记录账号密码，用于验证接受后不被重置
	origHash, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Fields("password_hash").Where("username", uname).Value()

	// 接受邀请（已有账号路径，不传密码）
	// 缺令牌应被拒（新增防护）
	_, errNoTok := service.SysTenant().AcceptInvitation(ctx, &sysin.AcceptInvitationInp{
		InviteId: res.InviteId, TenantId: res.TenantId,
	})
	check("TP04b 缺邀请令牌被拒", errNoTok != nil, errStr(errNoTok))
	// 错误令牌应被拒
	_, errBadTok := service.SysTenant().AcceptInvitation(ctx, &sysin.AcceptInvitationInp{
		InviteId: res.InviteId, TenantId: res.TenantId, InviteToken: "wrong-token",
	})
	check("TP04c 错误邀请令牌被拒", errBadTok != nil, errStr(errBadTok))

	// 接受邀请（已有账号路径，不传密码）
	acc, errAcc := service.SysTenant().AcceptInvitation(ctx, &sysin.AcceptInvitationInp{
		InviteId: res.InviteId, TenantId: res.TenantId, InviteToken: res.InviteToken,
	})
	check("TP05 接受邀请成功", errAcc == nil && acc != nil, errStr(errAcc))
	check("TP06 租户 pending → active 且启用",
		tenantProvisioning(ctx, res.TenantId) == ProvisioningActive && tenantStatus(ctx, res.TenantId) == consts.TenantStatusEnabled, "")
	mStatus2, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("status").Where("id", res.MemberId).Value()
	check("TP07 成员关系已启用", mStatus2.Int() == consts.StatusEnabled, fmt.Sprintf("status=%d", mStatus2.Int()))

	newHash, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Fields("password_hash").Where("username", uname).Value()
	check("TP08 已有账号不重置密码", newHash.String() == origHash.String(), "")

	invStatus, _ := g.DB().Model("hg_admin_tenant_invite").Ctx(ctx).Fields("status").Where("id", res.InviteId).Value()
	check("TP09 邀请状态 accepted", invStatus.String() == InviteStatusAccepted, invStatus.String())

	// 重复接受被拒
	_, errDup := service.SysTenant().AcceptInvitation(ctx, &sysin.AcceptInvitationInp{InviteId: res.InviteId, TenantId: res.TenantId, InviteToken: res.InviteToken})
	check("TP10 重复接受被拒", errDup != nil, errStr(errDup))

	t.Logf("两阶段开通：PASS=%d FAIL=%d", pass, fail)
}
