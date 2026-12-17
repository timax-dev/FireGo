// Package websocket
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package websocket

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
)

// identityVerifier 消息级身份重验（P0-10）。
//
// 背景：WebSocket 握手时会恢复身份（DeliverUserContext → BindUserContext），但长连接
// 建立后，账号停用、成员软删、角色/租户变更、登出等都可能在服务端已生效，而连接
// 仍持有旧身份继续收发消息。仅靠前端重连不是安全边界。
//
// 目标：每条消息处理前，以数据库当前状态重验身份有效性（成员存在、启用、租户可用），
// 失效则拒绝该消息并关闭连接，迫使客户端用新凭据重新握手。
//
// 该函数可通过 SetIdentityVerifier 注入，便于单测替换；默认实现查库。
var identityVerifier IdentityVerifier = defaultIdentityVerifier

// IdentityVerifier 校验连接身份是否仍然有效，并返回最新身份。
type IdentityVerifier func(ctx context.Context, user *model.Identity) (*model.Identity, error)

// SetIdentityVerifier 注入身份校验实现（测试或定制）。
func SetIdentityVerifier(v IdentityVerifier) {
	if v == nil {
		return
	}
	identityVerifier = v
}

// revalidateClient 在消息处理前重验客户端身份。
// 返回 (最新身份, nil) 表示有效；(nil, err) 表示失效，调用方应拒绝消息并关闭连接。
func revalidateClient(client *Client) (*model.Identity, error) {
	if client == nil || client.User == nil {
		return nil, gerror.New("连接身份缺失，请重新登录")
	}
	ctx := client.Context()

	// P2-05：Token 会话状态校验——登出/切换/撤销后服务端缓存中的 Token 变为 revoked，
	// 旧连接必须立即失效，不能仅靠数据库版本比对（登出不改数据库版本）。
	if sessionCheck != nil {
		if ok := sessionCheck(client); !ok {
			return nil, gerror.New("登录会话已失效，请重新登录")
		}
	}

	// 数据库版本校验：账号停用/凭据变更、成员停用/删除、租户不可用。
	latest, err := identityVerifier(ctx, client.User)
	if err != nil {
		return nil, err
	}
	if latest == nil {
		return nil, gerror.New("登录身份已失效，请重新登录")
	}

	// P2-05：版本号变化（auth_version/session_version）即关闭旧连接。
	if !sameVersion(client.User, latest) {
		return nil, gerror.New("账号或成员关系已变更，请重新登录")
	}
	return latest, nil
}

// sameVersion 比较账号认证版本与成员会话版本。
func sameVersion(a, b *model.Identity) bool {
	if a == nil || b == nil {
		return false
	}
	if a.AccountId == 0 && b.AccountId == 0 {
		// member 模式（无账号维度）不做版本比较
		return true
	}
	return a.AuthVersion == b.AuthVersion && a.MemberVersion == b.MemberVersion
}

// sessionCheck 会话状态校验器（P2-05，由启动时注入 Token 校验实现）。
var sessionCheck func(client *Client) bool

// SetSessionChecker 注入 Token 会话状态校验实现。
func SetSessionChecker(fn func(client *Client) bool) {
	sessionCheck = fn
}

// defaultIdentityVerifier 以数据库当前状态校验身份。
//
// 复用 AdminSite().BindUserContext：它会重查成员、停用状态、角色/部门与租户可用性，
// 任一项不通过即返回错误。
// 注意：WebSocket 连接上下文由 gctx 派生，不含 model.Context，SetUser 会静默失效，
// 故这里先注入一个最小 model.Context 承载身份，再绑定并读回完整身份。
func defaultIdentityVerifier(ctx context.Context, user *model.Identity) (*model.Identity, error) {
	if user == nil {
		return nil, gerror.New("连接身份缺失，请重新登录")
	}

	// 注入最小上下文容器（已存在则复用），使 BindUserContext 的 SetUser 生效。
	if contexts.Get(ctx) == nil {
		ctx = context.WithValue(ctx, consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	}

	fresh := &model.Identity{
		Id:            user.Id,
		AccountId:     user.AccountId,
		App:           user.App,
		LoginAt:       user.LoginAt,
		AuthVersion:   user.AuthVersion,
		MemberVersion: user.MemberVersion,
	}

	// 通过 service 层重绑（含成员存在/启用、租户可用性校验）。
	if binder != nil {
		if err := binder(ctx, fresh); err != nil {
			return nil, gerror.Wrap(err, "登录身份已失效，请重新登录")
		}
		// 读回绑定后的完整身份（租户、角色、部门等）。
		if bound := contexts.GetUser(ctx); bound != nil {
			bound.App = user.App
			return bound, nil
		}
		return fresh, nil
	}

	// 未注入 binder 时保守放行（仅用于极简测试环境），生产启动会注入真实实现。
	g.Log().Warning(ctx, "websocket 身份重验未注入 binder，按放行处理（仅测试环境应出现）")
	return user, nil
}

// 身份重绑实现（由 global 启动时注入，避免包级循环依赖）
var binder func(ctx context.Context, identity *model.Identity) error

// SetIdentityBinder 注入身份重绑实现。
func SetIdentityBinder(fn func(ctx context.Context, identity *model.Identity) error) {
	binder = fn
}
