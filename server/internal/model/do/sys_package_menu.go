// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPackageMenu is the golang structure of table hg_sys_package_menu for DAO operations like Where/Data.
type SysPackageMenu struct {
	g.Meta    `orm:"table:hg_sys_package_menu, do:true"`
	Id        any
	PackageId any
	MenuId    any
	CreatedAt *gtime.Time
}
