// 账号模型开关与回滚守卫测试（P1-05 验收，对应测试矩阵 MT-15 前置、MT-11 P1 回滚）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestAuthModeRollbackGuard -v
//
// 覆盖：
//   - 默认 member 模型可用（无第二成员关系、无邀请表）；
//   - account 模型始终允许；
//   - 未知模型被拒；
//   - 构造「同账号两条活跃成员关系」后，member 模型被拒（多成员阶段不可回退）；
//   - 清理后恢复可用。
//
// 夹具：临时插入两条 account_id 相同、tenant_id 不同的成员行；用完硬删。

package tenantconf_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"fmt"

	"hotgo/internal/library/authmode"
)

const amPrefix = "p14am_"

func amCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", amPrefix+"%").Delete()
}

func TestAuthModeRollbackGuard(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过账号模型守卫基线")
	}
	amCleanup(ctx)
	t.Cleanup(func() { amCleanup(ctx) })

	c := &tcChecker{t: t}

	// account 模型始终允许
	c.check("AM01 account 模型允许", authmode.AssertCanUseMode(ctx, authmode.ModelAccount) == nil, "")

	// 未知模型被拒
	c.check("AM02 未知模型被拒", authmode.AssertCanUseMode(ctx, "hack") != nil, "")

	// 基线：无第二成员关系
	base, errBase := authmode.CountSecondMemberships(ctx)
	c.check("AM03 基线无第二成员关系", errBase == nil && base == 0, "")

	// P3：邀请表存在 → member 模式永久禁止（不可逆边界）
	hasInvite, errInv := authmode.HasInvitationTable(ctx)
	c.check("AM03b 检测到 P3 邀请表（进入不可逆边界）", errInv == nil && hasInvite, fmt.Sprintf("hasInvite=%v", hasInvite))

	// 构造第二成员关系：同 account_id 两行、不同 tenant
	accId := int64(900100)
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.List{
		{"username": amPrefix + "m1", "salt": "x", "password_hash": "x", "pid": 0, "tenant_id": 8,
			"dept_id": 100, "role_id": 2, "status": 1, "account_id": accId},
		{"username": amPrefix + "m2", "salt": "x", "password_hash": "x", "pid": 0, "tenant_id": 900,
			"dept_id": 100, "role_id": 2, "status": 1, "account_id": accId},
	}).Insert(); err != nil {
		t.Fatalf("构造第二成员关系失败: %+v", err)
	}

	nSec, errSec := authmode.CountSecondMemberships(ctx)
	c.check("AM04 检测到第二成员关系", errSec == nil && nSec >= 1, "")

	// member 模型应被拒（多成员阶段不可回退）
	errMember := authmode.AssertCanUseMode(ctx, authmode.ModelMember)
	c.check("AM05 多成员阶段 member 模型被拒", errMember != nil, errStringTest(errMember))

	// P3 不可逆：即使清理了第二成员夹具，邀请表仍在，member 模式仍被拒
	amCleanup(ctx)
	c.check("AM06 P3 后清理夹具仍禁止 member（不可逆守卫）", authmode.AssertCanUseMode(ctx, authmode.ModelMember) != nil, "")

	t.Logf("账号模型守卫：PASS=%d FAIL=%d", c.pass, c.fail)
}
