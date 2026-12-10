package sys

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// Handoff 由真实平台超管签发 30 秒一次性票据，不直接改变任何客户会话。
func (s *sSysTenant) Handoff(ctx context.Context, in *sysin.TenantHandoffInp) (res *sysin.TenantHandoffModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "签发租户跳转票据"); err != nil {
		return nil, err
	}
	operator := contexts.GetUser(ctx)
	if operator == nil || !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		return nil, gerror.New("进入租户仅限平台超级管理员操作")
	}
	if in == nil || in.TenantId <= 0 {
		return nil, gerror.New("目标租户不正确")
	}
	mode := in.Mode
	if mode == "" {
		mode = consts.HandoffModeSuper
	}
	if mode != consts.HandoffModeSuper && mode != consts.HandoffModeReadonly {
		return nil, gerror.New("代理模式仅支持 super 或 readonly")
	}

	var targetTenant *entity.SysTenant
	if err = s.Model(ctx).WherePri(in.TenantId).Scan(&targetTenant); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if targetTenant == nil {
		return nil, gerror.New("目标租户不存在或已被删除")
	}
	if targetTenant.Status != consts.TenantStatusEnabled {
		return nil, gerror.New("目标租户已停用")
	}
	if targetTenant.ExpireAt != nil && targetTenant.ExpireAt.Before(gtime.Now()) {
		return nil, gerror.New("目标租户已到期")
	}

	member, err := findHandoffTenantAdmin(ctx, in.TenantId)
	if err != nil {
		return nil, err
	}
	random := make([]byte, 32)
	if _, err = rand.Read(random); err != nil {
		return nil, gerror.Wrap(err, "生成租户跳转票据失败")
	}
	ticket := hex.EncodeToString(random)
	operatorName := operator.Username
	if operatorName == "" {
		operatorName = operator.RealName
	}
	if operatorName == "" {
		operatorName = strconv.FormatInt(operator.Id, 10)
	}
	payload := &model.TenantHandoffTicket{
		TenantId: targetTenant.Id, TenantName: targetTenant.Name, MemberId: member.Id,
		ImpersonatedBy: operator.Id, ImpersonatorName: operatorName, Mode: mode,
	}
	if err = cache.Instance().Set(ctx, consts.CacheTenantHandoffPrefix+ticket, payload, consts.TenantHandoffTTL); err != nil {
		return nil, gerror.Wrap(err, "保存租户跳转票据失败")
	}
	// 安全边界：日志只允许非敏感审计字段，绝不记录 ticket 或任何 Token。
	g.Log().Infof(ctx, "签发租户跳转票据 targetTenantId:%d operatorMemberId:%d targetMemberId:%d mode:%s",
		targetTenant.Id, operator.Id, member.Id, mode)
	return &sysin.TenantHandoffModel{
		Ticket: ticket, TargetTenantId: targetTenant.Id, TargetTenantName: targetTenant.Name,
		Mode: mode, ExpiresIn: int64(consts.TenantHandoffTTL.Seconds()),
	}, nil
}

// findHandoffTenantAdmin 选择目标租户下状态正常的管理员，优先角色排序靠前、最早创建的成员。
func findHandoffTenantAdmin(ctx context.Context, tenantId int64) (*entity.AdminMember, error) {
	memberTable := dao.AdminMember.Table()
	memberCols := dao.AdminMember.Columns()
	deptCols := dao.AdminDept.Columns()
	roleCols := dao.AdminRole.Columns()
	var member *entity.AdminMember
	err := dao.AdminMember.Ctx(ctx).Fields(memberTable+".*").
		LeftJoin(dao.AdminDept.Table()+" d", memberTable+"."+memberCols.DeptId+"=d."+deptCols.Id).
		LeftJoin(dao.AdminRole.Table()+" r", memberTable+"."+memberCols.RoleId+"=r."+roleCols.Id).
		Where(memberTable+"."+memberCols.TenantId, tenantId).
		Where(memberTable+"."+memberCols.Status, consts.StatusEnabled).
		Where("d."+deptCols.Type, consts.DeptTypeTenant).
		Where("d."+deptCols.TenantId, tenantId).
		Where("r."+roleCols.Status, consts.StatusEnabled).
		OrderAsc("r." + roleCols.Sort).
		OrderAsc(memberTable + "." + memberCols.CreatedAt).
		OrderAsc(memberTable + "." + memberCols.Id).
		Scan(&member)
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if member == nil {
		return nil, gerror.New("目标租户没有可用的租户管理员")
	}
	return member, nil
}
