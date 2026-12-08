// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// AdminTenantInvite is the golang structure for table admin_tenant_invite.
type AdminTenantInvite struct {
	Id         int64       `json:"id"         orm:"id"          description:"邀请ID"`
	TenantId   int64       `json:"tenantId"   orm:"tenant_id"   description:"租户ID"`
	AccountId  int64       `json:"accountId"  orm:"account_id"  description:"受邀账号ID（0=新账号）"`
	MemberId   int64       `json:"memberId"   orm:"member_id"   description:"预建成员关系ID（0=未建）"`
	DeptId     int64       `json:"deptId"     orm:"dept_id"     description:"部门ID快照"`
	RoleId     int64       `json:"roleId"     orm:"role_id"     description:"角色ID快照"`
	Username   string      `json:"username"   orm:"username"    description:"拟定/受邀用户名"`
	Mobile     string      `json:"mobile"     orm:"mobile"      description:"拟定/受邀手机号"`
	Email      string      `json:"email"      orm:"email"       description:"拟定/受邀邮箱"`
	InviteToken string     `json:"inviteToken" orm:"invite_token" description:"邀请令牌（散列）"`
	Status     string      `json:"status"     orm:"status"      description:"pending/accepted/cancelled/expired"`
	ExpireAt   *gtime.Time `json:"expireAt"   orm:"expire_at"   description:"过期时间"`
	AcceptedAt *gtime.Time `json:"acceptedAt" orm:"accepted_at" description:"接受时间"`
	Remark     string      `json:"remark"     orm:"remark"      description:"备注"`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:"更新时间"`
}
