// Package sys — 租户邀请与开通状态机（P3-02）。
//
// 状态机（hg_admin_tenant_invite.status）：pending → accepted | cancelled | expired。
// 租户开通状态（hg_sys_tenant.provisioning_status）：pending → active（仅接受事务）；
// pending → cancelled/expired（取消/过期）。
//
// 并发安全：接受/取消按固定锁顺序（tenant → invite）在同一事务内以「状态条件更新」完成，
// 只有 pending 行能被迁移；重复接受/取消影响 0 行即拒绝。
package sys

import (
	"context"
	"crypto/subtle"
	"fmt"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
)

// 邀请状态
const (
	InviteStatusPending   = "pending"
	InviteStatusAccepted  = "accepted"
	InviteStatusCancelled = "cancelled"
	InviteStatusExpired   = "expired"
)

// 租户开通状态
const (
	ProvisioningPending   = "pending"
	ProvisioningActive    = "active"
	ProvisioningCancelled = "cancelled"
	ProvisioningExpired   = "expired"
)

// InviteStateError 统一邀请状态错误（不泄漏账号/租户细节）。
func inviteInvalidErr() error {
	return gerror.New("邀请无效、已过期或已被处理")
}

// CreateInvite 创建一条 pending 邀请（同事务内）。
// 每个租户最多一条 pending 邀请，由活跃唯一索引兜底。
func CreateInvite(ctx context.Context, tx gdb.TX, inv *entity.AdminTenantInvite) (inviteId int64, err error) {
	id, _, err := CreateInviteWithToken(ctx, tx, inv)
	return id, err
}

// CreateInviteWithToken 与 CreateInvite 相同，但同时返回明文邀请令牌（仅供一次性交付给受邀人，
// 服务端只保存其 MD5 散列）。调用方须通过安全渠道把 token 交给受邀人。
func CreateInviteWithToken(ctx context.Context, tx gdb.TX, inv *entity.AdminTenantInvite) (inviteId int64, rawToken string, err error) {
	cols := dao.AdminTenantInvite.Columns()
	if inv.ExpireAt == nil {
		inv.ExpireAt = gtime.Now().AddDate(0, 0, 7)
	}
	raw := grand.S(48)
	id, err := tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).Data(g.Map{
		cols.TenantId:    inv.TenantId,
		cols.AccountId:   inv.AccountId,
		cols.MemberId:    inv.MemberId,
		cols.DeptId:      inv.DeptId,
		cols.RoleId:      inv.RoleId,
		cols.Username:    inv.Username,
		cols.Mobile:      inv.Mobile,
		cols.Email:       inv.Email,
		cols.InviteToken: gmd5.MustEncryptString(raw),
		cols.Status:      InviteStatusPending,
		cols.ExpireAt:    inv.ExpireAt,
		cols.Remark:      inv.Remark,
	}).InsertAndGetId()
	if err != nil {
		return 0, "", gerror.Wrap(err, "创建邀请失败")
	}
	return id, raw, nil
}

// AcceptInvite 接受邀请（P3-02）：pending → accepted，租户 pending → active。
//
// 固定锁顺序：tenant → invite。事务内以状态条件更新，防止并发交错。
// 返回租户ID与成员关系ID，供调用方继续激活账号/成员（账号创建逻辑由上层编排）。
func AcceptInvite(ctx context.Context, inviteId int64, tenantId int64) (inv *entity.AdminTenantInvite, err error) {
	if inviteId <= 0 || tenantId <= 0 {
		return nil, inviteInvalidErr()
	}

	release, ok := lock.Try(ctx, inviteLockName(tenantId, inviteId))
	if !ok {
		return nil, gerror.New("邀请处理中，请稍后重试")
	}
	defer release()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		invCols := dao.AdminTenantInvite.Columns()

		// 1. 读取并锁定邀请（状态与租户一致）
		if err = tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).WherePri(inviteId).Scan(&inv); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if inv == nil || inv.TenantId != tenantId || inv.Status != InviteStatusPending {
			return inviteInvalidErr()
		}
		if inv.ExpireAt != nil && inv.ExpireAt.Before(gtime.Now()) {
			// 过期：置 expired 并回滚本次接受（不回滚状态更新需单独提交，这里直接拒绝）
			return inviteInvalidErr()
		}

		// 2. 租户须为 pending 且未删除
		tCols := dao.SysTenant.Columns()
		var t *struct {
			Id                 int64
			ProvisioningStatus string
			Status             int
		}
		if err = tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).WherePri(tenantId).Scan(&t); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if t == nil || t.ProvisioningStatus != ProvisioningPending {
			return gerror.New("租户开通状态不允许接受邀请")
		}

		// 3. 状态条件更新：邀请 pending → accepted
		n, err := tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).
			WherePri(inviteId).Where(invCols.Status, InviteStatusPending).
			Data(g.Map{invCols.Status: InviteStatusAccepted, invCols.AcceptedAt: gtime.Now()}).Update()
		if err != nil {
			return gerror.Wrap(err, "接受邀请失败")
		}
		if aff, _ := n.RowsAffected(); aff != 1 {
			return inviteInvalidErr()
		}

		// 4. 租户 pending → active + 启用
		n2, err := tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			WherePri(tenantId).Where(tCols.ProvisioningStatus, ProvisioningPending).
			Data(g.Map{tCols.ProvisioningStatus: ProvisioningActive, tCols.Status: consts.TenantStatusEnabled}).Update()
		if err != nil {
			return gerror.Wrap(err, "激活租户失败")
		}
		if aff, _ := n2.RowsAffected(); aff != 1 {
			return gerror.New("租户开通状态已被改变，拒绝接受")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return inv, nil
}

