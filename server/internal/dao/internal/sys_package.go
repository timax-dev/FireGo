// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysPackageDao is the data access object for the table hg_sys_package.
type SysPackageDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysPackageColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysPackageColumns defines and stores column names for the table hg_sys_package.
type SysPackageColumns struct {
	Id           string
	Name         string
	Code         string
	Price        string
	DurationDays string
	MemberLimit  string
	Sort         string
	Status       string
	Remark       string
	CreatedBy    string
	UpdatedBy    string
	CreatedAt    string
	UpdatedAt    string
	DeletedAt    string
}

var sysPackageColumns = SysPackageColumns{
	Id:           "id",
	Name:         "name",
	Code:         "code",
	Price:        "price",
	DurationDays: "duration_days",
	MemberLimit:  "member_limit",
	Sort:         "sort",
	Status:       "status",
	Remark:       "remark",
	CreatedBy:    "created_by",
	UpdatedBy:    "updated_by",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	DeletedAt:    "deleted_at",
}

// NewSysPackageDao creates and returns a new DAO object for table data access.
func NewSysPackageDao(handlers ...gdb.ModelHandler) *SysPackageDao {
	return &SysPackageDao{
		group:    "default",
		table:    "hg_sys_package",
		columns:  sysPackageColumns,
		handlers: handlers,
	}
}

func (dao *SysPackageDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *SysPackageDao) Table() string { return dao.table }
func (dao *SysPackageDao) Columns() SysPackageColumns { return dao.columns }
func (dao *SysPackageDao) Group() string { return dao.group }

func (dao *SysPackageDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *SysPackageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
