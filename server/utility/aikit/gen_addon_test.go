package aikit

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newGenRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, dir := range []string{
		filepath.Join(repo, "server", "addons"),
		filepath.Join(repo, "web", "src", "api"),
		filepath.Join(repo, "web", "src", "views"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("创建目录失败: %v", err)
		}
	}
	return repo
}

func validAddonSpec() GenAddonSpec {
	return GenAddonSpec{
		Name:  "blog",
		Label: "博客",
		Scope: "tenant",
		Group: 1,
	}
}

// TestGenAddonDryRun 验证 dry-run 不落盘但返回完整文件清单。
func TestGenAddonDryRun(t *testing.T) {
	repo := newGenRepo(t)
	spec := validAddonSpec()
	spec.DryRun = true

	result, err := GenAddon(context.Background(), repo, spec)
	if err != nil {
		t.Fatalf("GenAddon dry-run 失败: %v", err)
	}
	if !result.Success || !result.DryRun {
		t.Fatalf("dry-run 结果标记错误: %+v", result)
	}
	if result.MenuRoot != "blog" {
		t.Fatalf("menuRoot 默认应等于 name，实际 %q", result.MenuRoot)
	}
	if len(result.Files) != 10 {
		t.Fatalf("文件清单期望 10 项，实际 %d: %+v", len(result.Files), result.Files)
	}
	for _, file := range result.Files {
		if _, statErr := os.Stat(filepath.Join(repo, file.Path)); !os.IsNotExist(statErr) {
			t.Fatalf("dry-run 不应创建文件：%s", file.Path)
		}
	}
	if len(result.NextSteps) == 0 {
		t.Fatal("nextSteps 不能为空")
	}
}

// TestGenAddonWritesValidSkeleton 验证真实落盘结构合法且通过 doctor。
func TestGenAddonWritesValidSkeleton(t *testing.T) {
	repo := newGenRepo(t)
	spec := validAddonSpec()
	spec.Scope = "platform"
	spec.Group = 2
	spec.MenuRoot = "blog_root"
	spec.Repo = "https://github.com/example/blog"
	spec.Brief = "博客模块"
	spec.Author = "tester"
	spec.Version = "v0.1.0"

	result, err := GenAddon(context.Background(), repo, spec)
	if err != nil {
		t.Fatalf("GenAddon 失败: %v", err)
	}
	if result.DryRun {
		t.Fatal("非 dry-run 结果 DryRun 应为 false")
	}

	expected := []string{
		"server/addons/blog/main.go",
		"server/addons/blog/global/global.go",
		"server/addons/blog/global/init.go",
		"server/addons/blog/router/admin.go",
		"server/addons/blog/router/genrouter/init.go",
		"server/addons/blog/logic/logic.go",
		"server/addons/blog/service/doc.go",
		"server/addons/modules/blog.go",
		"web/src/api/addons/blog/.gitkeep",
		"web/src/views/addons/blog/.gitkeep",
	}
	for _, path := range expected {
		if _, statErr := os.Stat(filepath.Join(repo, path)); statErr != nil {
			t.Fatalf("期望生成文件 %s 不存在: %v", path, statErr)
		}
	}

	mainGo, err := os.ReadFile(filepath.Join(repo, "server/addons/blog/main.go"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(mainGo)
	for _, want := range []string{"Scope:", "MenuRoot:", `"blog"`, "consts.ModuleScopePlatform", "v0.1.0", "tester"} {
		if !strings.Contains(content, want) {
			t.Fatalf("main.go 缺少 %q\n%s", want, content)
		}
	}

	// platform 归属域必须提示登记 PlatformOnlyModules
	joined := strings.Join(result.NextSteps, "\n")
	if !strings.Contains(joined, "PlatformOnlyModules") {
		t.Fatalf("platform 域未提示登记 PlatformOnlyModules: %v", result.NextSteps)
	}

	report, err := RunDoctor(repo)
	if err != nil {
		t.Fatalf("RunDoctor 失败: %v", err)
	}
	for _, issue := range report.Issues {
		t.Logf("生成结果体检问题: %s %s:%d %s", issue.RuleID, issue.File, issue.Line, issue.Message)
	}
	if report.ErrorCount != 0 {
		t.Fatalf("生成结果必须 0 ERROR，实际 %d", report.ErrorCount)
	}
}

// TestGenAddonRejectsDuplicate 验证同名模块/目标文件存在时 fail-closed。
func TestGenAddonRejectsDuplicate(t *testing.T) {
	repo := newGenRepo(t)
	spec := validAddonSpec()
	if _, err := GenAddon(context.Background(), repo, spec); err != nil {
		t.Fatalf("首次生成失败: %v", err)
	}
	if _, err := GenAddon(context.Background(), repo, spec); err == nil {
		t.Fatal("同名模块二次生成必须被拒绝")
	}

	// 仅目标文件存在也必须拒绝
	repo2 := newGenRepo(t)
	writeFile(t, filepath.Join(repo2, "server/addons/modules/blog.go"), "package modules\n")
	if _, err := GenAddon(context.Background(), repo2, spec); err == nil {
		t.Fatal("目标文件已存在时必须拒绝覆写")
	}
}

// TestGenAddonValidates 校验非法参数一律拒绝。
func TestGenAddonValidates(t *testing.T) {
	repo := newGenRepo(t)

	cases := []struct {
		name   string
		mutate func(*GenAddonSpec)
	}{
		{"非法 Name", func(s *GenAddonSpec) { s.Name = "Blog-1" }},
		{"Name 太短", func(s *GenAddonSpec) { s.Name = "b" }},
		{"空 Label", func(s *GenAddonSpec) { s.Label = "  " }},
		{"非法 Scope", func(s *GenAddonSpec) { s.Scope = "global" }},
		{"非法 Group", func(s *GenAddonSpec) { s.Group = 5 }},
	}
	for _, tc := range cases {
		spec := validAddonSpec()
		tc.mutate(&spec)
		spec.DryRun = true
		if _, err := GenAddon(context.Background(), repo, spec); err == nil {
			t.Fatalf("%s 必须被拒绝", tc.name)
		}
	}
}
