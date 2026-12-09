// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/democategory"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	DemoCategory = cDemoCategory{}
)

type cDemoCategory struct{}

// List 查看测试分类树列表
func (c *cDemoCategory) List(ctx context.Context, req *democategory.ListReq) (res *democategory.ListRes, err error) {
	list, totalCount, err := service.SysDemoCategory().List(ctx, &req.DemoCategoryListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.DemoCategoryListModel{}
	}

	res = new(democategory.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出测试分类树列表
func (c *cDemoCategory) Export(ctx context.Context, req *democategory.ExportReq) (res *democategory.ExportRes, err error) {
	err = service.SysDemoCategory().Export(ctx, &req.DemoCategoryListInp)
	return
}

// Edit 更新测试分类树
func (c *cDemoCategory) Edit(ctx context.Context, req *democategory.EditReq) (res *democategory.EditRes, err error) {
	err = service.SysDemoCategory().Edit(ctx, &req.DemoCategoryEditInp)
	return
}

// MaxSort 获取测试分类树最大排序
func (c *cDemoCategory) MaxSort(ctx context.Context, req *democategory.MaxSortReq) (res *democategory.MaxSortRes, err error) {
	data, err := service.SysDemoCategory().MaxSort(ctx, &req.DemoCategoryMaxSortInp)
	if err != nil {
		return
	}

	res = new(democategory.MaxSortRes)
	res.DemoCategoryMaxSortModel = data
	return
}

// View 获取指定测试分类树信息
func (c *cDemoCategory) View(ctx context.Context, req *democategory.ViewReq) (res *democategory.ViewRes, err error) {
	data, err := service.SysDemoCategory().View(ctx, &req.DemoCategoryViewInp)
	if err != nil {
		return
	}

	res = new(democategory.ViewRes)
	res.DemoCategoryViewModel = data
	return
}

// Delete 删除测试分类树
func (c *cDemoCategory) Delete(ctx context.Context, req *democategory.DeleteReq) (res *democategory.DeleteRes, err error) {
	err = service.SysDemoCategory().Delete(ctx, &req.DemoCategoryDeleteInp)
	return
}

// Status 更新测试分类树状态
func (c *cDemoCategory) Status(ctx context.Context, req *democategory.StatusReq) (res *democategory.StatusRes, err error) {
	err = service.SysDemoCategory().Status(ctx, &req.DemoCategoryStatusInp)
	return
}

// TreeOption 获取测试分类树关系树选项
func (c *cDemoCategory) TreeOption(ctx context.Context, req *democategory.TreeOptionReq) (res *democategory.TreeOptionRes, err error) {
	data, err := service.SysDemoCategory().TreeOption(ctx)
	if err != nil {
		return nil, err
	}

	if len(data) > 0 {
		res = (*democategory.TreeOptionRes)(&data)
	} else {
		temp := make(democategory.TreeOptionRes, 0)
		res = &temp
	}
	return
}