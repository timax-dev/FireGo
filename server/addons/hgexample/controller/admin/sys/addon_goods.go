// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/addons/hgexample/api/admin/addongoods"
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/addons/hgexample/service"
)

var (
	AddonGoods = cAddonGoods{}
)

type cAddonGoods struct{}

// List 查看插件测试商品列表
func (c *cAddonGoods) List(ctx context.Context, req *addongoods.ListReq) (res *addongoods.ListRes, err error) {
	list, totalCount, err := service.SysAddonGoods().List(ctx, &req.AddonGoodsListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.AddonGoodsListModel{}
	}

	res = new(addongoods.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出插件测试商品列表
func (c *cAddonGoods) Export(ctx context.Context, req *addongoods.ExportReq) (res *addongoods.ExportRes, err error) {
	err = service.SysAddonGoods().Export(ctx, &req.AddonGoodsListInp)
	return
}

// Edit 更新插件测试商品
func (c *cAddonGoods) Edit(ctx context.Context, req *addongoods.EditReq) (res *addongoods.EditRes, err error) {
	err = service.SysAddonGoods().Edit(ctx, &req.AddonGoodsEditInp)
	return
}

// MaxSort 获取插件测试商品最大排序
func (c *cAddonGoods) MaxSort(ctx context.Context, req *addongoods.MaxSortReq) (res *addongoods.MaxSortRes, err error) {
	data, err := service.SysAddonGoods().MaxSort(ctx, &req.AddonGoodsMaxSortInp)
	if err != nil {
		return
	}

	res = new(addongoods.MaxSortRes)
	res.AddonGoodsMaxSortModel = data
	return
}

// View 获取指定插件测试商品信息
func (c *cAddonGoods) View(ctx context.Context, req *addongoods.ViewReq) (res *addongoods.ViewRes, err error) {
	data, err := service.SysAddonGoods().View(ctx, &req.AddonGoodsViewInp)
	if err != nil {
		return
	}

	res = new(addongoods.ViewRes)
	res.AddonGoodsViewModel = data
	return
}

// Delete 删除插件测试商品
func (c *cAddonGoods) Delete(ctx context.Context, req *addongoods.DeleteReq) (res *addongoods.DeleteRes, err error) {
	err = service.SysAddonGoods().Delete(ctx, &req.AddonGoodsDeleteInp)
	return
}

// Status 更新插件测试商品状态
func (c *cAddonGoods) Status(ctx context.Context, req *addongoods.StatusReq) (res *addongoods.StatusRes, err error) {
	err = service.SysAddonGoods().Status(ctx, &req.AddonGoodsStatusInp)
	return
}