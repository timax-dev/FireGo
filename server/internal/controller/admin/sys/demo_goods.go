// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/demogoods"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	DemoGoods = cDemoGoods{}
)

type cDemoGoods struct{}

// List 查看测试商品列表
func (c *cDemoGoods) List(ctx context.Context, req *demogoods.ListReq) (res *demogoods.ListRes, err error) {
	list, totalCount, err := service.SysDemoGoods().List(ctx, &req.DemoGoodsListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.DemoGoodsListModel{}
	}

	res = new(demogoods.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出测试商品列表
func (c *cDemoGoods) Export(ctx context.Context, req *demogoods.ExportReq) (res *demogoods.ExportRes, err error) {
	err = service.SysDemoGoods().Export(ctx, &req.DemoGoodsListInp)
	return
}

// Edit 更新测试商品
func (c *cDemoGoods) Edit(ctx context.Context, req *demogoods.EditReq) (res *demogoods.EditRes, err error) {
	err = service.SysDemoGoods().Edit(ctx, &req.DemoGoodsEditInp)
	return
}

// MaxSort 获取测试商品最大排序
func (c *cDemoGoods) MaxSort(ctx context.Context, req *demogoods.MaxSortReq) (res *demogoods.MaxSortRes, err error) {
	data, err := service.SysDemoGoods().MaxSort(ctx, &req.DemoGoodsMaxSortInp)
	if err != nil {
		return
	}

	res = new(demogoods.MaxSortRes)
	res.DemoGoodsMaxSortModel = data
	return
}

// View 获取指定测试商品信息
func (c *cDemoGoods) View(ctx context.Context, req *demogoods.ViewReq) (res *demogoods.ViewRes, err error) {
	data, err := service.SysDemoGoods().View(ctx, &req.DemoGoodsViewInp)
	if err != nil {
		return
	}

	res = new(demogoods.ViewRes)
	res.DemoGoodsViewModel = data
	return
}

// Delete 删除测试商品
func (c *cDemoGoods) Delete(ctx context.Context, req *demogoods.DeleteReq) (res *demogoods.DeleteRes, err error) {
	err = service.SysDemoGoods().Delete(ctx, &req.DemoGoodsDeleteInp)
	return
}

// Status 更新测试商品状态
func (c *cDemoGoods) Status(ctx context.Context, req *demogoods.StatusReq) (res *demogoods.StatusRes, err error) {
	err = service.SysDemoGoods().Status(ctx, &req.DemoGoodsStatusInp)
	return
}