// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysTenantDao is the data access object for the table hg_sys_tenant.
type SysTenantDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysTenantColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysTenantColumns defines and stores column names for the table hg_sys_tenant.
type SysTenantColumns struct {
	Id                 string // 租户ID
	Name               string // 租户名称
	Code               string // 租户编码
	Status             string // 状态：1启用 2停用
	ExpireAt           string // 到期时间，NULL 表示不限
	PackageId          string // 套餐ID
	Domain             string // 独立域名
	Config             string // 租户扩展配置
	Remark             string // 备注
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	DeletedAt          string // 软删除时间，NULL 表示未删除
	ProvisioningStatus string // 开通状态：pending/active/cancelled/expired
	MemberLimit        string // 成员数上限，0表示不限
	AuthInitialized    string // 功能授权是否已初始化：1是 0否
}

// sysTenantColumns holds the columns for the table hg_sys_tenant.
var sysTenantColumns = SysTenantColumns{
	Id:                 "id",
	Name:               "name",
	Code:               "code",
	Status:             "status",
	ExpireAt:           "expire_at",
	PackageId:          "package_id",
	Domain:             "domain",
	Config:             "config",
	Remark:             "remark",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
	ProvisioningStatus: "provisioning_status",
	MemberLimit:        "member_limit",
	AuthInitialized:    "auth_initialized",
}

// NewSysTenantDao creates and returns a new DAO object for table data access.
func NewSysTenantDao(handlers ...gdb.ModelHandler) *SysTenantDao {
	return &SysTenantDao{
		group:    "default",
		table:    "hg_sys_tenant",
		columns:  sysTenantColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysTenantDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysTenantDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysTenantDao) Columns() SysTenantColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysTenantDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysTenantDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysTenantDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
