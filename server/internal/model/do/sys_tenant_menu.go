// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTenantMenu is the golang structure of table hg_sys_tenant_menu for DAO operations like Where/Data.
type SysTenantMenu struct {
	g.Meta    `orm:"table:hg_sys_tenant_menu, do:true"`
	Id        any         // 主键
	TenantId  any         // 租户ID
	MenuId    any         // 菜单ID
	CreatedAt *gtime.Time // 创建时间
}
