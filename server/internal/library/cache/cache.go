// Package cache
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cache

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gfile"
	"hotgo/internal/library/cache/file"
	"hotgo/internal/library/cache/pgsql"
)

// cache 缓存驱动
var cache *gcache.Cache

// Instance 缓存实例
func Instance() *gcache.Cache {
	if cache == nil {
		panic("cache uninitialized.")
	}
	return cache
}

// SetAdapter 设置缓存适配器
//
// P0-07：集群部署前置校验。system.isCluster=true 时必须 cache.adapter=redis，
// 否则直接中止启动（跨节点登录态、绑定、登出、失败计数无法共享）。
func SetAdapter(ctx context.Context) {
	adapterName, err := ValidateClusterAdapter(ctx)
	if err != nil {
		g.Log().Fatalf(ctx, "缓存/集群配置校验失败，已中止启动：%+v", err)
		return
	}

	var adapter gcache.Adapter

	switch adapterName {
	case "redis":
		adapter = gcache.NewAdapterRedis(g.Redis())
	case "pgsql":
		adapter = pgsql.New(g.DB())
	case "file":
		fileDir := g.Cfg().MustGet(ctx, "cache.fileDir").String()
		if fileDir == "" {
			g.Log().Fatal(ctx, "file path must be configured for file caching.")
			return
		}

		if !gfile.Exists(fileDir) {
			if err := gfile.Mkdir(fileDir); err != nil {
				g.Log().Fatalf(ctx, "failed to create the cache directory. procedure, err:%+v", err)
				return
			}
		}
		adapter = file.NewAdapterFile(fileDir)
	default:
		adapter = gcache.NewAdapterMemory()
	}

	// 数据库缓存，默认和通用缓冲驱动一致，如果你不想使用默认的，可以自行调整
	g.DB().GetCache().SetAdapter(adapter)

	// 通用缓存
	cache = gcache.New()
	cache.SetAdapter(adapter)
}

// InitForTest 初始化内存缓存适配器（仅供单元测试使用）。
// 生产环境由 global.Init 调用 SetAdapter。测试若需运行涉及 cache.Instance() 的
// 业务路径（如登录失败计数、Token 会话），必须先调用本函数避免 nil panic。
func InitForTest() {
	if cache != nil {
		return
	}
	adapter := gcache.NewAdapterMemory()
	cache = gcache.New()
	cache.SetAdapter(adapter)
}
