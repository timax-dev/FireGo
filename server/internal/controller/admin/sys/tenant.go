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
