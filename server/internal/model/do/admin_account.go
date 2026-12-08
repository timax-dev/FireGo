// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminAccount is the golang structure of table hg_admin_account for DAO operations like Where/Data.
type AdminAccount struct {
	g.Meta             `orm:"table:hg_admin_account, do:true"`
	Id                 any         // 账号ID
	Username           any         // 登录名，全局唯一
	Mobile             any         // 手机号，非空时全局唯一
	Salt               any         // 密码盐
	PasswordHash       any         // 密码
	PasswordResetToken any         // 密码重置令牌
	RealName           any         // 真实姓名
	Avatar             any         // 头像
	Sex                any         // 性别
	Qq                 any         // qq
	Email              any         // 邮箱
	Birthday           *gtime.Time // 生日
	CityId             any         // 城市编码
	Address            any         // 联系地址
	Status             any         // 账号状态：0待激活 1启用 2停用
	AuthVersion        any         // 认证版本：凭据/状态变更时递增
	Remark             any         // 备注
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
	DeletedAt          *gtime.Time // 软删除时间，NULL 表示未删除
}