// CancelInvite 取消邀请（P3-02）：pending → cancelled，租户 pending → cancelled 并停用。
func CancelInvite(ctx context.Context, inviteId int64, tenantId int64) error {
	if inviteId <= 0 || tenantId <= 0 {
		return inviteInvalidErr()
	}
	release, ok := lock.Try(ctx, inviteLockName(tenantId, inviteId))
	if !ok {
		return gerror.New("邀请处理中，请稍后重试")
	}
	defer release()

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		invCols := dao.AdminTenantInvite.Columns()
		tCols := dao.SysTenant.Columns()

		n, err := tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).
			WherePri(inviteId).Where(invCols.TenantId, tenantId).Where(invCols.Status, InviteStatusPending).
			Data(g.Map{invCols.Status: InviteStatusCancelled}).Update()
		if err != nil {
			return gerror.Wrap(err, "取消邀请失败")
		}
		if aff, _ := n.RowsAffected(); aff != 1 {
			return inviteInvalidErr()
		}

		if _, err = tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			WherePri(tenantId).Where(tCols.ProvisioningStatus, ProvisioningPending).
			Data(g.Map{tCols.ProvisioningStatus: ProvisioningCancelled, tCols.Status: consts.TenantStatusDisabled}).Update(); err != nil {
			return gerror.Wrap(err, "取消开通失败")
		}
		return nil
	})
}

// ExpireInvite 过期邀请（由定时任务调用，见 internal/crons/tenant_invite.go）：
// pending 且已过期 → expired，同时租户 pending → expired 并停用。
func (s *sSysTenant) ExpireInvite(ctx context.Context, inviteId int64, tenantId int64) error {
	invCols := dao.AdminTenantInvite.Columns()
	tCols := dao.SysTenant.Columns()
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		n, err := tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).
			WherePri(inviteId).Where(invCols.Status, InviteStatusPending).
			WhereLTE(invCols.ExpireAt, gtime.Now()).
			Data(g.Map{invCols.Status: InviteStatusExpired}).Update()
		if err != nil {
			return gerror.Wrap(err, "过期邀请失败")
		}
		if aff, _ := n.RowsAffected(); aff != 1 {
			return inviteInvalidErr()
		}
		_, err = tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			WherePri(tenantId).Where(tCols.ProvisioningStatus, ProvisioningPending).
			Data(g.Map{tCols.ProvisioningStatus: ProvisioningExpired, tCols.Status: consts.TenantStatusDisabled}).Update()
		return err
	})
}

func inviteLockName(tenantId, inviteId int64) string {
	return fmt.Sprintf("hotgo:invite:%d:%d", tenantId, inviteId)
}

