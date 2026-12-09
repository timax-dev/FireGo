// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TestAccountDevice is the golang structure of table hg_test_account_device for DAO operations like Where/Data.
type TestAccountDevice struct {
	g.Meta     `orm:"table:hg_test_account_device, do:true"`
	Id         any         //
	AccountId  any         //
	DeviceName any         //
	DeviceSn   any         //
	Remark     any         //
	Status     any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}
