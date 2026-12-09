// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TestAccountDeviceDao is the data access object for the table hg_test_account_device.
type TestAccountDeviceDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  TestAccountDeviceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// TestAccountDeviceColumns defines and stores column names for the table hg_test_account_device.
type TestAccountDeviceColumns struct {
	Id         string //
	AccountId  string //
	DeviceName string //
	DeviceSn   string //
	Remark     string //
	Status     string //
	CreatedAt  string //
	UpdatedAt  string //
}

// testAccountDeviceColumns holds the columns for the table hg_test_account_device.
var testAccountDeviceColumns = TestAccountDeviceColumns{
	Id:         "id",
	AccountId:  "account_id",
	DeviceName: "device_name",
	DeviceSn:   "device_sn",
	Remark:     "remark",
	Status:     "status",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewTestAccountDeviceDao creates and returns a new DAO object for table data access.
func NewTestAccountDeviceDao(handlers ...gdb.ModelHandler) *TestAccountDeviceDao {
	return &TestAccountDeviceDao{
		group:    "default",
		table:    "hg_test_account_device",
		columns:  testAccountDeviceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TestAccountDeviceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TestAccountDeviceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TestAccountDeviceDao) Columns() TestAccountDeviceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TestAccountDeviceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TestAccountDeviceDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *TestAccountDeviceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
