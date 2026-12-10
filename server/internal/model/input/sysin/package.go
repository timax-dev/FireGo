// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"context"

	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

// PackageUpdateFields 修改套餐字段过滤
type PackageUpdateFields struct {
	Name         string  `json:"name"         dc:"套餐名称"`
	Code         string  `json:"code"         dc:"套餐编码"`
	Price        float64 `json:"price"       dc:"月价"`
	DurationDays int     `json:"durationDays" dc:"默认开通天数"`
	MemberLimit  int     `json:"memberLimit"  dc:"成员数上限"`
	Sort         int     `json:"sort"         dc:"排序"`
	Status       int     `json:"status"       dc:"状态"`
	Remark       string  `json:"remark"       dc:"备注"`
	UpdatedBy    int64   `json:"updatedBy"    dc:"更新者"`
}

// PackageInsertFields 新增套餐字段过滤
type PackageInsertFields struct {
	Name         string  `json:"name"         dc:"套餐名称"`
	Code         string  `json:"code"         dc:"套餐编码"`
	Price        float64 `json:"price"       dc:"月价"`
	DurationDays int     `json:"durationDays" dc:"默认开通天数"`
	MemberLimit  int     `json:"memberLimit"  dc:"成员数上限"`
	Sort         int     `json:"sort"         dc:"排序"`
	Status       int     `json:"status"       dc:"状态"`
	Remark       string  `json:"remark"       dc:"备注"`
	CreatedBy    int64   `json:"createdBy"    dc:"创建者"`
}

// PackageEditInp 修改/新增套餐
type PackageEditInp struct {
	entity.SysPackage
}

func (in *PackageEditInp) Filter(ctx context.Context) (err error) {
	if in.Name == "" {
		return gerror.New("套餐名称不能为空")
	}
	if in.Code == "" {
		return gerror.New("套餐编码不能为空")
	}
	if in.Price < 0 {
		return gerror.New("月价不能为负")
	}
	if in.DurationDays < 0 {
		return gerror.New("默认开通天数不能为负")
	}
	if in.MemberLimit < 0 {
		return gerror.New("成员数上限不能为负")
	}
	if in.Status <= 0 {
		in.Status = consts.StatusEnabled
	}
	if !validate.InSlice(consts.StatusSlice, in.Status) {
		return gerror.New("状态不正确")
	}
	return
}

type PackageEditModel struct{}

// PackageDeleteInp 删除套餐
type PackageDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *PackageDeleteInp) Filter(ctx context.Context) (err error) { return }

type PackageDeleteModel struct{}

// PackageViewInp 获取指定套餐信息
type PackageViewInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *PackageViewInp) Filter(ctx context.Context) (err error) { return }

type PackageViewModel struct {
	entity.SysPackage
}

