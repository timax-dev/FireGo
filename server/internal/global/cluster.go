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
	"hotgo/internal/library/hgrds/lock"
	"hotgo/internal/library/hgrds/pubsub"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// SubscribeClusterSync 订阅集群同步，可以用来集中同步数据、状态等
func SubscribeClusterSync(ctx context.Context) {
	if !simple.IsCluster(ctx) {
		return
	}

	err := pubsub.SubscribeMap(map[string]pubsub.SubHandler{
		consts.ClusterSyncSysconfig:     service.SysConfig().ClusterSync,             // 系统配置
		consts.ClusterSyncSysBlacklist:  service.SysBlacklist().ClusterSync,          // 系统黑名单
		consts.ClusterSyncSysSuperAdmin: service.AdminMember().ClusterSyncSuperAdmin, // 超管
		consts.ClusterSyncTenantUsable:  syncTenantUsable,                            // 租户可用性缓存（G-11）
		consts.ClusterSyncCasbin:        syncCasbin,                                  // casbin 策略缓存（G-16）
	})

	if err != nil {
		g.Log().Fatal(ctx, err)
	}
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
