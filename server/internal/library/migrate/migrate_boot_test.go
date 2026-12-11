// 并发启动迁移互斥测试（G-11 连带修复验收，MG01～MG05）
//
// 运行：server 目录下 go test ./internal/library/migrate/ -run TestConcurrentBootPg -v
//
// 背景：滚动发布时多实例同时启动，PostgreSQL 的 CREATE TABLE IF NOT EXISTS 在并发下
// 仍可能撞 pg_type_typname_nsp_index 唯一索引，使后启动的实例 Fatal 退出
// （G-11 双实例验证时实测复现）。修复为迁移临界区先取跨实例锁。
// 本测试以 4 路并发 Run 复现该场景，断言全部成功且每份脚本恰好应用一次。
//
// 使用独立库 hotgo_g11_boot，与开发库 hotgo、G-03 的 hotgo_g03_verify 完全隔离。
// 无 PostgreSQL 环境时自动跳过。

package migrate_test

import (
	"os"
	"sync"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/library/migrate"
)

const bootDB = "hotgo_g11_boot"

var bootLink = "pgsql:" + envOrDefault("PGUSER", "postgres") + ":" + envOrDefault("PGPASSWORD", "hg123456") + "@tcp(" + envOrDefault("PGHOST", "127.0.0.1") + ":" + envOrDefault("PGPORT", "5432") + ")/" + bootDB

func TestConcurrentBootPg(t *testing.T) {
	chdirServerRoot(t)

	seed, err := os.ReadFile("storage/data/hotgo-pg.sql")
	if err != nil {
		t.Fatalf("种子 SQL 不可读，跳过: %v", err)
	}
	if _, err := os.Stat("storage/data/migrate"); err != nil {
		t.Fatal("迁移脚本目录不可读，跳过")
	}

	gdb.SetConfig(gdb.Config{
		"default": gdb.ConfigGroup{
			gdb.ConfigNode{Type: "pgsql", Link: bootLink, Timezone: "Asia/Shanghai"},
		},
		"setup": gdb.ConfigGroup{
			gdb.ConfigNode{Type: "pgsql", Link: setupLink, Timezone: "Asia/Shanghai"},
		},
	})

	ctx := gctx.New()
	if _, err := g.DB("setup").Exec(ctx, "SELECT 1"); err != nil {
		t.Fatalf("PostgreSQL 不可用，跳过并发启动验证: %v", err)
	}

	if _, err := g.DB("setup").Exec(ctx, "DROP DATABASE IF EXISTS "+bootDB+" WITH (FORCE)"); err != nil {
		t.Fatalf("清理验证库失败: %v", err)
	}
	if _, err := g.DB("setup").Exec(ctx, "CREATE DATABASE "+bootDB); err != nil {
		t.Fatalf("创建验证库失败: %v", err)
	}
	t.Cleanup(func() {
		bg := gctx.New()
		if _, e := g.DB("setup").Exec(bg, "DROP DATABASE IF EXISTS "+bootDB+" WITH (FORCE)"); e != nil {
			t.Logf("清理验证库失败（需手工删除 %s）: %v", bootDB, e)
		}
	})

	if _, err := g.DB().Exec(ctx, string(seed)); err != nil {
		t.Fatalf("导入种子失败: %+v", err)
	}

	// 4 路并发启动：修复前此处必有实例因 pg_type 唯一索引冲突而失败
	const workers = 4
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := migrate.Run(gctx.New()); e != nil {
				mu.Lock()
				errs = append(errs, e)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	detail := "全部成功"
	if len(errs) > 0 {
		detail = errs[0].Error()
	}
	report(t, "MG01", "4路并发启动迁移全部成功", len(errs) == 0, detail)

	want := countPgsqlScripts(t)
	applied := countOf(t, ctx, "SELECT count(*) FROM "+migrate.TableMigration)
	report(t, "MG02", "每份脚本恰好应用一次", applied == want,
		"applied="+itoa(applied)+" want="+itoa(want))

	distinct := countOf(t, ctx, "SELECT count(DISTINCT name) FROM "+migrate.TableMigration)
	report(t, "MG03", "版本记录无重复", distinct == applied,
		"distinct="+itoa(distinct)+" rows="+itoa(applied))

	// 并发启动后再启动一次：仍幂等
	if err := migrate.Run(gctx.New()); err != nil {
		t.Fatalf("并发启动后再次执行迁移失败: %+v", err)
	}
	applied2 := countOf(t, ctx, "SELECT count(*) FROM "+migrate.TableMigration)
	report(t, "MG04", "并发启动后重复启动仍幂等", applied2 == applied,
		itoa(applied)+" -> "+itoa(applied2))

	// 结构完整性：并发未留下半应用状态
	tenantTable := countOf(t, ctx, "SELECT count(*) FROM information_schema.tables WHERE table_name='hg_sys_tenant'")
	cols := countOf(t, ctx, "SELECT count(DISTINCT table_name) FROM information_schema.columns "+
		"WHERE column_name='tenant_id' AND table_schema='public'")
	report(t, "MG05", "并发启动后结构完整", tenantTable == 1 && cols == 30,
		"租户表="+itoa(tenantTable)+" 归属表="+itoa(cols))
}
