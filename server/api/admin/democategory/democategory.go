// Package democategory
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package democategory

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询测试分类树列表
type ListReq struct {
	g.Meta `path:"/demoCategory/list" method:"get" tags:"测试分类树" summary:"获取测试分类树列表"`
	sysin.DemoCategoryListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.DemoCategoryListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出测试分类树列表
type ExportReq struct {
	g.Meta `path:"/demoCategory/export" method:"get" tags:"测试分类树" summary:"导出测试分类树列表"`
	sysin.DemoCategoryListInp
}

type ExportRes struct{}

// ViewReq 获取测试分类树指定信息
type ViewReq struct {
	g.Meta `path:"/demoCategory/view" method:"get" tags:"测试分类树" summary:"获取测试分类树指定信息"`
	sysin.DemoCategoryViewInp
}

type ViewRes struct {
	*sysin.DemoCategoryViewModel
}

// EditReq 修改/新增测试分类树
type EditReq struct {
	g.Meta `path:"/demoCategory/edit" method:"post" tags:"测试分类树" summary:"修改/新增测试分类树"`
	sysin.DemoCategoryEditInp
}

type EditRes struct{}

// DeleteReq 删除测试分类树
type DeleteReq struct {
	g.Meta `path:"/demoCategory/delete" method:"post" tags:"测试分类树" summary:"删除测试分类树"`
	sysin.DemoCategoryDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取测试分类树最大排序
type MaxSortReq struct {
	g.Meta `path:"/demoCategory/maxSort" method:"get" tags:"测试分类树" summary:"获取测试分类树最大排序"`
	sysin.DemoCategoryMaxSortInp
}

type MaxSortRes struct {
	*sysin.DemoCategoryMaxSortModel
}

// StatusReq 更新测试分类树状态
type StatusReq struct {
	g.Meta `path:"/demoCategory/status" method:"post" tags:"测试分类树" summary:"更新测试分类树状态"`
	sysin.DemoCategoryStatusInp
}

type StatusRes struct{}

// TreeOptionReq 获取测试分类树关系树选项
type TreeOptionReq struct {
	g.Meta `path:"/demoCategory/treeOption" method:"get" tags:"测试分类树" summary:"获取测试分类树关系树选项"`
}

type TreeOptionRes []tree.Node