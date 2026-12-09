// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/p8crudmulti"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	P8CrudMulti = cP8CrudMulti{}
)

type cP8CrudMulti struct{}

// List 查看P8多条件列表
func (c *cP8CrudMulti) List(ctx context.Context, req *p8crudmulti.ListReq) (res *p8crudmulti.ListRes, err error) {
	list, totalCount, err := service.SysP8CrudMulti().List(ctx, &req.P8CrudMultiListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.P8CrudMultiListModel{}
	}

	res = new(p8crudmulti.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出P8多条件列表
func (c *cP8CrudMulti) Export(ctx context.Context, req *p8crudmulti.ExportReq) (res *p8crudmulti.ExportRes, err error) {
	err = service.SysP8CrudMulti().Export(ctx, &req.P8CrudMultiListInp)
	return
}

// Edit 更新P8多条件
func (c *cP8CrudMulti) Edit(ctx context.Context, req *p8crudmulti.EditReq) (res *p8crudmulti.EditRes, err error) {
	err = service.SysP8CrudMulti().Edit(ctx, &req.P8CrudMultiEditInp)
	return
}

// MaxSort 获取P8多条件最大排序
func (c *cP8CrudMulti) MaxSort(ctx context.Context, req *p8crudmulti.MaxSortReq) (res *p8crudmulti.MaxSortRes, err error) {
	data, err := service.SysP8CrudMulti().MaxSort(ctx, &req.P8CrudMultiMaxSortInp)
	if err != nil {
		return
	}

	res = new(p8crudmulti.MaxSortRes)
	res.P8CrudMultiMaxSortModel = data
	return
}

// View 获取指定P8多条件信息
func (c *cP8CrudMulti) View(ctx context.Context, req *p8crudmulti.ViewReq) (res *p8crudmulti.ViewRes, err error) {
	data, err := service.SysP8CrudMulti().View(ctx, &req.P8CrudMultiViewInp)
	if err != nil {
		return
	}

	res = new(p8crudmulti.ViewRes)
	res.P8CrudMultiViewModel = data
	return
}

// Delete 删除P8多条件
func (c *cP8CrudMulti) Delete(ctx context.Context, req *p8crudmulti.DeleteReq) (res *p8crudmulti.DeleteRes, err error) {
	err = service.SysP8CrudMulti().Delete(ctx, &req.P8CrudMultiDeleteInp)
	return
}

// Status 更新P8多条件状态
func (c *cP8CrudMulti) Status(ctx context.Context, req *p8crudmulti.StatusReq) (res *p8crudmulti.StatusRes, err error) {
	err = service.SysP8CrudMulti().Status(ctx, &req.P8CrudMultiStatusInp)
	return
}