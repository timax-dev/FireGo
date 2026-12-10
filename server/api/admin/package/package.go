// Package package
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package packageapi

import (
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询套餐列表
type ListReq struct {
	g.Meta `path:"/package/list" method:"get" tags:"套餐" summary:"获取套餐列表"`
	sysin.PackageListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.PackageListModel `json:"list" dc:"数据列表"`
}

// ExportReq 导出套餐
type ExportReq struct {
	g.Meta `path:"/package/export" method:"get" tags:"套餐" summary:"导出套餐"`
	sysin.PackageListInp
}

type ExportRes struct{}

// ViewReq 获取套餐指定信息
type ViewReq struct {
	g.Meta `path:"/package/view" method:"get" tags:"套餐" summary:"获取套餐指定信息"`
	sysin.PackageViewInp
}

type ViewRes struct {
	*sysin.PackageViewModel
}

// EditReq 修改/新增套餐
type EditReq struct {
	g.Meta `path:"/package/edit" method:"post" tags:"套餐" summary:"修改/新增套餐"`
	sysin.PackageEditInp
}

// EditRes 返回套餐ID：新增时前端需要它紧接着保存「功能授权」，
// 否则只能按编码回查，多一次往返且并发下不可靠。
type EditRes struct {
	Id int64 `json:"id" dc:"套餐ID"`
}

// DeleteReq 删除套餐
type DeleteReq struct {
	g.Meta `path:"/package/delete" method:"post" tags:"套餐" summary:"删除套餐"`
	sysin.PackageDeleteInp
}

type DeleteRes struct{}

// StatusReq 更新套餐状态
type StatusReq struct {
	g.Meta `path:"/package/status" method:"post" tags:"套餐" summary:"更新套餐状态"`
	sysin.PackageStatusInp
}

type StatusRes struct{}

// MaxSortReq 获取套餐最大排序
type MaxSortReq struct {
	g.Meta `path:"/package/maxSort" method:"get" tags:"套餐" summary:"获取套餐最大排序"`
	sysin.PackageMaxSortInp
}

type MaxSortRes struct {
	*sysin.PackageMaxSortModel
}

// OptionReq 套餐下拉选项
type OptionReq struct {
	g.Meta `path:"/package/option" method:"get" tags:"套餐" summary:"获取套餐下拉选项"`
	sysin.PackageOptionInp
}

type OptionRes struct {
	*sysin.PackageOptionModel
}

// MenuIdsReq 获取套餐已授权菜单
type MenuIdsReq struct {
	g.Meta `path:"/package/menuIds" method:"get" tags:"套餐" summary:"获取套餐功能授权"`
	sysin.PackageMenuGetInp
}

type MenuIdsRes struct {
	*sysin.PackageMenuGetModel
}

// UpdateMenuIdsReq 保存套餐功能授权
type UpdateMenuIdsReq struct {
	g.Meta `path:"/package/updateMenuIds" method:"post" tags:"套餐" summary:"保存套餐功能授权"`
	sysin.PackageMenuUpdateInp
}

type UpdateMenuIdsRes struct{}

// ModuleGroupsReq 获取套餐模块菜单分组
type ModuleGroupsReq struct {
	g.Meta `path:"/package/moduleGroups" method:"get" tags:"套餐" summary:"获取套餐模块菜单分组"`
}

type ModuleGroupsRes struct {
	List []*sysin.PackageModuleGroup `json:"list" dc:"模块菜单分组"`
}

// SyncToTenantsReq 同步套餐菜单至存量租户
type SyncToTenantsReq struct {
	g.Meta `path:"/package/syncToTenants" method:"post" tags:"套餐" summary:"同步套餐菜单至存量租户"`
	sysin.PackageSyncTenantsInp
}

type SyncToTenantsRes struct {
	*sysin.PackageSyncTenantsModel
}
