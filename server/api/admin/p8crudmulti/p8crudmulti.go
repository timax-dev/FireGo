// Package p8crudmulti
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package p8crudmulti

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询P8多条件列表
type ListReq struct {
	g.Meta `path:"/p8CrudMulti/list" method:"get" tags:"P8多条件" summary:"获取P8多条件列表"`
	sysin.P8CrudMultiListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.P8CrudMultiListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出P8多条件列表
type ExportReq struct {
	g.Meta `path:"/p8CrudMulti/export" method:"get" tags:"P8多条件" summary:"导出P8多条件列表"`
	sysin.P8CrudMultiListInp
}

type ExportRes struct{}

// ViewReq 获取P8多条件指定信息
type ViewReq struct {
	g.Meta `path:"/p8CrudMulti/view" method:"get" tags:"P8多条件" summary:"获取P8多条件指定信息"`
	sysin.P8CrudMultiViewInp
}

type ViewRes struct {
	*sysin.P8CrudMultiViewModel
}

// EditReq 修改/新增P8多条件
type EditReq struct {
	g.Meta `path:"/p8CrudMulti/edit" method:"post" tags:"P8多条件" summary:"修改/新增P8多条件"`
	sysin.P8CrudMultiEditInp
}

type EditRes struct{}

// DeleteReq 删除P8多条件
type DeleteReq struct {
	g.Meta `path:"/p8CrudMulti/delete" method:"post" tags:"P8多条件" summary:"删除P8多条件"`
	sysin.P8CrudMultiDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 获取P8多条件最大排序
type MaxSortReq struct {
	g.Meta `path:"/p8CrudMulti/maxSort" method:"get" tags:"P8多条件" summary:"获取P8多条件最大排序"`
	sysin.P8CrudMultiMaxSortInp
}

type MaxSortRes struct {
	*sysin.P8CrudMultiMaxSortModel
}

// StatusReq 更新P8多条件状态
type StatusReq struct {
	g.Meta `path:"/p8CrudMulti/status" method:"post" tags:"P8多条件" summary:"更新P8多条件状态"`
	sysin.P8CrudMultiStatusInp
}

type StatusRes struct{}