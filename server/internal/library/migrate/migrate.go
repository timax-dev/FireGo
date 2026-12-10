// Package migrate 数据库结构迁移执行器。
//
// 设计要点：
//  1. 启动时按方言扫描 storage/data/migrate/*_{dialect}.sql，按文件名顺序执行未应用的脚本；
//  2. 已应用记录在 hg_sys_migration，重复启动不会重跑（幂等第一层）；
//     脚本自身亦为幂等写法（IF NOT EXISTS / 守卫过程），构成第二层保险；
//  3. 本包直接使用 g.DB() 裸执行，不经 hgorm/handler.Model：
//     迁移必须在业务表结构就绪之前运行，此时 tenant_id 等字段可能尚不存在，
//     且版本表属平台级元数据、无租户归属，不应参与行级隔离。
//
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/library/hgrds/lock"
)

const (
	// TableMigration 迁移版本追踪表（平台级元数据，无 tenant_id）
	TableMigration = "hg_sys_migration"

	// DefaultPath 迁移脚本目录，相对运行根路径
	DefaultPath = "storage/data/migrate"

	dialectMysql = "mysql"
	dialectPgsql = "pgsql"
)

// file 一个待执行的迁移脚本
type file struct {
	name     string // 文件名，作为版本键
	path     string // 脚本路径
	checksum string // 内容 MD5，用于识别脚本被改动
}

// Run 执行所有未应用的迁移脚本。
// 任一脚本失败即返回错误并中断，避免半应用状态被后续启动误判为已完成。
//
// 并发启动互斥（G-11 连带修复）：滚动发布时多实例会同时启动，而 PostgreSQL 的
// CREATE TABLE IF NOT EXISTS 在并发下仍可能撞 pg_type_typname_nsp_index 唯一索引，
// 使后启动的实例 Fatal 退出。故临界区（建版本表 → 读已应用 → 逐份应用）
// 必须先拿到跨实例锁；抢不到的实例等待持锁者完成后再进入，此时版本表已就绪、
// 脚本已被记录，自然跳过，不会重复应用。
func Run(ctx context.Context) error {
	if !g.Cfg().MustGet(ctx, "migration.switch", true).Bool() {
		g.Log().Info(ctx, "数据库迁移：migration.switch=false，跳过")
		return nil
	}

	dialect, err := Dialect(ctx)
	if err != nil {
		return err
	}

	dir := g.Cfg().MustGet(ctx, "migration.path", DefaultPath).String()
	if !gfile.Exists(dir) {
		g.Log().Warningf(ctx, "数据库迁移：脚本目录不存在(%s)，跳过", dir)
		return nil
	}

	files, err := scan(dir, dialect)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}

	release, err := acquireBootLock(ctx)
	if err != nil {
		return err
	}
	defer release()

	if err = ensureTable(ctx, dialect); err != nil {
		return err
	}

	applied, err := loadApplied(ctx)
	if err != nil {
		return err
	}

	var done int
	for _, f := range files {
		if checksum, ok := applied[f.name]; ok {
			// P0-09：已应用的脚本内容变更即中止启动。
			// 编辑已发布脚本会让「库里已执行的结构」与「脚本声明」永久漂移，静默继续会掩盖
			// 真实差异（例如生产缺少新加的列），排查成本极高。正确做法是新增增量脚本。
			if err = verifyChecksum(f, checksum); err != nil {
				return err
			}
			continue
		}

		if err = apply(ctx, dialect, f); err != nil {
			return gerror.Wrapf(err, "数据库迁移失败：%s", f.name)
		}
		if err = record(ctx, f); err != nil {
			return gerror.Wrapf(err, "数据库迁移记录失败：%s", f.name)
		}
		done++
		g.Log().Infof(ctx, "数据库迁移：已应用 %s", f.name)
	}

	if done == 0 {
		g.Log().Debugf(ctx, "数据库迁移：无待应用脚本(%s，共 %d 份)", dialect, len(files))
	} else {
		g.Log().Infof(ctx, "数据库迁移：本次应用 %d 份脚本(%s)", done, dialect)
	}
	return nil
}

// 迁移启动互斥锁：名称跨实例一致，驱动由 lock 包按数据库方言自动选择
// （pgsql 会话级 advisory lock / mysql GET_LOCK / redis / 进程内 memory 兜底）。
const (
	bootLockName = "hotgo:migrate:boot"
	bootLockWait = 120 * time.Second
	bootLockPoll = 200 * time.Millisecond
)

