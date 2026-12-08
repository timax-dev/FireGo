// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysPackageMenuDao is the data access object for the table hg_sys_package_menu.
type SysPackageMenuDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  SysPackageMenuColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// SysPackageMenuColumns defines and stores column names for the table hg_sys_package_menu.
type SysPackageMenuColumns struct {
	Id        string
	PackageId string
	MenuId    string
	CreatedAt string
}

var sysPackageMenuColumns = SysPackageMenuColumns{
	Id:        "id",
	PackageId: "package_id",
	MenuId:    "menu_id",
	CreatedAt: "created_at",
}

// NewSysPackageMenuDao creates and returns a new DAO object for table data access.
func NewSysPackageMenuDao(handlers ...gdb.ModelHandler) *SysPackageMenuDao {
	return &SysPackageMenuDao{
		group:    "default",
		table:    "hg_sys_package_menu",
		columns:  sysPackageMenuColumns,
		handlers: handlers,
	}
}

func (dao *SysPackageMenuDao) DB() gdb.DB                          { return g.DB(dao.group) }
func (dao *SysPackageMenuDao) Table() string                       { return dao.table }
func (dao *SysPackageMenuDao) Columns() SysPackageMenuColumns      { return dao.columns }
func (dao *SysPackageMenuDao) Group() string                       { return dao.group }

func (dao *SysPackageMenuDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *SysPackageMenuDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
