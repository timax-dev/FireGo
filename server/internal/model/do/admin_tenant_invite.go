// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminTenantInvite is the golang structure of table hg_admin_tenant_invite for DAO operations like Where/Data.
type AdminTenantInvite struct {
	g.Meta      `orm:"table:hg_admin_tenant_invite, do:true"`
	Id          any
	TenantId    any
	AccountId   any
	MemberId    any
	DeptId      any
	RoleId      any
	Username    any
	Mobile      any
	Email       any
	InviteToken any
	Status      any
	ExpireAt    *gtime.Time
	AcceptedAt  *gtime.Time
	Remark      any
	CreatedAt   *gtime.Time
	UpdatedAt   *gtime.Time
}
