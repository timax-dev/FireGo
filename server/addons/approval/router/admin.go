// Package router 审批中心插件路由注册：按 Skeleton.Scope 双面分流。
package router

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/approval/controller/admin/sys"
	"hotgo/addons/approval/global"
	"hotgo/addons/approval/router/genrouter"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

// Admin 注册审批中心插件路由（仅租户面 /tenant/approval/*，legacyCompat 时保留旧兼容入口）。
func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	skeleton := global.GetSkeleton()
	planeAuth := service.Middleware().TenantAuth
	if skeleton.Scope == consts.ModuleScopePlatform {
		planeAuth = service.Middleware().PlatformAuth
	}
	group.Group(addons.PlaneRouterPrefix(ctx, skeleton.Scope, skeleton.Name), func(group *ghttp.RouterGroup) {
		group.Middleware(planeAuth)
		group.Bind(sys.Flow, sys.Form, sys.Apply, sys.Task, sys.Instance, sys.Stats, sys.Delegate, sys.Monitor)
	})
	genrouter.RegisterPlane(ctx, group, skeleton.Scope)

	if !g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool() {
		return
	}
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, skeleton.Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().AdminAuth)
		group.Bind(sys.Flow, sys.Form, sys.Apply, sys.Task, sys.Instance, sys.Stats, sys.Delegate, sys.Monitor)
	})
	genrouter.Register(ctx, group)
}
