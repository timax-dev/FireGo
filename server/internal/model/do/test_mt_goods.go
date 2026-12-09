// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TestMtGoods is the golang structure of table hg_test_mt_goods for DAO operations like Where/Data.
type TestMtGoods struct {
	g.Meta     `orm:"table:hg_test_mt_goods, do:true"`
	Id         any         //
	TenantId   any         // 租户ID
	MerchantId any         // 商户ID
	UserId     any         // 用户ID
	Name       any         // 商品名
	Price      any         // 价格
	Remark     any         //
	Sort       any         //
	Status     any         //
	CreatedBy  any         //
	UpdatedBy  any         //
	DeletedBy  any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
}
