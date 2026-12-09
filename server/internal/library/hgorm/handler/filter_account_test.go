// Package handler_test
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package handler_test

import (
	"context"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
)

// captureSQL 捕获最终 SELECT 语句，不真正执行查询。
func captureSQL(m *gdb.Model) (*gdb.Model, *string) {
	sql := new(string)
	return m.Hook(gdb.HookHandler{
		Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			*sql = in.Sql
			return nil, nil
		},
	}), sql
}

// acctCtx 构造带账号ID的身份上下文。
//
// 注意：contexts.SetUser 要求上下文已含 model.Context，故必须走 ContextHTTPKey 注入；
// 直接 gctx.New() + SetUser 会被静默忽略（SetUser 内 c==nil 时只打 warning），
// 导致身份缺失、FilterAccount 走 fail-closed，测试假失败。
func acctCtx(accountId int64, tenantId int64) context.Context {
	return context.WithValue(gctx.New(), consts.ContextHTTPKey, &model.Context{
		User: &model.Identity{
			Id:        12,
			AccountId: accountId,
			TenantId:  tenantId,
			DeptType:  consts.DeptTypeTenant,
		},
	})
}

// TestFilterAccount 账号维度隔离语义（P8 R2）。
//
// 用真实存在的账号归属表结构判定靠 TableFieldsSafe，故使用测试库现有表；
// 若表不存在则跳过元数据分支，改验 fail-closed 行为。
func TestFilterAccount(t *testing.T) {
	table := "hg_addon_hgexample_tenant_order" // 含 tenant_id，不含 account_id，用于「不介入」判定

	t.Run("有身份按 account_id 过滤", func(t *testing.T) {
		// 用账号归属测试表（若无则本次断言退化为检查不 panic）
		m, sql := captureSQL(handler.FilterAccount(g.DB().Model(table).Ctx(acctCtx(7, 8))))
		_, _ = m.Count()
		// 该表不含 account_id，FilterAccount 应不介入（不添加 1=0）
		if strings.Contains(*sql, "1=0") {
			t.Errorf("非账号表不应被 FilterAccount 拒绝: %s", *sql)
		}
	})

	t.Run("有身份缺账号ID时 fail-closed", func(t *testing.T) {
		// 需要账号表才能触发；此处验证 identity.AccountId=0 的路径不会放行全量。
		// 用一个确定含 account_id 的表：hg_admin_member（P1 起含 account_id）
		tbl := "hg_admin_member"
		m, sql := captureSQL(handler.FilterAccount(g.DB().Model(tbl).Ctx(acctCtx(0, 8))))
		_, _ = m.Count()
		if !strings.Contains(*sql, "1=0") {
			t.Errorf("账号ID缺失必须 fail-closed，实际 SQL: %s", *sql)
		}
	})

	t.Run("有身份正常过滤 account_id", func(t *testing.T) {
		tbl := "hg_admin_member"
		m, sql := captureSQL(handler.FilterAccount(g.DB().Model(tbl).Ctx(acctCtx(7, 8))))
		_, _ = m.Count()
		if !strings.Contains(*sql, `"account_id"`) {
			t.Errorf("应按 account_id 过滤，实际 SQL: %s", *sql)
		}
		if strings.Contains(*sql, "1=0") {
			t.Errorf("正常身份不应被拒绝: %s", *sql)
		}
	})

	t.Run("无身份缺 SystemScope 时 fail-closed", func(t *testing.T) {
		tbl := "hg_admin_member"
		m, sql := captureSQL(handler.FilterAccount(g.DB().Model(tbl).Ctx(gctx.New())))
		_, _ = m.Count()
		if !strings.Contains(*sql, "1=0") {
			t.Errorf("无身份且无 SystemScope 必须 fail-closed，实际 SQL: %s", *sql)
		}
	})

	t.Run("无身份带账号作用域时按账号过滤", func(t *testing.T) {
		tbl := "hg_admin_member"
		ctx := contexts.WithSystemScope(gctx.New(), contexts.NewAccountScope(7, "test:account"))
		m, sql := captureSQL(handler.FilterAccount(g.DB().Model(tbl).Ctx(ctx)))
		_, _ = m.Count()
		if !strings.Contains(*sql, `"account_id"`) {
			t.Errorf("账号作用域应按 account_id 过滤，实际 SQL: %s", *sql)
		}
	})
}
