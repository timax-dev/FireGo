package admin

import (
	"context"
	"encoding/hex"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
)

// HandoffLogin 在命名锁内先取即删票据，再复核目标状态并签发不占用客户绑定键的 Token。
func (s *sAdminSite) HandoffLogin(ctx context.Context, in *adminin.HandoffLoginInp) (res *adminin.HandoffLoginModel, err error) {
	if in == nil || len(in.Ticket) != 64 || in.Ticket != strings.ToLower(in.Ticket) {
		return nil, gerror.New("跳转票据无效或已过期")
	}
	if _, err = hex.DecodeString(in.Ticket); err != nil {
		return nil, gerror.New("跳转票据无效或已过期")
	}
	release, ok := lock.Try(ctx, consts.CacheTenantHandoffPrefix+in.Ticket+":consume")
	if !ok {
		return nil, gerror.New("跳转票据正在兑换，请勿重复提交")
	}
	defer release()

	cacheKey := consts.CacheTenantHandoffPrefix + in.Ticket
	value, err := cache.Instance().Get(ctx, cacheKey)
	if err != nil {
		return nil, gerror.Wrap(err, "读取跳转票据失败")
	}
	// 不论后续复核成功或失败都立即消费，避免目标停用/成员停用期间反复尝试。
	if _, err = cache.Instance().Remove(ctx, cacheKey); err != nil {
		return nil, gerror.Wrap(err, "消费跳转票据失败")
	}
	if value == nil || value.IsEmpty() {
		return nil, gerror.New("跳转票据无效、已使用或已过期")
	}
	var payload *model.TenantHandoffTicket
	if err = value.Scan(&payload); err != nil || payload == nil || payload.TenantId <= 0 || payload.MemberId <= 0 || payload.ImpersonatedBy <= 0 {
		return nil, gerror.New("跳转票据内容无效")
	}
	if payload.Mode != consts.HandoffModeSuper && payload.Mode != consts.HandoffModeReadonly {
		return nil, gerror.New("跳转票据代理模式无效")
	}

	var targetTenant *entity.SysTenant
	if err = dao.SysTenant.Ctx(ctx).WherePri(payload.TenantId).Scan(&targetTenant); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if err = checkTenantUsable(targetTenant); err != nil {
		return nil, err
	}
	var member *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).WherePri(payload.MemberId).
		Where(dao.AdminMember.Columns().TenantId, payload.TenantId).Scan(&member); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if member == nil || member.Status != consts.StatusEnabled {
		return nil, gerror.New("目标租户管理员不存在或已停用")
	}
	role, dept, err := s.getLoginRoleAndDept(ctx, member.RoleId, member.DeptId)
	if err != nil {
		return nil, err
	}
	if err = assertRoleAndDeptOwnership(ctx, member, role, dept); err != nil {
		return nil, err
	}
	tenantId, tenantCode, err := s.resolveTenant(ctx, member, dept, false)
	if err != nil {
		return nil, err
	}
	if tenantId != payload.TenantId {
		return nil, gerror.New("跳转票据目标与成员归属不一致")
	}

	var authVersion int64
	if member.AccountId > 0 {
		var account *entity.AdminAccount
		if err = dao.AdminAccount.Ctx(ctx).WherePri(member.AccountId).Scan(&account); err != nil {
			return nil, gerror.Wrap(err, consts.ErrorORM)
		}
		if account == nil || account.Status != consts.StatusEnabled {
			return nil, gerror.New("目标账号不存在或已停用")
		}
		authVersion = account.AuthVersion
	}
	identity := &model.Identity{
		AccountId: member.AccountId, Id: member.Id, Pid: member.Pid,
		DeptId: dept.Id, DeptType: dept.Type, TenantId: tenantId, TenantCode: tenantCode,
		RoleId: role.Id, RoleKey: role.Key, Username: member.Username, RealName: member.RealName,
		Avatar: member.Avatar, Email: member.Email, Mobile: member.Mobile, App: consts.AppAdmin,
		LoginAt: gtime.Now(), AuthVersion: authVersion, MemberVersion: member.SessionVersion,
		ImpersonatedBy: payload.ImpersonatedBy, ImpersonatorName: payload.ImpersonatorName, ImpersonateMode: payload.Mode,
	}
	rawToken, expires, err := token.LoginHandoff(ctx, identity)
	if err != nil {
		return nil, err
	}
	g.Log().Infof(ctx, "租户跳转票据兑换成功 targetTenantId:%d operatorMemberId:%d targetMemberId:%d mode:%s",
		tenantId, payload.ImpersonatedBy, member.Id, payload.Mode)
	return &adminin.HandoffLoginModel{
		LoginModel:     adminin.LoginModel{Id: member.Id, Username: member.Username, Token: rawToken, Expires: expires},
		ImpersonatedBy: payload.ImpersonatedBy, ImpersonatorName: payload.ImpersonatorName,
		ImpersonateMode: payload.Mode, TenantName: targetTenant.Name,
	}, nil
}
