package aikit

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// writeMigration 在临时 server 根下创建迁移脚本。
func writeMigration(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, MigrationDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("创建迁移目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("-- fixture\n"), 0o644); err != nil {
		t.Fatalf("写入迁移脚本失败: %v", err)
	}
}

// TestScanMigrationsNumericOrder 验证按数值排序而非字典序：
// p17 必须排在 p9 之后，.disabled 脚本必须排除，下一前缀按最大值 +1。
func TestScanMigrationsNumericOrder(t *testing.T) {
	root := t.TempDir()
	writeMigration(t, root, "p2_a_pgsql.sql")
	writeMigration(t, root, "p9_b_pgsql.sql")
	writeMigration(t, root, "p17_c_pgsql.sql")
	writeMigration(t, root, "p11_x.sql.disabled")

	summary, err := ScanMigrations(root)
	if err != nil {
		t.Fatalf("ScanMigrations 失败: %v", err)
	}
	if summary.LatestNumber != 17 {
		t.Fatalf("latestNumber 期望 17，实际 %d（若为 9 说明按字典序排序）", summary.LatestNumber)
	}
	if summary.NextPrefix != "p18_" {
		t.Fatalf("nextPrefix 期望 p18_，实际 %q", summary.NextPrefix)
	}
	if summary.LatestFile != "p17_c_pgsql.sql" {
		t.Fatalf("latestFile 期望 p17_c_pgsql.sql，实际 %q", summary.LatestFile)
	}
	if summary.Total != 3 {
		t.Fatalf("total 期望 3（排除 .disabled），实际 %d", summary.Total)
	}
	want := []string{"p2_a_pgsql.sql", "p9_b_pgsql.sql", "p17_c_pgsql.sql"}
	if !reflect.DeepEqual(summary.Files, want) {
		t.Fatalf("文件顺序期望 %v，实际 %v", want, summary.Files)
	}
}

// TestInspectReportFields 验证自省报告字段齐全、非空且排序确定。
func TestInspectReportFields(t *testing.T) {
	root := t.TempDir()
	writeMigration(t, root, "p1_seed_pgsql.sql")
	writeMigration(t, root, "p1_seed_mysql.sql")

	report, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	if report.AppVersion == "" || report.GoVersion == "" {
		t.Fatalf("版本字段不能为空: app=%q go=%q", report.AppVersion, report.GoVersion)
	}
	if report.ServerRoot != root {
		t.Fatalf("serverRoot 期望 %s，实际 %s", root, report.ServerRoot)
	}
	if len(report.PlatformOnlyModules) == 0 {
		t.Fatal("platformOnlyModules 不能为空")
	}
	if len(report.SharedTables) == 0 {
		t.Fatal("sharedTables 不能为空")
	}
	if len(report.Dicts) == 0 {
		t.Fatal("dicts 不能为空（枚举字典由 consts 注册）")
	}
	if len(report.CLICommands) == 0 {
		t.Fatal("cliCommands 不能为空")
	}
	if len(report.HardRules) != 8 {
		t.Fatalf("hardRules 期望 8 条，实际 %d", len(report.HardRules))
	}
	if report.Modules == nil {
		t.Fatal("modules 必须为空数组而非 nil，保证 JSON 输出为 []")
	}
	if report.Migrations.LatestNumber != 1 || report.Migrations.NextPrefix != "p2_" {
		t.Fatalf("迁移摘要异常: latest=%d next=%q", report.Migrations.LatestNumber, report.Migrations.NextPrefix)
	}

	// 排序确定性
	assertStringsAscending(t, "platformOnlyModules", platformPrefixes(report))
	assertStringsAscending(t, "sharedTables", sharedTableNames(report))
	assertStringsAscending(t, "dicts", dictKeys(report))

	// 两次调用结果必须字节级一致
	again, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatalf("第二次 Inspect 失败: %v", err)
	}
	b1, _ := json.Marshal(report)
	b2, _ := json.Marshal(again)
	if string(b1) != string(b2) {
		t.Fatal("Inspect 输出不确定：两次调用 JSON 不一致")
	}

	// 硬约束必须关联 doctor 规则 ID
	ruleIDs := map[string]bool{}
	for _, r := range report.HardRules {
		if !strings.HasPrefix(r.DoctorRuleID, "ARCH-0") {
			t.Fatalf("硬约束 %s 的 doctorRuleId 非法: %q", r.ID, r.DoctorRuleID)
		}
		ruleIDs[r.DoctorRuleID] = true
	}
	if len(ruleIDs) != 8 {
		t.Fatalf("8 条硬约束必须分别对应 8 条 doctor 规则，实际 %v", ruleIDs)
	}
}