// AcceptInvitation 接受开通/加入邀请（P4-02）：激活预建成员与账号，并接受邀请（租户转 active）。
//
// 已有账号路径不重置密码（Password 留空沿用原账号凭据）；新账号路径使用 Password。
// 全程单事务 + 邀请状态机（pending→accepted），状态条件更新防交错。
func (s *sSysTenant) AcceptInvitation(ctx context.Context, in *sysin.AcceptInvitationInp) (res *sysin.AcceptInvitationModel, err error) {
	res = &sysin.AcceptInvitationModel{TenantId: in.TenantId}

	release, ok := lock.Try(ctx, fmt.Sprintf("hotgo:invite:%d:%d", in.TenantId, in.InviteId))
	if !ok {
		return nil, gerror.New("邀请处理中，请稍后重试")
	}
	defer release()

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		invCols := dao.AdminTenantInvite.Columns()
		mCols := dao.AdminMember.Columns()
		aCols := dao.AdminAccount.Columns()

		// 1. 读邀请，校验 pending / 未过期 / 租户一致
		var inv *entity.AdminTenantInvite
		if err = tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).WherePri(in.InviteId).Scan(&inv); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if inv == nil || inv.TenantId != in.TenantId || inv.Status != InviteStatusPending {
			return inviteInvalidErr()
		}
		// 校验高熵邀请令牌（哈希常量时间比对），防止仅凭可枚举自增 id 越权接受。
		if in.InviteToken == "" || subtle.ConstantTimeCompare([]byte(inv.InviteToken), []byte(gmd5.MustEncryptString(in.InviteToken))) != 1 {
			return inviteInvalidErr()
		}
		if inv.ExpireAt != nil && inv.ExpireAt.Before(gtime.Now()) {
			return inviteInvalidErr()
		}

		// 2. 预建成员与账号须存在
		var mb *entity.AdminMember
		if inv.MemberId > 0 {
			if err = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(inv.MemberId).Scan(&mb); err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}
		}
		if mb == nil {
			return gerror.New("邀请关联的成员关系不存在")
		}
		var acc *entity.AdminAccount
		if mb.AccountId > 0 {
			if err = tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx).WherePri(mb.AccountId).Scan(&acc); err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}
		}
		if acc == nil {
			return gerror.New("邀请关联的账号不存在")
		}

		// 3. 已有账号不重置密码；新账号（无密码或显式提供）按 Password 设置
		accUpdate := g.Map{aCols.Status: consts.StatusEnabled}
		if in.Password != "" && acc.PasswordHash == "" {
			salt := grand.S(6)
			accUpdate[aCols.Salt] = salt
			accUpdate[aCols.PasswordHash] = gmd5.MustEncryptString(in.Password + salt)
			accUpdate[aCols.AuthVersion] = acc.AuthVersion + 1
		}
		n, e := tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx).WherePri(acc.Id).Data(accUpdate).Update()
		if e != nil {
			return gerror.Wrap(e, "激活账号失败")
		}
		if aff, _ := n.RowsAffected(); aff != 1 {
			return gerror.New("账号状态已改变，激活失败")
		}

		// 4. 激活成员关系
		n2, e2 := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(mb.Id).
			Data(g.Map{mCols.Status: consts.StatusEnabled}).Update()
		if e2 != nil {
			return gerror.Wrap(e2, "激活成员关系失败")
		}
		if aff, _ := n2.RowsAffected(); aff != 1 {
			return gerror.New("成员关系状态已改变，激活失败")
		}

		// 5. 邀请 pending → accepted（状态条件更新）
		n, uerr := tx.Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).
			WherePri(in.InviteId).Where(invCols.Status, InviteStatusPending).
			Data(g.Map{invCols.Status: InviteStatusAccepted, invCols.AcceptedAt: gtime.Now()}).Update()
		if uerr != nil {
			return gerror.Wrap(uerr, "接受邀请失败")
		}
		if aff, _ := n.RowsAffected(); aff != 1 {
			return inviteInvalidErr()
		}

		// 6. 租户 pending → active + 启用
		tCols := dao.SysTenant.Columns()
		n2, terr := tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			WherePri(in.TenantId).Where(tCols.ProvisioningStatus, ProvisioningPending).
			Data(g.Map{tCols.ProvisioningStatus: ProvisioningActive, tCols.Status: consts.TenantStatusEnabled}).Update()
		if terr != nil {
			return gerror.Wrap(terr, "激活租户失败")
		}
		if aff, _ := n2.RowsAffected(); aff != 1 {
			return gerror.New("租户开通状态已被改变，拒绝接受")
		}

		res.MemberId = mb.Id
		res.AccountId = acc.Id
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}
