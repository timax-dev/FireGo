package migrate_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/library/migrate"
)

// 全新环境安装的可重复验证。
//
// 自举流程：建一次性库 -> 导入合并后的种子 -> 断言「仅种子」即结构完整
// -> 跑执行器断言幂等无副作用 -> 再跑一次断言版本记录不变。
//
// 使用独立库 hotgo_g03_verify，与开发库 hotgo 完全隔离，不影响运行中的实例。
// 无 PostgreSQL 环境时自动跳过。
const (
	verifyDB = "hotgo_g03_verify"
)

var (
	setupLink  = "pgsql:" + envOrDefault("PGUSER", "postgres") + ":" + envOrDefault("PGPASSWORD", "hg123456") + "@tcp(" + envOrDefault("PGHOST", "127.0.0.1") + ":" + envOrDefault("PGPORT", "5432") + ")/postgres"
	verifyLink = "pgsql:" + envOrDefault("PGUSER", "postgres") + ":" + envOrDefault("PGPASSWORD", "hg123456") + "@tcp(" + envOrDefault("PGHOST", "127.0.0.1") + ":" + envOrDefault("PGPORT", "5432") + ")/" + verifyDB
)

// chdirServerRoot 切换到 server 运行根目录。
// 用源文件位置推导绝对路径：Chdir 是进程级副作用，同包多个测试依次执行时
// 相对路径会在第二次切换时跑错目录。
func chdirServerRoot(t *testing.T) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位测试源文件路径")
	}
	// thisFile = <root>/internal/library/migrate/migrate_pg_test.go
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile))))
	if err := os.Chdir(root); err != nil {
		t.Fatalf("切换到 server 根目录失败: %v", err)
	}
}

