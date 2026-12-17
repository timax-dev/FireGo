// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTenant is the golang structure of table hg_sys_tenant for DAO operations like Where/Data.
type SysTenant struct {
	g.Meta             `orm:"table:hg_sys_tenant, do:true"`
	Id                 any         // 租户ID
	Name               any         // 租户名称
	Code               any         // 租户编码
	Status             any         // 状态：1启用 2停用
	ExpireAt           *gtime.Time // 到期时间，NULL 表示不限
	PackageId          any         // 套餐ID
	Domain             any         // 独立域名
	Config             *gjson.Json // 租户扩展配置
	Remark             any         // 备注
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
	DeletedAt          *gtime.Time // 软删除时间，NULL 表示未删除
	ProvisioningStatus any         // 开通状态：pending/active/cancelled/expired
	MemberLimit        any         // 成员数上限，0表示不限
	AuthInitialized    any         // 功能授权是否已初始化：1是 0否
}
