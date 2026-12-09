// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sysin

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/utility/tree"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// AddonCategoryUpdateFields 修改插件测试分类字段过滤
type AddonCategoryUpdateFields struct {
	Pid        int    `json:"pid"        dc:"上级ID"`
	Level      int    `json:"level"      dc:"层级"`
	Tree       string `json:"tree"       dc:"关系树"`
	TenantId   int    `json:"tenantId"   dc:"租户ID"`
	MerchantId int    `json:"merchantId" dc:"商户ID"`
	UserId     int    `json:"userId"     dc:"用户ID"`
	Name       string `json:"name"       dc:"分类名"`
	Sort       int    `json:"sort"       dc:"排序"`
	Status     int    `json:"status"     dc:"状态"`
	UpdatedBy  int    `json:"updatedBy"  dc:"更新者"`
}

// AddonCategoryInsertFields 新增插件测试分类字段过滤
type AddonCategoryInsertFields struct {
	Pid        int    `json:"pid"        dc:"上级ID"`
	Level      int    `json:"level"      dc:"层级"`
	Tree       string `json:"tree"       dc:"关系树"`
	TenantId   int    `json:"tenantId"   dc:"租户ID"`
	MerchantId int    `json:"merchantId" dc:"商户ID"`
	UserId     int    `json:"userId"     dc:"用户ID"`
	Name       string `json:"name"       dc:"分类名"`
	Sort       int    `json:"sort"       dc:"排序"`
	Status     int    `json:"status"     dc:"状态"`
	CreatedBy  int    `json:"createdBy"  dc:"创建者"`
}

// AddonCategoryEditInp 修改/新增插件测试分类
type AddonCategoryEditInp struct {
	entity.TestTreeDept
}

func (in *AddonCategoryEditInp) Filter(ctx context.Context) (err error) {
	// 验证分类名
	if err := g.Validator().Rules("required").Data(in.Name).Messages("分类名不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type AddonCategoryEditModel struct{}

// AddonCategoryDeleteInp 删除插件测试分类
type AddonCategoryDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *AddonCategoryDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonCategoryDeleteModel struct{}

// AddonCategoryViewInp 获取指定插件测试分类信息
type AddonCategoryViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *AddonCategoryViewInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonCategoryViewModel struct {
	entity.TestTreeDept
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// AddonCategoryListInp 获取插件测试分类列表
type AddonCategoryListInp struct {
	form.PageReq
	Pid       int           `json:"pid"       dc:"上级ID"`
	Name      string        `json:"name"      dc:"分类名"`
	Sort      int           `json:"sort"      dc:"排序"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedBy string        `json:"createdBy" dc:"创建者"`
	UpdatedBy string        `json:"updatedBy" dc:"更新者"`
	DeletedBy string        `json:"deletedBy" dc:"删除者"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time   `json:"updatedAt" dc:"更新时间"`
}

func (in *AddonCategoryListInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonCategoryListModel struct {
	Id             int               `json:"id"             dc:"ID"`
	Pid            int               `json:"pid"            dc:"上级ID"`
	Name           string            `json:"name"           dc:"分类名"`
	Sort           int               `json:"sort"           dc:"排序"`
	Status         int               `json:"status"         dc:"状态"`
	CreatedBy      int               `json:"createdBy"      dc:"创建者"`
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBy      int               `json:"updatedBy"      dc:"更新者"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBy      int               `json:"deletedBy"      dc:"删除者"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
	CreatedAt      *gtime.Time       `json:"createdAt"      dc:"创建时间"`
	UpdatedAt      *gtime.Time       `json:"updatedAt"      dc:"更新时间"`
}

// AddonCategoryExportModel 导出插件测试分类
type AddonCategoryExportModel struct {
	Pid       int         `json:"pid"       dc:"上级ID"`
	Name      string      `json:"name"      dc:"分类名"`
	Sort      int         `json:"sort"      dc:"排序"`
	Status    int         `json:"status"    dc:"状态"`
	CreatedBy int         `json:"createdBy" dc:"创建者"`
	UpdatedBy int         `json:"updatedBy" dc:"更新者"`
	DeletedBy int         `json:"deletedBy" dc:"删除者"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"更新时间"`
}

// AddonCategoryMaxSortInp 获取插件测试分类最大排序
type AddonCategoryMaxSortInp struct{}

func (in *AddonCategoryMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonCategoryMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// AddonCategoryStatusInp 更新插件测试分类状态
type AddonCategoryStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *AddonCategoryStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("ID不能为空")
		return
	}

	if in.Status <= 0 {
		err = gerror.New("状态不能为空")
		return
	}

	if !validate.InSlice(consts.StatusSlice, in.Status) {
		err = gerror.New("状态不正确")
		return
	}
	return
}

type AddonCategoryStatusModel struct{}

// AddonCategoryTreeOption 关系树选项
type AddonCategoryTreeOption struct {
	Id   int    `json:"id"   dc:"ID"`
	Pid  int    `json:"pid"  dc:"上级ID"`
	Name string `json:"name" dc:"分类名"`

	Children []tree.Node `json:"children"  dc:"子节点"`
}

// ID 获取节点ID
func (t *AddonCategoryTreeOption) ID() int64 {
	return gconv.Int64(t.Id)
}

// PID 获取父级节点ID
func (t *AddonCategoryTreeOption) PID() int64 {
	return gconv.Int64(t.Pid)
}

// SetChildren 设置子节点数据
func (t *AddonCategoryTreeOption) SetChildren(children []tree.Node) {
	t.Children = children
}