func TestFreshInstallPg(t *testing.T) {
	chdirServerRoot(t)

	seedPath := "storage/data/hotgo-pg.sql"
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("种子 SQL 不可读，跳过: %v", err)
	}
	if _, err := os.Stat("storage/data/migrate"); err != nil {
		t.Fatal("迁移脚本目录不可读，跳过")
	}

	gdb.SetConfig(gdb.Config{
		"default": gdb.ConfigGroup{
			gdb.ConfigNode{Type: "pgsql", Link: verifyLink, Timezone: "Asia/Shanghai"},
		},
		"setup": gdb.ConfigGroup{
			gdb.ConfigNode{Type: "pgsql", Link: setupLink, Timezone: "Asia/Shanghai"},
		},
	})

	ctx := gctx.New()
	if _, err := g.DB("setup").Exec(ctx, "SELECT 1"); err != nil {
		t.Fatalf("PostgreSQL 不可用，跳过全新安装验证: %v", err)
	}

	// F01 建一次性验证库（先强制断开既有连接）
	if _, err := g.DB("setup").Exec(ctx, "DROP DATABASE IF EXISTS "+verifyDB+" WITH (FORCE)"); err != nil {
		t.Fatalf("清理验证库失败: %v", err)
	}
	if _, err := g.DB("setup").Exec(ctx, "CREATE DATABASE "+verifyDB); err != nil {
		t.Fatalf("创建验证库失败: %v", err)
	}
	report(t, "F01", "一次性验证库建立", true, verifyDB)

	// F02 导入合并后的种子（整份一次 Exec，验证 lib/pq 多语句支持）
	if _, err := g.DB().Exec(ctx, string(seed)); err != nil {
		t.Fatalf("导入种子失败: %+v", err)
	}
	report(t, "F02", "合并种子整份导入成功", true, "")

	// —— 仅种子路径：不跑执行器就应结构完整（DoD-1 可安装）——
	report(t, "F03", "仅种子即含租户主数据表",
		countOf(t, ctx, "SELECT count(*) FROM information_schema.tables WHERE table_name='hg_sys_tenant'") == 1, "")

	cols := countOf(t, ctx, "SELECT count(DISTINCT table_name) FROM information_schema.columns "+
		"WHERE column_name='tenant_id' AND table_schema='public'")
	report(t, "F04", "仅种子即含 30 张租户归属表", cols == 30, "表数="+itoa(cols))

	report(t, "F05", "租户管理菜单与开通/续期按钮齐全",
		countOf(t, ctx, "SELECT count(*) FROM hg_admin_menu WHERE name='system_tenant'") == 1 &&
			countOf(t, ctx, "SELECT count(*) FROM hg_admin_menu WHERE permissions IN ('/tenant/open','/tenant/renew')") == 2, "")

	tenants := countOf(t, ctx, "SELECT count(*) FROM hg_sys_tenant")
	assigned := countOf(t, ctx, "SELECT count(*) FROM hg_admin_member WHERE tenant_id>0")
	report(t, "F06", "种子存量归属已回填", tenants >= 1 && assigned >= 1,
		"租户="+itoa(tenants)+" 已归属成员="+itoa(assigned))

	tz := countOf(t, ctx, "SELECT count(*) FROM information_schema.columns WHERE table_name='hg_sys_tenant' "+
		"AND column_name IN ('created_at','updated_at','expire_at') AND data_type='timestamp with time zone'")
	report(t, "F07", "租户时间列为 timestamptz", tz == 3, "列数="+itoa(tz))

	report(t, "F08", "仅种子阶段尚无版本表",
		countOf(t, ctx, "SELECT count(*) FROM information_schema.tables WHERE table_name='"+migrate.TableMigration+"'") == 0, "")

	// —— 叠加执行器：真实启动会再跑一遍迁移，必须无副作用 ——
	before := snapshot(t, ctx)
	if err := migrate.Run(ctx); err != nil {
		t.Fatalf("在已合并种子上执行迁移失败（全新环境启动会失败）: %+v", err)
	}
	dialect, err := migrate.Dialect(ctx)
	report(t, "F09", "方言识别为 pgsql", err == nil && dialect == "pgsql", "dialect="+dialect)

	applied := countOf(t, ctx, "SELECT count(*) FROM "+migrate.TableMigration)
	wantScripts := countPgsqlScripts(t)
	report(t, "F10", "版本表记录全部 pgsql 脚本", applied == wantScripts,
		"applied="+itoa(applied)+" want="+itoa(wantScripts))

	after := snapshot(t, ctx)
	for _, k := range []string{"cols", "tenants", "members", "menus"} {
		report(t, "F11_"+k, "叠加执行后 "+k+" 不变", before[k] == after[k],
			itoa(before[k])+" -> "+itoa(after[k]))
	}
	report(t, "F12", "表数仅增版本表(+1)", after["tables"]-before["tables"] == 1,
		itoa(before["tables"])+" -> "+itoa(after["tables"]))

	// —— 二次启动：幂等 ——
	if err := migrate.Run(ctx); err != nil {
		t.Fatalf("二次执行迁移失败（幂等性破坏）: %+v", err)
	}
	applied2 := countOf(t, ctx, "SELECT count(*) FROM "+migrate.TableMigration)
	report(t, "F13", "重复启动幂等，版本记录不变", applied2 == applied,
		itoa(applied)+" -> "+itoa(applied2))

	// 清理一次性库，避免残留
	if _, err := g.DB("setup").Exec(ctx, "DROP DATABASE IF EXISTS "+verifyDB+" WITH (FORCE)"); err != nil {
		t.Logf("清理验证库失败（需手工删除 %s）: %v", verifyDB, err)
	}
}

func snapshot(t *testing.T, ctx context.Context) map[string]int {
	t.Helper()
	return map[string]int{
		"tables":  countOf(t, ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'"),
		"cols":    countOf(t, ctx, "SELECT count(DISTINCT table_name) FROM information_schema.columns WHERE column_name='tenant_id' AND table_schema='public'"),
		"tenants": countOf(t, ctx, "SELECT count(*) FROM hg_sys_tenant"),
		"members": countOf(t, ctx, "SELECT count(*) FROM hg_admin_member"),
		"menus":   countOf(t, ctx, "SELECT count(*) FROM hg_admin_menu"),
	}
}

func countOf(t *testing.T, ctx context.Context, sql string) int {
	t.Helper()
	v, err := g.DB().GetValue(ctx, sql)
	if err != nil {
		t.Fatalf("查询失败: %v (sql=%s)", err, sql)
	}
	return v.Int()
}

// countPgsqlScripts 动态统计 pgsql 迁移脚本数，避免新增迁移时硬编码计数失效。
// 依赖 chdirServerRoot 已切换到运行根。
func countPgsqlScripts(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("storage/data/migrate")
	if err != nil {
		t.Fatalf("读取迁移目录失败: %v", err)
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_pgsql.sql") {
			n++
		}
	}
	return n
}
