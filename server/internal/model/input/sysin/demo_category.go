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

// DemoCategoryUpdateFields 修改测试分类树字段过滤
type DemoCategoryUpdateFields struct {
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

// DemoCategoryInsertFields 新增测试分类树字段过滤
type DemoCategoryInsertFields struct {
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

// DemoCategoryEditInp 修改/新增测试分类树
type DemoCategoryEditInp struct {
	entity.TestTreeDept
}

func (in *DemoCategoryEditInp) Filter(ctx context.Context) (err error) {
	// 验证分类名
	if err := g.Validator().Rules("required").Data(in.Name).Messages("分类名不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type DemoCategoryEditModel struct{}

// DemoCategoryDeleteInp 删除测试分类树
type DemoCategoryDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *DemoCategoryDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoCategoryDeleteModel struct{}

// DemoCategoryViewInp 获取指定测试分类树信息
type DemoCategoryViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *DemoCategoryViewInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoCategoryViewModel struct {
	entity.TestTreeDept
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// DemoCategoryListInp 获取测试分类树列表
type DemoCategoryListInp struct {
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

func (in *DemoCategoryListInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoCategoryListModel struct {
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

// DemoCategoryExportModel 导出测试分类树
type DemoCategoryExportModel struct {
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

// DemoCategoryMaxSortInp 获取测试分类树最大排序
type DemoCategoryMaxSortInp struct{}

func (in *DemoCategoryMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoCategoryMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// DemoCategoryStatusInp 更新测试分类树状态
type DemoCategoryStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *DemoCategoryStatusInp) Filter(ctx context.Context) (err error) {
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

type DemoCategoryStatusModel struct{}

// DemoCategoryTreeOption 关系树选项
type DemoCategoryTreeOption struct {
	Id   int    `json:"id"   dc:"ID"`
	Pid  int    `json:"pid"  dc:"上级ID"`
	Name string `json:"name" dc:"分类名"`

	Children []tree.Node `json:"children"  dc:"子节点"`
}

// ID 获取节点ID
func (t *DemoCategoryTreeOption) ID() int64 {
	return gconv.Int64(t.Id)
}

// PID 获取父级节点ID
func (t *DemoCategoryTreeOption) PID() int64 {
	return gconv.Int64(t.Pid)
}

// SetChildren 设置子节点数据
func (t *DemoCategoryTreeOption) SetChildren(children []tree.Node) {
	t.Children = children
}