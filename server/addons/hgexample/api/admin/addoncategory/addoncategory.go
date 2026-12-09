// Package addoncategory
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package addoncategory

import (
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/internal/model/input/form"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询插件测试分类列表
type ListReq struct {
	g.Meta `path:"/addonCategory/list" method:"get" tags:"插件测试分类" summary:"获取插件测试分类列表"`
	sysin.AddonCategoryListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.AddonCategoryListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出插件测试分类列表
type ExportReq struct {
	g.Meta `path:"/addonCategory/export" method:"get" tags:"插件测试分类" summary:"导出插件测试分类列表"`
	sysin.AddonCategoryListInp
}

type ExportRes struct{}

// ViewReq 获取插件测试分类指定信息
type ViewReq struct {
	g.Meta `path:"/addonCategory/view" method:"get" tags:"插件测试分类" summary:"获取插件测试分类指定信息"`
	sysin.AddonCategoryViewInp
}

type ViewRes struct {
	*sysin.AddonCategoryViewModel
}

// EditReq 修改/新增插件测试分类
type EditReq struct {
	g.Meta `path:"/addonCategory/edit" method:"post" tags:"插件测试分类" summary:"修改/新增插件测试分类"`
	sysin.AddonCategoryEditInp
}

type EditRes struct{}

// DeleteReq 删除插件测试分类
type DeleteReq struct {
	g.Meta `path:"/addonCategory/delete" method:"post" tags:"插件测试分类" summary:"删除插件测试分类"`
	sysin.AddonCategoryDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取插件测试分类最大排序
type MaxSortReq struct {
	g.Meta `path:"/addonCategory/maxSort" method:"get" tags:"插件测试分类" summary:"获取插件测试分类最大排序"`
	sysin.AddonCategoryMaxSortInp
}

type MaxSortRes struct {
	*sysin.AddonCategoryMaxSortModel
}

// StatusReq 更新插件测试分类状态
type StatusReq struct {
	g.Meta `path:"/addonCategory/status" method:"post" tags:"插件测试分类" summary:"更新插件测试分类状态"`
	sysin.AddonCategoryStatusInp
}

type StatusRes struct{}

// TreeOptionReq 获取插件测试分类关系树选项
type TreeOptionReq struct {
	g.Meta `path:"/addonCategory/treeOption" method:"get" tags:"插件测试分类" summary:"获取插件测试分类关系树选项"`
}

type TreeOptionRes []tree.Node