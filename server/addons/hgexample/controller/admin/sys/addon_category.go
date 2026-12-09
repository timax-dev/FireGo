// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"hotgo/addons/hgexample/api/admin/addoncategory"
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/addons/hgexample/service"
)

var (
	AddonCategory = cAddonCategory{}
)

type cAddonCategory struct{}

// List 查看插件测试分类列表
func (c *cAddonCategory) List(ctx context.Context, req *addoncategory.ListReq) (res *addoncategory.ListRes, err error) {
	list, totalCount, err := service.SysAddonCategory().List(ctx, &req.AddonCategoryListInp)
	if err != nil {
		return
	}

	if list == nil {
		list = []*sysin.AddonCategoryListModel{}
	}

	res = new(addoncategory.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// Export 导出插件测试分类列表
func (c *cAddonCategory) Export(ctx context.Context, req *addoncategory.ExportReq) (res *addoncategory.ExportRes, err error) {
	err = service.SysAddonCategory().Export(ctx, &req.AddonCategoryListInp)
	return
}

// Edit 更新插件测试分类
func (c *cAddonCategory) Edit(ctx context.Context, req *addoncategory.EditReq) (res *addoncategory.EditRes, err error) {
	err = service.SysAddonCategory().Edit(ctx, &req.AddonCategoryEditInp)
	return
}

// MaxSort 获取插件测试分类最大排序
func (c *cAddonCategory) MaxSort(ctx context.Context, req *addoncategory.MaxSortReq) (res *addoncategory.MaxSortRes, err error) {
	data, err := service.SysAddonCategory().MaxSort(ctx, &req.AddonCategoryMaxSortInp)
	if err != nil {
		return
	}

	res = new(addoncategory.MaxSortRes)
	res.AddonCategoryMaxSortModel = data
	return
}

// View 获取指定插件测试分类信息
func (c *cAddonCategory) View(ctx context.Context, req *addoncategory.ViewReq) (res *addoncategory.ViewRes, err error) {
	data, err := service.SysAddonCategory().View(ctx, &req.AddonCategoryViewInp)
	if err != nil {
		return
	}

	res = new(addoncategory.ViewRes)
	res.AddonCategoryViewModel = data
	return
}

// Delete 删除插件测试分类
func (c *cAddonCategory) Delete(ctx context.Context, req *addoncategory.DeleteReq) (res *addoncategory.DeleteRes, err error) {
	err = service.SysAddonCategory().Delete(ctx, &req.AddonCategoryDeleteInp)
	return
}

// Status 更新插件测试分类状态
func (c *cAddonCategory) Status(ctx context.Context, req *addoncategory.StatusReq) (res *addoncategory.StatusRes, err error) {
	err = service.SysAddonCategory().Status(ctx, &req.AddonCategoryStatusInp)
	return
}

// TreeOption 获取插件测试分类关系树选项
func (c *cAddonCategory) TreeOption(ctx context.Context, req *addoncategory.TreeOptionReq) (res *addoncategory.TreeOptionRes, err error) {
	data, err := service.SysAddonCategory().TreeOption(ctx)
	if err != nil {
		return nil, err
	}

	if len(data) > 0 {
		res = (*addoncategory.TreeOptionRes)(&data)
	} else {
		temp := make(addoncategory.TreeOptionRes, 0)
		res = &temp
	}
	return
}