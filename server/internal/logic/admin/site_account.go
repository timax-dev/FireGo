// Package admin — 账号权威登录与租户选择（P2-01 / P2-03）。
//
// 本文件实现 C 架构 P2 的登录路径：
//   - 用户名/手机号 + 密码/验证码 → 查 hg_admin_account（全局唯一）
//   - 校验账号状态、auth_version、密码/验证码
//   - 解析该账号的可用成员关系（member 有效 + 租户可用）
//   - 0 条拒绝；1 条直接签发；多条返回选择挑战（selectionToken）
//
// 兼容：authMembership.model=member（P1 回滚）时仍走旧逻辑；account 模式下新逻辑生效。
package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/authmode"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// selectionTTL 选择挑战有效期
const selectionTTL = 5 * 60

// selectionKey 选择挑战缓存键（按散列，不存原文）。
func selectionKey(hash string) string {
	return fmt.Sprintf("%sadmin:%s", consts.CacheToken, hash)
}

// selectionPayload 选择挑战载荷（服务端保存）
type selectionPayload struct {
	AccountId   int64   `json:"accountId"`
	AuthVersion int64   `json:"authVersion"`
	MemberIds   []int64 `json:"memberIds"` // 允许选择的成员关系集合
	ExpireAt    int64   `json:"expireAt"`
}

// isAccountMode 当前是否为账号权威登录模式。
func isAccountMode(ctx context.Context) bool {
	return authmode.IsAccount(ctx)
}

// AccountLoginV2 账号权威登录（account 模式）。
func (s *sAdminSite) accountLoginV2(ctx context.Context, username, password string) (res *adminin.LoginModel, err error) {
	// 1. 查账号
	var acc *entity.AdminAccount
	if err = dao.AdminAccount.Ctx(ctx).Where(dao.AdminAccount.Columns().Username, username).Scan(&acc); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if acc == nil {
		err = gerror.New("用户名或密码错误")
		return
	}

	// 2. 校验状态与口令
	if acc.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用")
		return
	}
	if acc.Salt == "" {
		err = gerror.New("用户信息错误")
		return
	}
	if err = simple.CheckPassword(password, acc.Salt, acc.PasswordHash); err != nil {
		err = gerror.New("用户名或密码错误")
		return
	}

	// 3. 解析可用成员关系，决定直接签发还是选择挑战
	return s.issueLoginForAccount(ctx, acc)
}

// issueLoginForAccount 根据账号的可用成员关系签发登录结果。
func (s *sAdminSite) issueLoginForAccount(ctx context.Context, acc *entity.AdminAccount) (res *adminin.LoginModel, err error) {
	candidates, err := s.listAvailableMembers(ctx, acc.Id)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, gerror.New("账号未加入任何可用租户，请联系管理员")
	}

	if len(candidates) == 1 {
		// 单成员：直接签发，保持原体验
		member := &candidates[0].member
		return s.issueTokenForMember(ctx, acc, member)
	}

	// 多成员：返回选择挑战，不下发业务 Token
	raw := grand.S(64) // 高熵不透明令牌
	hash := gmd5.MustEncryptString(raw)
	ids := make([]int64, 0, len(candidates))
	list := make([]*adminin.TenantCandidate, 0, len(candidates))
	for _, c := range candidates {
		ids = append(ids, c.member.Id)
		list = append(list, c.candidate)
	}
	payload := &selectionPayload{
		AccountId:   acc.Id,
		AuthVersion: acc.AuthVersion,
		MemberIds:   ids,
		ExpireAt:    gtime.Now().Unix() + selectionTTL,
	}
	if err = cache.Instance().Set(ctx, selectionKey(hash), payload, selectionTTL*1e9); err != nil {
		return nil, err
	}

	// 原始挑战不写日志、不进 URL，仅返回给前端
	return &adminin.LoginModel{
		Username:       acc.Username,
		NeedSelect:     true,
		SelectionToken: raw,
		Tenants:        list,
	}, nil
}

// memberCandidate 可用成员关系（含实体与展示）
type memberCandidate struct {
	member    entity.AdminMember
	candidate *adminin.TenantCandidate
}

// listAvailableMembers 列出账号的可用成员关系（member 有效 + 租户可用）。
func (s *sAdminSite) listAvailableMembers(ctx context.Context, accountId int64) ([]*memberCandidate, error) {
	memberCols := dao.AdminMember.Columns()
	// 登录前无身份，必须裸 DAO 查询（handler.Model 会因无 SystemScope 而 fail-closed）。
	var rows []*entity.AdminMember
	if err := dao.AdminMember.Ctx(ctx).
		Where(memberCols.AccountId, accountId).
		Where(memberCols.Status, consts.StatusEnabled).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}

	var out []*memberCandidate
	for _, mb := range rows {
		role, dept, err := s.getLoginRoleAndDept(ctx, mb.RoleId, mb.DeptId)
		if err != nil {
			// 角色/部门异常：跳过该成员，不作为可选
			continue
		}
		if err = assertRoleAndDeptOwnership(ctx, mb, role, dept); err != nil {
			continue // 归属错位：不作为可选
		}
		if _, _, err = s.resolveTenant(ctx, mb, dept, false); err != nil {
			continue // 租户不可用
		}
		out = append(out, &memberCandidate{
			member: *mb,
			candidate: &adminin.TenantCandidate{
				MemberId:   mb.Id,
				TenantId:   mb.TenantId,
				TenantCode: "",
				DeptName:   dept.Name,
				RoleName:   role.Name,
				IsPlatform: mb.TenantId == consts.PlatformTenantId,
			},
		})
	}
	// 补充租户名称/编码
	for _, c := range out {
		if c.candidate.TenantId > 0 {
			var t *entity.SysTenant
			if err := dao.SysTenant.Ctx(ctx).WherePri(c.candidate.TenantId).Scan(&t); err == nil && t != nil {
				c.candidate.TenantName = t.Name
				c.candidate.TenantCode = t.Code
			}
		} else {
			c.candidate.TenantName = "平台"
			c.candidate.TenantCode = ""
		}
	}
	return out, nil
}

