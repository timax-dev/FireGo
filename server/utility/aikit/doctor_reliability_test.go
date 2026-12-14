package aikit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func ruleOf(report *DoctorReport, ruleID string) *DoctorRuleResult {
	for i := range report.Rules {
		if report.Rules[i].RuleID == ruleID {
			return &report.Rules[i]
		}
	}
	return nil
}

// 语法错误 .go 文件必须转为带 file/line/fixHint 的 issue，其余规则继续执行且 JSON 可序列化。
func TestRunDoctorSyntaxErrorProducesJSONReport(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", "internal", "bad", "bad.go"), `package bad

func Broken( {
`)
	// 让迁移规则有可检查目录并保持合法
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_pgsql.sql"), "-- ok\n")
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_mysql.sql"), "-- ok\n")

	report, err := RunDoctor(repo)
	if err != nil {
		t.Fatalf("RunDoctor 不应因语法错误中止: %v", err)
	}
	if report.Passed || report.ErrorCount == 0 {
		t.Fatalf("语法错误应导致 passed=false 且 errorCount>0: passed=%v errorCount=%d", report.Passed, report.ErrorCount)
	}
	var found *DoctorIssue
	for i := range report.Issues {
		if report.Issues[i].File == "server/internal/bad/bad.go" {
			found = &report.Issues[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("报告缺少语法错误文件 issue: %+v", report.Issues)
	}
	if found.Line == 0 || found.FixHint == "" || found.RuleID == "" {
		t.Fatalf("语法错误 issue 缺少 line/fixHint/ruleId: %+v", *found)
	}
	if len(report.Rules) != 9 {
		t.Fatalf("其余规则结果应保留，rule 数期望 9，实际 %d", len(report.Rules))
	}
	if report.SchemaVersion != "1" {
		t.Fatalf("schemaVersion 期望 1，实际 %q", report.SchemaVersion)
	}
	if _, err = json.Marshal(report); err != nil {
		t.Fatalf("语法错误场景报告必须可序列化 JSON: %v", err)
	}
}

// web/ 或 addons/ 缺失时对应规则必须为 SKIPPED，不能静默 PASS。
func TestRunDoctorSkipsMissingTargets(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "server", MigrationDir), 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}
	writeFile(t, filepath.Join(repo, "AGENTS.md"), "# Test Repo\n")
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_pgsql.sql"), "-- ok\n")
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_mysql.sql"), "-- ok\n")

	report, err := RunDoctor(repo)
	if err != nil {
		t.Fatalf("RunDoctor 失败: %v", err)
	}
	if report.SchemaVersion != "1" {
		t.Fatalf("schemaVersion 期望 1，实际 %q", report.SchemaVersion)
	}
	if report.SkippedCount == 0 {
		t.Fatalf("缺失 addons/web 时 skippedCount 应 > 0: %+v", report.Rules)
	}
	for _, ruleID := range []string{ArchRuleAddonIsolation, ArchRuleModuleEnabledGuard, ArchRuleAddonScopeDeclared, ArchRuleFrontendConvention} {
		rule := ruleOf(report, ruleID)
		if rule == nil {
			t.Fatalf("缺少规则 %s", ruleID)
		}
		if rule.Status != DoctorRuleStatusSkipped {
			t.Errorf("规则 %s 缺失目标目录应为 SKIPPED，实际 %q", ruleID, rule.Status)
		}
		if rule.Passed {
			t.Errorf("规则 %s 为 SKIPPED 时 passed 不能为 true", ruleID)
		}
		if rule.Reason == "" {
			t.Errorf("规则 %s 为 SKIPPED 时应带 reason", ruleID)
		}
	}
	if !report.Passed {
		t.Fatalf("仅 SKIPPED 无 ERROR 时整体 passed 应为 true: %+v", report.Issues)
	}
	if _, err = json.Marshal(report); err != nil {
		t.Fatalf("报告必须可序列化 JSON: %v", err)
	}
}

// ARCH-04 收紧：仅在函数末尾调用 IsModuleEnabled 必须 FAIL。
func TestArch04GuardMustBeAtFunctionStart(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", "addons", "aaa", "crons", "crons.go"), `package crons

import (
	"context"

	"hotgo/internal/library/addons"
)

func Execute(ctx context.Context) error {
	work := func() error { return nil }
	if err := work(); err != nil {
		return err
	}
	if !addons.IsModuleEnabled(ctx, "aaa") {
		return nil
	}
	return nil
}
`)
	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleModuleEnabledGuard)
	if len(issues) != 1 {
		t.Fatalf("ARCH-04 末尾守卫应命中 1 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].Line != 9 {
		t.Fatalf("ARCH-04 应定位函数入口行 9，实际 %d", issues[0].Line)
	}
}

func TestDoctorRuleCountExported(t *testing.T) {
	if got := DoctorRuleCount(); got != 9 {
		t.Fatalf("DoctorRuleCount 期望 9，实际 %d", got)
	}
}

// ARCH-05 非法 Scope 常量（非 platform/tenant/account）必须 FAIL。
func TestArch05RejectsUnknownScopeConstant(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", "addons", "aaa", "main.go"), `package aaa

import (
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

func newModule() {
	skeleton := &addons.Skeleton{Name: "aaa", Scope: consts.ModuleScopeUnknown}
	_ = skeleton
	addons.RegisterModule(nil)
}
`)
	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleAddonScopeDeclared)
	if len(issues) != 1 {
		t.Fatalf("ARCH-05 非法 Scope 常量应命中 1 条，实际 %d: %+v", len(issues), issues)
	}
}
