// Package common
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package common

import (
	"context"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"hotgo/api/admin/common"
	"hotgo/internal/consts"
	"hotgo/internal/library/captcha"
	"hotgo/internal/library/token"
	"hotgo/internal/service"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
)

var Site = cSite{}

type cSite struct{}

// SiteAuth 需要登录身份的基础接口（myTenants/switchTenant），
// 必须在 AdminAuth 中间件之后注册，否则上下文无身份、GetAccountId=0。
var SiteAuth = cSiteAuth{}

type cSiteAuth struct{}

// Ping ping
func (c *cSite) Ping(_ context.Context, _ *common.SitePingReq) (res *common.SitePingRes, err error) {
	return
}

// Config 获取配置
//
// 该接口在登录前被调用（前端需要 wsAddr/domain 才能建立连接），因此不能挂鉴权。
// 响应里只回运维必需字段：version 与 mode 属于部署指纹（精确版本号 + 是否 develop），
// 一旦泄露即可反向定位已知漏洞与调试面，故生产模式下置空，仅开发/测试环境返回。
func (c *cSite) Config(ctx context.Context, _ *common.SiteConfigReq) (res *common.SiteConfigRes, err error) {
	request := ghttp.RequestFromCtx(ctx)
	res = &common.SiteConfigRes{
		WsAddr: c.getWsAddr(ctx, request),
		Domain: c.getDomain(ctx, request),
	}
	res.Version, res.Mode = siteConfigPublicFields(gmode.IsProduct())
	return
}

// siteConfigPublicFields 决定 /site/config 是否回部署指纹字段。
// product 模式下两者一律为空：version 是精确版本号、mode 会暴露 develop（即调试面开启）。
func siteConfigPublicFields(isProduct bool) (version, mode string) {
	if isProduct {
		return "", ""
	}
	return consts.VersionApp, gmode.Mode()
}

func (c *cSite) getWsAddr(ctx context.Context, request *ghttp.Request) string {
	// 如果是本地IP访问，则认为是调试模式，走实际请求地址，否则走配置中的地址
	// 尝试读取hostname，兼容本地运行模式
	ip := ghttp.RequestFromCtx(ctx).GetHeader("hostname")
	if len(ip) == 0 {
		ip = ghttp.RequestFromCtx(ctx).GetHost()
	}

	if validate.IsLocalIPAddr(ip) {
		return "ws://" + ip + ":" + gstr.StrEx(request.Host, ":") + g.Cfg().MustGet(ctx, "router.websocket.prefix").String()
	}

	basic, err := service.SysConfig().GetBasic(ctx)
	if err != nil || basic == nil {
		return ""
	}
	return basic.WsAddr
}

func (c *cSite) getDomain(ctx context.Context, request *ghttp.Request) string {
	// 如果是本地IP访问，则认为是调试模式，走实际请求地址，否则走配置中的地址
	// 尝试读取hostname，兼容本地运行模式
	ip := ghttp.RequestFromCtx(ctx).GetHeader("hostname")
	if len(ip) == 0 {
		ip = ghttp.RequestFromCtx(ctx).GetHost()
	}

	if validate.IsLocalIPAddr(ip) {
		return "http://" + ip + ":" + gstr.StrEx(request.Host, ":")
	}

	basic, err := service.SysConfig().GetBasic(ctx)
	if err != nil || basic == nil {
		return ""
	}
	return basic.Domain
}

// LoginConfig 登录配置
func (c *cSite) LoginConfig(ctx context.Context, _ *common.SiteLoginConfigReq) (res *common.SiteLoginConfigRes, err error) {
	res = new(common.SiteLoginConfigRes)
	login, err := service.SysConfig().GetLogin(ctx)
	if err != nil {
		return
	}

	res.LoginConfig = login
	res.I18nSwitch = g.Cfg().MustGet(ctx, "system.i18n.switch", true).Bool()
	res.DefaultLanguage = g.Cfg().MustGet(ctx, "system.i18n.defaultLanguage", consts.SysDefaultLanguage).String()
	// 品牌名统一取 consts 常量（此前硬编码 "HotGo管理系统"，改名易遗漏）。
	// 仍走 i18n：翻译文件里 BrandAppName 的键会被替换为英文/繁体；
	// 未命中时 gi18n 原样返回中文，不会出现空标题。
	res.ProjectName = gi18n.T(ctx, consts.BrandAppName)
	return
}

// Captcha 登录验证码
func (c *cSite) Captcha(ctx context.Context, _ *common.LoginCaptchaReq) (res *common.LoginCaptchaRes, err error) {
	loginConf, err := service.SysConfig().GetLogin(ctx)
	if err != nil {
		return
	}
	cid, base64 := captcha.Generate(ctx, loginConf.CaptchaType)
	res = &common.LoginCaptchaRes{Cid: cid, Base64: base64}
	return
}

