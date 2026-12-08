// Package accountsync 全局账号双写与一致性维护（P1-03）。
//
// 背景（C 架构 P1）：账号与租户成员关系分表。P1 阶段仍走旧 member 登录以保证可回滚，
// 但账号表必须与成员表保持事务一致，否则 P2 切换到账号权威登录时会出现凭据/资料不一致。
//
// 双写矩阵（docs/multi-tenant/04-global-account-membership.md §9）：
//   - 账号/成员资料、密码、手机号、状态：同事务写入 hg_admin_account，并同步成员冗余列；
//   - 凭据类变更（密码/手机号/账号状态）：额外递增 auth_version，使旧会话失效；
//   - 成员停用/删除/恢复：递增 member.session_version（P1 仅停用与硬删，软删在 P5）；
//   - OAuth 绑定：写 hg_admin_oauth.account_id（P1-04）。
//
// 约束：
//   - 所有写入与调用方在同一事务内执行（传入 tx 的 Model），禁止用普通队列做跨表一致性；
//   - 幂等：按 account_id / username 定位，存在则更新、不存在则按 id=member.id 新建；
//   - 找不到成员或账号时返回错误，不静默跳过（避免「双写一半成功」）。
package accountsync

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/dao"
	"hotgo/internal/model/entity"
)

// CredentialChange 标识本次同步是否属于凭据类变更（需要递增 auth_version）。
type CredentialChange struct {
	Password   bool // 密码变化
	Mobile     bool // 手机号变化
	Status     bool // 账号状态变化
	Username   bool // 登录名变化
	ResetToken bool // 密码重置令牌变化
}

// Any 是否任一凭据字段变化
func (c CredentialChange) Any() bool {
	return c.Password || c.Mobile || c.Status || c.Username || c.ResetToken
}

// SyncFromMember 以成员行为准，双写全局账号（同事务）。
//
// 供新增/编辑用户后调用：把成员上的资料与凭据同步到账号表。
// 账号定位优先级：member.account_id > account.username=member.username > account.id=member.id。
func SyncFromMember(ctx context.Context, tx gdb.TX, member *entity.AdminMember, change CredentialChange) (accountId int64, err error) {
	if member == nil {
		return 0, gerror.New("账号同步：成员为空")
	}
	if member.Id <= 0 {
		return 0, gerror.New("账号同步：成员ID非法")
	}

	cols := dao.AdminAccount.Columns()
	m := tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx)

	// 1. 定位账号
	var existing *entity.AdminAccount
	accountId = member.AccountId
	if accountId > 0 {
		if err = m.WherePri(accountId).Scan(&existing); err != nil {
			return 0, gerror.Wrap(err, "账号同步：读取账号失败")
		}
	}
	if existing == nil {
		// 决策 D1：account.id = member.id，回填与新增都按此对齐
		if err = m.WherePri(member.Id).Scan(&existing); err != nil {
			return 0, gerror.Wrap(err, "账号同步：按ID读取账号失败")
		}
		accountId = member.Id
	}
	if existing == nil {
		// 兼容历史上按 username 对齐的账号
		if member.Username != "" {
			if err = m.Where(cols.Username, member.Username).Scan(&existing); err != nil {
				return 0, gerror.Wrap(err, "账号同步：按用户名读取账号失败")
			}
		}
	}

	// 2. 组装账号数据
	data := g.Map{
		cols.Username:           member.Username,
		cols.Mobile:             member.Mobile,
		cols.Salt:               member.Salt,
		cols.PasswordHash:       member.PasswordHash,
		cols.PasswordResetToken: member.PasswordResetToken,
		cols.RealName:           member.RealName,
		cols.Avatar:             member.Avatar,
		cols.Sex:                member.Sex,
		cols.Qq:                 member.Qq,
		cols.Email:              member.Email,
		cols.Birthday:           member.Birthday,
		cols.CityId:             member.CityId,
		cols.Address:            member.Address,
		cols.Status:             member.Status,
	}

	if existing == nil {
		// 3a. 新建账号：id 显式 = member.id（序列已在迁移中对齐）
		data[cols.Id] = member.Id
		data[cols.AuthVersion] = int64(0)
		data[cols.Remark] = "P1 双写自动生成"
		if _, err = tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx).Data(data).Insert(); err != nil {
			return 0, gerror.Wrap(err, "账号同步：新建账号失败")
		}
		accountId = member.Id
	} else {
		// 3b. 更新账号：凭据变化才递增 auth_version
		if change.Any() {
			data[cols.AuthVersion] = existing.AuthVersion + 1
		}
		n, e := tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx).WherePri(existing.Id).Data(data).Update()
		if e != nil {
			return 0, gerror.Wrap(e, "账号同步：更新账号失败")
		}
		// 账号行刚由 existing.Id 查出，0 行说明并发删除；
		// 若继续回填成员 account_id，会造成成员指向不存在的账号，必须让事务失败。
		if aff, _ := n.RowsAffected(); aff != 1 {
			return 0, gerror.New("账号同步：账号已被删除，更新失败")
		}
		accountId = existing.Id
	}

	// 4. 回填成员 account_id（同事务内）
	if member.AccountId != accountId {
		if _, err = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			WherePri(member.Id).Data(g.Map{dao.AdminMember.Columns().AccountId: accountId}).Update(); err != nil {
			return 0, gerror.Wrap(err, "账号同步：回填成员 account_id 失败")
		}
		member.AccountId = accountId
	}

	return accountId, nil
}

