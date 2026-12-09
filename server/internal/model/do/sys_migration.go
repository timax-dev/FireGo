// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMigration is the golang structure of table hg_sys_migration for DAO operations like Where/Data.
type SysMigration struct {
	g.Meta    `orm:"table:hg_sys_migration, do:true"`
	Name      any         //
	Checksum  any         //
	AppliedAt *gtime.Time //
}
