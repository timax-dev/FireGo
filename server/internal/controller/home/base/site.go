// Package base
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package base

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gmode"
	"hotgo/api/home/base"
	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// Site 基础
var Site = cSite{}

type cSite struct{}

// Index 根路径跳转管理后台。
//
// 管理后台是主要入口且挂在 /admin/ 下，根路径继续渲染欢迎页会让访问者
// 误以为这是系统首页。这里 302 跳转，保证「打开域名即进登录页」。
func (a *cSite) Index(ctx context.Context, _ *base.SiteIndexReq) (res *base.SiteIndexRes, err error) {
	redirectToAdmin(ctx)
	return
}

// Ops 平台控制面快捷入口。
func (a *cSite) Ops(ctx context.Context, _ *base.SiteOpsReq) (res *base.SiteOpsRes, err error) {
	redirectToPlane(ctx, consts.AppPlatform)
	return
}

// App 租户业务面快捷入口。
func (a *cSite) App(ctx context.Context, _ *base.SiteAppReq) (res *base.SiteAppRes, err error) {
	redirectToPlane(ctx, consts.AppTenant)
	return
}

// Home 欢迎页：保留原有渲染逻辑，路径迁到 /home。
// 生产模式下隐藏精确版本号，避免未登录页面暴露部署指纹。
func (a *cSite) Home(ctx context.Context, _ *base.SiteHomeReq) (res *base.SiteHomeRes, err error) {
	service.View().Render(ctx, model.View{Data: g.Map{
		"name":    simple.AppName(ctx),
		"version": homePublicVersion(gmode.IsProduct()),
	}})
	return
}

func homePublicVersion(isProduct bool) string {
	if isProduct {
		return ""
	}
	return consts.VersionApp
}
