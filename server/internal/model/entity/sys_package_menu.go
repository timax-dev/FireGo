// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// SysPackageMenu is the golang structure for table sys_package_menu.
type SysPackageMenu struct {
	Id        int64       `json:"id"        orm:"id"         description:"主键"`
	PackageId int64       `json:"packageId" orm:"package_id" description:"套餐ID"`
	MenuId    int64       `json:"menuId"    orm:"menu_id"    description:"菜单ID"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
}