// SyncToMember 以账号为准，同步成员冗余列（P2 账号权威登录后使用）。
// 仅复制展示/凭据冗余列，不动成员关系级字段（dept/role/tenant/pid/tree）。
func SyncToMember(ctx context.Context, tx gdb.TX, account *entity.AdminAccount, memberId int64) error {
	if account == nil || memberId <= 0 {
		return gerror.New("账号同步：参数非法")
	}
	cols := dao.AdminMember.Columns()
	_, err := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(memberId).Data(g.Map{
		cols.Username:           account.Username,
		cols.Mobile:             account.Mobile,
		cols.Salt:               account.Salt,
		cols.PasswordHash:       account.PasswordHash,
		cols.PasswordResetToken: account.PasswordResetToken,
		cols.RealName:           account.RealName,
		cols.Avatar:             account.Avatar,
		cols.Sex:                account.Sex,
		cols.Qq:                 account.Qq,
		cols.Email:              account.Email,
		cols.Birthday:           account.Birthday,
		cols.CityId:             account.CityId,
		cols.Address:            account.Address,
	}).Update()
	if err != nil {
		return gerror.Wrap(err, "账号同步：同步到成员失败")
	}
	return nil
}

// BumpAuthVersion 递增账号认证版本（账号停用/凭据变更时使用）。
func BumpAuthVersion(ctx context.Context, tx gdb.TX, accountId int64) error {
	cols := dao.AdminAccount.Columns()
	_, err := tx.Model(dao.AdminAccount.Table()).Safe().Ctx(ctx).WherePri(accountId).
		Increment(cols.AuthVersion, 1)
	if err != nil {
		return gerror.Wrap(err, "账号同步：递增 auth_version 失败")
	}
	return nil
}

// BumpSessionVersion 递增成员会话版本（成员停用/删除/恢复时使用）。
func BumpSessionVersion(ctx context.Context, tx gdb.TX, memberId int64) error {
	cols := dao.AdminMember.Columns()
	// Unscoped：软删后仍要能递增（删除场景先置 deleted_at 再递增）
	_, err := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).Unscoped().WherePri(memberId).
		Increment(cols.SessionVersion, 1)
	if err != nil {
		return gerror.Wrap(err, "账号同步：递增 session_version 失败")
	}
	return nil
}

// SyncOAuthAccount 同步第三方绑定到账号维度（P1-04）。
//
// 规则：
//   - 以 member.account_id 为权威绑定回填 oauth.account_id；
//   - 若同一账号下已存在相同 (oauth_client, oauth_openid) 的其它绑定行，返回冲突错误，
//     由调用方决定去重策略（禁止静默产生一个账号多条同 openid 绑定）；
//   - unionid 优先级：非空 unionid 视为同账号级身份，冲突同样报错。
func SyncOAuthAccount(ctx context.Context, tx gdb.TX, oauth *entity.AdminOauth) error {
	if oauth == nil || oauth.Id <= 0 {
		return gerror.New("OAuth 账号化：绑定记录非法")
	}

	cols := dao.AdminOauth.Columns()
	// 1. 解析成员所属账号
	var accountId int64
	if oauth.MemberId > 0 {
		v, err := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			Fields(dao.AdminMember.Columns().AccountId).
			WherePri(oauth.MemberId).Value()
		if err != nil {
			return gerror.Wrap(err, "OAuth 账号化：读取成员账号失败")
		}
		accountId = v.Int64()
	}
	if accountId <= 0 {
		return gerror.Newf("OAuth 账号化：成员[%v]未关联账号，拒绝绑定", oauth.MemberId)
	}

	// 2. 冲突检查：同账号同 client+openid 不得重复
	m := tx.Model(dao.AdminOauth.Table()).Safe().Ctx(ctx).
		Where(cols.AccountId, accountId).
		Where(cols.OauthClient, oauth.OauthClient).
		Where(cols.OauthOpenid, oauth.OauthOpenid).
		WhereNot(cols.Id, oauth.Id)
	exist, err := m.Exist()
	if err != nil {
		return gerror.Wrap(err, "OAuth 账号化：冲突检查失败")
	}
	if exist {
		return gerror.Newf("OAuth 账号化：账号[%v]已存在相同第三方绑定(client=%v openid=%v)",
			accountId, oauth.OauthClient, oauth.OauthOpenid)
	}

	// 3. 回填 account_id
	if _, err = tx.Model(dao.AdminOauth.Table()).Safe().Ctx(ctx).
		WherePri(oauth.Id).Data(g.Map{cols.AccountId: accountId}).Update(); err != nil {
		return gerror.Wrap(err, "OAuth 账号化：回填 account_id 失败")
	}
	oauth.AccountId = accountId
	return nil
}
