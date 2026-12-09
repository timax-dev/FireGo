// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TestAccountDevice is the golang structure for table test_account_device.
type TestAccountDevice struct {
	Id         int64       `json:"id"         orm:"id"          description:""`
	AccountId  int64       `json:"accountId"  orm:"account_id"  description:""`
	DeviceName string      `json:"deviceName" orm:"device_name" description:""`
	DeviceSn   string      `json:"deviceSn"   orm:"device_sn"   description:""`
	Remark     string      `json:"remark"     orm:"remark"      description:""`
	Status     int         `json:"status"     orm:"status"      description:""`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`
}
