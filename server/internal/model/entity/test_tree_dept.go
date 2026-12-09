// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TestTreeDept is the golang structure for table test_tree_dept.
type TestTreeDept struct {
	Id         int64       `json:"id"         orm:"id"          description:"ID"`
	Pid        int64       `json:"pid"        orm:"pid"         description:"上级ID"`
	Level      int         `json:"level"      orm:"level"       description:"层级"`
	Tree       string      `json:"tree"       orm:"tree"        description:"关系树"`
	TenantId   int64       `json:"tenantId"   orm:"tenant_id"   description:"租户ID"`
	MerchantId int64       `json:"merchantId" orm:"merchant_id" description:""`
	UserId     int64       `json:"userId"     orm:"user_id"     description:""`
	Name       string      `json:"name"       orm:"name"        description:"分类名"`
	Sort       int         `json:"sort"       orm:"sort"        description:"排序"`
	Status     int         `json:"status"     orm:"status"      description:"状态"`
	CreatedBy  int64       `json:"createdBy"  orm:"created_by"  description:""`
	UpdatedBy  int64       `json:"updatedBy"  orm:"updated_by"  description:""`
	DeletedBy  int64       `json:"deletedBy"  orm:"deleted_by"  description:""`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:""`
}
