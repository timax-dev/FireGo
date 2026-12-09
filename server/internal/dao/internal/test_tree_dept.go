// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TestTreeDeptDao is the data access object for the table hg_test_tree_dept.
type TestTreeDeptDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  TestTreeDeptColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// TestTreeDeptColumns defines and stores column names for the table hg_test_tree_dept.
type TestTreeDeptColumns struct {
	Id         string // ID
	Pid        string // 上级ID
	Level      string // 层级
	Tree       string // 关系树
	TenantId   string // 租户ID
	MerchantId string //
	UserId     string //
	Name       string // 分类名
	Sort       string // 排序
	Status     string // 状态
	CreatedBy  string //
	UpdatedBy  string //
	DeletedBy  string //
	CreatedAt  string //
	UpdatedAt  string //
	DeletedAt  string //
}

// testTreeDeptColumns holds the columns for the table hg_test_tree_dept.
var testTreeDeptColumns = TestTreeDeptColumns{
	Id:         "id",
	Pid:        "pid",
	Level:      "level",
	Tree:       "tree",
	TenantId:   "tenant_id",
	MerchantId: "merchant_id",
	UserId:     "user_id",
	Name:       "name",
	Sort:       "sort",
	Status:     "status",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	DeletedBy:  "deleted_by",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
}

// NewTestTreeDeptDao creates and returns a new DAO object for table data access.
func NewTestTreeDeptDao(handlers ...gdb.ModelHandler) *TestTreeDeptDao {
	return &TestTreeDeptDao{
		group:    "default",
		table:    "hg_test_tree_dept",
		columns:  testTreeDeptColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TestTreeDeptDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TestTreeDeptDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TestTreeDeptDao) Columns() TestTreeDeptColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TestTreeDeptDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TestTreeDeptDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TestTreeDeptDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