// issueTokenForMember 为指定账号+成员关系签发 Token（含版本）。
func (s *sAdminSite) issueTokenForMember(ctx context.Context, acc *entity.AdminAccount, mb *entity.AdminMember) (*adminin.LoginModel, error) {
	user, err := s.buildIdentity(ctx, acc, mb)
	if err != nil {
		return nil, err
	}
	lt, expires, err := token.Login(ctx, user)
	if err != nil {
		return nil, err
	}
	return &adminin.LoginModel{
		Id:       user.Id,
		Username: user.Username,
		Token:    lt,
		Expires:  expires,
	}, nil
}

// buildIdentity 由账号 + 成员关系构建 Identity（含 AccountId/AuthVersion/MemberVersion）。
func (s *sAdminSite) buildIdentity(ctx context.Context, acc *entity.AdminAccount, mb *entity.AdminMember) (*model.Identity, error) {
	role, dept, err := s.getLoginRoleAndDept(ctx, mb.RoleId, mb.DeptId)
	if err != nil {
		return nil, err
	}
	if err = assertRoleAndDeptOwnership(ctx, mb, role, dept); err != nil {
		return nil, err
	}
	tenantId, tenantCode, err := s.resolveTenant(ctx, mb, dept, false)
	if err != nil {
		return nil, err
	}
	return &model.Identity{
		AccountId:     acc.Id,
		Id:            mb.Id,
		Pid:           mb.Pid,
		DeptId:        dept.Id,
		DeptType:      dept.Type,
		TenantId:      tenantId,
		TenantCode:    tenantCode,
		RoleId:        role.Id,
		RoleKey:       role.Key,
		Username:      acc.Username,
		RealName:      acc.RealName,
		Avatar:        acc.Avatar,
		Email:         acc.Email,
		Mobile:        acc.Mobile,
		App:           consts.AppAdmin,
		LoginAt:       gtime.Now(),
		AuthVersion:   acc.AuthVersion,
		MemberVersion: mb.SessionVersion,
	}, nil
}

// SelectTenant 登录阶段选择租户（P2-03）：原子消费 selectionToken 后签发 Token。
func (s *sAdminSite) SelectTenant(ctx context.Context, in *adminin.SelectTenantInp) (res *adminin.LoginModel, err error) {
	hash := gmd5.MustEncryptString(in.SelectionToken)
	key := selectionKey(hash)

	// 原子消费：Get + Remove 组合在锁内完成，防止并发重放。
	// 使用 lock.Try（按方言选择 redis/pgsql/memory），而非固定 redis 的 Lock。
	var payload *selectionPayload
	release, ok := lock.Try(ctx, "hotgo:selection:"+key)
	if !ok {
		return nil, gerror.New("选择令牌处理失败，请稍后重试")
	}
	val, gerr := cache.Instance().Get(ctx, key)
	if gerr == nil && !val.IsEmpty() {
		_ = val.Scan(&payload)
		_, _ = cache.Instance().Remove(ctx, key)
	}
	release()
	if payload == nil {
		return nil, gerror.New("选择令牌无效或已过期，请重新登录")
	}
	if payload.ExpireAt < gtime.Now().Unix() {
		return nil, gerror.New("选择令牌已过期，请重新登录")
	}
	if !containsInt64(payload.MemberIds, in.MemberId) {
		return nil, gerror.New("选择令牌无效或已过期，请重新登录")
	}

	// 重新读取账号与成员，校验 auth_version 与关系一致
	var acc *entity.AdminAccount
	if err = dao.AdminAccount.Ctx(ctx).WherePri(payload.AccountId).Scan(&acc); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if acc == nil || acc.Status != consts.StatusEnabled {
		return nil, gerror.New("账号不可用，请重新登录")
	}
	if acc.AuthVersion != payload.AuthVersion {
		return nil, gerror.New("账号凭据已变更，请重新登录")
	}

	var mb *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).WherePri(in.MemberId).Scan(&mb); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if mb == nil || mb.AccountId != acc.Id || mb.Status != consts.StatusEnabled {
		return nil, gerror.New("成员关系不可用，请重新登录")
	}

	return s.issueTokenForMember(ctx, acc, mb)
}

