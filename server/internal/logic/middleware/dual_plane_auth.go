package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/response"
	"hotgo/internal/model"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

var dualPlanePublicPaths = map[string]struct{}{
	"/site/ping":             {},
	"/site/config":           {},
	"/site/loginConfig":      {},
	"/site/accountLogin":     {},
	"/site/mobileLogin":      {},
	"/site/captcha":          {},
	"/site/selectTenant":     {},
	"/site/acceptInvitation": {},
	"/sms/send":              {},
	"/wechat/authorizeCall":  {},
}

func isDualPlanePublicPath(path, app string) bool {
	if path == "/site/handoffLogin" {
		return app == consts.AppTenant
	}
	_, ok := dualPlanePublicPaths[path]
	return ok
}

func validatePlatformPlaneUser(user *model.Identity) error {
	if err := validateDualPlaneIdentity(user); err != nil {
		return err
	}
	if user.TenantId != consts.PlatformTenantId || user.DeptType != consts.DeptTypeCompany {
		return gerror.NewCode(gcode.CodeSecurityReason, "该入口仅限平台管理员访问")
	}
	return nil
}

func isTenantSelfInfoRead(path, method string) bool {
	return path == "/tenant/info" && strings.EqualFold(method, http.MethodGet)
}

func validateTenantPlaneRequest(user *model.Identity, path, method string) error {
	if err := validateDualPlaneIdentity(user); err != nil {
		return err
	}
	if user.TenantId <= consts.PlatformTenantId {
		return gerror.NewCode(gcode.CodeSecurityReason, "租户业务入口仅允许真实租户身份访问，请使用租户账号或从平台「进入租户」打开")
	}
	if !isTenantSelfInfoRead(path, method) && consts.IsPlatformOnlyPermission(path) {
		return gerror.NewCode(gcode.CodeSecurityReason, "平台专属功能不得在租户业务面访问")
	}
	if user.ImpersonateMode == consts.HandoffModeReadonly && isDualPlaneWriteMethod(method) && path != "/site/logout" {
		return gerror.NewCode(gcode.CodeSecurityReason, "只读排查模式禁止写入")
	}
	return nil
}

func validateDualPlaneIdentity(user *model.Identity) error {
	if user == nil || user.App != consts.AppAdmin {
		return gerror.NewCode(gcode.CodeNotAuthorized, "登录身份已失效，请重新登录！")
	}
	return nil
}

// 账号自身服务在业务层按 account_id 限定成员关系，不属于角色菜单能力。
// 仍须先通过对应平面身份认证，不能加入免登录白名单。
func isDualPlaneAccountService(path string) bool {
	return path == "/site/myTenants" || path == "/site/switchTenant"
}

func isDualPlaneWriteMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (s *sMiddleware) isDualPlaneExceptLogin(ctx context.Context, app, path string) bool {
	return isDualPlanePublicPath(path, app) || s.IsExceptLogin(ctx, app, path) || s.IsExceptLogin(ctx, consts.AppAdmin, path)
}

// PlatformAuth 平台控制面入口：公共站点接口免登录，其余请求仅允许平台公司身份。
func (s *sMiddleware) PlatformAuth(r *ghttp.Request) {
	ctx := r.Context()
	path := strings.TrimPrefix(r.URL.Path, simple.RouterPrefix(ctx, consts.AppPlatform))
	if s.isDualPlaneExceptLogin(ctx, consts.AppPlatform, path) {
		r.Middleware.Next()
		return
	}
	if err := s.DeliverUserContext(r); err != nil {
		response.JsonExit(r, gcode.CodeNotAuthorized.Code(), err.Error())
		return
	}
	if err := validatePlatformPlaneUser(contexts.GetUser(ctx)); err != nil || !contexts.IsPlatform(ctx) {
		code := gcode.CodeSecurityReason.Code()
		message := "该入口仅限平台管理员访问"
		if err != nil {
			code = gerror.Code(err).Code()
			message = err.Error()
		}
		response.JsonExit(r, code, message)
		return
	}
	s.verifyDualPlanePermission(r, consts.AppPlatform, path)
}

// TenantAuth 租户业务面入口：DeliverUserContext 已逐请求校验租户存在、启用且未到期。
func (s *sMiddleware) TenantAuth(r *ghttp.Request) {
	ctx := r.Context()
	path := strings.TrimPrefix(r.URL.Path, simple.RouterPrefix(ctx, consts.AppTenant))
	if s.isDualPlaneExceptLogin(ctx, consts.AppTenant, path) {
		r.Middleware.Next()
		return
	}
	if err := s.DeliverUserContext(r); err != nil {
		response.JsonExit(r, gcode.CodeNotAuthorized.Code(), err.Error())
		return
	}
	if err := validateTenantPlaneRequest(contexts.GetUser(ctx), path, r.Method); err != nil {
		impersonateMode := ""
		if u := contexts.GetUser(ctx); u != nil {
			impersonateMode = u.ImpersonateMode
		}
		g.Log().Warningf(ctx, "TenantAuth 拒绝请求 path:%v method:%v memberId:%v tenantId:%v mode:%v err:%v",
			path, r.Method, contexts.GetUserId(ctx), contexts.GetTenantId(ctx), impersonateMode, err)
		response.JsonExit(r, gerror.Code(err).Code(), err.Error())
		return
	}
	s.verifyDualPlanePermission(r, consts.AppTenant, path)
}

func (s *sMiddleware) verifyDualPlanePermission(r *ghttp.Request, app, path string) {
	ctx := r.Context()
	if isDualPlaneAccountService(path) || s.IsExceptAuth(ctx, app, path) || s.IsExceptAuth(ctx, consts.AppAdmin, path) {
		r.Middleware.Next()
		return
	}
	if !service.AdminRole().Verify(ctx, path, r.Method) {
		g.Log().Debugf(ctx, "双面权限校验失败 app:%v path:%v method:%v roleKey:%v", app, path, r.Method, contexts.GetRoleKey(ctx))
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "你没有访问权限！")
		return
	}
	r.Middleware.Next()
}
