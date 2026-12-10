// Package genrouter
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package genrouter

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/controller/admin/sys"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

var (
	NoLoginRouter       []interface{} // 无需登录
	LoginRequiredRouter []interface{} // 需要登录（旧 /admin 兼容入口）
	// 平台专属生成路由采用显式白名单，其余生成路由默认进入租户面。
	PlatformLoginRequiredRouter = []interface{}{sys.Package, sys.AiCode}
)

// Register 注册通过代码生成的后台路由
func Register(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppAdmin), func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().AdminAuth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}

// RegisterPlatform 仅注册平台白名单中的生成控制器。
func RegisterPlatform(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppPlatform), func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().PlatformAuth, service.Middleware().Develop)
		group.Bind(PlatformLoginRequiredRouter...)
	})
}

// RegisterTenant 注册全部非平台白名单的生成控制器。
func RegisterTenant(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppTenant), func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().TenantAuth)
		for _, controller := range LoginRequiredRouter {
			switch controller {
			case sys.Package, sys.AiCode:
				continue
			}
			group.Bind(controller)
		}
	})
}
