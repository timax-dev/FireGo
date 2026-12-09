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

// P8TreeDeptUpdateFields 修改P8分类树字段过滤
type P8TreeDeptUpdateFields struct {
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

// P8TreeDeptInsertFields 新增P8分类树字段过滤
type P8TreeDeptInsertFields struct {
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

// P8TreeDeptEditInp 修改/新增P8分类树
type P8TreeDeptEditInp struct {
	entity.TestTreeDept
}

func (in *P8TreeDeptEditInp) Filter(ctx context.Context) (err error) {
	// 验证分类名
	if err := g.Validator().Rules("required").Data(in.Name).Messages("分类名不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type P8TreeDeptEditModel struct{}

// P8TreeDeptDeleteInp 删除P8分类树
type P8TreeDeptDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8TreeDeptDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type P8TreeDeptDeleteModel struct{}

// P8TreeDeptViewInp 获取指定P8分类树信息
type P8TreeDeptViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8TreeDeptViewInp) Filter(ctx context.Context) (err error) {
	return
}

type P8TreeDeptViewModel struct {
	entity.TestTreeDept
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// P8TreeDeptListInp 获取P8分类树列表
type P8TreeDeptListInp struct {
	form.PageReq
	Id        int           `json:"id"        dc:"ID"`
	Pid       int           `json:"pid"       dc:"上级ID"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *P8TreeDeptListInp) Filter(ctx context.Context) (err error) {
	return
}

type P8TreeDeptListModel struct {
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

// P8TreeDeptExportModel 导出P8分类树
type P8TreeDeptExportModel struct {
	Id        int         `json:"id"        dc:"ID"`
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

// P8TreeDeptMaxSortInp 获取P8分类树最大排序
type P8TreeDeptMaxSortInp struct{}

func (in *P8TreeDeptMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type P8TreeDeptMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// P8TreeDeptStatusInp 更新P8分类树状态
type P8TreeDeptStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *P8TreeDeptStatusInp) Filter(ctx context.Context) (err error) {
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

type P8TreeDeptStatusModel struct{}

// P8TreeDeptTreeOption 关系树选项
type P8TreeDeptTreeOption struct {
	Id   int    `json:"id"   dc:"ID"`
	Pid  int    `json:"pid"  dc:"上级ID"`
	Name string `json:"name" dc:"分类名"`

	Children []tree.Node `json:"children"  dc:"子节点"`
}

// ID 获取节点ID
func (t *P8TreeDeptTreeOption) ID() int64 {
	return gconv.Int64(t.Id)
}

// PID 获取父级节点ID
func (t *P8TreeDeptTreeOption) PID() int64 {
	return gconv.Int64(t.Pid)
}

// SetChildren 设置子节点数据
func (t *P8TreeDeptTreeOption) SetChildren(children []tree.Node) {
	t.Children = children
}