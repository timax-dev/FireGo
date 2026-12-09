// Package p8treedept
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package p8treedept

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询P8分类树列表
type ListReq struct {
	g.Meta `path:"/p8TreeDept/list" method:"get" tags:"P8分类树" summary:"获取P8分类树列表"`
	sysin.P8TreeDeptListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.P8TreeDeptListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出P8分类树列表
type ExportReq struct {
	g.Meta `path:"/p8TreeDept/export" method:"get" tags:"P8分类树" summary:"导出P8分类树列表"`
	sysin.P8TreeDeptListInp
}

type ExportRes struct{}

// ViewReq 获取P8分类树指定信息
type ViewReq struct {
	g.Meta `path:"/p8TreeDept/view" method:"get" tags:"P8分类树" summary:"获取P8分类树指定信息"`
	sysin.P8TreeDeptViewInp
}

type ViewRes struct {
	*sysin.P8TreeDeptViewModel
}

// EditReq 修改/新增P8分类树
type EditReq struct {
	g.Meta `path:"/p8TreeDept/edit" method:"post" tags:"P8分类树" summary:"修改/新增P8分类树"`
	sysin.P8TreeDeptEditInp
}

type EditRes struct{}

// DeleteReq 删除P8分类树
type DeleteReq struct {
	g.Meta `path:"/p8TreeDept/delete" method:"post" tags:"P8分类树" summary:"删除P8分类树"`
	sysin.P8TreeDeptDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取P8分类树最大排序
type MaxSortReq struct {
	g.Meta `path:"/p8TreeDept/maxSort" method:"get" tags:"P8分类树" summary:"获取P8分类树最大排序"`
	sysin.P8TreeDeptMaxSortInp
}

type MaxSortRes struct {
	*sysin.P8TreeDeptMaxSortModel
}

// StatusReq 更新P8分类树状态
type StatusReq struct {
	g.Meta `path:"/p8TreeDept/status" method:"post" tags:"P8分类树" summary:"更新P8分类树状态"`
	sysin.P8TreeDeptStatusInp
}

type StatusRes struct{}

// TreeOptionReq 获取P8分类树关系树选项
type TreeOptionReq struct {
	g.Meta `path:"/p8TreeDept/treeOption" method:"get" tags:"P8分类树" summary:"获取P8分类树关系树选项"`
}

type TreeOptionRes []tree.Node