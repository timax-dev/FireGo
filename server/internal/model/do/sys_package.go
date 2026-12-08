// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPackage is the golang structure of table hg_sys_package for DAO operations like Where/Data.
type SysPackage struct {
	g.Meta       `orm:"table:hg_sys_package, do:true"`
	Id           any
	Name         any
	Code         any
	Price        any
	DurationDays any
	MemberLimit  any
	Sort         any
	Status       any
	Remark       any
	CreatedBy    any
	UpdatedBy    any
	CreatedAt    *gtime.Time
	UpdatedAt    *gtime.Time
	DeletedAt    *gtime.Time
}
