package aikit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"hotgo/internal/library/tenantconf"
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
	if len(report.HardRules) != 9 {
		t.Fatalf("hardRules 期望 9 条，实际 %d", len(report.HardRules))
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
		if !strings.HasPrefix(r.DoctorRuleID, "ARCH-0") && r.DoctorRuleID != ArchRuleDocsTruth {
			t.Fatalf("硬约束 %s 的 doctorRuleId 非法: %q", r.ID, r.DoctorRuleID)
		}
		ruleIDs[r.DoctorRuleID] = true
	}
	if len(ruleIDs) != 9 {
		t.Fatalf("9 条硬约束必须分别对应 9 条 doctor 规则，实际 %v", ruleIDs)
	}
	if report.Architecture == nil {
		t.Fatal("architecture 不能为空")
	}
}

// TestInspectArchitecture 验证架构拓扑输出与运行期真实注册同源：
// C 架构三张核心表、双面路由（/platform 与 /tenant）、旧 /admin 兼容说明、
// 默认业务域、租户层级与 Handoff 模式，供新 AI 一条命令建立准确心智模型。
func TestInspectArchitecture(t *testing.T) {
	root := t.TempDir()
	writeMigration(t, root, "p1_seed_pgsql.sql")

	report, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	arch := report.Architecture
	if arch == nil {
		t.Fatal("architecture 不能为空")
	}
	if arch.DefaultBusinessScope != "tenant" {
		t.Fatalf("defaultBusinessScope 期望 tenant，实际 %q", arch.DefaultBusinessScope)
	}
	if arch.AccountModel != "account" {
		t.Fatalf("accountModel 期望 account（authMembership.model=account），实际 %q", arch.AccountModel)
	}
	if want := []string{"tenant", "merchant", "user"}; !reflect.DeepEqual(arch.TenantHierarchy, want) {
		t.Fatalf("tenantHierarchy 期望 %v，实际 %v", want, arch.TenantHierarchy)
	}
	if want := []string{"super", "readonly"}; !reflect.DeepEqual(arch.HandoffModes, want) {
		t.Fatalf("handoffModes 期望 %v，实际 %v", want, arch.HandoffModes)
	}

	// C 架构三张核心表必须给出说明
	for _, table := range []string{"hg_admin_account", "hg_admin_member", "hg_sys_tenant"} {
		if arch.CoreTables[table] == "" {
			t.Fatalf("coreTables 缺少 %q 的说明，实际 %v", table, arch.CoreTables)
		}
	}

	// 双面拓扑：前缀 →（入口参数 / 鉴权中间件 / 路由注册表）
	want := map[string][3]string{
		"/platform": {"?plane=platform", "PlatformAuth", "PlatformLoginRequiredRouter"},
		"/tenant":   {"?plane=tenant", "TenantAuth", "LoginRequiredRouter"},
	}
	seen := map[string]PlaneSpec{}
	for _, p := range arch.Planes {
		seen[p.Prefix] = p
		exp, ok := want[p.Prefix]
		if !ok {
			continue
		}
		if p.Entry != exp[0] || p.Auth != exp[1] || p.Router != exp[2] {
			t.Errorf("%s 面拓扑期望 %v，实际 entry=%q auth=%q router=%q",
				p.Prefix, exp, p.Entry, p.Auth, p.Router)
		}
		if p.Purpose == "" {
			t.Errorf("%s 面缺少用途说明", p.Prefix)
		}
	}
	for prefix := range want {
		if _, ok := seen[prefix]; !ok {
			t.Errorf("planes 缺少 %s 面，实际 %v", prefix, arch.Planes)
		}
	}

	// 旧 /admin 仅 legacyCompat 兼容过渡，必须显式说明不得作为新业务入口
	legacy, ok := seen["/admin"]
	if !ok {
		t.Fatalf("planes 缺少旧 /admin 的 legacyCompat 说明，实际 %v", arch.Planes)
	}
	if !strings.Contains(legacy.Note, "legacyCompat") || !strings.Contains(legacy.Note, "router.admin.legacyCompat") {
		t.Fatalf("旧 /admin 说明必须指明 router.admin.legacyCompat，实际 %q", legacy.Note)
	}

	// 平台→租户 Handoff：票据模式与一次性 TTL 说明挂在租户面
	if tenant := seen["/tenant"]; !strings.Contains(tenant.Note, "Handoff") {
		t.Fatalf("租户面缺少 Handoff 说明，实际 %q", tenant.Note)
	}
}

// TestInspectTenantOverridableKeysSameSource 验证租户可覆盖配置键与 tenantconf 白名单同源且升序：
// 不允许硬编码漂移，也不允许输出随 map 迭代顺序变化。
func TestInspectTenantOverridableKeysSameSource(t *testing.T) {
	root := t.TempDir()
	writeMigration(t, root, "p1_seed_pgsql.sql")

	report, err := Inspect(context.Background(), root)
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	want := tenantconf.OverridableKeys()
	if len(want) == 0 {
		t.Fatal("tenantconf.OverridableKeys 不能为空")
	}
	sort.Strings(want)

	got := report.Architecture.TenantOverridableKeys
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tenantOverridableKeys 与 tenantconf.OverridableKeys() 不一致：\n期望 %v\n实际 %v", want, got)
	}
	assertStringsAscending(t, "tenantOverridableKeys", got)
}

// TestCLICommandsGenCrudExample 验证 gen crud 示例为租户业务示例（UPG-A2）：
// 旧示例指向含归属列的表却声明 platform 域，照抄执行会被归属校验直接拒绝。
func TestCLICommandsGenCrudExample(t *testing.T) {
	for _, c := range CLICommands() {
		if c.Name != "gen crud" {
			continue
		}
		if !strings.Contains(c.Example, "--scope tenant") {
			t.Fatalf("gen crud 示例应为 --scope tenant，实际 %q", c.Example)
		}
		if strings.Contains(c.Example, "--scope platform") {
			t.Fatalf("gen crud 示例不应再引导平台域，实际 %q", c.Example)
		}
		return
	}
	t.Fatal("cliCommands 缺少 gen crud")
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
	for _, key := range []string{"appVersion", "goVersion", "modules", "platformOnlyModules", "sharedTables", "dicts", "migrations", "cliCommands", "hardRules", "architecture"} {
		if _, ok := payload[key]; !ok {
			t.Fatalf("JSON 缺少字段 %q，实际字段: %v", key, mapKeys(payload))
		}
	}

	// architecture 与 tenantconf 白名单同源（CLI 端到端，防硬编码漂移）
	architecture, ok := payload["architecture"].(map[string]any)
	if !ok {
		t.Fatalf("architecture 类型异常: %T", payload["architecture"])
	}
	if scope, _ := architecture["defaultBusinessScope"].(string); scope != "tenant" {
		t.Fatalf("architecture.defaultBusinessScope 期望 tenant，实际 %v", architecture["defaultBusinessScope"])
	}
	wantKeys := tenantconf.OverridableKeys()
	sort.Strings(wantKeys)
	var gotKeys []string
	rawKeys, _ := architecture["tenantOverridableKeys"].([]any)
	for _, v := range rawKeys {
		gotKeys = append(gotKeys, fmt.Sprint(v))
	}
	if !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("architecture.tenantOverridableKeys 与 tenantconf 白名单不一致：\n期望 %v\n实际 %v", wantKeys, gotKeys)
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
