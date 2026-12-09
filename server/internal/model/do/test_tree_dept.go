// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TestTreeDept is the golang structure of table hg_test_tree_dept for DAO operations like Where/Data.
type TestTreeDept struct {
	g.Meta     `orm:"table:hg_test_tree_dept, do:true"`
	Id         any         // ID
	Pid        any         // 上级ID
	Level      any         // 层级
	Tree       any         // 关系树
	TenantId   any         // 租户ID
	MerchantId any         //
	UserId     any         //
	Name       any         // 分类名
	Sort       any         // 排序
	Status     any         // 状态
	CreatedBy  any         //
	UpdatedBy  any         //
	DeletedBy  any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
}
