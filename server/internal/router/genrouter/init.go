// Package genrouter
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package genrouter

import (
	"context"
	"reflect"

	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

var (
	NoLoginRouter       []interface{} // 无需登录
	LoginRequiredRouter []interface{} // 需要登录（主模块 tenant/account 域 + 插件生成路由）
	// 平台专属生成路由由各平台模块生成文件在 init() 中追加（package.go/ai_code.go 及
	// gen crud 产出的 platform 域模块），RegisterTenant/Register 按类型去重排除。
	PlatformLoginRequiredRouter []interface{}
)

// Register 注册通过代码生成的后台路由（旧 /admin 兼容入口，legacyCompat=true 时生效）
func Register(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppAdmin), func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().AdminAuth)
		if merged := dedupControllers(LoginRequiredRouter, PlatformLoginRequiredRouter); len(merged) > 0 {
			group.Bind(merged...)
		}
	})
}

// RegisterPlatform 注册平台域生成路由。
//
// 只挂 PlatformAuth：Develop 的 hggen.allowedIPs 白名单仅适用于真正的开发工具
// （/platform/genCodes、/platform/addons，在 router/dual_plane.go 显式绑定），
// 套餐管理等平台业务路由不应被开发白名单误拦（DP2-01）。
func RegisterPlatform(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppPlatform), func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().PlatformAuth)
		if len(PlatformLoginRequiredRouter) > 0 {
			group.Bind(PlatformLoginRequiredRouter...)
		}
	})
}

// RegisterTenant 注册全部非平台域的生成控制器（tenant/account 主模块 + 各插件）。
//
// 绑定时自动排除任何已出现在 PlatformLoginRequiredRouter 中的控制器（按类型去重），
// 消除旧实现按 sys.Package/sys.AiCode 硬编码 switch 的维护成本。
func RegisterTenant(ctx context.Context, group *ghttp.RouterGroup) {
	platformTypes := controllerTypes(PlatformLoginRequiredRouter)
	group.Group(simple.RouterPrefix(ctx, consts.AppTenant), func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().TenantAuth)
		for _, controller := range LoginRequiredRouter {
			if _, isPlatform := platformTypes[reflect.TypeOf(controller)]; isPlatform {
				continue
			}
			group.Bind(controller)
		}
	})
}

// dedupControllers 合并多个注册表并按控制器类型去重，防止同一控制器被重复绑定。
func dedupControllers(registries ...[]interface{}) []interface{} {
	seen := make(map[reflect.Type]struct{})
	merged := make([]interface{}, 0)
	for _, registry := range registries {
		for _, controller := range registry {
			t := reflect.TypeOf(controller)
			if _, ok := seen[t]; ok {
				continue
			}
			seen[t] = struct{}{}
			merged = append(merged, controller)
		}
	}
	return merged
}

// controllerTypes 返回注册表中全部控制器的类型集合。
func controllerTypes(controllers []interface{}) map[reflect.Type]struct{} {
	types := make(map[reflect.Type]struct{}, len(controllers))
	for _, controller := range controllers {
		types[reflect.TypeOf(controller)] = struct{}{}
	}
	return types
}
