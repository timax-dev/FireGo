// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTenant is the golang structure for table sys_tenant.
type SysTenant struct {
	Id                 int64       `json:"id"                 orm:"id"                  description:"租户ID"`
	Name               string      `json:"name"               orm:"name"                description:"租户名称"`
	Code               string      `json:"code"               orm:"code"                description:"租户编码"`
	Status             int         `json:"status"             orm:"status"              description:"状态：1启用 2停用"`
	ExpireAt           *gtime.Time `json:"expireAt"           orm:"expire_at"           description:"到期时间，NULL 表示不限"`
	PackageId          int64       `json:"packageId"          orm:"package_id"          description:"套餐ID"`
	Domain             string      `json:"domain"             orm:"domain"              description:"独立域名"`
	Config             *gjson.Json `json:"config"             orm:"config"              description:"租户扩展配置"`
	Remark             string      `json:"remark"             orm:"remark"              description:"备注"`
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"          description:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"          description:"更新时间"`
	DeletedAt          *gtime.Time `json:"deletedAt"          orm:"deleted_at"          description:"软删除时间，NULL 表示未删除"`
	ProvisioningStatus string      `json:"provisioningStatus" orm:"provisioning_status" description:"开通状态：pending/active/cancelled/expired"`
	MemberLimit        int         `json:"memberLimit"        orm:"member_limit"        description:"成员数上限，0表示不限"`
	AuthInitialized    int         `json:"authInitialized"    orm:"auth_initialized"    description:"功能授权是否已初始化：1是 0否"`
}
