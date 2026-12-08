// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysPackage is the golang structure for table sys_package.
type SysPackage struct {
	Id           int64       `json:"id"           orm:"id"            description:"套餐ID"`
	Name         string      `json:"name"         orm:"name"          description:"套餐名称"`
	Code         string      `json:"code"         orm:"code"          description:"套餐编码，唯一"`
	Price        float64     `json:"price"        orm:"price"         description:"月价（仅档案）"`
	DurationDays int         `json:"durationDays" orm:"duration_days" description:"默认开通天数，0 表示不限期"`
	MemberLimit  int         `json:"memberLimit"  orm:"member_limit"  description:"成员数上限，0 表示不限"`
	Sort         int         `json:"sort"         orm:"sort"          description:"排序"`
	Status       int         `json:"status"       orm:"status"        description:"状态：1启用 2停用"`
	Remark       string      `json:"remark"       orm:"remark"        description:"备注"`
	CreatedBy    int64       `json:"createdBy"    orm:"created_by"    description:"创建者"`
	UpdatedBy    int64       `json:"updatedBy"    orm:"updated_by"    description:"更新者"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"软删除时间，NULL 表示未删除"`
}
