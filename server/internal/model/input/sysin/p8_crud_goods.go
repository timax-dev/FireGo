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

// P8CrudGoodsUpdateFields 修改P8商品字段过滤
type P8CrudGoodsUpdateFields struct {
	TenantId   int     `json:"tenantId"   dc:"租户ID"`
	MerchantId int     `json:"merchantId" dc:"商户ID"`
	UserId     int     `json:"userId"     dc:"用户ID"`
	Name       string  `json:"name"       dc:"商品名"`
	Price      float64 `json:"price"      dc:"价格"`
	Remark     string  `json:"remark"     dc:"备注"`
	Sort       int     `json:"sort"       dc:"排序"`
	Status     int     `json:"status"     dc:"状态"`
	UpdatedBy  int     `json:"updatedBy"  dc:"更新者"`
}

// P8CrudGoodsInsertFields 新增P8商品字段过滤
type P8CrudGoodsInsertFields struct {
	TenantId   int     `json:"tenantId"   dc:"租户ID"`
	MerchantId int     `json:"merchantId" dc:"商户ID"`
	UserId     int     `json:"userId"     dc:"用户ID"`
	Name       string  `json:"name"       dc:"商品名"`
	Price      float64 `json:"price"      dc:"价格"`
	Remark     string  `json:"remark"     dc:"备注"`
	Sort       int     `json:"sort"       dc:"排序"`
	Status     int     `json:"status"     dc:"状态"`
	CreatedBy  int     `json:"createdBy"  dc:"创建者"`
}

// P8CrudGoodsEditInp 修改/新增P8商品
type P8CrudGoodsEditInp struct {
	entity.TestCrudGoods
}

func (in *P8CrudGoodsEditInp) Filter(ctx context.Context) (err error) {
	// 验证商品名
	if err := g.Validator().Rules("required").Data(in.Name).Messages("商品名不能为空").Run(ctx); err != nil {
		return err.Current()
	}
	// 验证价格
	if err := g.Validator().Rules("regex:(^[0-9]{1,10}$)|(^[0-9]{1,10}[\\.]{1}[0-9]{1,2}$)").Data(in.Price).Messages("价格最多允许输入10位整数及2位小数").Run(ctx); err != nil {
		return err.Current()
	}
	return
}

type P8CrudGoodsEditModel struct{}

// P8CrudGoodsDeleteInp 删除P8商品
type P8CrudGoodsDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8CrudGoodsDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudGoodsDeleteModel struct{}

// P8CrudGoodsViewInp 获取指定P8商品信息
type P8CrudGoodsViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *P8CrudGoodsViewInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudGoodsViewModel struct {
	entity.TestCrudGoods
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// P8CrudGoodsListInp 获取P8商品列表
type P8CrudGoodsListInp struct {
	form.PageReq
	Id        int           `json:"id"        dc:"ID"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

func (in *P8CrudGoodsListInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudGoodsListModel struct {
	Id             int               `json:"id"             dc:"ID"`
	Name           string            `json:"name"           dc:"商品名"`
	Remark         string            `json:"remark"         dc:"备注"`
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

// P8CrudGoodsExportModel 导出P8商品
type P8CrudGoodsExportModel struct {
	Id        int         `json:"id"        dc:"ID"`
	Name      string      `json:"name"      dc:"商品名"`
	Remark    string      `json:"remark"    dc:"备注"`
	Sort      int         `json:"sort"      dc:"排序"`
	Status    int         `json:"status"    dc:"状态"`
	CreatedBy int         `json:"createdBy" dc:"创建者"`
	UpdatedBy int         `json:"updatedBy" dc:"更新者"`
	DeletedBy int         `json:"deletedBy" dc:"删除者"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"更新时间"`
}

// P8CrudGoodsMaxSortInp 获取P8商品最大排序
type P8CrudGoodsMaxSortInp struct{}

func (in *P8CrudGoodsMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type P8CrudGoodsMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// P8CrudGoodsStatusInp 更新P8商品状态
type P8CrudGoodsStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *P8CrudGoodsStatusInp) Filter(ctx context.Context) (err error) {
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

type P8CrudGoodsStatusModel struct{}