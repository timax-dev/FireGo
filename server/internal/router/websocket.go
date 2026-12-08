// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/controller/websocket/handler/admin"
	"hotgo/internal/controller/websocket/handler/common"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/service"
	"hotgo/internal/websocket"
	"hotgo/utility/simple"
)

// WebSocket ws路由配置
func WebSocket(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppWebSocket), func(group *ghttp.RouterGroup) {
		// 注意：曾在此处（鉴权中间件之前）无认证绑定 controller.Send，
		// 使 POST /socket/send/toTag 可被任何人调用向任意标签广播消息（已实测复现）。
		// 前端并未使用该入口，属调试残留，已移除；如需服务端推消息，
		// 请在业务 logic 中调用 websocket.SendToTenant / SendToUserInTenant（自带租户过滤）。

		// ws连接中间件
		group.Middleware(service.Middleware().WebSocketAuth)

		// ws
		group.GET("/", websocket.WsPage)
	})

	// 启动websocket监听
	websocket.Start()

	// P0-10：注入消息级身份重验实现（复用 AdminSite.BindUserContext 的成员重查/停用/租户可用性校验）。
	websocket.SetIdentityBinder(func(ctx context.Context, identity *model.Identity) error {
		return service.AdminSite().BindUserContext(ctx, identity)
	})

	// P2-05：注入 Token 会话状态校验——登出/切换/撤销后旧连接立即失效。
	websocket.SetSessionChecker(func(client *websocket.Client) bool {
		if client == nil || client.User == nil || client.TokenHeader == "" {
			return false
		}
		status, ok := token.GetSessionToken(client.Context(), consts.AppAdmin, client.User, client.TokenHeader)
		return ok && status == token.SessionActive
	})

	// 注册消息路由
	websocket.RegisterMsg(websocket.EventHandlers{
		"ping":                  common.Site.Ping,      // 心跳
		"join":                  common.Site.Join,      // 加入组
		"quit":                  common.Site.Quit,      // 退出组
		"admin/monitor/trends":  admin.Monitor.Trends,  // 后台监控，动态数据
		"admin/monitor/runInfo": admin.Monitor.RunInfo, // 后台监控，运行信息
	})
}
