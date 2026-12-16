// @AutoGenerate
// Package cms 插件入口：注册模块骨架并挂载后台路由。
package cms

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/addons/cms/global"
	_ "hotgo/addons/cms/logic"
	"hotgo/addons/cms/router"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

type module struct {
	skeleton *addons.Skeleton
	ctx      context.Context
	sync.Mutex
}

func init() { newModule() }

func newModule() {
	m := &module{
		skeleton: &addons.Skeleton{
			Label:       "政务CMS",
			Name:        "cms",
			Scope:       consts.ModuleScopeTenant,
			MenuRoot:    "addon_cms",
			Group:       1,
			Repo:        "",
			Brief:       "政务栏目、文章与网站发布配置管理",
			Description: "提供政务栏目/菜单树、富文本文章管理、租户级网站配置与发布审批策略配置，通过主模块 IBizApproval 契约与审批中心解耦协同。",
			Author:      "FireGo",
			Version:     "v1.0.0",
		},
		ctx: gctx.New(),
	}
	addons.RegisterModule(m)
}

// Start 启动模块：挂载统一熔断中间件与后台路由。
func (m *module) Start(option *addons.Option) (err error) {
	global.Init(m.ctx, m.skeleton)
	option.Server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().Addon)
		router.Admin(m.ctx, group)
		router.Api(m.ctx, group)
	})
	return
}

// Stop 停止模块。
func (m *module) Stop() (err error) { return }

// Ctx 模块上下文。
func (m *module) Ctx() context.Context { return m.ctx }

// GetSkeleton 模块骨架。
func (m *module) GetSkeleton() *addons.Skeleton { return m.skeleton }

// Install 安装模块（默认空实现）。
func (m *module) Install(ctx context.Context) (err error) { return }

// Upgrade 升级模块（默认空实现）。
func (m *module) Upgrade(ctx context.Context) (err error) { return }

// UnInstall 卸载模块（默认空实现）。
func (m *module) UnInstall(ctx context.Context) (err error) { return }
