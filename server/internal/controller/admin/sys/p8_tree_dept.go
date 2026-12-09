// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/p8treedept"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	P8TreeDept = cP8TreeDept{}
)

type cP8TreeDept struct{}

// List 查看P8分类树列表
func (c *cP8TreeDept) List(ctx context.Context, req *p8treedept.ListReq) (res *p8treedept.ListRes, err error) {
	list, totalCount, err := service.SysP8TreeDept().List(ctx, &req.P8TreeDeptListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.P8TreeDeptListModel{}
	}

	res = new(p8treedept.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出P8分类树列表
func (c *cP8TreeDept) Export(ctx context.Context, req *p8treedept.ExportReq) (res *p8treedept.ExportRes, err error) {
	err = service.SysP8TreeDept().Export(ctx, &req.P8TreeDeptListInp)
	return
}

// Edit 更新P8分类树
func (c *cP8TreeDept) Edit(ctx context.Context, req *p8treedept.EditReq) (res *p8treedept.EditRes, err error) {
	err = service.SysP8TreeDept().Edit(ctx, &req.P8TreeDeptEditInp)
	return
}

// MaxSort 获取P8分类树最大排序
func (c *cP8TreeDept) MaxSort(ctx context.Context, req *p8treedept.MaxSortReq) (res *p8treedept.MaxSortRes, err error) {
	data, err := service.SysP8TreeDept().MaxSort(ctx, &req.P8TreeDeptMaxSortInp)
	if err != nil {
		return
	}

	res = new(p8treedept.MaxSortRes)
	res.P8TreeDeptMaxSortModel = data
	return
}

// View 获取指定P8分类树信息
func (c *cP8TreeDept) View(ctx context.Context, req *p8treedept.ViewReq) (res *p8treedept.ViewRes, err error) {
	data, err := service.SysP8TreeDept().View(ctx, &req.P8TreeDeptViewInp)
	if err != nil {
		return
	}

	res = new(p8treedept.ViewRes)
	res.P8TreeDeptViewModel = data
	return
}

// Delete 删除P8分类树
func (c *cP8TreeDept) Delete(ctx context.Context, req *p8treedept.DeleteReq) (res *p8treedept.DeleteRes, err error) {
	err = service.SysP8TreeDept().Delete(ctx, &req.P8TreeDeptDeleteInp)
	return
}

// Status 更新P8分类树状态
func (c *cP8TreeDept) Status(ctx context.Context, req *p8treedept.StatusReq) (res *p8treedept.StatusRes, err error) {
	err = service.SysP8TreeDept().Status(ctx, &req.P8TreeDeptStatusInp)
	return
}

// TreeOption 获取P8分类树关系树选项
func (c *cP8TreeDept) TreeOption(ctx context.Context, req *p8treedept.TreeOptionReq) (res *p8treedept.TreeOptionRes, err error) {
	data, err := service.SysP8TreeDept().TreeOption(ctx)
	if err != nil {
		return nil, err
	}

	if len(data) > 0 {
		res = (*p8treedept.TreeOptionRes)(&data)
	} else {
		temp := make(p8treedept.TreeOptionRes, 0)
		res = &temp
	}
	return
}