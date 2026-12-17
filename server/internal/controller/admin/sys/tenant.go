// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"hotgo/api/admin/tenant"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// Tenant 租户管理（平台端）
var Tenant = cTenant{}

type cTenant struct{}

// List 获取租户列表
func (c *cTenant) List(ctx context.Context, req *tenant.ListReq) (res *tenant.ListRes, err error) {
	list, totalCount, err := service.SysTenant().List(ctx, &req.TenantListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.TenantListModel{}
	}

	res = new(tenant.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// View 获取指定租户信息
func (c *cTenant) View(ctx context.Context, req *tenant.ViewReq) (res *tenant.ViewRes, err error) {
	data, err := service.SysTenant().View(ctx, &req.TenantViewInp)
	if err != nil {
		return
	}

	res = new(tenant.ViewRes)
	res.TenantViewModel = data
	return
}

// Info 获取本租户信息（租户端只读）
func (c *cTenant) Info(ctx context.Context, req *tenant.InfoReq) (res *tenant.InfoRes, err error) {
	data, err := service.SysTenant().Info(ctx)
	if err != nil {
		return
	}

	res = new(tenant.InfoRes)
	res.TenantInfoModel = data
	return
}

// Handoff 签发一次性跳转票据，控制器只透传服务层。
func (c *cTenant) Handoff(ctx context.Context, req *tenant.HandoffReq) (res *tenant.HandoffRes, err error) {
	data, err := service.SysTenant().Handoff(ctx, &req.TenantHandoffInp)
	if err != nil {
		return
	}
	res = &tenant.HandoffRes{TenantHandoffModel: data}
	return
}

// Edit 修改/新增租户
func (c *cTenant) Edit(ctx context.Context, req *tenant.EditReq) (res *tenant.EditRes, err error) {
	err = service.SysTenant().Edit(ctx, &req.TenantEditInp)
	return
}

// Delete 删除租户
func (c *cTenant) Delete(ctx context.Context, req *tenant.DeleteReq) (res *tenant.DeleteRes, err error) {
	err = service.SysTenant().Delete(ctx, &req.TenantDeleteInp)
	return
}

// Status 更新租户状态
func (c *cTenant) Status(ctx context.Context, req *tenant.StatusReq) (res *tenant.StatusRes, err error) {
	err = service.SysTenant().Status(ctx, &req.TenantStatusInp)
	return
}

// Export 导出租户
func (c *cTenant) Export(ctx context.Context, req *tenant.ExportReq) (res *tenant.ExportRes, err error) {
	err = service.SysTenant().Export(ctx, &req.TenantListInp)
	return
}

// Open 开通租户
func (c *cTenant) Open(ctx context.Context, req *tenant.OpenReq) (res *tenant.OpenRes, err error) {
	data, err := service.SysTenant().Open(ctx, &req.TenantOpenInp)
	if err != nil {
		return
	}

	res = new(tenant.OpenRes)
	res.TenantOpenModel = data
	return
}

// Renew 租户续期
func (c *cTenant) Renew(ctx context.Context, req *tenant.RenewReq) (res *tenant.RenewRes, err error) {
	data, err := service.SysTenant().Renew(ctx, &req.TenantRenewInp)
	if err != nil {
		return
	}

	res = new(tenant.RenewRes)
	res.TenantRenewModel = data
	return
}

// Stats 租户维度统计（平台端，G-09）
func (c *cTenant) Stats(ctx context.Context, req *tenant.StatsReq) (res *tenant.StatsRes, err error) {
	list, summary, err := service.SysTenant().Stats(ctx, &req.TenantStatsInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.TenantStatsModel{}
	}

	res = new(tenant.StatsRes)
	res.List = list
	res.Summary = summary
	return
}

// ==================== UPG-UX1：租户用户/角色运维（薄控制器透传，仅 /platform 注册） ====================

// TenantRoleList 获取目标租户角色树
func (c *cTenant) TenantRoleList(ctx context.Context, req *tenant.TenantRoleListReq) (res *tenant.TenantRoleListRes, err error) {
	data, err := service.SysTenant().TenantRoleList(ctx, &req.TenantRoleListInp)
	if err != nil {
		return
	}
	res = new(tenant.TenantRoleListRes)
	res.TenantRoleListModel = data
	return
}

// TenantRoleEdit 目标租户内新增/更新角色
func (c *cTenant) TenantRoleEdit(ctx context.Context, req *tenant.TenantRoleEditReq) (res *tenant.TenantRoleEditRes, err error) {
	err = service.SysTenant().TenantRoleEdit(ctx, &req.TenantRoleEditInp)
	return
}

// TenantRoleDelete 删除目标租户角色
func (c *cTenant) TenantRoleDelete(ctx context.Context, req *tenant.TenantRoleDeleteReq) (res *tenant.TenantRoleDeleteRes, err error) {
	err = service.SysTenant().TenantRoleDelete(ctx, &req.TenantRoleDeleteInp)
	return
}

// TenantRolePermissions 获取目标租户角色菜单权限
func (c *cTenant) TenantRolePermissions(ctx context.Context, req *tenant.TenantRolePermissionsReq) (res *tenant.TenantRolePermissionsRes, err error) {
	data, err := service.SysTenant().TenantRolePermissions(ctx, &req.TenantRolePermissionsInp)
	if err != nil {
		return
	}
	res = new(tenant.TenantRolePermissionsRes)
	res.TenantRolePermissionsModel = data
	return
}

// TenantRoleUpdatePermissions 更新目标租户角色菜单权限
func (c *cTenant) TenantRoleUpdatePermissions(ctx context.Context, req *tenant.TenantRoleUpdatePermissionsReq) (res *tenant.TenantRoleUpdatePermissionsRes, err error) {
	err = service.SysTenant().TenantRoleUpdatePermissions(ctx, &req.TenantRoleUpdatePermissionsInp)
	return
}

// TenantRoleDataScopeEdit 更新目标租户角色数据权限
func (c *cTenant) TenantRoleDataScopeEdit(ctx context.Context, req *tenant.TenantRoleDataScopeEditReq) (res *tenant.TenantRoleDataScopeEditRes, err error) {
	err = service.SysTenant().TenantRoleDataScopeEdit(ctx, &req.TenantRoleDataScopeEditInp)
	return
}

// TenantMemberList 查询目标租户成员列表
func (c *cTenant) TenantMemberList(ctx context.Context, req *tenant.TenantMemberListReq) (res *tenant.TenantMemberListRes, err error) {
	list, totalCount, err := service.SysTenant().TenantMemberList(ctx, &req.TenantMemberListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.TenantMemberListModel{}
	}
	res = new(tenant.TenantMemberListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// TenantMemberOptions 获取目标租户成员表单选项
func (c *cTenant) TenantMemberOptions(ctx context.Context, req *tenant.TenantMemberOptionsReq) (res *tenant.TenantMemberOptionsRes, err error) {
	data, err := service.SysTenant().TenantMemberOptions(ctx, &req.TenantMemberOptionsInp)
	if err != nil {
		return
	}
	res = new(tenant.TenantMemberOptionsRes)
	res.TenantMemberOptionsModel = data
	return
}

// TenantMemberEdit 目标租户内新增/更新成员
func (c *cTenant) TenantMemberEdit(ctx context.Context, req *tenant.TenantMemberEditReq) (res *tenant.TenantMemberEditRes, err error) {
	err = service.SysTenant().TenantMemberEdit(ctx, &req.TenantMemberEditInp)
	return
}

// TenantMemberStatus 更新目标租户成员状态
func (c *cTenant) TenantMemberStatus(ctx context.Context, req *tenant.TenantMemberStatusReq) (res *tenant.TenantMemberStatusRes, err error) {
	err = service.SysTenant().TenantMemberStatus(ctx, &req.TenantMemberStatusInp)
	return
}

// TenantMemberResetPwd 重置目标租户成员密码
func (c *cTenant) TenantMemberResetPwd(ctx context.Context, req *tenant.TenantMemberResetPwdReq) (res *tenant.TenantMemberResetPwdRes, err error) {
	err = service.SysTenant().TenantMemberResetPwd(ctx, &req.TenantMemberResetPwdInp)
	return
}

// TenantMemberDelete 删除目标租户成员
func (c *cTenant) TenantMemberDelete(ctx context.Context, req *tenant.TenantMemberDeleteReq) (res *tenant.TenantMemberDeleteRes, err error) {
	err = service.SysTenant().TenantMemberDelete(ctx, &req.TenantMemberDeleteInp)
	return
}

// ==================== UPG-AUTH1：租户功能授权（薄控制器透传，仅 /platform 注册） ====================

// TenantAuthModuleGroups 获取租户可授权业务模块分组
func (c *cTenant) TenantAuthModuleGroups(ctx context.Context, req *tenant.TenantAuthModuleGroupsReq) (res *tenant.TenantAuthModuleGroupsRes, err error) {
	data, err := service.SysTenant().TenantAuthModuleGroups(ctx)
	if err != nil {
		return
	}
	res = new(tenant.TenantAuthModuleGroupsRes)
	res.TenantAuthModuleGroupsModel = data
	return
}

// TenantAuthGet 获取目标租户功能授权
func (c *cTenant) TenantAuthGet(ctx context.Context, req *tenant.TenantAuthGetReq) (res *tenant.TenantAuthGetRes, err error) {
	data, err := service.SysTenant().TenantAuthGet(ctx, &req.TenantAuthGetInp)
	if err != nil {
		return
	}
	res = new(tenant.TenantAuthGetRes)
	res.TenantAuthGetModel = data
	return
}

// TenantAuthUpdate 保存目标租户功能授权
func (c *cTenant) TenantAuthUpdate(ctx context.Context, req *tenant.TenantAuthUpdateReq) (res *tenant.TenantAuthUpdateRes, err error) {
	data, err := service.SysTenant().TenantAuthUpdate(ctx, &req.TenantAuthUpdateInp)
	if err != nil {
		return
	}
	res = new(tenant.TenantAuthUpdateRes)
	res.TenantAuthUpdateModel = data
	return
}
