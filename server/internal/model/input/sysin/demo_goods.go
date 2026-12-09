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

// DemoGoodsUpdateFields 修改测试商品字段过滤
type DemoGoodsUpdateFields struct {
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

// DemoGoodsInsertFields 新增测试商品字段过滤
type DemoGoodsInsertFields struct {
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

// DemoGoodsEditInp 修改/新增测试商品
type DemoGoodsEditInp struct {
	entity.TestCrudGoods
}

func (in *DemoGoodsEditInp) Filter(ctx context.Context) (err error) {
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

type DemoGoodsEditModel struct{}

// DemoGoodsDeleteInp 删除测试商品
type DemoGoodsDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *DemoGoodsDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoGoodsDeleteModel struct{}

// DemoGoodsViewInp 获取指定测试商品信息
type DemoGoodsViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *DemoGoodsViewInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoGoodsViewModel struct {
	entity.TestCrudGoods
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// DemoGoodsListInp 获取测试商品列表
type DemoGoodsListInp struct {
	form.PageReq
	Name      string        `json:"name"      dc:"商品名"`
	Remark    string        `json:"remark"    dc:"备注"`
	Sort      int           `json:"sort"      dc:"排序"`
	Status    int           `json:"status"    dc:"状态"`
	CreatedBy string        `json:"createdBy" dc:"创建者"`
	UpdatedBy string        `json:"updatedBy" dc:"更新者"`
	DeletedBy string        `json:"deletedBy" dc:"删除者"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
	UpdatedAt *gtime.Time   `json:"updatedAt" dc:"更新时间"`
}

func (in *DemoGoodsListInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoGoodsListModel struct {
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

// DemoGoodsExportModel 导出测试商品
type DemoGoodsExportModel struct {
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

// DemoGoodsMaxSortInp 获取测试商品最大排序
type DemoGoodsMaxSortInp struct{}

func (in *DemoGoodsMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type DemoGoodsMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// DemoGoodsStatusInp 更新测试商品状态
type DemoGoodsStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *DemoGoodsStatusInp) Filter(ctx context.Context) (err error) {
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

type DemoGoodsStatusModel struct{}