// Package cache
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cache

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// ValidateClusterAdapter 集群缓存前置校验（P0-07）。
//
// 多实例部署（system.isCluster=true）时，登录 Token、Token 绑定、登出状态与
// 登录失败计数都必须跨节点共享，否则会出现「A 节点登录、B 节点不认」「A 节点登出、
// B 节点仍有效」等跨节点登录态不一致。此状态只能由共享缓存（当前为 redis）承载，
// 本地 file/memory/pgsql 都无法满足。
//
// 因此集群开启而缓存适配器不是 redis 时，直接返回错误，由启动流程 Fatalf 中止，
// 而不是带着不一致风险继续启动。非集群部署不受影响。
//
// 返回 (adapter, err)：adapter 为实际生效的适配器名（小写），便于日志与诊断。
func ValidateClusterAdapter(ctx context.Context) (adapter string, err error) {
	adapter = g.Cfg().MustGet(ctx, "cache.adapter", "memory").String()
	isCluster := g.Cfg().MustGet(ctx, "system.isCluster", false).Bool()

	if !isCluster {
		return adapter, nil
	}

	if adapter != "redis" {
		return adapter, gerror.Newf(
			"集群部署(system.isCluster=true)要求 cache.adapter=redis，"+
				"当前为 %q：多实例间 Token/绑定/登出/失败计数无法共享，已拒绝启动",
			adapter)
	}

	// redis 适配器存在但连接不可用同样属于致命配置问题，尽早暴露。
	// g.Redis() 在缺少 redis 配置时会 panic，这里统一 recover 转为错误，
	// 避免校验阶段以 panic 形式中断（更难诊断）。
	if err = pingRedis(ctx); err != nil {
		return adapter, gerror.Wrap(err, "集群部署要求可用的 redis")
	}

	return adapter, nil
}

// pingRedis 探测 redis 可用性，将 g.Redis() 的 panic 转为错误。
func pingRedis(ctx context.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = gerror.Newf("redis 初始化失败: %v", r)
		}
	}()
	_, err = g.Redis().Do(ctx, "PING")
	return err
}
