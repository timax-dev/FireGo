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

// MtGoodsUpdateFields 修改多租户商品字段过滤
type MtGoodsUpdateFields struct {
	TenantId   int     `json:"tenantId"   dc:"租户ID"`
	MerchantId int     `json:"merchantId" dc:"商户ID"`
	UserId     int     `json:"userId"     dc:"用户ID"`
	Name       string  `json:"name"       dc:"商品名"`
	Price      float64 `json:"price"      dc:"价格"`
	Remark     string  `json:"remark"     dc:"remark"`
	Sort       int     `json:"sort"       dc:"sort"`
	Status     int     `json:"status"     dc:"status"`
	UpdatedBy  int     `json:"updatedBy"  dc:"updated_by"`
}

// MtGoodsInsertFields 新增多租户商品字段过滤
type MtGoodsInsertFields struct {
	TenantId   int     `json:"tenantId"   dc:"租户ID"`
	MerchantId int     `json:"merchantId" dc:"商户ID"`
	UserId     int     `json:"userId"     dc:"用户ID"`
	Name       string  `json:"name"       dc:"商品名"`
	Price      float64 `json:"price"      dc:"价格"`
	Remark     string  `json:"remark"     dc:"remark"`
	Sort       int     `json:"sort"       dc:"sort"`
	Status     int     `json:"status"     dc:"status"`
	CreatedBy  int     `json:"createdBy"  dc:"created_by"`
}

// MtGoodsEditInp 修改/新增多租户商品
type MtGoodsEditInp struct {
	entity.TestMtGoods
}

func (in *MtGoodsEditInp) Filter(ctx context.Context) (err error) {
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

type MtGoodsEditModel struct{}

// MtGoodsDeleteInp 删除多租户商品
type MtGoodsDeleteInp struct {
	Id interface{} `json:"id" v:"required#id不能为空" dc:"id"`
}

func (in *MtGoodsDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type MtGoodsDeleteModel struct{}

// MtGoodsViewInp 获取指定多租户商品信息
type MtGoodsViewInp struct {
	Id int `json:"id" v:"required#id不能为空" dc:"id"`
}

func (in *MtGoodsViewInp) Filter(ctx context.Context) (err error) {
	return
}

type MtGoodsViewModel struct {
	entity.TestMtGoods
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"created_by摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"updated_by摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"deleted_by摘要信息"`
}

// MtGoodsListInp 获取多租户商品列表
type MtGoodsListInp struct {
	form.PageReq
	Id        int           `json:"id"        dc:"id"`
	Status    int           `json:"status"    dc:"status"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"created_at"`
}

func (in *MtGoodsListInp) Filter(ctx context.Context) (err error) {
	return
}

type MtGoodsListModel struct {
	Id             int               `json:"id"             dc:"id"`
	Name           string            `json:"name"           dc:"商品名"`
	Remark         string            `json:"remark"         dc:"remark"`
	Sort           int               `json:"sort"           dc:"sort"`
	Status         int               `json:"status"         dc:"status"`
	CreatedBy      int               `json:"createdBy"      dc:"created_by"`
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"created_by摘要信息"`
	UpdatedBy      int               `json:"updatedBy"      dc:"updated_by"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"updated_by摘要信息"`
	DeletedBy      int               `json:"deletedBy"      dc:"deleted_by"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"deleted_by摘要信息"`
	CreatedAt      *gtime.Time       `json:"createdAt"      dc:"created_at"`
	UpdatedAt      *gtime.Time       `json:"updatedAt"      dc:"updated_at"`
}

// MtGoodsExportModel 导出多租户商品
type MtGoodsExportModel struct {
	Id        int         `json:"id"        dc:"id"`
	Name      string      `json:"name"      dc:"商品名"`
	Remark    string      `json:"remark"    dc:"remark"`
	Sort      int         `json:"sort"      dc:"sort"`
	Status    int         `json:"status"    dc:"status"`
	CreatedBy int         `json:"createdBy" dc:"created_by"`
	UpdatedBy int         `json:"updatedBy" dc:"updated_by"`
	DeletedBy int         `json:"deletedBy" dc:"deleted_by"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"created_at"`
	UpdatedAt *gtime.Time `json:"updatedAt" dc:"updated_at"`
}

// MtGoodsMaxSortInp 获取多租户商品最大排序
type MtGoodsMaxSortInp struct{}

func (in *MtGoodsMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type MtGoodsMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// MtGoodsStatusInp 更新多租户商品状态
type MtGoodsStatusInp struct {
	Id     int `json:"id" v:"required#id不能为空" dc:"id"`
	Status int `json:"status" dc:"状态"`
}

func (in *MtGoodsStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("id不能为空")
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

type MtGoodsStatusModel struct{}