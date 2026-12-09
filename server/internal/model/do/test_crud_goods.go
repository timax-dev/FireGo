// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TestCrudGoods is the golang structure of table hg_test_crud_goods for DAO operations like Where/Data.
type TestCrudGoods struct {
	g.Meta     `orm:"table:hg_test_crud_goods, do:true"`
	Id         any         // ID
	TenantId   any         // 租户ID
	MerchantId any         //
	UserId     any         //
	Name       any         // 商品名
	Price      any         // 价格
	Remark     any         // 备注
	Sort       any         // 排序
	Status     any         // 状态
	CreatedBy  any         //
	UpdatedBy  any         //
	DeletedBy  any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
}
