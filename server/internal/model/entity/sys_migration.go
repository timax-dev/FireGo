// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMigration is the golang structure for table sys_migration.
type SysMigration struct {
	Name      string      `json:"name"      orm:"name"       description:""`
	Checksum  string      `json:"checksum"  orm:"checksum"   description:""`
	AppliedAt *gtime.Time `json:"appliedAt" orm:"applied_at" description:""`
}
