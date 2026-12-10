// Package common
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package common

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
)

// LoginLogoutReq 注销登录
type LoginLogoutReq struct {
	g.Meta `path:"/site/logout" method:"post" tags:"后台基础" summary:"注销登录"`
}

type LoginLogoutRes struct{}

// RegisterReq 提交账号注册
type RegisterReq struct {
	g.Meta `path:"/site/register" method:"post" tags:"后台基础" summary:"账号注册"`
	adminin.RegisterInp
}

type RegisterRes struct {
	*adminin.LoginModel
}

// LoginCaptchaReq 获取登录验证码
type LoginCaptchaReq struct {
	g.Meta `path:"/site/captcha" method:"get" tags:"后台基础" summary:"获取登录验证码"`
}

type LoginCaptchaRes struct {
	Cid    string `json:"cid" dc:"验证码ID"`
	Base64 string `json:"base64" dc:"验证码"`
}

// AccountLoginReq 提交账号登录
type AccountLoginReq struct {
	g.Meta `path:"/site/accountLogin" method:"post" tags:"后台基础" summary:"账号登录"`
	adminin.AccountLoginInp
}

type AccountLoginRes struct {
	*adminin.LoginModel
}

// MobileLoginReq 提交手机号登录
type MobileLoginReq struct {
	g.Meta `path:"/site/mobileLogin" method:"post" tags:"后台基础" summary:"手机号登录"`
	adminin.MobileLoginInp
}

type MobileLoginRes struct {
	*adminin.LoginModel
}

// HandoffLoginReq 租户面免登录兑换一次性票据。
type HandoffLoginReq struct {
	g.Meta `path:"/site/handoffLogin" method:"post" tags:"后台基础" summary:"兑换租户跳转票据"`
	adminin.HandoffLoginInp
}

type HandoffLoginRes struct {
	*adminin.HandoffLoginModel
}

// SiteConfigReq 获取配置
type SiteConfigReq struct {
	g.Meta `path:"/site/config" method:"get" tags:"后台基础" summary:"获取配置"`
}

type SiteConfigRes struct {
	Version string `json:"version"        dc:"系统版本"`
	WsAddr  string `json:"wsAddr"         dc:"客户端websocket地址"`
	Domain  string `json:"domain"         dc:"对外域名"`
	Mode    string `json:"mode"           dc:"运行模式"`
}

// SiteLoginConfigReq 获取登录配置
type SiteLoginConfigReq struct {
	g.Meta `path:"/site/loginConfig" method:"get" tags:"后台基础" summary:"获取登录配置"`
}

type SiteLoginConfigRes struct {
	*model.LoginConfig
	I18nSwitch      bool   `json:"i18nSwitch" dc:"国际化开关"`
	DefaultLanguage string `json:"defaultLanguage" dc:"默认语言设置"`
	ProjectName     string `json:"projectName" dc:"项目名称"`
}

// SitePingReq ping
type SitePingReq struct {
	g.Meta `path:"/site/ping" method:"get" tags:"后台基础" summary:"ping"`
}

type SitePingRes struct{}

// SelectTenantReq 登录阶段选择租户（P2-03）
type SelectTenantReq struct {
	g.Meta `path:"/site/selectTenant" method:"post" tags:"后台基础" summary:"登录选择租户"`
	adminin.SelectTenantInp
}

type SelectTenantRes struct {
	*adminin.LoginModel
}

// MyTenantsReq 我的租户
type MyTenantsReq struct {
	g.Meta `path:"/site/myTenants" method:"get" tags:"后台基础" summary:"我的租户列表"`
}

type MyTenantsRes struct {
	List []*adminin.TenantCandidate `json:"list" dc:"可用成员关系"`
}

// SwitchTenantReq 会话内切换租户
type SwitchTenantReq struct {
	g.Meta `path:"/site/switchTenant" method:"post" tags:"后台基础" summary:"切换租户"`
	adminin.SwitchTenantInp
}

type SwitchTenantRes struct {
	*adminin.SwitchTenantModel
}

// AcceptInvitationReq 接受开通/加入邀请（P4-02，登录前可调用）
type AcceptInvitationReq struct {
	g.Meta `path:"/site/acceptInvitation" method:"post" tags:"后台基础" summary:"接受开通邀请"`
	sysin.AcceptInvitationInp
}

type AcceptInvitationRes struct {
	sysin.AcceptInvitationModel
}
