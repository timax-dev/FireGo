// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TestMtGoodsDao is the data access object for the table hg_test_mt_goods.
type TestMtGoodsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TestMtGoodsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TestMtGoodsColumns defines and stores column names for the table hg_test_mt_goods.
type TestMtGoodsColumns struct {
	Id         string //
	TenantId   string // 租户ID
	MerchantId string // 商户ID
	UserId     string // 用户ID
	Name       string // 商品名
	Price      string // 价格
	Remark     string //
	Sort       string //
	Status     string //
	CreatedBy  string //
	UpdatedBy  string //
	DeletedBy  string //
	CreatedAt  string //
	UpdatedAt  string //
	DeletedAt  string //
}

// testMtGoodsColumns holds the columns for the table hg_test_mt_goods.
var testMtGoodsColumns = TestMtGoodsColumns{
	Id:         "id",
	TenantId:   "tenant_id",
	MerchantId: "merchant_id",
	UserId:     "user_id",
	Name:       "name",
	Price:      "price",
	Remark:     "remark",
	Sort:       "sort",
	Status:     "status",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	DeletedBy:  "deleted_by",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
}

// NewTestMtGoodsDao creates and returns a new DAO object for table data access.
func NewTestMtGoodsDao(handlers ...gdb.ModelHandler) *TestMtGoodsDao {
	return &TestMtGoodsDao{
		group:    "default",
		table:    "hg_test_mt_goods",
		columns:  testMtGoodsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TestMtGoodsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TestMtGoodsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TestMtGoodsDao) Columns() TestMtGoodsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TestMtGoodsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TestMtGoodsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TestMtGoodsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
