// Package demogoods
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package demogoods

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询测试商品列表
type ListReq struct {
	g.Meta `path:"/demoGoods/list" method:"get" tags:"测试商品" summary:"获取测试商品列表"`
	sysin.DemoGoodsListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.DemoGoodsListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出测试商品列表
type ExportReq struct {
	g.Meta `path:"/demoGoods/export" method:"get" tags:"测试商品" summary:"导出测试商品列表"`
	sysin.DemoGoodsListInp
}

type ExportRes struct{}

// ViewReq 获取测试商品指定信息
type ViewReq struct {
	g.Meta `path:"/demoGoods/view" method:"get" tags:"测试商品" summary:"获取测试商品指定信息"`
	sysin.DemoGoodsViewInp
}

type ViewRes struct {
	*sysin.DemoGoodsViewModel
}

// EditReq 修改/新增测试商品
type EditReq struct {
	g.Meta `path:"/demoGoods/edit" method:"post" tags:"测试商品" summary:"修改/新增测试商品"`
	sysin.DemoGoodsEditInp
}

type EditRes struct{}

// DeleteReq 删除测试商品
type DeleteReq struct {
	g.Meta `path:"/demoGoods/delete" method:"post" tags:"测试商品" summary:"删除测试商品"`
	sysin.DemoGoodsDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取测试商品最大排序
type MaxSortReq struct {
	g.Meta `path:"/demoGoods/maxSort" method:"get" tags:"测试商品" summary:"获取测试商品最大排序"`
	sysin.DemoGoodsMaxSortInp
}

type MaxSortRes struct {
	*sysin.DemoGoodsMaxSortModel
}

// StatusReq 更新测试商品状态
type StatusReq struct {
	g.Meta `path:"/demoGoods/status" method:"post" tags:"测试商品" summary:"更新测试商品状态"`
	sysin.DemoGoodsStatusInp
}

type StatusRes struct{}