// Package mtgoods
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package mtgoods

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询多租户商品列表
type ListReq struct {
	g.Meta `path:"/mtGoods/list" method:"get" tags:"多租户商品" summary:"获取多租户商品列表"`
	sysin.MtGoodsListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.MtGoodsListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出多租户商品列表
type ExportReq struct {
	g.Meta `path:"/mtGoods/export" method:"get" tags:"多租户商品" summary:"导出多租户商品列表"`
	sysin.MtGoodsListInp
}

type ExportRes struct{}

// ViewReq 获取多租户商品指定信息
type ViewReq struct {
	g.Meta `path:"/mtGoods/view" method:"get" tags:"多租户商品" summary:"获取多租户商品指定信息"`
	sysin.MtGoodsViewInp
}

type ViewRes struct {
	*sysin.MtGoodsViewModel
}

// EditReq 修改/新增多租户商品
type EditReq struct {
	g.Meta `path:"/mtGoods/edit" method:"post" tags:"多租户商品" summary:"修改/新增多租户商品"`
	sysin.MtGoodsEditInp
}

type EditRes struct{}

// DeleteReq 删除多租户商品
type DeleteReq struct {
	g.Meta `path:"/mtGoods/delete" method:"post" tags:"多租户商品" summary:"删除多租户商品"`
	sysin.MtGoodsDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取多租户商品最大排序
type MaxSortReq struct {
	g.Meta `path:"/mtGoods/maxSort" method:"get" tags:"多租户商品" summary:"获取多租户商品最大排序"`
	sysin.MtGoodsMaxSortInp
}

type MaxSortRes struct {
	*sysin.MtGoodsMaxSortModel
}

// StatusReq 更新多租户商品状态
type StatusReq struct {
	g.Meta `path:"/mtGoods/status" method:"post" tags:"多租户商品" summary:"更新多租户商品状态"`
	sysin.MtGoodsStatusInp
}

type StatusRes struct{}