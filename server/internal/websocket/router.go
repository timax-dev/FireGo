// Package websocket
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package websocket

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"runtime/debug"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// handlerMsg 处理消息
func handlerMsg(client *Client, message []byte) {
	defer func() {
		if r := recover(); r != nil {
			g.Log().Warningf(mctx, "handlerMsg recover, err:%+v, stack:%+v", r, string(debug.Stack()))
		}
	}()

	var request *WRequest
	if err := gconv.Struct(message, &request); err != nil {
		g.Log().Warningf(mctx, "handlerMsg 数据解析失败,err:%+v, message:%+v", err, string(message))
		return
	}

	if request.Event == "" {
		g.Log().Warning(mctx, "handlerMsg request.Event is null")
		return
	}

	fun, ok := routers[request.Event]
	if !ok {
		g.Log().Warningf(mctx, "handlerMsg function id %v: not registered", request.Event)
		return
	}

	if addonName := extractAddonNameFromEvent(request.Event); addonName != "" {
		if err := addons.RequireModuleEnabled(mctx, addonName); err != nil {
			SendError(client, request.Event, err)
			return
		}
	}

	// P0-10 消息级身份重验：长连接建立后账号可能已停用/成员被删/租户到期/撤权，
	// 仅靠前端重连不是安全边界。每条消息处理前以数据库当前状态重验身份，
	// 失效则拒绝本条消息并关闭该连接，强制客户端用新凭据重新握手。
	latest, verr := revalidateClient(client)
	if verr != nil {
		var uid int64
		if client.User != nil {
			uid = client.User.Id
		}
		g.Log().Warningf(mctx, "websocket 身份重验失败，关闭连接 memberId:%v event:%v err:%v",
			uid, request.Event, verr)
		SendError(client, request.Event, verr)
		Close(client)
		return
	}
	if latest != nil {
		client.User = latest
	}

	// 前台(api) token 也能连主 WS，admin/ 事件只给后台 token
	if strings.HasPrefix(request.Event, "admin/") && (client.User == nil || client.User.App != consts.AppAdmin) {
		SendError(client, request.Event, gerror.New("没有访问权限"))
		return
	}

	err := msgGo.AddWithRecover(mctx,
		func(ctx context.Context) {
			fun(client, request)
		},
		func(ctx context.Context, err error) {
			g.Log().Warningf(mctx, "handlerMsg msgGo exec err:%+v", err)
		},
	)

	if err != nil {
		g.Log().Warningf(mctx, "handlerMsg msgGo Add err:%+v", err)
		return
	}
}

// extractAddonNameFromEvent 从 admin/addons/<name>/... 或 addons/<name>/... 事件中提取模块编码。
func extractAddonNameFromEvent(event string) string {
	parts := strings.Split(strings.Trim(event, "/"), "/")
	if len(parts) >= 4 && parts[0] == "admin" && parts[1] == "addons" {
		return parts[2]
	}
	if len(parts) >= 3 && parts[0] == "addons" {
		return parts[1]
	}
	return ""
}

// RegisterMsg 注册消息
func RegisterMsg(handlers EventHandlers) {
	for id, f := range handlers {
		if _, ok := routers[id]; ok {
			g.Log().Fatalf(mctx, "RegisterMsg function id %v: already registered", id)
			return
		}
		routers[id] = f
	}
}