func assertStringsAscending(t *testing.T, name string, values []string) {
	t.Helper()
	for i := 1; i < len(values); i++ {
		if values[i-1] > values[i] {
			t.Fatalf("%s 未按升序排列：%q 在 %q 之前", name, values[i-1], values[i])
		}
	}
}

func platformPrefixes(r *InspectReport) []string {
	out := make([]string, 0, len(r.PlatformOnlyModules))
	for _, m := range r.PlatformOnlyModules {
		out = append(out, m.PermissionPrefix)
	}
	return out
}

func sharedTableNames(r *InspectReport) []string {
	out := make([]string, 0, len(r.SharedTables))
	for _, m := range r.SharedTables {
		out = append(out, m.Table)
	}
	return out
}

func dictKeys(r *InspectReport) []string {
	out := make([]string, 0, len(r.Dicts))
	for _, m := range r.Dicts {
		out = append(out, m.Key)
	}
	return out
}

// TestResolveServerRoot 验证向上查找 server 根。
func TestResolveServerRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, MigrationDir), 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveServerRoot(nested)
	if err != nil {
		t.Fatalf("ResolveServerRoot 失败: %v", err)
	}
	if got != root {
		t.Fatalf("期望 %s，实际 %s", root, got)
	}

	if _, err = ResolveServerRoot(t.TempDir()); err == nil {
		t.Fatal("无迁移目录时必须返回错误")
	}
}

// TestInspectCLIJSON 端到端验证 `go run main.go inspect --json` 的 stdout 可被干净解析。
func TestInspectCLIJSON(t *testing.T) {
	serverRoot := findServerRoot(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "main.go", "inspect", "--json")
	cmd.Dir = serverRoot
	cmd.Env = append(os.Environ(), "GO111MODULE=on")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("执行 go run main.go inspect --json 失败: %v\nstderr:\n%s", err, stderr.String())
	}

	var payload map[string]any
	if err = json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("stdout 不是合法 JSON: %v\n原始输出(前500字节):\n%s", err, truncate(string(out), 500))
	}
	for _, key := range []string{"appVersion", "goVersion", "modules", "platformOnlyModules", "sharedTables", "dicts", "migrations", "cliCommands", "hardRules"} {
		if _, ok := payload[key]; !ok {
			t.Fatalf("JSON 缺少字段 %q，实际字段: %v", key, mapKeys(payload))
		}
	}

	migrations, ok := payload["migrations"].(map[string]any)
	if !ok {
		t.Fatalf("migrations 类型异常: %T", payload["migrations"])
	}
	nextPrefix, _ := migrations["nextPrefix"].(string)
	if !regexp.MustCompile(`^p\d+_$`).MatchString(nextPrefix) {
		t.Fatalf("nextPrefix 格式非法: %q", nextPrefix)
	}
	latest, _ := migrations["latestNumber"].(float64)
	if latest < 17 {
		t.Fatalf("latestNumber 期望 >= 17，实际 %v", latest)
	}

	commands, ok := payload["cliCommands"].([]any)
	if !ok || len(commands) == 0 {
		t.Fatalf("cliCommands 必须为非空数组，实际 %T/%v", payload["cliCommands"], payload["cliCommands"])
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func mapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// findServerRoot 从测试工作目录向上定位 server 根（含 go.mod 与 main.go）。
func findServerRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if fileExists(filepath.Join(dir, "go.mod")) && fileExists(filepath.Join(dir, "main.go")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("未找到 server 根目录（go.mod+main.go）")
		}
		dir = parent
	}
}
