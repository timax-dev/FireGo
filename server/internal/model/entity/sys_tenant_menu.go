// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTenantMenu is the golang structure for table sys_tenant_menu.
type SysTenantMenu struct {
	Id        int64       `json:"id"        orm:"id"         description:"主键"`
	TenantId  int64       `json:"tenantId"  orm:"tenant_id"  description:"租户ID"`
	MenuId    int64       `json:"menuId"    orm:"menu_id"    description:"菜单ID"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
}