// PackageListInp 获取套餐列表
type PackageListInp struct {
	form.PageReq
	Id        int64         `json:"id"        dc:"套餐ID"`
	Name      string        `json:"name"      dc:"套餐名称"`
	Code      string        `json:"code"      dc:"套餐编码"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *PackageListInp) Filter(ctx context.Context) (err error) { return }

type PackageListModel struct {
	entity.SysPackage
}

// PackageExportModel 导出套餐
type PackageExportModel struct {
	Id           int64       `json:"id"           dc:"套餐ID"`
	Name         string      `json:"name"         dc:"套餐名称"`
	Code         string      `json:"code"         dc:"套餐编码"`
	Price        float64     `json:"price"        dc:"月价"`
	DurationDays int         `json:"durationDays" dc:"默认开通天数"`
	MemberLimit  int         `json:"memberLimit"  dc:"成员数上限"`
	Sort         int         `json:"sort"         dc:"排序"`
	Status       int         `json:"status"       dc:"状态"`
	Remark       string      `json:"remark"       dc:"备注"`
	CreatedAt    *gtime.Time `json:"createdAt"    dc:"创建时间"`
}

// PackageMaxSortInp 获取套餐最大排序
type PackageMaxSortInp struct{}

func (in *PackageMaxSortInp) Filter(ctx context.Context) (err error) { return }

type PackageMaxSortModel struct {
	Sort int `json:"sort" description:"排序"`
}

// PackageStatusInp 更新套餐状态
type PackageStatusInp struct {
	Id     int64 `json:"id"     v:"required#ID不能为空" dc:"ID"`
	Status int   `json:"status" dc:"状态"`
}

func (in *PackageStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		return gerror.New("ID不能为空")
	}
	if in.Status <= 0 {
		return gerror.New("状态不能为空")
	}
	if !validate.InSlice(consts.StatusSlice, in.Status) {
		return gerror.New("状态不正确")
	}
	return
}

type PackageStatusModel struct{}

// PackageOptionInp 套餐下拉选项（租户开通/编辑用）
type PackageOptionInp struct{}

func (in *PackageOptionInp) Filter(ctx context.Context) (err error) { return }

type PackageOptionModel struct {
	List []*PackageOption `json:"list" dc:"套餐选项"`
}

type PackageOption struct {
	Id           int64   `json:"id"           dc:"套餐ID"`
	Name         string  `json:"name"         dc:"套餐名称"`
	Code         string  `json:"code"         dc:"套餐编码"`
	Price        float64 `json:"price"        dc:"月价"`
	DurationDays int     `json:"durationDays" dc:"默认开通天数"`
	MemberLimit  int     `json:"memberLimit"  dc:"成员数上限"`
}

// ---- 套餐功能授权（A+ 层）----
//
// 把「套餐 → 菜单集合」固化为模板：开通租户时可直接套用，无需每次手工勾选。
// 只存菜单ID集合，具体角色仍由开通时创建（租户管理员角色），授权结果复制到 hg_admin_role_menu。

// PackageMenuGetInp 获取套餐已授权菜单
type PackageMenuGetInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"套餐ID"`
}

func (in *PackageMenuGetInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		return gerror.New("套餐ID不能为空")
	}
	return
}

// PackageMenuGetModel 套餐已授权菜单
type PackageMenuGetModel struct {
	MenuIds []int64 `json:"menuIds" dc:"已授权的菜单ID集合"`
}

// PackageMenuUpdateInp 保存套餐功能授权（全量覆盖）
type PackageMenuUpdateInp struct {
	Id      int64   `json:"id"      v:"required#套餐ID不能为空" dc:"套餐ID"`
	MenuIds []int64 `json:"menuIds" dc:"菜单ID集合；空数组表示不授权任何菜单"`
}

func (in *PackageMenuUpdateInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		return gerror.New("套餐ID不能为空")
	}
	for _, v := range in.MenuIds {
		if v <= 0 {
			return gerror.New("菜单ID不合法")
		}
	}
	return
}

type PackageMenuUpdateModel struct{}

// PackageModuleGroup 非平台域模块及其可授权菜单子树。
type PackageModuleGroup struct {
	Name       string  `json:"name"       dc:"模块编码"`
	Label      string  `json:"label"      dc:"模块名称"`
	Version    string  `json:"version"    dc:"模块版本"`
	Scope      string  `json:"scope"      dc:"归属域"`
	Brief      string  `json:"brief"      dc:"模块简介"`
	RootMenuId int64   `json:"rootMenuId" dc:"菜单根节点ID"`
	MenuIds    []int64 `json:"menuIds"    dc:"可授权菜单ID集合"`
}

// PackageSyncTenantsInp 同步套餐菜单至存量租户。
type PackageSyncTenantsInp struct {
	Id     int64 `json:"id"     v:"required#套餐ID不能为空" dc:"套餐ID"`
	DryRun bool  `json:"dryRun" dc:"仅预览影响，不写库"`
}

// PackageSyncTenantsModel 套餐存量租户同步结果。
type PackageSyncTenantsModel struct {
	PackageId          int64 `json:"packageId"          dc:"套餐ID"`
	TenantCount        int   `json:"tenantCount"        dc:"目标租户数"`
	RoleCount          int   `json:"roleCount"          dc:"命中根角色数"`
	SkippedTenantCount int   `json:"skippedTenantCount" dc:"缺失根角色而跳过的租户数"`
	AddedGrantCount    int   `json:"addedGrantCount"    dc:"新增授权数"`
	DryRun             bool  `json:"dryRun"             dc:"是否为预览"`
}
