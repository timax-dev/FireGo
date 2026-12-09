// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/controller/home/base"
	"hotgo/internal/service"
)

// Home 前台页面路由
//
// 入口约定：
//   - /      跳转管理后台（/admin/），保证「打开域名即进登录页」
//   - /home  欢迎页（原根路径内容）
//
// 此前 base.Site 同时绑在根路径和 /home 前缀组下，根路径渲染营销欢迎页，
// 访问者会误以为「Hello, firego!!」就是系统首页，或误判服务未就绪。
func Home(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().HomeAuth)
		// SiteIndexReq -> "/"（跳转后台），SiteHomeReq -> "/home"（欢迎页）
		group.Bind(
			base.Site, // 基础
		)
	})
}
