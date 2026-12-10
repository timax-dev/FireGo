// Package base
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package base

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

// adminEntryPath 管理后台入口路径。
//
// 前端构建产物部署在 resource/public/admin 下，由静态资源服务提供，
// 访问 /admin/ 会加载 SPA 并由前端路由跳到登录页。
const adminEntryPath = "/admin/"

// redirectToAdmin 将当前请求 302 跳转到管理后台。
func redirectToAdmin(ctx context.Context) {
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		r.Response.RedirectTo(adminEntryPath)
	}
}

func redirectToPlane(ctx context.Context, plane string) {
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		r.Response.RedirectTo(adminEntryPath + "?plane=" + plane + "#/login")
	}
}
