// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TestMtGoods is the golang structure for table test_mt_goods.
type TestMtGoods struct {
	Id         int64       `json:"id"         orm:"id"          description:""`
	TenantId   int64       `json:"tenantId"   orm:"tenant_id"   description:"租户ID"`
	MerchantId int64       `json:"merchantId" orm:"merchant_id" description:"商户ID"`
	UserId     int64       `json:"userId"     orm:"user_id"     description:"用户ID"`
	Name       string      `json:"name"       orm:"name"        description:"商品名"`
	Price      float64     `json:"price"      orm:"price"       description:"价格"`
	Remark     string      `json:"remark"     orm:"remark"      description:""`
	Sort       int         `json:"sort"       orm:"sort"        description:""`
	Status     int         `json:"status"     orm:"status"      description:""`
	CreatedBy  int64       `json:"createdBy"  orm:"created_by"  description:""`
	UpdatedBy  int64       `json:"updatedBy"  orm:"updated_by"  description:""`
	DeletedBy  int64       `json:"deletedBy"  orm:"deleted_by"  description:""`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:""`
}
