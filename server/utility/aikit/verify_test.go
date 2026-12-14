package aikit

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func verifyRepoRoot(t *testing.T) string {
	t.Helper()
	serverRoot := findServerRoot(t)
	candidates := []string{filepath.Dir(serverRoot), serverRoot}
	for _, root := range candidates {
		if fileExists(filepath.Join(root, "scripts", "verify.sh")) {
			return root
		}
	}
	t.Fatalf("未找到 scripts/verify.sh（已检查 %v）", candidates)
	return ""
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// newFakeVerifyRepo 构造含假命令的最小仓库，用于验证 scripts/verify.sh 的检查集合/顺序/失败语义。
func newFakeVerifyRepo(t *testing.T) (repo, binDir string) {
	t.Helper()
	repo = t.TempDir()
	binDir = filepath.Join(repo, "fakebin")
	writeExecutable(t, filepath.Join(repo, "scripts", "check-arch.sh"), "#!/usr/bin/env bash\necho '{\"passed\":true}'\nexit 0\n")
	writeExecutable(t, filepath.Join(repo, "scripts", "test-tenant.sh"), "#!/usr/bin/env bash\necho 'tenant regression ok'\nexit 0\n")
	writeExecutable(t, filepath.Join(binDir, "go"), `#!/usr/bin/env bash
if [[ "${1:-}" == "vet" && "${FAKE_GO_VET_FAIL:-0}" == "1" ]]; then
  echo "fake go vet failure" >&2
  exit 1
fi
echo "fake go $*"
exit 0
`)
	writeExecutable(t, filepath.Join(binDir, "pnpm"), "#!/usr/bin/env bash\necho \"fake pnpm $*\"\nexit 0\n")
	writeExecutable(t, filepath.Join(binDir, "git"), "#!/usr/bin/env bash\necho \"fake git $*\"\nexit 0\n")
	if err := os.MkdirAll(filepath.Join(repo, "server"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	return repo, binDir
}

func runVerifyScript(t *testing.T, repo, binDir, reportPath string, env []string, args ...string) (stdout string, exitCode int) {
	t.Helper()
	script := filepath.Join(verifyRepoRoot(t), "scripts", "verify.sh")
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(),
		"PATH="+binDir+":"+os.Getenv("PATH"),
		"VERIFY_REPO_ROOT="+repo,
		"VERIFY_REPORT_PATH="+reportPath,
	)
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	stdout = string(out)
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			t.Fatalf("执行 verify.sh 失败: %v\n%s", err, out)
		}
	}
	return stdout, exitCode
}

func parseVerifyReport(t *testing.T, payload []byte) map[string]any {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(payload, &report); err != nil {
		t.Fatalf("verify 输出不是合法 JSON: %v\n%s", err, truncate(string(payload), 500))
	}
	return report
}

func reportCheckIDs(t *testing.T, report map[string]any) []string {
	t.Helper()
	checks, ok := report["checks"].([]any)
	if !ok {
		t.Fatalf("checks 缺失或类型错误: %#v", report["checks"])
	}
	ids := make([]string, 0, len(checks))
	for _, raw := range checks {
		check, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("check 项类型错误: %#v", raw)
		}
		ids = append(ids, check["id"].(string))
	}
	return ids
}

func TestVerifyScriptFastJSON(t *testing.T) {
	repo, binDir := newFakeVerifyRepo(t)
	reportPath := filepath.Join(t.TempDir(), "nested", "verify-report.json")
	out, code := runVerifyScript(t, repo, binDir, reportPath, nil, "--fast", "--json")
	if code != 0 {
		t.Fatalf("fast 全绿应退出 0，实际 %d\n%s", code, out)
	}
	report := parseVerifyReport(t, []byte(out))
	if report["schemaVersion"] != "1" {
		t.Fatalf("schemaVersion 期望 1，实际 %v", report["schemaVersion"])
	}
	if report["mode"] != "fast" {
		t.Fatalf("mode 期望 fast，实际 %v", report["mode"])
	}
	if report["passed"] != true {
		t.Fatalf("passed 期望 true，实际 %v", report["passed"])
	}
	wantIDs := []string{"arch-doctor", "go-build", "go-vet", "web-build", "frontend-typecheck", "frontend-unit-test"}
	if got := reportCheckIDs(t, report); !reflect.DeepEqual(got, wantIDs) {
		t.Fatalf("fast 检查顺序期望 %v，实际 %v", wantIDs, got)
	}
	checks := report["checks"].([]any)
	for _, raw := range checks {
		check := raw.(map[string]any)
		for _, field := range []string{"id", "name", "status", "exitCode", "durationMs", "fixHint", "logPath"} {
			if _, ok := check[field]; !ok {
				t.Fatalf("check 缺少字段 %s: %#v", field, check)
			}
		}
		if check["status"] != "PASS" {
			t.Fatalf("fast 全绿 check 应 PASS: %#v", check)
		}
		logPath := check["logPath"].(string)
		if _, err := os.Stat(logPath); err != nil {
			t.Fatalf("logPath 不可访问 %s: %v", logPath, err)
		}
	}
	summary := report["summary"].(map[string]any)
	if summary["passed"] != float64(6) || summary["failed"] != float64(0) {
		t.Fatalf("summary 期望 passed=6 failed=0，实际 %#v", summary)
	}

	// 注入报告路径必须落到磁盘，且内容与 stdout JSON 等价。
	raw, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("报告未写入注入路径 %s: %v", reportPath, err)
	}
	disk := parseVerifyReport(t, raw)
	if disk["schemaVersion"] != "1" || disk["passed"] != true {
		t.Fatalf("报告文件内容异常: %#v", disk)
	}
}

