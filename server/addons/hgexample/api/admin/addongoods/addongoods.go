// Package addongoods
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package addongoods

import (
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/internal/model/input/form"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询插件测试商品列表
type ListReq struct {
	g.Meta `path:"/addonGoods/list" method:"get" tags:"插件测试商品" summary:"获取插件测试商品列表"`
	sysin.AddonGoodsListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.AddonGoodsListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出插件测试商品列表
type ExportReq struct {
	g.Meta `path:"/addonGoods/export" method:"get" tags:"插件测试商品" summary:"导出插件测试商品列表"`
	sysin.AddonGoodsListInp
}

type ExportRes struct{}

// ViewReq 获取插件测试商品指定信息
type ViewReq struct {
	g.Meta `path:"/addonGoods/view" method:"get" tags:"插件测试商品" summary:"获取插件测试商品指定信息"`
	sysin.AddonGoodsViewInp
}

type ViewRes struct {
	*sysin.AddonGoodsViewModel
}

// EditReq 修改/新增插件测试商品
type EditReq struct {
	g.Meta `path:"/addonGoods/edit" method:"post" tags:"插件测试商品" summary:"修改/新增插件测试商品"`
	sysin.AddonGoodsEditInp
}

type EditRes struct{}

// DeleteReq 删除插件测试商品
type DeleteReq struct {
	g.Meta `path:"/addonGoods/delete" method:"post" tags:"插件测试商品" summary:"删除插件测试商品"`
	sysin.AddonGoodsDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取插件测试商品最大排序
type MaxSortReq struct {
	g.Meta `path:"/addonGoods/maxSort" method:"get" tags:"插件测试商品" summary:"获取插件测试商品最大排序"`
	sysin.AddonGoodsMaxSortInp
}

type MaxSortRes struct {
	*sysin.AddonGoodsMaxSortModel
}

// StatusReq 更新插件测试商品状态
type StatusReq struct {
	g.Meta `path:"/addonGoods/status" method:"post" tags:"插件测试商品" summary:"更新插件测试商品状态"`
	sysin.AddonGoodsStatusInp
}

type StatusRes struct{}