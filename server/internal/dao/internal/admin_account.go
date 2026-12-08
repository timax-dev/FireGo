// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdminAccountDao is the data access object for the table hg_admin_account.
type AdminAccountDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  AdminAccountColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// AdminAccountColumns defines and stores column names for the table hg_admin_account.
type AdminAccountColumns struct {
	Id                 string // 账号ID
	Username           string // 登录名，全局唯一
	Mobile             string // 手机号，非空时全局唯一
	Salt               string // 密码盐
	PasswordHash       string // 密码
	PasswordResetToken string // 密码重置令牌
	RealName           string // 真实姓名
	Avatar             string // 头像
	Sex                string // 性别
	Qq                 string // qq
	Email              string // 邮箱
	Birthday           string // 生日
	CityId             string // 城市编码
	Address            string // 联系地址
	Status             string // 账号状态：0待激活 1启用 2停用
	AuthVersion        string // 认证版本：凭据/状态变更时递增
	Remark             string // 备注
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	DeletedAt          string // 软删除时间，NULL 表示未删除
}

// adminAccountColumns holds the columns for the table hg_admin_account.
var adminAccountColumns = AdminAccountColumns{
	Id:                 "id",
	Username:           "username",
	Mobile:             "mobile",
	Salt:               "salt",
	PasswordHash:       "password_hash",
	PasswordResetToken: "password_reset_token",
	RealName:           "real_name",
	Avatar:             "avatar",
	Sex:                "sex",
	Qq:                 "qq",
	Email:              "email",
	Birthday:           "birthday",
	CityId:             "city_id",
	Address:            "address",
	Status:             "status",
	AuthVersion:        "auth_version",
	Remark:             "remark",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
}

// NewAdminAccountDao creates and returns a new DAO object for table data access.
func NewAdminAccountDao(handlers ...gdb.ModelHandler) *AdminAccountDao {
	return &AdminAccountDao{
		group:    "default",
		table:    "hg_admin_account",
		columns:  adminAccountColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AdminAccountDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AdminAccountDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AdminAccountDao) Columns() AdminAccountColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AdminAccountDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AdminAccountDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AdminAccountDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
