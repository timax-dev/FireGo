// Package middleware
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/text/gstr"
	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/response"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// AdminAuth 后台鉴权中间件
func (s *sMiddleware) AdminAuth(r *ghttp.Request) {
	var (
		ctx  = r.Context()
		path = gstr.Replace(r.URL.Path, simple.RouterPrefix(ctx, consts.AppAdmin), "", 1)
	)

	// 不需要验证登录的路由地址
	if s.IsExceptLogin(ctx, consts.AppAdmin, path) {
		r.Middleware.Next()
		return
	}

	// 将用户信息传递到上下文中
	if err := s.DeliverUserContext(r); err != nil {
		response.JsonExit(r, gcode.CodeNotAuthorized.Code(), err.Error())
		return
	}

	// 前台(api)等其他应用的 token 也能解析出用户，后台接口只认 App=admin 的 token
	if user := contexts.GetUser(ctx); user == nil || user.App != consts.AppAdmin {
		response.JsonExit(r, gcode.CodeNotAuthorized.Code(), "登录身份已失效，请重新登录！")
		return
	}

	// 平台超管代管租户（G-07）：必须在身份绑定之后、业务处理之前应用。
	// 放在 IsExceptAuth 之前，使 /member/info 等免鉴权接口也处于同一代管视图。
	if err := s.applyViewTenant(r, path); err != nil {
		g.Log().Warningf(ctx, "AdminAuth 代管租户被拒 path:%v memberId:%v err:%v",
			path, contexts.GetUserId(ctx), err)
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), err.Error())
		return
	}
	// 代管生效时补记视图 span（G-10）：DeliverUserContext 阶段视图尚未应用，
	// 此处的 view_tenant_id 才是本次请求实际生效的代管目标。
	if contexts.GetViewTenantId(ctx) > 0 {
		s.traceTenant(r, "middleware.view_tenant")
	}

	// P0-04 只读代管写守卫（HTTP 层纵深防御）：代管态禁止所有写方法。
	// ORM 层 SaveTenant 已按身份拒绝写入，此处再加一道，覆盖未走统一入口的写路径，
	// 并给出更明确的错误。GET/HEAD/OPTIONS（含导出）不受影响。
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		if contexts.IsImpersonating(ctx) {
			g.Log().Warningf(ctx, "AdminAuth 代管态写请求被拒 method:%v path:%v memberId:%v viewTenantId:%v",
				r.Method, path, contexts.GetUserId(ctx), contexts.GetViewTenantId(ctx))
			response.JsonExit(r, gcode.CodeSecurityReason.Code(),
				"代管租户为只读模式，禁止写入；如需代租户操作请联系平台管理员")
			return
		}
	}

	// 不需要验证权限的路由地址
	if s.IsExceptAuth(ctx, consts.AppAdmin, path) {
		r.Middleware.Next()
		return
	}

	// 验证路由访问权限
	if !service.AdminRole().Verify(ctx, path, r.Method) {
		g.Log().Debugf(ctx, "AdminAuth fail path:%+v, GetRoleKey:%+v, r.Method:%+v", path, contexts.GetRoleKey(ctx), r.Method)
		response.JsonExit(r, gcode.CodeSecurityReason.Code(), "你没有访问权限！")
		return
	}

	r.Middleware.Next()
}
