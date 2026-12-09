// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/api/admin/mtgoods"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

var (
	MtGoods = cMtGoods{}
)

type cMtGoods struct{}

// List 查看多租户商品列表
func (c *cMtGoods) List(ctx context.Context, req *mtgoods.ListReq) (res *mtgoods.ListRes, err error) {
	list, totalCount, err := service.SysMtGoods().List(ctx, &req.MtGoodsListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.MtGoodsListModel{}
	}

	res = new(mtgoods.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出多租户商品列表
func (c *cMtGoods) Export(ctx context.Context, req *mtgoods.ExportReq) (res *mtgoods.ExportRes, err error) {
	err = service.SysMtGoods().Export(ctx, &req.MtGoodsListInp)
	return
}

// Edit 更新多租户商品
func (c *cMtGoods) Edit(ctx context.Context, req *mtgoods.EditReq) (res *mtgoods.EditRes, err error) {
	err = service.SysMtGoods().Edit(ctx, &req.MtGoodsEditInp)
	return
}

// MaxSort 获取多租户商品最大排序
func (c *cMtGoods) MaxSort(ctx context.Context, req *mtgoods.MaxSortReq) (res *mtgoods.MaxSortRes, err error) {
	data, err := service.SysMtGoods().MaxSort(ctx, &req.MtGoodsMaxSortInp)
	if err != nil {
		return
	}

	res = new(mtgoods.MaxSortRes)
	res.MtGoodsMaxSortModel = data
	return
}

// View 获取指定多租户商品信息
func (c *cMtGoods) View(ctx context.Context, req *mtgoods.ViewReq) (res *mtgoods.ViewRes, err error) {
	data, err := service.SysMtGoods().View(ctx, &req.MtGoodsViewInp)
	if err != nil {
		return
	}

	res = new(mtgoods.ViewRes)
	res.MtGoodsViewModel = data
	return
}

// Delete 删除多租户商品
func (c *cMtGoods) Delete(ctx context.Context, req *mtgoods.DeleteReq) (res *mtgoods.DeleteRes, err error) {
	err = service.SysMtGoods().Delete(ctx, &req.MtGoodsDeleteInp)
	return
}

// Status 更新多租户商品状态
func (c *cMtGoods) Status(ctx context.Context, req *mtgoods.StatusReq) (res *mtgoods.StatusRes, err error) {
	err = service.SysMtGoods().Status(ctx, &req.MtGoodsStatusInp)
	return
}