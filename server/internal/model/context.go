// Package model
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package model

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Context 请求上下文结构
type Context struct {
	Module    string    // 应用模块 admin｜api｜home｜websocket
	AddonName string    // 插件名称 如果不是插件模块请求，可能为空
	User      *Identity // 上下文用户信息
	Response  *Response // 请求响应
	Data      g.Map     // 自定kv变量 业务模块根据需要设置，不固定
}

// Identity 通用身份模型
type Identity struct {
	// AccountId 全局账号ID（C 架构，P2 起权威）。member 回滚模式下可为 0。
	AccountId  int64       `json:"accountId"         description:"全局账号ID"`
	Id         int64       `json:"id"              description:"用户ID（当前激活成员关系ID）"`
	Pid        int64       `json:"pid"             description:"上级ID"`
	DeptId     int64       `json:"deptId"          description:"部门ID"`
	DeptType   string      `json:"deptType"        description:"部门类型"`
	TenantId   int64       `json:"tenantId"        description:"租户ID，0为平台"`
	TenantCode string      `json:"tenantCode"      description:"租户编码"`
	RoleId     int64       `json:"roleId"          description:"角色ID"`
	RoleKey    string      `json:"roleKey"         description:"角色唯一标识符"`
	Username   string      `json:"username"        description:"用户名"`
	RealName   string      `json:"realName"        description:"姓名"`
	Avatar     string      `json:"avatar"          description:"头像"`
	Email      string      `json:"email"           description:"邮箱"`
	Mobile     string      `json:"mobile"          description:"手机号码"`
	App        string      `json:"app"             description:"登录应用"`
	LoginAt    *gtime.Time `json:"loginAt"         description:"登录时间"`

	// AuthVersion 账号认证版本（P2）：与 hg_admin_account.auth_version 比较，
	// 不一致即拒绝，使凭据/账号状态变更后的所有旧会话失效。
	AuthVersion int64 `json:"authVersion"       description:"账号认证版本"`
	// MemberVersion 成员会话版本（P2）：与 hg_admin_member.session_version 比较，
	// 成员停用/删除/恢复时递增，防止旧 Token 在恢复后复活。
	MemberVersion int64 `json:"memberVersion"     description:"成员会话版本"`

	// ViewTenantId 平台超管显式代管的目标租户ID，0 表示未代管（G-07）。
	// 与 TenantId 是两个维度：TenantId 始终是 DB 解析出的真实归属（平台恒为0），
	// 代管只改变「读视图」的有效租户，不改变真实身份，故鉴权与写入归属口径不受影响。
	// 只能由后端在验证「真实平台超管 + 目标租户有效」后设置，绝不接受前端直接指定身份。
	ViewTenantId int64 `json:"viewTenantId"    description:"代管目标租户ID，0为未代管"`

	// 平台管理员通过一次性票据进入租户时保留操作者身份，供入口隔离与审计使用。
	ImpersonatedBy   int64  `json:"impersonatedBy,omitempty"    description:"发起代理进入的平台成员ID，0表示非代理"`
	ImpersonatorName string `json:"impersonatorName,omitempty" description:"发起代理的平台账号名"`
	ImpersonateMode  string `json:"impersonateMode,omitempty"  description:"代理模式：super或readonly"`
}
