// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"

	"hotgo/api/admin/package"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	Package = cPackage{}
)

type cPackage struct{}

// List 查看套餐列表
func (c *cPackage) List(ctx context.Context, req *packageapi.ListReq) (res *packageapi.ListRes, err error) {
	list, totalCount, err := service.SysPackage().List(ctx, &req.PackageListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.PackageListModel{}
	}
	res = new(packageapi.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出套餐
func (c *cPackage) Export(ctx context.Context, req *packageapi.ExportReq) (res *packageapi.ExportRes, err error) {
	err = service.SysPackage().Export(ctx, &req.PackageListInp)
	return
}

// View 获取套餐指定信息
func (c *cPackage) View(ctx context.Context, req *packageapi.ViewReq) (res *packageapi.ViewRes, err error) {
	data, err := service.SysPackage().View(ctx, &req.PackageViewInp)
	if err != nil {
		return
	}
	res = new(packageapi.ViewRes)
	res.PackageViewModel = data
	return
}

// Edit 修改/新增套餐
func (c *cPackage) Edit(ctx context.Context, req *packageapi.EditReq) (res *packageapi.EditRes, err error) {
	if err = service.SysPackage().Edit(ctx, &req.PackageEditInp); err != nil {
		return
	}
	res = &packageapi.EditRes{Id: req.Id}
	return
}

// Delete 删除套餐
func (c *cPackage) Delete(ctx context.Context, req *packageapi.DeleteReq) (res *packageapi.DeleteRes, err error) {
	err = service.SysPackage().Delete(ctx, &req.PackageDeleteInp)
	return
}

// Status 更新套餐状态
func (c *cPackage) Status(ctx context.Context, req *packageapi.StatusReq) (res *packageapi.StatusRes, err error) {
	err = service.SysPackage().Status(ctx, &req.PackageStatusInp)
	return
}

// MaxSort 获取套餐最大排序
func (c *cPackage) MaxSort(ctx context.Context, req *packageapi.MaxSortReq) (res *packageapi.MaxSortRes, err error) {
	data, err := service.SysPackage().MaxSort(ctx, &req.PackageMaxSortInp)
	if err != nil {
		return
	}
	res = new(packageapi.MaxSortRes)
	res.PackageMaxSortModel = data
	return
}

// Option 套餐下拉选项
func (c *cPackage) Option(ctx context.Context, req *packageapi.OptionReq) (res *packageapi.OptionRes, err error) {
	data, err := service.SysPackage().Option(ctx, &req.PackageOptionInp)
	if err != nil {
		return
	}
	res = new(packageapi.OptionRes)
	res.PackageOptionModel = data
	return
}

// MenuIds 获取套餐已授权菜单
func (c *cPackage) MenuIds(ctx context.Context, req *packageapi.MenuIdsReq) (res *packageapi.MenuIdsRes, err error) {
	data, err := service.SysPackage().GetMenuIds(ctx, &req.PackageMenuGetInp)
	if err != nil {
		return
	}
	res = new(packageapi.MenuIdsRes)
	res.PackageMenuGetModel = data
	return
}

// UpdateMenuIds 保存套餐功能授权
func (c *cPackage) UpdateMenuIds(ctx context.Context, req *packageapi.UpdateMenuIdsReq) (res *packageapi.UpdateMenuIdsRes, err error) {
	if err = service.SysPackage().UpdateMenuIds(ctx, &req.PackageMenuUpdateInp); err != nil {
		return
	}
	res = new(packageapi.UpdateMenuIdsRes)
	return
}

// ModuleGroups 获取套餐模块菜单分组
func (c *cPackage) ModuleGroups(ctx context.Context, req *packageapi.ModuleGroupsReq) (res *packageapi.ModuleGroupsRes, err error) {
	list, err := service.SysPackage().ModuleGroups(ctx)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.PackageModuleGroup{}
	}
	res = new(packageapi.ModuleGroupsRes)
	res.List = list
	return
}

// SyncToTenants 同步套餐菜单至存量租户
func (c *cPackage) SyncToTenants(ctx context.Context, req *packageapi.SyncToTenantsReq) (res *packageapi.SyncToTenantsRes, err error) {
	data, err := service.SysPackage().SyncToTenants(ctx, &req.PackageSyncTenantsInp)
	if err != nil {
		return
	}
	res = new(packageapi.SyncToTenantsRes)
	res.PackageSyncTenantsModel = data
	return
}
