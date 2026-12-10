// Package global
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package global

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/library/hgrds/pubsub"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// SubscribeClusterSync 订阅集群同步，可以用来集中同步数据、状态等
//
// P0-08 可靠收敛：
//   - 启动时先做一次全量加载，保证不以「错过启动前的广播」开头；
//   - 每个 channel 登记重连后全量兜底回调，断连恢复后自动收敛；
//   - 订阅本身具备自动重连（见 pubsub.subscribeLoop）。
//
// 三者叠加后，不依赖单次广播即可保证最终一致。
func SubscribeClusterSync(ctx context.Context) {
	if !simple.IsCluster(ctx) {
		return
	}

	// 1) 启动全量加载（广播不可回放，必须主动初始化一次）
	clusterFullSync(ctx)

	// 2) 登记各 channel 的重连兜底回调（幂等、可重复执行）
	pubsub.RegisterResync(consts.ClusterSyncSysconfig, func(ctx context.Context) {
		if err := service.SysConfig().LoadConfig(ctx); err != nil {
			g.Log().Warningf(ctx, "订阅重连兜底：重载系统配置失败 err:%v", err)
		}
	})
	pubsub.RegisterResync(consts.ClusterSyncSysBlacklist, func(ctx context.Context) {
		service.SysBlacklist().Load(ctx)
	})
	pubsub.RegisterResync(consts.ClusterSyncSysSuperAdmin, func(ctx context.Context) {
		service.AdminMember().LoadSuperAdmin(ctx)
	})
	pubsub.RegisterResync(consts.ClusterSyncTenantUsable, func(ctx context.Context) {
		tenantconf.ClearTenantCache(ctx)
	})
	pubsub.RegisterResync(consts.ClusterSyncModuleRuntime, resyncModuleRuntime)
	pubsub.RegisterResync(consts.ClusterSyncCasbin, func(ctx context.Context) {
		if err := syncCasbinRefresh(ctx); err != nil {
			g.Log().Warningf(ctx, "订阅重连兜底：casbin 策略重载失败 err:%v", err)
		}
	})

	err := pubsub.SubscribeMap(map[string]pubsub.SubHandler{
		consts.ClusterSyncSysconfig:     service.SysConfig().ClusterSync,             // 系统配置
		consts.ClusterSyncSysBlacklist:  service.SysBlacklist().ClusterSync,          // 系统黑名单
		consts.ClusterSyncSysSuperAdmin: service.AdminMember().ClusterSyncSuperAdmin, // 超管
		consts.ClusterSyncTenantUsable:  syncTenantUsable,                            // 租户可用性缓存（G-11）
		consts.ClusterSyncModuleRuntime: syncModuleRuntime,                           // 模块运行状态缓存
		consts.ClusterSyncCasbin:        syncCasbin,                                  // casbin 策略缓存（G-16）
	})

	if err != nil {
		g.Log().Fatal(ctx, err)
	}
}

// clusterFullSync 启动时全量加载集群同步相关状态（P0-08）。
// 各加载函数均为幂等全量刷新，失败仅告警不阻断启动（后续重连兜底会再次尝试）。
func clusterFullSync(ctx context.Context) {
	if err := service.SysConfig().LoadConfig(ctx); err != nil {
		g.Log().Warningf(ctx, "启动全量加载：系统配置失败 err:%v", err)
	}
	service.SysBlacklist().Load(ctx)
	service.AdminMember().LoadSuperAdmin(ctx)
	tenantconf.ClearTenantCache(ctx)
	addons.InvalidateModuleEnabledCache(ctx, "")
	if err := syncCasbinRefresh(ctx); err != nil {
		g.Log().Warningf(ctx, "启动全量加载：casbin 策略失败 err:%v", err)
	}
}

// syncCasbinRefresh 全量重建本节点 casbin 策略（幂等，不广播，避免集群回环）。
func syncCasbinRefresh(ctx context.Context) error {
	return casbin.Refresh(ctx)
}

// syncTenantUsable 租户可用性缓存失效广播的订阅端（G-11）。
//
// 载荷为租户 ID 字符串；解析失败或 <=0 时清空本节点全部可用性缓存
// （宁可多清一次重新回源，不可漏清导致已停用租户仍可操作）。
// 只做本地失效、不再发布消息，避免集群回环。
func syncTenantUsable(ctx context.Context, message *gredis.Message) {
	var tenantId int64
	if message != nil {
		tenantId = gconv.Int64(message.Payload)
	}
	if tenantId > 0 {
		tenantconf.InvalidateTenantCache(ctx, tenantId)
		return
	}
	tenantconf.ClearTenantCache(ctx)
}

// syncModuleRuntime 处理模块运行状态缓存失效广播，仅清理本进程，避免集群回环。
func syncModuleRuntime(ctx context.Context, message *gredis.Message) {
	if message == nil {
		addons.InvalidateModuleEnabledCache(ctx, "")
		return
	}
	addons.InvalidateModuleEnabledCache(ctx, message.Payload)
}

// resyncModuleRuntime 在订阅重连后全清模块运行状态缓存。
func resyncModuleRuntime(ctx context.Context) {
	addons.InvalidateModuleEnabledCache(ctx, "")
}

// PublishClusterSync 推送集群同步消息，如果没有开启集群部署，则不进行推送
func PublishClusterSync(ctx context.Context, channel string, message interface{}) {
	if !simple.IsCluster(ctx) {
		return
	}

	mutex := lock.Mutex(fmt.Sprintf("%s:%s", "lock", channel))
	err := mutex.LockFunc(ctx, func() {
		if _, err := pubsub.Publish(ctx, channel, message); err != nil {
			g.Log().Warningf(ctx, "PublishClusterSync %v err:%v", channel, err)
		}
	})
	if err != nil {
		g.Log().Warningf(ctx, "PublishClusterSync %v LockFunc err:%v", channel, err)
	}
}
