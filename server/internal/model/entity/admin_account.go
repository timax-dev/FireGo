// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminAccount is the golang structure for table admin_account.
type AdminAccount struct {
	Id                 int64       `json:"id"                 orm:"id"                   description:"账号ID"`
	Username           string      `json:"username"           orm:"username"             description:"登录名，全局唯一"`
	Mobile             string      `json:"mobile"             orm:"mobile"               description:"手机号，非空时全局唯一"`
	Salt               string      `json:"salt"               orm:"salt"                 description:"密码盐"`
	PasswordHash       string      `json:"passwordHash"       orm:"password_hash"        description:"密码"`
	PasswordResetToken string      `json:"passwordResetToken" orm:"password_reset_token" description:"密码重置令牌"`
	RealName           string      `json:"realName"           orm:"real_name"            description:"真实姓名"`
	Avatar             string      `json:"avatar"             orm:"avatar"               description:"头像"`
	Sex                int         `json:"sex"                orm:"sex"                  description:"性别"`
	Qq                 string      `json:"qq"                 orm:"qq"                   description:"qq"`
	Email              string      `json:"email"              orm:"email"                description:"邮箱"`
	Birthday           *gtime.Time `json:"birthday"           orm:"birthday"             description:"生日"`
	CityId             int64       `json:"cityId"             orm:"city_id"              description:"城市编码"`
	Address            string      `json:"address"            orm:"address"              description:"联系地址"`
	Status             int         `json:"status"             orm:"status"               description:"账号状态：0待激活 1启用 2停用"`
	AuthVersion        int64       `json:"authVersion"        orm:"auth_version"         description:"认证版本：凭据/状态变更时递增"`
	Remark             string      `json:"remark"             orm:"remark"               description:"备注"`
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"           description:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"           description:"更新时间"`
	DeletedAt          *gtime.Time `json:"deletedAt"          orm:"deleted_at"           description:"软删除时间，NULL 表示未删除"`
}
