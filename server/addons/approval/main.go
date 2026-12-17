// @AutoGenerate
// Package approval 插件入口：注册模块骨架并挂载后台路由。
package approval

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	_ "hotgo/addons/approval/crons"
	"hotgo/addons/approval/global"
	_ "hotgo/addons/approval/logic"
	"hotgo/addons/approval/router"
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
			Label:       "审批中心",
			Name:        "approval",
			Scope:       consts.ModuleScopeTenant,
			MenuRoot:    "addon_approval",
			Group:       2,
			Repo:        "https://github.com/rulego/gflow-engine",
			Brief:       "基于 GFlow Engine 的租户审批中心，提供流程定义与审批工作台",
			Description: "集成 github.com/rulego/gflow-engine 嵌入式审批流引擎，提供流程定义管理、待办/已办/我发起的/全部台账，并向主模块注册 IBizApproval 对外审批协同契约。",
			Author:      "FireGo",
			Version:     "v1.0.0",
		},
		ctx: gctx.New(),
	}
	global.Init(m.ctx, m.skeleton)
	addons.RegisterModule(m)
}

// Start 启动模块：挂载统一熔断中间件与后台路由。
func (m *module) Start(option *addons.Option) (err error) {
	global.Init(m.ctx, m.skeleton)
	option.Server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().Addon)
		router.Admin(m.ctx, group)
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
