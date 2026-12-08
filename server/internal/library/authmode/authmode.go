// Package authmode 账号模型分期开关与回滚守卫（P1-05 / P3-04）。
//
// 背景：C 架构分阶段推进，登录模型通过 authMembership.model 切换：
//   - member  ：P1 默认，仍以 hg_admin_member 为登录主体（可回滚）；
//   - account ：P2 起以 hg_admin_account 为权威登录主体。
//
// 回滚守卫（P1/P2 可回退，P3 后不可逆）：
//   - 一旦检测到「同一账号存在多条活跃成员关系」（第二成员关系），说明已进入多成员阶段，
//     此时禁止切回 member 模式——旧登录按 username/mobile 定位成员，多关系会登录歧义；
//   - P3 schema（如邀请表）存在时同样禁止回退。
//
// 本包只做判定与查询，不含登录逻辑；启动校验与运行期切换均调用 AssertCanUseMode。
package authmode

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
)

// 模型取值
const (
	ModelMember  = "member"
	ModelAccount = "account"
)

// Model 读取当前配置的账号模型，缺省按 member（P1 安全默认）。
func Model(ctx context.Context) string {
	m := g.Cfg().MustGet(ctx, "authMembership.model", ModelMember).String()
	if m == "" {
		return ModelMember
	}
	return m
}

// IsAccount 当前是否为账号权威登录模型。
func IsAccount(ctx context.Context) bool {
	return Model(ctx) == ModelAccount
}

// CountSecondMemberships 统计存在「同一账号多条活跃成员关系」的账号数量（P1/P2 应为 0）。
//
// 活跃定义：member.deleted_at IS NULL（P1 尚未软删则全部计入），且 account_id > 0。
func CountSecondMemberships(ctx context.Context) (int, error) {
	rows, err := g.DB().GetAll(ctx, `
		SELECT COUNT(*) AS cnt FROM (
			SELECT account_id FROM `+dao.AdminMember.Table()+`
			 WHERE account_id > 0 AND deleted_at IS NULL
			 GROUP BY account_id HAVING COUNT(*) > 1
		) t`)
	if err != nil {
		return 0, gerror.Wrap(err, "统计第二成员关系失败")
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0]["cnt"].Int(), nil
}

// HasInvitationTable P3 邀请表是否存在（存在即视为已进入 P3 schema，不可回退）。
func HasInvitationTable(ctx context.Context) (bool, error) {
	v, err := g.DB().GetValue(ctx, `
		SELECT COUNT(*) FROM information_schema.tables
		 WHERE table_name = 'hg_admin_tenant_invite'`)
	if err != nil {
		return false, gerror.Wrap(err, "检查邀请表失败")
	}
	return v.Int() > 0, nil
}

// AssertCanUseMode 校验目标模型是否可用；不可用时返回明确错误（禁止静默降级）。
//
// 规则：
//   - account：始终允许（权威模型）；
//   - member：仅在「无第二成员关系」且「无 P3 schema」时允许——即 P1/P2 可回滚。
func AssertCanUseMode(ctx context.Context, mode string) error {
	if mode == ModelAccount {
		return nil
	}
	if mode != ModelMember {
		return gerror.Newf("未知的账号模型：%q（仅支持 member/account）", mode)
	}

	n, err := CountSecondMemberships(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return gerror.Newf("检测到 %d 个账号存在多条活跃成员关系，已进入多成员阶段，"+
			"禁止回退到 member 登录模式（旧登录会产生租户歧义）", n)
	}

	hasInvite, err := HasInvitationTable(ctx)
	if err != nil {
		return err
	}
	if hasInvite {
		return gerror.New("检测到 P3 邀请表(hg_admin_tenant_invite)，已越过不可逆边界，禁止回退到 member 模式")
	}
	return nil
}

// AssertCurrent 校验当前生效模型是否安全（启动时调用）。
func AssertCurrent(ctx context.Context) error {
	return AssertCanUseMode(ctx, Model(ctx))
}

// 编译期确保 gdb 被引用（CountSecondMemberships 使用裸 SQL 返回 gdb.Result 之外的类型）。
var _ = gdb.DB(nil)

// CanManageAccountCredential 判定操作者能否修改目标成员的账号级凭据（P2-04）。
//
// 安全边界：租户管理员只能管理「成员关系」（部门/角色/状态），不能修改账号级凭据
// （密码重置、用户名、手机号）。只有「本人」或「平台身份（tenant_id=0 且 company）」可操作。
//
// 参数：
//   - operatorTenantId：操作者真实租户（0=平台）
//   - operatorMemberId：操作者成员关系ID
//   - targetMemberId：目标成员关系ID
func CanManageAccountCredential(ctx context.Context, operatorTenantId, operatorMemberId, targetMemberId int64) bool {
	// 本人
	if operatorMemberId > 0 && operatorMemberId == targetMemberId {
		return true
	}
	// 平台身份
	return operatorTenantId == 0 && contexts.IsCompanyDept(ctx)
}
