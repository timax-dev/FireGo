// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

import (
	"sync"
)

// 账号归属表登记（P8，MT-08 §5 R3）。
//
// 背景：hook.TenantTableGuard 对「不含 tenant_id 且未登记为共享表」的表在非平台身份下
// fail-closed，因此只含 account_id 的账号级业务表会被直接拒绝访问。
//
// 这类表既不是平台共享数据（不能进 sharedTables 放行全量），也不是租户数据
// （没有 tenant_id 可过滤），必须单独登记：登记后由 handler.FilterAccount 按
// account_id 隔离，TenantTableGuard 不再拦截。
//
// 约束：
//   - 仅登记「含 account_id、不含 tenant_id」的账号级业务表；
//   - 同时含 tenant_id 与 account_id 的表不得登记（归属语义冲突，应走租户域）；
//   - 登记只改变守卫归属判定，不改变任何访问控制强度——FilterAccount 必须同时就绪。
var (
	accountOwnedTablesMu sync.RWMutex
	accountOwnedTables   = map[string]string{}
)

// RegisterAccountOwnedTable 登记账号归属表。
//
// reason 必填，用于诊断与审计追溯。表名与 IsSharedTable 采用同一套归一化规则
// （去引号/反引号、去 schema 前缀、取空格前首段、小写），避免守卫侧表名带引号
// 时匹配失败（gf Hook 传入的 Table 可能形如 `"hg_test_account_device"`）。
func RegisterAccountOwnedTable(table, reason string) {
	name := normalizeTableName(table)
	if name == "" {
		return
	}
	accountOwnedTablesMu.Lock()
	defer accountOwnedTablesMu.Unlock()
	accountOwnedTables[name] = reason
}

// IsAccountOwnedTable 判断表是否为已登记的账号归属表。
func IsAccountOwnedTable(table string) bool {
	name := normalizeTableName(table)
	if name == "" {
		return false
	}
	accountOwnedTablesMu.RLock()
	defer accountOwnedTablesMu.RUnlock()
	_, ok := accountOwnedTables[name]
	return ok
}

// AccountOwnedTables 返回当前登记的账号归属表清单（快照，用于诊断与测试）。
func AccountOwnedTables() map[string]string {
	accountOwnedTablesMu.RLock()
	defer accountOwnedTablesMu.RUnlock()
	out := make(map[string]string, len(accountOwnedTables))
	for k, v := range accountOwnedTables {
		out[k] = v
	}
	return out
}
