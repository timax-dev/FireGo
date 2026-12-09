// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm_test

import (
	"testing"

	"hotgo/internal/library/hgorm"
)

// TestRegisterAccountOwnedTable 账号归属表登记语义（P8 R3）。
func TestRegisterAccountOwnedTable(t *testing.T) {
	const table = "hg_test_account_owned_registry_case"

	if hgorm.IsAccountOwnedTable(table) {
		t.Fatal("未登记的表不应被判为账号归属表")
	}

	hgorm.RegisterAccountOwnedTable(table, "测试：账号级设备表")
	if !hgorm.IsAccountOwnedTable(table) {
		t.Error("登记后应判为账号归属表")
	}

	// 大小写不敏感
	if !hgorm.IsAccountOwnedTable("HG_TEST_ACCOUNT_OWNED_REGISTRY_CASE") {
		t.Error("表名判定应大小写不敏感")
	}

	// 守卫侧传入的表名可能带引号/schema 前缀，归一化后必须能匹配。
	// 这是 TenantTableGuard 与 IsSharedTable 的一致性要求（曾导致账号表被误拒）。
	for _, alias := range []string{`"hg_test_account_owned_registry_case"`, "`hg_test_account_owned_registry_case`", "public.hg_test_account_owned_registry_case"} {
		if !hgorm.IsAccountOwnedTable(alias) {
			t.Errorf("归一化后的表名 %q 应能匹配登记项", alias)
		}
	}

	// 快照包含登记项与理由
	snap := hgorm.AccountOwnedTables()
	if reason, ok := snap[table]; !ok || reason == "" {
		t.Errorf("快照缺少登记项或理由: %v", snap)
	}

	// 空表名安全
	if hgorm.IsAccountOwnedTable("") {
		t.Error("空表名不应判为账号归属表")
	}
	hgorm.RegisterAccountOwnedTable("", "空表名应被忽略")
}
