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

// AddonGoodsUpdateFields 修改插件测试商品字段过滤
type AddonGoodsUpdateFields struct {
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

// AddonGoodsInsertFields 新增插件测试商品字段过滤
type AddonGoodsInsertFields struct {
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

// AddonGoodsEditInp 修改/新增插件测试商品
type AddonGoodsEditInp struct {
	entity.TestCrudGoods
}

func (in *AddonGoodsEditInp) Filter(ctx context.Context) (err error) {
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

type AddonGoodsEditModel struct{}

// AddonGoodsDeleteInp 删除插件测试商品
type AddonGoodsDeleteInp struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *AddonGoodsDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonGoodsDeleteModel struct{}

// AddonGoodsViewInp 获取指定插件测试商品信息
type AddonGoodsViewInp struct {
	Id int `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *AddonGoodsViewInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonGoodsViewModel struct {
	entity.TestCrudGoods
	CreatedBySumma *hook.MemberSumma `json:"createdBySumma" dc:"创建者摘要信息"`
	UpdatedBySumma *hook.MemberSumma `json:"updatedBySumma" dc:"更新者摘要信息"`
	DeletedBySumma *hook.MemberSumma `json:"deletedBySumma" dc:"删除者摘要信息"`
}

// AddonGoodsListInp 获取插件测试商品列表
type AddonGoodsListInp struct {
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

func (in *AddonGoodsListInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonGoodsListModel struct {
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

// AddonGoodsExportModel 导出插件测试商品
type AddonGoodsExportModel struct {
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

// AddonGoodsMaxSortInp 获取插件测试商品最大排序
type AddonGoodsMaxSortInp struct{}

func (in *AddonGoodsMaxSortInp) Filter(ctx context.Context) (err error) {
	return
}

type AddonGoodsMaxSortModel struct {
	Sort int `json:"sort"  description:"排序"`
}

// AddonGoodsStatusInp 更新插件测试商品状态
type AddonGoodsStatusInp struct {
	Id     int `json:"id" v:"required#ID不能为空" dc:"ID"`
	Status int `json:"status" dc:"状态"`
}

func (in *AddonGoodsStatusInp) Filter(ctx context.Context) (err error) {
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

type AddonGoodsStatusModel struct{}