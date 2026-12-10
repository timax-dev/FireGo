// Package base
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package base

import "github.com/gogf/gf/v2/frame/g"

// SiteIndexReq 根路径入口：跳转管理后台。
//
// 背景：管理后台是本系统的主要入口，但它挂在 /admin/ 下；根路径此前渲染
// 营销欢迎页（Hello, firego!!），访问者会误以为这就是系统首页，或误判服务
// 未就绪。现改为 / 重定向到 /admin/，欢迎页保留在 /home。
type SiteIndexReq struct {
	g.Meta `path:"/" method:"get" summary:"根路径跳转管理后台" tags:"首页"`
}

type SiteIndexRes struct{}

// SiteOpsReq 平台控制面快捷入口。
type SiteOpsReq struct {
	g.Meta `path:"/ops" method:"get" summary:"跳转平台控制面登录" tags:"首页"`
}

type SiteOpsRes struct{}

// SiteAppReq 租户业务面快捷入口。
type SiteAppReq struct {
	g.Meta `path:"/app" method:"get" summary:"跳转租户业务面登录" tags:"首页"`
}

type SiteAppRes struct{}

// SiteHomeReq 欢迎页（原根路径内容）。
type SiteHomeReq struct {
	g.Meta `path:"/home" method:"get" summary:"欢迎页" tags:"首页"`
}

type SiteHomeRes struct {
	g.Meta `mime:"text/html" type:"string" example:"<html/>"`
}