// Register 账号注册
func (c *cSite) Register(ctx context.Context, req *common.RegisterReq) (res *common.RegisterRes, err error) {
	err = service.AdminSite().Register(ctx, &req.RegisterInp)
	return
}

// IsLock 由客户端传，只有带同账号有效后台 token 才算锁屏解锁
func canSkipCaptcha(ctx context.Context, username string) bool {
	// 演示系统（须显式 system.isDemo: true 才成立）放行免验证码登录；
	// IsDemo 已改为缺省 false（fail-closed），部署遗漏配置不会误开。
	if g.Cfg().MustGet(ctx, "system.isDemo", false).Bool() {
		return true
	}

	r := g.RequestFromCtx(ctx)
	if r == nil {
		return false
	}
	// 解锁校验不能顺带续期，单端登录下会与新签的 token 竞争
	user, err := token.PeekLoginUser(r)
	if err != nil || user == nil {
		return false
	}
	return user.App == consts.AppAdmin && user.Username == username
}

// AccountLogin 账号登录
func (c *cSite) AccountLogin(ctx context.Context, req *common.AccountLoginReq) (res *common.AccountLoginRes, err error) {
	login, err := service.SysConfig().GetLogin(ctx)
	if err != nil {
		return
	}

	if login.CaptchaSwitch == consts.StatusEnabled && !(req.IsLock && canSkipCaptcha(ctx, req.Username)) {
		// 校验 验证码
		if !captcha.Verify(req.Cid, req.Code) {
			err = gerror.New("验证码错误")
			return
		}
	}

	model, err := service.AdminSite().AccountLogin(ctx, &req.AccountLoginInp)
	if err != nil {
		return
	}

	err = gconv.Scan(model, &res)
	return
}

// MobileLogin 手机号登录
func (c *cSite) MobileLogin(ctx context.Context, req *common.MobileLoginReq) (res *common.MobileLoginRes, err error) {
	model, err := service.AdminSite().MobileLogin(ctx, &req.MobileLoginInp)
	if err != nil {
		return
	}

	err = gconv.Scan(model, &res)
	return
}

// HandoffLogin 消费一次性票据并签发独立代理会话。
func (c *cSite) HandoffLogin(ctx context.Context, req *common.HandoffLoginReq) (res *common.HandoffLoginRes, err error) {
	data, err := service.AdminSite().HandoffLogin(ctx, &req.HandoffLoginInp)
	if err != nil {
		return
	}
	res = &common.HandoffLoginRes{HandoffLoginModel: data}
	return
}

// Logout 注销登录
func (c *cSite) Logout(ctx context.Context, _ *common.LoginLogoutReq) (res *common.LoginLogoutRes, err error) {
	err = token.Logout(ghttp.RequestFromCtx(ctx))
	return
}

// SelectTenant 登录阶段选择租户（P2-03）
func (c *cSite) SelectTenant(ctx context.Context, req *common.SelectTenantReq) (res *common.SelectTenantRes, err error) {
	login, err := service.AdminSite().SelectTenant(ctx, &req.SelectTenantInp)
	if err != nil {
		return
	}
	res = &common.SelectTenantRes{LoginModel: login}
	return
}

// MyTenants 我的租户列表（需登录身份；注册在 AdminAuth 之后）
func (c *cSiteAuth) MyTenants(ctx context.Context, _ *common.MyTenantsReq) (res *common.MyTenantsRes, err error) {
	list, err := service.AdminSite().MyTenants(ctx)
	if err != nil {
		return
	}
	res = &common.MyTenantsRes{List: list}
	return
}

// SwitchTenant 会话内切换租户（需登录身份；注册在 AdminAuth 之后）
func (c *cSiteAuth) SwitchTenant(ctx context.Context, req *common.SwitchTenantReq) (res *common.SwitchTenantRes, err error) {
	out, err := service.AdminSite().SwitchTenant(ctx, &req.SwitchTenantInp)
	res = &common.SwitchTenantRes{SwitchTenantModel: out}
	return
}

// AcceptInvitation 接受开通/加入邀请（P4-02）
func (c *cSite) AcceptInvitation(ctx context.Context, req *common.AcceptInvitationReq) (res *common.AcceptInvitationRes, err error) {
	out, err := service.SysTenant().AcceptInvitation(ctx, &req.AcceptInvitationInp)
	if err != nil {
		return
	}
	res = &common.AcceptInvitationRes{AcceptInvitationModel: *out}
	return
}
