package aikit

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newGenRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, dir := range []string{
		filepath.Join(repo, "server", "addons"),
		filepath.Join(repo, "web", "src", "api"),
		filepath.Join(repo, "web", "src", "views"),
		filepath.Join(repo, ".agents", "skills"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("创建目录失败: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte("# Test Repo\n"), 0o644); err != nil {
		t.Fatalf("写入 AGENTS.md 失败: %v", err)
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

// ---- DP2-03：gen addon 双面路由 ----

// TestGenAddonDualPlaneRouter 三种归属域生成的骨架必须通过 go/parser，
// 且携带 RegisterPlane / PlaneRouterPrefix / PlatformAuth / TenantAuth / legacyCompat 双面注册要素，
// 生成的插件还要通过 doctor 全部 8 条规则（0 ERROR）。
func TestGenAddonDualPlaneRouter(t *testing.T) {
	for _, scope := range []string{"tenant", "platform", "account"} {
		t.Run(scope, func(t *testing.T) {
			repo := newGenRepo(t)
			spec := validAddonSpec()
			spec.Scope = scope
			result, err := GenAddon(context.Background(), repo, spec)
			if err != nil {
				t.Fatalf("GenAddon(%s) 失败: %v", scope, err)
			}

			// 双面路由文件必须语法合法
			adminSrc := readAddonFile(t, repo, "server/addons/blog/router/admin.go")
			initSrc := readAddonFile(t, repo, "server/addons/blog/router/genrouter/init.go")
			for rel, src := range map[string]string{
				"server/addons/blog/router/admin.go":          adminSrc,
				"server/addons/blog/router/genrouter/init.go": initSrc,
			} {
				if _, err := parser.ParseFile(token.NewFileSet(), rel, src, parser.AllErrors); err != nil {
					t.Fatalf("%s 语法非法: %v\n----\n%s", rel, err, src)
				}
			}

			// 双面注册要素：admin.go 负责分流入口与 legacyCompat；genrouter/init.go 负责 RegisterPlane 实现
			combined := adminSrc + "\n" + initSrc
			for _, want := range []string{
				"RegisterPlane", "addons.PlaneRouterPrefix", "PlatformAuth", "TenantAuth", "router.admin.legacyCompat",
			} {
				if !strings.Contains(combined, want) {
					t.Errorf("scope=%s 生成的路由骨架缺少 %q\n----admin.go----\n%s\n----init.go----\n%s", scope, want, adminSrc, initSrc)
				}
			}

			// doctor 8 条规则全部通过
			report, err := RunDoctor(repo)
			if err != nil {
				t.Fatalf("RunDoctor 失败: %v", err)
			}
			if report.RuleCount != 9 || report.ErrorCount != 0 {
				for _, issue := range report.Issues {
					t.Logf("doctor 问题: %s %s:%d %s", issue.RuleID, issue.File, issue.Line, issue.Message)
				}
				t.Fatalf("scope=%s 生成骨架必须 0 ERROR，实际 rules=%d errors=%d", scope, report.RuleCount, report.ErrorCount)
			}

			// NextSteps 必须提示双面访问路径
			joined := strings.Join(result.NextSteps, "\n")
			wantPath := "/tenant/blog/"
			if scope == "platform" {
				wantPath = "/platform/blog/"
			}
			if !strings.Contains(joined, wantPath) {
				t.Errorf("scope=%s 的 NextSteps 应提示双面路径 %s，实际: %v", scope, wantPath, result.NextSteps)
			}
		})
	}
}

func readAddonFile(t *testing.T, repo, rel string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(repo, rel))
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", rel, err)
	}
	return string(src)
}

// TestGenAddonGeneratedCodeCompiles 在真实模块上下文中编译生成的插件骨架（零编译错误）。
// 生成目录使用唯一名称，测试结束即清理，不在仓库遗留任何文件。
func TestGenAddonGeneratedCodeCompiles(t *testing.T) {
	serverRoot := findServerRoot(t)
	repo := filepath.Dir(serverRoot)
	// GenAddon 按 <repoRoot>/server/addons/<name> 布局落盘。仓库布局（server/ 是子目录）直接用父目录；
	// 扁平 server 树（test-tenant --fresh 副本：副本根即 server 目录）改用临时仓库根 + server 符号链接适配，
	// 生成的文件经链接写入副本，go build 与清理均按同一路径解析。
	if filepath.Join(repo, "server") != filepath.Clean(serverRoot) {
		synthetic := t.TempDir()
		if err := os.Symlink(serverRoot, filepath.Join(synthetic, "server")); err != nil {
			t.Fatalf("创建 server 符号链接失败: %v", err)
		}
		repo = synthetic
	}
	name := "zzdp2compile"

	// 清理范围必须覆盖全部生成产物（server/addons、modules、web 两处 .gitkeep）
	addonDir := filepath.Join(repo, "server", "addons", name)
	modulesFile := filepath.Join(repo, "server", "addons", "modules", name+".go")
	webDirs := []string{
		filepath.Join(repo, "web", "src", "api", "addons", name),
		filepath.Join(repo, "web", "src", "views", "addons", name),
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(addonDir)
		_ = os.Remove(modulesFile)
		for _, dir := range webDirs {
			_ = os.RemoveAll(dir)
		}
	})
	for _, conflict := range append([]string{addonDir, modulesFile}, webDirs...) {
		if _, err := os.Stat(conflict); err == nil {
			t.Fatalf("编译验证目标已存在，请先清理：%s", conflict)
		}
	}

	spec := validAddonSpec()
	spec.Name = name
	spec.Label = "DP2编译验证"
	spec.Scope = "tenant"
	if _, err := GenAddon(context.Background(), repo, spec); err != nil {
		t.Fatalf("GenAddon 失败: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "build", "./addons/"+name+"/...")
	cmd.Dir = serverRoot
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if out, err := cmd.Output(); err != nil {
		t.Fatalf("生成的插件骨架编译失败: %v\nstderr:\n%s\nstdout:\n%s", err, stderr.String(), truncate(string(out), 2000))
	}
}

// TestGenAddonEnvelopeAndForce A3-04：统一信封字段、冲突结构化错误与 @AutoGenerate 覆盖规则。
func TestGenAddonEnvelopeAndForce(t *testing.T) {
	repo := newGenRepo(t)
	spec := validAddonSpec()
	spec.DryRun = true
	spec.Diff = true
	result, err := GenAddon(context.Background(), repo, spec)
	if err != nil {
		t.Fatalf("dry-run 失败: %v", err)
	}
	if result.SchemaVersion != GenSchemaVersion || result.Command != "gen addon" || !result.Success || !result.DryRun {
		t.Fatalf("信封字段异常: %+v", result.GenEnvelope)
	}
	if result.SideEffects == nil || result.NextSteps == nil {
		t.Fatalf("sideEffects/nextSteps 必须为非 nil 数组: %+v", result.GenEnvelope)
	}
	for _, f := range result.Files {
		if f.Action != "create" || !f.Required || f.Bytes == 0 || len(f.SHA256) != 64 || f.Diff == "" {
			t.Fatalf("dry-run 文件元数据不完整: %+v", f)
		}
	}

	// 实际生成后再 dry-run：必须返回结构化 CONFLICT 且不写入新文件
	spec.DryRun = false
	spec.Diff = false
	if _, err = GenAddon(context.Background(), repo, spec); err != nil {
		t.Fatalf("首次生成失败: %v", err)
	}
	spec.DryRun = true
	_, err = GenAddon(context.Background(), repo, spec)
	var ge *GenError
	if !errors.As(err, &ge) || ge.Code != GenCodeConflict {
		t.Fatalf("重复生成必须返回 CONFLICT 结构化错误，实际 %v", err)
	}
	if len(ge.Files) == 0 {
		t.Fatalf("CONFLICT 错误必须携带冲突文件清单: %+v", ge)
	}
	for _, f := range ge.Files {
		if f.Action != "conflict" || f.Path == "" {
			t.Fatalf("冲突文件动作/路径异常: %+v", f)
		}
	}

	// --force：带 @AutoGenerate 标记的生成文件允许覆盖
	spec.DryRun = false
	spec.Force = true
	result, err = GenAddon(context.Background(), repo, spec)
	if err != nil {
		t.Fatalf("force 覆盖自动生成文件失败: %v", err)
	}
	covered := 0
	for _, f := range result.Files {
		if f.Action == "cover" {
			covered++
		}
	}
	if covered == 0 {
		t.Fatalf("force 重跑应报告 cover: %+v", result.Files)
	}

	// 手工修改且去掉 @AutoGenerate 标记：force 必须拒绝覆盖
	repo2 := newGenRepo(t)
	writeFile(t, filepath.Join(repo2, "server/addons/modules/blog.go"), "package modules // manual file\n")
	spec2 := validAddonSpec()
	spec2.Force = true
	_, err = GenAddon(context.Background(), repo2, spec2)
	if !errors.As(err, &ge) || ge.Code != GenCodeConflict {
		t.Fatalf("无标记手工文件必须被 CONFLICT 拒绝，实际 %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(repo2, "server/addons/blog/main.go")); !os.IsNotExist(statErr) {
		t.Fatalf("CONFLICT 时不得写入任何文件")
	}
}

// TestGenAddonMarkerRollbackMarker 确认生成文件均带 @AutoGenerate 标记。
func TestGenAddonMarkerPresent(t *testing.T) {
	repo := newGenRepo(t)
	if _, err := GenAddon(context.Background(), repo, validAddonSpec()); err != nil {
		t.Fatalf("生成失败: %v", err)
	}
	for _, rel := range []string{
		"server/addons/blog/main.go",
		"server/addons/blog/router/genrouter/init.go",
		"server/addons/modules/blog.go",
		"web/src/api/addons/blog/.gitkeep",
	} {
		data, err := os.ReadFile(filepath.Join(repo, rel))
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", rel, err)
		}
		if !HasAutoGenerateMarker(string(data)) {
			t.Fatalf("%s 缺少 @AutoGenerate 标记:\n%s", rel, string(data))
		}
	}
}
