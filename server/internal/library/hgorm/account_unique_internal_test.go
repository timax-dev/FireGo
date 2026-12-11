// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

import (
	"context"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

// captureWhereSQL 执行查询并捕获最终 SQL（不真正取数）。
func captureWhereSQL(t *testing.T, m *gdb.Model) string {
	t.Helper()
	var sql string
	m = m.Hook(gdb.HookHandler{
		Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			sql = in.Sql
			return nil, nil
		},
	})
	_, _ = m.Count()
	return sql
}

// requireTable 校验目标表存在；缺失时 Skip（集成项需 --fresh 导入种子）。
//
// 这是环境前提校验，不是掩盖失败：正式门禁（scripts/test-tenant.sh --fresh）
// 会导入含该表的种子，不会走到跳过分支。
func requireTable(t *testing.T, table string) {
	t.Helper()
	v, err := g.DB().Ctx(context.Background()).Raw(
		"SELECT COUNT(1) FROM information_schema.tables WHERE table_name = ? AND table_schema = 'public'", table).Value()
	if err != nil {
		t.Fatalf("检查表是否存在失败: %+v", err)
	}
	if v.Int() == 0 {
		t.Fatalf("集成项需表 %s，当前库缺失；请用 scripts/test-tenant.sh --fresh 执行", table)
	}
}

// TestTenantUniqueScope_AccountDomain 账号归属域的唯一性边界为 account_id（P8 R4）。
//
// 判定依据是字段形态（含 account_id 且不含 tenant_id），不依赖表名——
// Model 未导出表名访问器，且该形态正是账号域建表约定。
func TestTenantUniqueScope_AccountDomain(t *testing.T) {
	newCtx := func(accountId int64) context.Context {
		return context.WithValue(gctx.New(), consts.ContextHTTPKey, &model.Context{
			User: &model.Identity{
				Id:        12,
				AccountId: accountId,
				TenantId:  8,
				DeptType:  consts.DeptTypeTenant,
			},
		})
	}

	t.Run("账号表按 account_id 建边界", func(t *testing.T) {
		requireTable(t, "hg_test_account_device")
		// hg_test_account_device 含 account_id 且无 tenant_id
		m, err := tenantUniqueScope(newCtx(1001), g.DB().Model("hg_test_account_device"))
		if err != nil {
			t.Fatalf("意外错误: %+v", err)
		}
		sql := captureWhereSQL(t, m)
		if !strings.Contains(sql, "account_id") {
			t.Errorf("账号表唯一性应按 account_id 过滤，实际 SQL: %s", sql)
		}
		if strings.Contains(sql, "tenant_id") {
			t.Errorf("账号表唯一性不应带 tenant_id 条件，实际 SQL: %s", sql)
		}
	})

	t.Run("账号身份缺账号ID时拒绝", func(t *testing.T) {
		requireTable(t, "hg_test_account_device")
		// fail-closed：不允许退化为全局校验（会把其他账号的行算作冲突）
		_, err := tenantUniqueScope(newCtx(0), g.DB().Model("hg_test_account_device"))
		if err == nil {
			t.Error("账号身份缺账号ID时必须拒绝，不能退化为全局校验")
		}
	})

	t.Run("租户表仍按 tenant_id 边界", func(t *testing.T) {
		// 回归：tenant 域行为不因新增分支而改变
		m, err := tenantUniqueScope(newCtx(1001), g.DB().Model("hg_addon_hgexample_tenant_order"))
		if err != nil {
			t.Fatalf("意外错误: %+v", err)
		}
		sql := captureWhereSQL(t, m)
		if !strings.Contains(sql, "tenant_id") {
			t.Errorf("租户表唯一性仍应按 tenant_id 过滤，实际 SQL: %s", sql)
		}
	})
}
