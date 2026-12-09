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
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// P8CrudMultiUpdateFields 修改P8多条件字段过滤
type P8CrudMultiUpdateFields struct {
	CategoryId  int    `json:"categoryId"  dc:"分类ID"`
	Title       string `json:"title"       dc:"标题"`
	Description string `json:"description" dc:"描述"`
	Content     string `json:"content"     dc:"内容"`
	Image       string `json:"image"       dc:"单图"`
	Attachfile  string `json:"attachfile"  dc:"附件"`
	CityId      int    `json:"cityId"      dc:"所在城市"`
	Switch      int    `json:"switch"      dc:"显示开关"`
	Sort        int    `json:"sort"        dc:"排序"`
	Status      int    `json:"status"      dc:"状态"`
	UpdatedBy   int    `json:"updatedBy"   dc:"更新者"`
	TenantId    int    `json:"tenantId"    dc:"租户ID，0为平台"`
}

// P8CrudMultiInsertFields 新增P8多条件字段过滤
type P8CrudMultiInsertFields struct {
	CategoryId  int    `json:"categoryId"  dc:"分类ID"`
	Title       string `json:"title"       dc:"标题"`
	Description string `json:"description" dc:"描述"`
	Content     string `json:"content"     dc:"内容"`
	Image       string `json:"image"       dc:"单图"`
	Attachfile  string `json:"attachfile"  dc:"附件"`
	CityId      int    `json:"cityId"      dc:"所在城市"`
	Switch      int    `json:"switch"      dc:"显示开关"`
	Sort        int    `json:"sort"        dc:"排序"`
	Status      int    `json:"status"      dc:"状态"`
	CreatedBy   int    `json:"createdBy"   dc:"创建者"`
	TenantId    int    `json:"tenantId"    dc:"租户ID，0为平台"`
}

// P8CrudMultiEditInp 修改/新增P8多条件
type P8CrudMultiEditInp struct {
	entity.SysGenCurdDemo
}

func (in *P8CrudMultiEditInp) Filter(ctx context.Context) (err error) {
	// 验证标题
	if err := g.Validator().Rules("required").Data(in.Title).Messages("标题不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证租户ID，0为平台
	if err := g.Validator().Rules("required").Data(in.TenantId).Messages("租户ID，0为平台不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type P8CrudMultiEditModel struct{}

// P8CrudMultiDeleteInp 删除P8多条件
type P8CrudMultiDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8CrudMultiDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudMultiDeleteModel struct{}

// P8CrudMultiViewInp 获取指定P8多条件信息
type P8CrudMultiViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8CrudMultiViewInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudMultiViewModel struct {
	entity.SysGenCurdDemo
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// P8CrudMultiListInp 获取P8多条件列表
type P8CrudMultiListInp struct {
	form.PageReq
	Id        int           `json:"id"        dc:"ID"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *P8CrudMultiListInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudMultiListModel struct {
	Id             int               `json:"id"             dc:"ID"`
	CategoryId     int               `json:"categoryId"     dc:"分类ID"`
	Title          string            `json:"title"          dc:"标题"`
	Description    string            `json:"description"    dc:"描述"`
	Content        string            `json:"content"        dc:"内容"`
	Image          string            `json:"image"          dc:"单图"`
	Attachfile     string            `json:"attachfile"     dc:"附件"`
	CityId         int               `json:"cityId"         dc:"所在城市"`
	Switch         int               `json:"switch"         dc:"显示开关"`
	Sort           int               `json:"sort"           dc:"排序"`
	Status         int               `json:"status"         dc:"状态"`
	CreatedBy      int               `json:"createdBy"      dc:"创建者"`
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBy      int               `json:"updatedBy"      dc:"更新者"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBy      int               `json:"deletedBy"      dc:"删除者"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
	CreatedAt      *gtime.Time       `json:"createdAt"      dc:"创建时间"`
	UpdatedAt      *gtime.Time       `json:"updatedAt"      dc:"修改时间"`
}

// P8CrudMultiExportModel 导出P8多条件
type P8CrudMultiExportModel struct {
	Id          int         `json:"id"          dc:"ID"`
	CategoryId  int         `json:"categoryId"  dc:"分类ID"`
	Title       string      `json:"title"       dc:"标题"`
	Description string      `json:"description" dc:"描述"`
	Content     string      `json:"content"     dc:"内容"`
	Image       string      `json:"image"       dc:"单图"`
	Attachfile  string      `json:"attachfile"  dc:"附件"`
	CityId      int         `json:"cityId"      dc:"所在城市"`
	Switch      int         `json:"switch"      dc:"显示开关"`
	Sort        int         `json:"sort"        dc:"排序"`
	Status      int         `json:"status"      dc:"状态"`
	CreatedBy   int         `json:"createdBy"   dc:"创建者"`
	UpdatedBy   int         `json:"updatedBy"   dc:"更新者"`
	DeletedBy   int         `json:"deletedBy"   dc:"删除者"`
	CreatedAt   *gtime.Time `json:"createdAt"   dc:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   dc:"修改时间"`
}

// P8CrudMultiMaxSortInp 获取P8多条件最大排序
type P8CrudMultiMaxSortInp struct{}

func (in *P8CrudMultiMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudMultiMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// P8CrudMultiStatusInp 更新P8多条件状态
type P8CrudMultiStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *P8CrudMultiStatusInp) Filter(ctx context.Context) (err error) {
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

type P8CrudMultiStatusModel struct{}