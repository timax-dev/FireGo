// Package global
//
// File: casbin.go
// Description: casbin 策略缓存的集群同步：本地刷新后广播，各节点各自重建策略
//
// 背景：casbin.Refresh 只重建本进程内存策略。策略源虽是库表，但加载后常驻内存，
// 因此角色/菜单授权变更若只刷新处理该请求的节点，其余节点会一直用旧策略判定权限，
// 直到各自重启——与 G-11 修复的租户可用性缓存属同一类「进程内缓存缺广播」缺陷。
// 授权收紧（撤权、停用角色、删菜单）尤其敏感：未重载的节点会继续放行已撤销的权限。

package global

import (
	"context"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
)

// RefreshCasbinCluster 刷新本节点 casbin 策略，成功后广播让集群内各节点重建策略。
//
// 本地刷新失败时不广播：本地尚未生效，通知其他节点重载没有意义；
// 且调用方需要拿到错误，向用户提示「数据已保存，但权限刷新失败」。
//
// 业务侧凡改动角色/菜单授权（含租户开通时的初始授权）都应调用本函数，
// 而不是直接调 casbin.Refresh；后者仅用于本节点启动时的首次加载。
func RefreshCasbinCluster(ctx context.Context) error {
	if err := casbin.Refresh(ctx); err != nil {
		return err
	}
	PublishClusterSync(ctx, consts.ClusterSyncCasbin, nil)
	return nil
}

// syncCasbin 处理其他节点的策略刷新通知：只重建本地策略，不再发布，避免集群回环。
//
// 策略全量来自库表，故忽略载荷。重载失败时本节点会保留旧策略：
// 此时权限判定可能偏宽（已撤销的权限仍被放行），故记 Error 级日志供告警，
// 需运维介入（重试保存该角色/菜单，或重启该节点）。相比修复前「所有其他节点
// 一律长期陈旧」，影响面已收敛到重载失败的个别节点。
func syncCasbin(ctx context.Context, _ *gredis.Message) {
	if err := casbin.Refresh(ctx); err != nil {
		g.Log().Errorf(ctx, "syncCasbin 重载 casbin 策略失败，本节点仍在用旧策略，权限判定可能偏宽，请重试授权操作或重启本节点: %+v", err)
	}
}
