// @AutoGenerate
// Package genrouter 代码生成路由的插件版注册器（双面分流，DP2-03）。
package genrouter

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/approval/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

var (
	NoLoginRouter       []interface{} // 无需登录
	LoginRequiredRouter []interface{} // 需要登录（gen crud --addon 生成的模块在 init() 中追加）
)

// RegisterPlane 按插件归属域注册生成路由：
// platform 域挂 /platform/<name>（PlatformAuth），tenant/account 域挂 /tenant/<name>（TenantAuth）。
func RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string) {
	prefix := addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)
	auth := service.Middleware().TenantAuth
	if scope == consts.ModuleScopePlatform {
		auth = service.Middleware().PlatformAuth
	}
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(auth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}

// Register 注册旧 /admin/<name> 生成路由（legacyCompat=true 过渡期兼容入口）。
func Register(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().AdminAuth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}
