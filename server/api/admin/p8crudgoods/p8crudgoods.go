// Package p8crudgoods
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package p8crudgoods

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询P8商品列表
type ListReq struct {
	g.Meta `path:"/p8CrudGoods/list" method:"get" tags:"P8商品" summary:"获取P8商品列表"`
	sysin.P8CrudGoodsListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.P8CrudGoodsListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出P8商品列表
type ExportReq struct {
	g.Meta `path:"/p8CrudGoods/export" method:"get" tags:"P8商品" summary:"导出P8商品列表"`
	sysin.P8CrudGoodsListInp
}

type ExportRes struct{}

// ViewReq 获取P8商品指定信息
type ViewReq struct {
	g.Meta `path:"/p8CrudGoods/view" method:"get" tags:"P8商品" summary:"获取P8商品指定信息"`
	sysin.P8CrudGoodsViewInp
}

type ViewRes struct {
	*sysin.P8CrudGoodsViewModel
}

// EditReq 修改/新增P8商品
type EditReq struct {
	g.Meta `path:"/p8CrudGoods/edit" method:"post" tags:"P8商品" summary:"修改/新增P8商品"`
	sysin.P8CrudGoodsEditInp
}

type EditRes struct{}

// DeleteReq 删除P8商品
type DeleteReq struct {
	g.Meta `path:"/p8CrudGoods/delete" method:"post" tags:"P8商品" summary:"删除P8商品"`
	sysin.P8CrudGoodsDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取P8商品最大排序
type MaxSortReq struct {
	g.Meta `path:"/p8CrudGoods/maxSort" method:"get" tags:"P8商品" summary:"获取P8商品最大排序"`
	sysin.P8CrudGoodsMaxSortInp
}

type MaxSortRes struct {
	*sysin.P8CrudGoodsMaxSortModel
}

// StatusReq 更新P8商品状态
type StatusReq struct {
	g.Meta `path:"/p8CrudGoods/status" method:"post" tags:"P8商品" summary:"更新P8商品状态"`
	sysin.P8CrudGoodsStatusInp
}

type StatusRes struct{}