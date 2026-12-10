// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/addons/hgexample/controller/admin/sys"
	"hotgo/addons/hgexample/global"
	"hotgo/addons/hgexample/router/genrouter"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	skeleton := global.GetSkeleton()
	planeAuth := service.Middleware().TenantAuth
	if skeleton.Scope == consts.ModuleScopePlatform {
		planeAuth = service.Middleware().PlatformAuth
	}
	group.Group(addons.PlaneRouterPrefix(ctx, skeleton.Scope, skeleton.Name), func(group *ghttp.RouterGroup) {
		group.Bind(sys.Index)
		group.Middleware(planeAuth)
		group.Bind(
			sys.Comp,
			sys.Config,
			sys.Table,
			sys.TreeTable,
		)
	})
	genrouter.RegisterPlane(ctx, group, skeleton.Scope)

	if !g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool() {
		return
	}
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, skeleton.Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Bind(
			sys.Index,
		)
		group.Middleware(service.Middleware().AdminAuth)
		group.Bind(
			sys.Comp,
			sys.Config,
			sys.Table,
			sys.TreeTable,
		)
	})

	// 注册生成路由
	genrouter.Register(ctx, group)
}
