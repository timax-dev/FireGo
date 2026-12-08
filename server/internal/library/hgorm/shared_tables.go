// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

// 共享表白名单（P0-02）
//
// 背景：旧实现把「不含 tenant_id 的表」一律视为平台共享数据直接放行，
// 新增业务表若漏加 tenant_id 就会自动变成跨租户可读，属于静默隔离缺口。
//
// 现在改为显式登记：只有登记在白名单中的表才允许在身份请求中不带 tenant_id 访问；
// 未登记且不含 tenant_id 的表一律 fail-closed（由 hook.TenantTableGuard 拦截）。
//
// 登记要求（逐表说明理由）：
//   - 平台级主数据 / 平台统一维护：平台自身的数据，租户只读引用；
//   - 基础设施表：不属于任何业务租户（缓存、队列、迁移版本、许可证）；
//   - 关联表例外：hg_admin_role_menu / hg_admin_role_casbin 为角色继承关联行，
//     虽无 tenant_id，但**不得**登记为共享表，必须经租户内角色作用域方法访问，
//     否则仅凭客户端提交的 role_id 就能跨租户增删关联行。
var sharedTables = map[string]string{
	"hg_admin_menu":         "平台统一维护的菜单树，租户角色仅做授权引用",
	"hg_sys_addons_config":  "插件全局配置，平台级单例",
	"hg_sys_addons_install": "插件安装状态，平台级",
	"hg_sys_blacklist":      "IP/访问黑名单，平台级安全配置",
	"hg_sys_cache":          "缓存元数据，基础设施表",
	"hg_sys_cron":           "定时任务定义，平台级调度元数据",
	"hg_sys_cron_group":     "定时任务分组，平台级调度元数据",
	"hg_sys_gen_codes":      "代码生成配置，平台开发工具数据",
	"hg_sys_migration":      "迁移版本表，平台级元数据",
	"hg_sys_provinces":      "行政区划基准数据，全局只读",
	"hg_sys_queue_message":  "队列消息表，基础设施表",
	"hg_sys_serve_license":  "服务许可证，平台级",
	"hg_sys_tenant":         "租户主数据，平台级（租户只读自身）",
	"hg_sys_package":        "套餐档案，平台级主数据",
	"hg_sys_package_menu":   "套餐功能授权（套餐→菜单集合），平台级主数据",
}

var (
	sharedTablesMu    sync.RWMutex
	sharedTablesExtra = map[string]string{}
)

// RegisterSharedTable 登记额外共享表（仅限平台级主数据/基础设施）。
// 供插件在自身初始化时登记其平台级表；业务租户表禁止登记。
func RegisterSharedTable(table, reason string) {
	if table == "" {
		return
	}
	sharedTablesMu.Lock()
	defer sharedTablesMu.Unlock()
	sharedTablesExtra[gstr.ToLower(table)] = reason
}

// IsSharedTable 判断表是否为登记在册的共享表
func IsSharedTable(table string) bool {
	name := normalizeTableName(table)
	if name == "" {
		return false
	}
	if _, ok := sharedTables[name]; ok {
		return true
	}
	sharedTablesMu.RLock()
	defer sharedTablesMu.RUnlock()
	_, ok := sharedTablesExtra[name]
	return ok
}

// SharedTables 返回当前登记的共享表清单（快照，用于诊断与测试）
func SharedTables() map[string]string {
	out := make(map[string]string, len(sharedTables))
	for k, v := range sharedTables {
		out[k] = v
	}
	sharedTablesMu.RLock()
	defer sharedTablesMu.RUnlock()
	for k, v := range sharedTablesExtra {
		out[k] = v
	}
	return out
}

// normalizeTableName 归一化表名：去引号、去空白、取首个 token（忽略别名）。
// 「user u」→「user」；「"hg_admin_member"」→「hg_admin_member」。
func normalizeTableName(table string) string {
	s := gstr.Trim(table)
	s = gstr.Replace(s, "\"", "")
	s = gstr.Replace(s, "`", "")
	s = gstr.Trim(s)
	if pos := gstr.Pos(s, " "); pos > 0 {
		s = s[:pos]
	}
	if pos := gstr.Pos(s, "."); pos > 0 {
		s = s[pos+1:]
	}
	return gstr.ToLower(gstr.Trim(s))
}

// AuditUnregisteredTable 记录未登记且无 tenant_id 表的访问（仅告警，便于补登记）
func AuditUnregisteredTable(ctx context.Context, table, sql string) {
	g.Log().Warningf(ctx, "多租户共享表白名单：未登记且不含 tenant_id 的表被身份请求访问 table=%v sql=%v", table, sql)
}
