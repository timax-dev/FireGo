package aikit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoc01MissingPathFails(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "AGENTS.md"), "# Repo\n\n失效路径：server/not-exist/foo.go\n")
	writeFile(t, filepath.Join(repo, ".agents", "skills", "demo", "SKILL.md"), `---
name: demo
description: demo skill
---

参考 docs/missing/guide.md
`)
	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleDocsTruth)
	if len(issues) != 2 {
		t.Fatalf("DOC-01 期望命中 2 条缺失路径，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != ".agents/skills/demo/SKILL.md" || issues[0].Line != 6 || issues[0].FixHint == "" {
		t.Fatalf("skill 路径 issue 定位错误: %+v", issues[0])
	}
	if issues[1].File != "AGENTS.md" || issues[1].Line != 3 || issues[1].FixHint == "" {
		t.Fatalf("AGENTS 路径 issue 定位错误: %+v", issues[1])
	}
	if report.Passed {
		t.Fatal("存在 DOC-01 缺失路径时 passed 必须为 false")
	}
}

func TestDoc01AgentsTooLongFails(t *testing.T) {
	repo := newTempRepo(t)
	lines := make([]string, 291)
	for i := range lines {
		lines[i] = "# line"
	}
	writeFile(t, filepath.Join(repo, "AGENTS.md"), strings.Join(lines, "\n")+"\n")
	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleDocsTruth)
	if len(issues) != 1 {
		t.Fatalf("DOC-01 超长期望 1 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "AGENTS.md" || issues[0].Line != 291 || issues[0].FixHint == "" {
		t.Fatalf("DOC-01 超长 issue 异常: %+v", issues[0])
	}
	if report.Passed {
		t.Fatal("AGENTS 超 290 行时 passed 必须为 false")
	}
}

func TestDoc01ValidDocsAndPlaceholdersPass(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", "foo.go"), "package server\n")
	writeFile(t, filepath.Join(repo, ".agents", "skills", "demo", "SKILL.md"), `---
name: demo
description: demo skill
---

参考 server/foo.go 与 web/src/views
占位：server/addons/<name>/、web/src/views/{a,b}、docs/**/*.md、docs/framework-upgrade/evidence/x.log
`)
	writeFile(t, filepath.Join(repo, "AGENTS.md"), `# Repo

现行路径：server/foo.go、.agents/skills/demo/SKILL.md、web/src/views
占位说明：server/addons/<name>/、web/src/views/{a,b}、docs/**/*.md、docs/framework-upgrade/evidence/demo.log
`)
	report := mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleDocsTruth); len(got) != 0 {
		t.Fatalf("合法文档/占位符不应命中 DOC-01: %+v", got)
	}
	var docRule *DoctorRuleResult
	for i := range report.Rules {
		if report.Rules[i].RuleID == ArchRuleDocsTruth {
			docRule = &report.Rules[i]
		}
	}
	if docRule == nil || docRule.Status != DoctorRuleStatusPass {
		t.Fatalf("DOC-01 规则应为 PASS: %+v", docRule)
	}
	if !report.Passed {
		t.Fatalf("合法文档应通过体检: %+v", report.Issues)
	}
}

func TestDoc01MissingAgentsFails(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "server"), 0o755); err != nil {
		t.Fatal(err)
	}
	report, err := RunDoctor(repo)
	if err != nil {
		t.Fatal(err)
	}
	issues := issuesOf(report, ArchRuleDocsTruth)
	if len(issues) != 1 || issues[0].File != "AGENTS.md" || issues[0].Line != 1 {
		t.Fatalf("缺少 AGENTS.md 应命中 DOC-01: %+v", issues)
	}
}