// MyTenants 当前账号可用成员关系列表（P4-01 前置）。
func (s *sAdminSite) MyTenants(ctx context.Context) (list []*adminin.TenantCandidate, err error) {
	accId := contexts.GetAccountId(ctx)
	if accId <= 0 {
		return nil, gerror.New("当前身份无账号信息，请重新登录")
	}
	cands, err := s.listAvailableMembers(ctx, accId)
	if err != nil {
		return nil, err
	}
	list = make([]*adminin.TenantCandidate, 0, len(cands))
	for _, c := range cands {
		list = append(list, c.candidate)
	}
	return list, nil
}

// SwitchTenant 会话内切换租户（P4-01 前置）：新 Token 先 pending，撤销旧 Token 后激活。
func (s *sAdminSite) SwitchTenant(ctx context.Context, in *adminin.SwitchTenantInp) (res *adminin.SwitchTenantModel, err error) {
	res = &adminin.SwitchTenantModel{SwitchStatus: "unknown", OldSessionStatus: "unknown"}

	accId := contexts.GetAccountId(ctx)
	if accId <= 0 {
		res.SwitchStatus = "rejected"
		return res, gerror.New("当前身份无账号信息，请重新登录")
	}

	// 目标成员必须属于本账号且可用
	// 切换时已认证，但目标成员可能属他租户维度（同账号跨租户），故按 ID 裸查后校验归属。
	var mb *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).WherePri(in.MemberId).Scan(&mb); err != nil {
		res.SwitchStatus = "rejected"
		return res, gerror.Wrap(err, consts.ErrorORM)
	}
	if mb == nil || mb.AccountId != accId || mb.Status != consts.StatusEnabled {
		res.SwitchStatus = "rejected"
		return res, gerror.New("目标成员关系不可用")
	}
	var acc *entity.AdminAccount
	if err = dao.AdminAccount.Ctx(ctx).WherePri(accId).Scan(&acc); err != nil {
		res.SwitchStatus = "rejected"
		return res, gerror.Wrap(err, consts.ErrorORM)
	}
	if acc == nil || acc.Status != consts.StatusEnabled {
		res.SwitchStatus = "rejected"
		return res, gerror.New("账号不可用")
	}

	user, err := s.buildIdentity(ctx, acc, mb)
	if err != nil {
		res.SwitchStatus = "rejected"
		return res, err
	}

	// 账号级锁内执行提交：pending → 撤销旧 → 激活
	oldHeader := currentAuthorization(ctx)
	release, ok := lock.Try(ctx, fmt.Sprintf("hotgo:token:%v:%v", consts.AppAdmin, accId))
	if !ok {
		res.SwitchStatus = "rejected"
		return res, gerror.New("切换过于频繁，请稍后重试")
	}
	defer release()

	// 新 Token 写为 pending（不可认证）
	header, _, ierr := issuePending(ctx, user)
	if ierr != nil {
		res.SwitchStatus = "rejected"
		return res, ierr
	}
	// 撤销当前请求的旧 Token（提交点）
	if oldHeader != "" {
		_, _ = cache.Instance().Remove(ctx, token.GetTokenKey(user.App, token.GetAuthKey(oldHeader)))
	}
	newTokenKey := token.GetTokenKey(user.App, token.GetAuthKey(header))

	// 单端模式：把绑定键改指向新 Token（否则新 Token 认证时绑定检查失败）
	if !token.GetConfig().MultiLogin {
		if berr := cache.Instance().Set(ctx, token.GetBindKey(user.App, accId), newTokenKey,
			time.Duration(token.GetConfig().Expires)*time.Second); berr != nil {
			res.SwitchStatus = "rejected"
			// 激活前失败：清理 pending 新 Token，旧 Token 已撤销 → 需重新登录
			_, _ = cache.Instance().Remove(ctx, newTokenKey)
			res.OldSessionStatus = "revoked"
			return res, berr
		}
	}

	// 激活新 Token
	if aerr := token.Activate(ctx, newTokenKey); aerr != nil {
		res.SwitchStatus = "rejected"
		res.OldSessionStatus = "revoked"
		return res, aerr
	}
	res.Token = header
	res.Expires = token.GetConfig().Expires
	res.SwitchStatus = "switched"
	res.OldSessionStatus = "revoked"
	return res, nil
}

// verifySms 简化验证码校验（复用 SmsLog 服务）
func (s *sAdminSite) verifyLoginSms(ctx context.Context, mobile, code string) error {
	return service.SysSmsLog().VerifyCode(ctx, &sysin.VerifyCodeInp{
		Event:  consts.SmsTemplateLogin,
		Mobile: mobile,
		Code:   code,
	})
}

// issuePending 签发 pending Token（切换时先写不可用状态）。
func issuePending(ctx context.Context, user *model.Identity) (string, string, error) {
	return token.IssuePending(ctx, user)
}

// currentAuthorization 读取当前请求的 Authorization（用于撤销旧 Token）。
func currentAuthorization(ctx context.Context) string {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}
	return token.GetAuthorization(r)
}

// containsInt64 判断切片是否包含指定值。
func containsInt64(s []int64, v int64) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
