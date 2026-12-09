// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/p8crudgoods"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	P8CrudGoods = cP8CrudGoods{}
)

type cP8CrudGoods struct{}

// List 查看P8商品列表
func (c *cP8CrudGoods) List(ctx context.Context, req *p8crudgoods.ListReq) (res *p8crudgoods.ListRes, err error) {
	list, totalCount, err := service.SysP8CrudGoods().List(ctx, &req.P8CrudGoodsListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.P8CrudGoodsListModel{}
	}

	res = new(p8crudgoods.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出P8商品列表
func (c *cP8CrudGoods) Export(ctx context.Context, req *p8crudgoods.ExportReq) (res *p8crudgoods.ExportRes, err error) {
	err = service.SysP8CrudGoods().Export(ctx, &req.P8CrudGoodsListInp)
	return
}

// Edit 更新P8商品
func (c *cP8CrudGoods) Edit(ctx context.Context, req *p8crudgoods.EditReq) (res *p8crudgoods.EditRes, err error) {
	err = service.SysP8CrudGoods().Edit(ctx, &req.P8CrudGoodsEditInp)
	return
}

// MaxSort 获取P8商品最大排序
func (c *cP8CrudGoods) MaxSort(ctx context.Context, req *p8crudgoods.MaxSortReq) (res *p8crudgoods.MaxSortRes, err error) {
	data, err := service.SysP8CrudGoods().MaxSort(ctx, &req.P8CrudGoodsMaxSortInp)
	if err != nil {
		return
	}

	res = new(p8crudgoods.MaxSortRes)
	res.P8CrudGoodsMaxSortModel = data
	return
}

// View 获取指定P8商品信息
func (c *cP8CrudGoods) View(ctx context.Context, req *p8crudgoods.ViewReq) (res *p8crudgoods.ViewRes, err error) {
	data, err := service.SysP8CrudGoods().View(ctx, &req.P8CrudGoodsViewInp)
	if err != nil {
		return
	}

	res = new(p8crudgoods.ViewRes)
	res.P8CrudGoodsViewModel = data
	return
}

// Delete 删除P8商品
func (c *cP8CrudGoods) Delete(ctx context.Context, req *p8crudgoods.DeleteReq) (res *p8crudgoods.DeleteRes, err error) {
	err = service.SysP8CrudGoods().Delete(ctx, &req.P8CrudGoodsDeleteInp)
	return
}

// Status 更新P8商品状态
func (c *cP8CrudGoods) Status(ctx context.Context, req *p8crudgoods.StatusReq) (res *p8crudgoods.StatusRes, err error) {
	err = service.SysP8CrudGoods().Status(ctx, &req.P8CrudGoodsStatusInp)
	return
}