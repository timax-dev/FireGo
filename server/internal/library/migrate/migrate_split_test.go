package migrate_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"hotgo/internal/library/migrate"
)

// migrateDir 用源文件位置推导迁移目录绝对路径。
// 不用相对路径：同包 PG 测试会 Chdir 到运行根，相对路径会失效导致本测试被跳过。
func migrateDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位测试源文件路径")
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile))))
	return filepath.Join(root, "storage", "data", "migrate")
}

// splitCheck 一条切分断言
type splitCheck struct {
	name  string
	got   bool
	want  bool
	extra string
}

func report(t *testing.T, id, title string, ok bool, extra string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %s %-46s %s", id, title, extra)
	} else {
		t.Errorf("  [FAIL] %s %-46s %s", id, title, extra)
	}
}

// TestSplitStatements 覆盖 DELIMITER 感知切分的语法要点。
// MySQL 迁移用存储过程实现幂等加列，过程体内含分号；切分错误会直接导致
// 全新 MySQL 环境安装失败，而本地无 MySQL 环境无法实跑，故以本测试兜底。
func TestSplitStatements(t *testing.T) {
	// S01 普通分号切分
	{
		got := migrate.SplitStatements("SELECT 1;\nSELECT 2;\n")
		report(t, "S01", "普通分号切分为两条", len(got) == 2, strings.Join(got, " | "))
	}

	// S02 DELIMITER 指令自身不产出语句
	{
		script := "DELIMITER $$\nCREATE PROCEDURE p() BEGIN SELECT 1; END$$\nDELIMITER ;\n"
		got := migrate.SplitStatements(script)
		ok := len(got) == 1 && !strings.Contains(strings.ToUpper(got[0]), "DELIMITER")
		report(t, "S02", "DELIMITER 指令不产出语句", ok, strings.Join(got, " | "))
	}

	// S03 存储过程体内的分号不触发切分
	{
		script := "DELIMITER $$\n" +
			"CREATE PROCEDURE p() BEGIN\n" +
			"  IF NOT EXISTS (SELECT 1 FROM t) THEN\n" +
			"    SET @s = 'ALTER TABLE t ADD c int';\n" +
			"    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;\n" +
			"  END IF;\n" +
			"END$$\nDELIMITER ;\n"
		got := migrate.SplitStatements(script)
		ok := len(got) == 1 &&
			strings.Contains(got[0], "PREPARE stmt FROM @s; EXECUTE stmt;") &&
			strings.HasSuffix(strings.TrimSpace(got[0]), "END")
		report(t, "S03", "过程体内分号不切分且 END 完整", ok,
			"语句数="+itoa(len(got)))
	}

	// S04 单引号内的分号不切分
	{
		got := migrate.SplitStatements("SELECT 'a;b';\nSELECT 2;\n")
		ok := len(got) == 2 && strings.Contains(got[0], "'a;b'")
		report(t, "S04", "单引号内分号不切分", ok, strings.Join(got, " | "))
	}

	// S05 成对单引号转义（MySQL COMMENT ''中文''）
	{
		got := migrate.SplitStatements("CALL p('c', '`c` int COMMENT ''租户ID''');\nSELECT 2;\n")
		ok := len(got) == 2 && strings.Contains(got[0], "''租户ID''")
		report(t, "S05", "成对单引号转义不误判闭合", ok, strings.Join(got, " | "))
	}

	// S06 反引号内的分号不切分
	{
		got := migrate.SplitStatements("ALTER TABLE `t;x` ADD c int;\n")
		ok := len(got) == 1 && strings.Contains(got[0], "`t;x`")
		report(t, "S06", "反引号内分号不切分", ok, strings.Join(got, " | "))
	}

	// S07 注释与空行不产出语句
	{
		got := migrate.SplitStatements("-- 注释\n\n# 另一种注释\nSELECT 1;\n-- 尾注释\n")
		ok := len(got) == 1 && got[0] == "SELECT 1"
		report(t, "S07", "注释与空行不产出语句", ok, strings.Join(got, " | "))
	}

	// S08 末尾无分隔符的残余仍产出
	{
		got := migrate.SplitStatements("SELECT 1;\nSELECT 2")
		report(t, "S08", "末尾无分号残余仍产出", len(got) == 2, strings.Join(got, " | "))
	}

	// S09 自定义分隔符恢复为分号后继续正常切分
	{
		script := "DELIMITER $$\nSELECT 1$$\nDELIMITER ;\nSELECT 2;\nSELECT 3;\n"
		got := migrate.SplitStatements(script)
		report(t, "S09", "分隔符恢复后继续切分", len(got) == 3, strings.Join(got, " | "))
	}
}

// TestSplitRealMysqlScripts 用仓库内真实的 6 份 MySQL 迁移脚本核对切分结果。
// 这是 MySQL 侧「静态核对」的核心：确保执行器不会把 DELIMITER 指令发给服务端，
// 也不会把存储过程切碎。
func TestSplitRealMysqlScripts(t *testing.T) {
	dir := migrateDir(t)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("迁移目录不可读，跳过: %v", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_mysql.sql") {
			files = append(files, e.Name())
		}
	}
	if len(files) == 0 {
		t.Fatal("未找到 MySQL 迁移脚本")
	}

	for i, name := range files {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", name, err)
		}
		stmts := migrate.SplitStatements(string(content))
		id := "M" + itoa(i+1)

		// 断言1：无 DELIMITER 指令残留（服务端不识别，会直接报语法错）
		var hasDelimiter bool
		// 断言2：CREATE PROCEDURE 必须与其 END 在同一条语句内
		var brokenProc bool
		// 断言3：不得产出空语句
		var hasEmpty bool
		var procCount int

		for _, s := range stmts {
			up := strings.ToUpper(s)
			if strings.HasPrefix(strings.TrimSpace(up), "DELIMITER") {
				hasDelimiter = true
			}
			if strings.TrimSpace(s) == "" {
				hasEmpty = true
			}
			if strings.Contains(up, "CREATE PROCEDURE") {
				procCount++
				// 过程体必须以 END 收尾（允许尾部空白）
				if !strings.HasSuffix(strings.TrimSpace(up), "END") {
					brokenProc = true
				}
			}
		}

		ok := !hasDelimiter && !brokenProc && !hasEmpty && len(stmts) > 0
		report(t, id, name, ok,
			"语句数="+itoa(len(stmts))+" 过程数="+itoa(procCount)+
				" DELIMITER残留="+btoa(hasDelimiter)+" 过程被切碎="+btoa(brokenProc))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func btoa(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
