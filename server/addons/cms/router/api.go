package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/cms/controller/api"
	"hotgo/addons/cms/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

// Api 注册政务 CMS 公开门户只读路由（/api/cms/*）。
func Api(ctx context.Context, group *ghttp.RouterGroup) {
	skeleton := global.GetSkeleton()
	prefix := addons.RouterPrefix(ctx, consts.AppApi, skeleton.Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Bind(api.Portal)
	})
}