// acquireBootLock 等待并取得迁移启动锁。
// 持锁者完成迁移后释放（连接断开也会自动释放，不会因实例崩溃而永久死锁）；
// 等待超时则返回错误中止启动，绝不绕过互斥直接执行 DDL。
func acquireBootLock(ctx context.Context) (func(), error) {
	deadline := time.Now().Add(bootLockWait)
	for {
		if release, ok := lock.Try(ctx, bootLockName); ok {
			return release, nil
		}
		if time.Now().After(deadline) {
			return nil, gerror.Newf("数据库迁移：等待其他实例完成迁移超时(%v)，已中止启动", bootLockWait)
		}
		select {
		case <-ctx.Done():
			return nil, gerror.Wrap(ctx.Err(), "数据库迁移：等待启动锁时上下文取消")
		case <-time.After(bootLockPoll):
		}
	}
}

// Dialect 返回当前默认数据库连接的方言（mysql / pgsql）。
func Dialect(ctx context.Context) (string, error) {
	conf := g.DB().GetConfig()
	t := strings.ToLower(strings.TrimSpace(conf.Type))
	if t == "" {
		// 兜底：从 link 前缀解析，形如 "pgsql:user:pass@tcp(host:port)/db"
		if i := strings.Index(conf.Link, ":"); i > 0 {
			t = strings.ToLower(conf.Link[:i])
		}
	}
	switch t {
	case dialectMysql, dialectPgsql:
		return t, nil
	case "postgres", "postgresql":
		return dialectPgsql, nil
	default:
		return "", gerror.Newf("数据库迁移：暂不支持的数据库类型 %q，仅支持 mysql/pgsql", t)
	}
}

var coreMigrationNameRe = regexp.MustCompile(`^p([0-9]+)_`)

func compareMigrationName(a, b string) bool {
	aNumber, aCore := migrationNumber(a)
	bNumber, bCore := migrationNumber(b)
	if aCore != bCore {
		return aCore
	}
	if aCore && aNumber != bNumber {
		return aNumber < bNumber
	}
	return a < b
}

func migrationNumber(name string) (int64, bool) {
	match := coreMigrationNameRe.FindStringSubmatch(name)
	if len(match) != 2 {
		return 0, false
	}
	number, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

// scan 收集指定方言的脚本：底座 p<N> 按数值序优先，业务 biz_* 在后按文件名执行。
func scan(dir, dialect string) ([]file, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, gerror.Wrap(err, "数据库迁移：读取脚本目录失败")
	}

	suffix := "_" + dialect + ".sql"
	var files []file
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		p := filepath.Join(dir, e.Name())
		content, err := os.ReadFile(p)
		if err != nil {
			return nil, gerror.Wrapf(err, "数据库迁移：读取脚本失败 %s", e.Name())
		}
		files = append(files, file{
			name:     e.Name(),
			path:     p,
			checksum: gmd5.MustEncryptString(string(content)),
		})
	}
	sort.Slice(files, func(i, j int) bool { return compareMigrationName(files[i].name, files[j].name) })
	return files, nil
}

// ensureTable 建立版本追踪表。
func ensureTable(ctx context.Context, dialect string) error {
	var ddl string
	if dialect == dialectPgsql {
		ddl = `CREATE TABLE IF NOT EXISTS ` + TableMigration + ` (
			name       varchar(128) PRIMARY KEY,
			checksum   varchar(64)  NOT NULL DEFAULT '',
			applied_at timestamptz  NOT NULL DEFAULT now()
		)`
	} else {
		ddl = "CREATE TABLE IF NOT EXISTS `" + TableMigration + "` (" +
			"`name` varchar(128) NOT NULL COMMENT '脚本文件名'," +
			"`checksum` varchar(64) NOT NULL DEFAULT '' COMMENT '内容MD5'," +
			"`applied_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '应用时间'," +
			"PRIMARY KEY (`name`)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据库迁移版本'"
	}
	if _, err := g.DB().Exec(ctx, ddl); err != nil {
		return gerror.Wrap(err, "数据库迁移：建立版本表失败")
	}
	return nil
}

// loadApplied 读取已应用脚本及其 checksum。
func loadApplied(ctx context.Context) (map[string]string, error) {
	rows, err := g.DB().GetAll(ctx, "SELECT name, checksum FROM "+TableMigration)
	if err != nil {
		return nil, gerror.Wrap(err, "数据库迁移：读取版本表失败")
	}
	applied := make(map[string]string, len(rows))
	for _, r := range rows {
		applied[r["name"].String()] = r["checksum"].String()
	}
	return applied, nil
}