func TestVerifyScriptFullCheckSet(t *testing.T) {
	repo, binDir := newFakeVerifyRepo(t)
	reportPath := filepath.Join(t.TempDir(), "verify-report.json")
	out, code := runVerifyScript(t, repo, binDir, reportPath, nil, "--full", "--json")
	if code != 0 {
		t.Fatalf("full 全绿应退出 0，实际 %d\n%s", code, out)
	}
	report := parseVerifyReport(t, []byte(out))
	wantIDs := []string{"arch-doctor", "go-build", "go-vet", "web-build", "frontend-typecheck", "frontend-unit-test", "tenant-regression", "git-diff-check"}
	if got := reportCheckIDs(t, report); !reflect.DeepEqual(got, wantIDs) {
		t.Fatalf("full 检查顺序期望 %v，实际 %v", wantIDs, got)
	}
	if report["mode"] != "full" {
		t.Fatalf("mode 期望 full，实际 %v", report["mode"])
	}
}

func TestVerifyScriptFailureContinuesAndReportsFixHint(t *testing.T) {
	repo, binDir := newFakeVerifyRepo(t)
	reportPath := filepath.Join(t.TempDir(), "verify-report.json")
	out, code := runVerifyScript(t, repo, binDir, reportPath, []string{"FAKE_GO_VET_FAIL=1"}, "--fast", "--json")
	if code != 1 {
		t.Fatalf("存在失败检查应退出 1，实际 %d\n%s", code, out)
	}
	report := parseVerifyReport(t, []byte(out))
	if report["passed"] != false {
		t.Fatalf("passed 期望 false，实际 %v", report["passed"])
	}
	checks := report["checks"].([]any)
	if len(checks) != 6 {
		t.Fatalf("失败后仍应执行其余检查，期望 6 项实际 %d", len(checks))
	}
	failed := 0
	var vetFix string
	for _, raw := range checks {
		check := raw.(map[string]any)
		if check["id"] == "go-vet" {
			if check["status"] != "FAIL" || check["exitCode"] != float64(1) {
				t.Fatalf("go-vet 应为 FAIL exitCode=1: %#v", check)
			}
			vetFix = check["fixHint"].(string)
		}
		if check["status"] == "FAIL" {
			failed++
			if check["fixHint"].(string) == "" {
				t.Fatalf("失败项缺少 fixHint: %#v", check)
			}
		}
	}
	if failed != 1 || strings.TrimSpace(vetFix) == "" {
		t.Fatalf("期望仅 go-vet 失败且带 fixHint，实际 failed=%d fix=%q", failed, vetFix)
	}
	summary := report["summary"].(map[string]any)
	if summary["passed"] != float64(5) || summary["failed"] != float64(1) {
		t.Fatalf("summary 期望 passed=5 failed=1，实际 %#v", summary)
	}
}

func TestInspectCLICommandsIncludesVerify(t *testing.T) {
	var found bool
	for _, c := range CLICommands() {
		if c.Name != "verify" {
			continue
		}
		found = true
		if !strings.Contains(c.Example, "bash scripts/verify.sh --fast --json") {
			t.Fatalf("verify 示例应使用 scripts/verify.sh，实际 %q", c.Example)
		}
		if !c.SupportsJSON {
			t.Fatal("verify 必须声明 SupportsJSON")
		}
	}
	if !found {
		t.Fatal("inspect.cliCommands 缺少 verify 条目")
	}
}
