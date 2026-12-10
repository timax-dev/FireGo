// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts

const (
	ClusterSyncSysconfig     = "cluster.sync.sysConfig"    // 系统配置
	ClusterSyncSysBlacklist  = "cluster.sync.sysBlacklist" // 系统黑名单
	ClusterSyncSysSuperAdmin = "cluster.sync.superAdmin"   // 超管
	// ClusterSyncTenantUsable 租户可用性缓存失效广播（G-11）。
	// 载荷为租户 ID 字符串；解析失败或 <=0 时各节点清空全部可用性缓存（宁可多清，不可漏清）。
	ClusterSyncTenantUsable = "cluster.sync.tenantUsable" // 租户停用/到期/删除/续期
	// ClusterSyncModuleRuntime 模块运行状态缓存失效广播，载荷为模块编码；空载荷全清。
	ClusterSyncModuleRuntime = "cluster.sync.moduleRuntime"

	// ClusterSyncCasbin casbin 策略缓存重载。无载荷，各节点自行从库表全量重建。
	// 角色/菜单授权变更后必须广播，否则未处理该请求的节点会一直用旧策略判定权限。
	ClusterSyncCasbin = "cluster.sync.casbin" // 角色/菜单授权变更、租户开通初始授权
)