// apply 执行单个脚本。
//
// PostgreSQL：整份文件一次 Exec。lib/pq 在无参数时走简单查询协议，支持多语句，
// 且能完整保留 DO $$ ... $$ 块（块内含分号，按分号切分会破坏语法）。
// 外层事务保证单份脚本原子生效。
//
// MySQL：必须按 DELIMITER 指令切分后逐条执行——DELIMITER 是 mysql 客户端指令，
// 服务端不识别；脚本用存储过程实现幂等加列，过程体内部含分号。
// MySQL 的 DDL 隐式提交，无法用事务回滚，故依赖脚本自身的幂等守卫。
func apply(ctx context.Context, dialect string, f file) error {
	content, err := os.ReadFile(f.path)
	if err != nil {
		return gerror.Wrap(err, "读取脚本失败")
	}
	sqlText := string(content)

	if dialect == dialectPgsql {
		return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			_, err := tx.Exec(sqlText)
			return err
		})
	}

	stmts := SplitStatements(sqlText)
	for i, s := range stmts {
		if _, err := g.DB().Exec(ctx, s); err != nil {
			return gerror.Wrapf(err, "第 %d 条语句执行失败: %s", i+1, gstr.StrLimit(s, 200))
		}
	}
	return nil
}

// record 记录脚本已应用。
func record(ctx context.Context, f file) error {
	_, err := g.DB().Exec(ctx,
		fmt.Sprintf("INSERT INTO %s (name, checksum) VALUES (?, ?)", TableMigration),
		f.name, f.checksum)
	return err
}

// SplitStatements 按 DELIMITER 指令切分 SQL 脚本为可独立执行的语句。
//
// 处理要点：
//   - "DELIMITER xxx" 为客户端指令，切换当前分隔符且自身不产出语句；
//   - 引号（' " `）内的分隔符不触发切分，并支持 ” 与 \' 两种转义；
//   - "--" 行注释与空行不产出语句；
//   - 末尾无分隔符的残余内容若含有效 SQL 也作为一条语句返回。
//
// 导出以便单元测试覆盖 MySQL 存储过程脚本的切分正确性。
func SplitStatements(script string) []string {
	var (
		stmts     []string
		buf       strings.Builder
		delimiter = ";"
		inQuote   byte // 当前所处的引号字符，0 表示不在引号内
	)

	flush := func() {
		s := strings.TrimSpace(buf.String())
		buf.Reset()
		if s == "" || isCommentOnly(s) {
			return
		}
		stmts = append(stmts, s)
	}

	for _, line := range strings.Split(script, "\n") {
		trimmed := strings.TrimSpace(line)

		// DELIMITER 指令仅在引号外识别
		if inQuote == 0 && strings.HasPrefix(strings.ToUpper(trimmed), "DELIMITER ") {
			flush()
			delimiter = strings.TrimSpace(trimmed[len("DELIMITER "):])
			if delimiter == "" {
				delimiter = ";"
			}
			continue
		}

		// 引号外的整行注释直接丢弃，避免累积成空语句
		if inQuote == 0 && (strings.HasPrefix(trimmed, "--") || strings.HasPrefix(trimmed, "#")) {
			continue
		}

		for i := 0; i < len(line); i++ {
			c := line[i]

			// 引号内：原样保留，仅跟踪闭合
			if inQuote != 0 {
				buf.WriteByte(c)
				if c == '\\' && i+1 < len(line) { // 反斜杠转义，吞掉下一个字符
					i++
					buf.WriteByte(line[i])
					continue
				}
				if c == inQuote {
					if i+1 < len(line) && line[i+1] == inQuote { // '' 成对转义
						i++
						buf.WriteByte(line[i])
						continue
					}
					inQuote = 0
				}
				continue
			}

			if c == '\'' || c == '"' || c == '`' {
				inQuote = c
				buf.WriteByte(c)
				continue
			}

			// 引号外命中分隔符：分隔符本身全部丢弃，不写入缓冲
			if strings.HasPrefix(line[i:], delimiter) {
				i += len(delimiter) - 1
				flush()
				continue
			}

			buf.WriteByte(c)
		}
		buf.WriteByte('\n')
	}
	flush()
	return stmts
}

// isCommentOnly 判断一段内容是否只有注释与空白。
func isCommentOnly(s string) bool {
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "--") || strings.HasPrefix(t, "#") {
			continue
		}
		return false
	}
	return true
}

// verifyChecksum 校验已应用脚本的 checksum（P0-09）。
//
// 抽成独立函数便于单测：不依赖数据库即可验证「不一致必须中止」的语义。
// recordChecksum 为库中记录的 checksum，f.checksum 为当前文件内容 MD5。
func verifyChecksum(f file, recordChecksum string) error {
	if recordChecksum == f.checksum {
		return nil
	}
	return gerror.Newf(
		"数据库迁移中止：%s 已应用但内容已变更（记录 checksum=%s / 当前=%s）。"+
			"已发布的迁移脚本禁止编辑，请新增增量脚本；如确需修正历史记录须经确认后手工处理",
		f.name, recordChecksum, f.checksum)
}
