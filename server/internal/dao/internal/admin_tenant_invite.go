// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminTenantInviteDao is the data access object for the table hg_admin_tenant_invite.
type AdminTenantInviteDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  AdminTenantInviteColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// AdminTenantInviteColumns defines and stores column names for the table hg_admin_tenant_invite.
type AdminTenantInviteColumns struct {
	Id          string
	TenantId    string
	AccountId   string
	MemberId    string
	DeptId      string
	RoleId      string
	Username    string
	Mobile      string
	Email       string
	InviteToken string
	Status      string
	ExpireAt    string
	AcceptedAt  string
	Remark      string
	CreatedAt   string
	UpdatedAt   string
}

var adminTenantInviteColumns = AdminTenantInviteColumns{
	Id:          "id",
	TenantId:    "tenant_id",
	AccountId:   "account_id",
	MemberId:    "member_id",
	DeptId:      "dept_id",
	RoleId:      "role_id",
	Username:    "username",
	Mobile:      "mobile",
	Email:       "email",
	InviteToken: "invite_token",
	Status:      "status",
	ExpireAt:    "expire_at",
	AcceptedAt:  "accepted_at",
	Remark:      "remark",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewAdminTenantInviteDao creates and returns a new DAO object for table data access.
func NewAdminTenantInviteDao(handlers ...gdb.ModelHandler) *AdminTenantInviteDao {
	return &AdminTenantInviteDao{
		group:    "default",
		table:    "hg_admin_tenant_invite",
		columns:  adminTenantInviteColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminTenantInviteDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminTenantInviteDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminTenantInviteDao) Columns() AdminTenantInviteColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminTenantInviteDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminTenantInviteDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminTenantInviteDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
