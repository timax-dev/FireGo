package aikit

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newTempRepo 构造最小仓库骨架（server/ 与 web/src/{views,api}）。
func newTempRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for _, dir := range []string{
		filepath.Join(repo, "server"),
		filepath.Join(repo, "web", "src", "views"),
		filepath.Join(repo, "web", "src", "api"),
		filepath.Join(repo, ".agents", "skills"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("创建临时仓库目录失败: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "AGENTS.md"), []byte("# Test Repo\n"), 0o644); err != nil {
		t.Fatalf("写入 AGENTS.md 失败: %v", err)
	}
	return repo
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录失败 %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入文件失败 %s: %v", path, err)
	}
}

// issuesOf 过滤指定规则的问题。
func issuesOf(report *DoctorReport, ruleID string) []DoctorIssue {
	var out []DoctorIssue
	for _, issue := range report.Issues {
		if issue.RuleID == ruleID {
			out = append(out, issue)
		}
	}
	return out
}

func mustRunDoctor(t *testing.T, repo string) *DoctorReport {
	t.Helper()
	report, err := RunDoctor(repo)
	if err != nil {
		t.Fatalf("RunDoctor 失败: %v", err)
	}
	if report.RuleCount != 9 {
		t.Fatalf("ruleCount 期望 9，实际 %d", report.RuleCount)
	}
	return report
}

// 先红后绿：每条规则构造违规夹具 → 精确命中（ruleId/file/line）→ 修复后变绿。

func TestArch01InternalImportAddons(t *testing.T) {
	repo := newTempRepo(t)
	file := filepath.Join(repo, "server", "internal", "foo", "foo.go")
	writeFile(t, file, `package foo

import "hotgo/addons/hgexample"

var _ = hgexample.Module{}
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleInternalImportAddons)
	if len(issues) != 1 {
		t.Fatalf("ARCH-01 期望 1 条，实际 %d: %+v", len(issues), issues)
	}
	issue := issues[0]
	if issue.File != "server/internal/foo/foo.go" || issue.Line != 3 {
		t.Fatalf("ARCH-01 定位错误: file=%s line=%d", issue.File, issue.Line)
	}
	if issue.Severity != SeverityError || issue.FixHint == "" {
		t.Fatalf("ARCH-01 严重级别/修复提示缺失: %+v", issue)
	}

	writeFile(t, file, `package foo

import "hotgo/internal/library/addons"

var _ = addons.Skeleton{}
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleInternalImportAddons); len(got) != 0 {
		t.Fatalf("修复后 ARCH-01 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch02AddonIsolation(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", "addons", "bbb", "main.go"), `package bbb

func main() {}
`)
	bad := filepath.Join(repo, "server", "addons", "aaa", "logic", "logic.go")
	writeFile(t, bad, `package logic

import "hotgo/addons/bbb/logic"

var _ = logic.Foo
`)
	// 同包内自引用与其他目录引用均不算违规
	writeFile(t, filepath.Join(repo, "server", "addons", "aaa", "router", "admin.go"), `package router

import (
	"hotgo/addons/aaa/logic"
	"hotgo/addons/modules"
)

var (
	_ = logic.Foo
	_ = modules.Hello
)
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleAddonIsolation)
	if len(issues) != 1 {
		t.Fatalf("ARCH-02 期望 1 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "server/addons/aaa/logic/logic.go" || issues[0].Line != 3 {
		t.Fatalf("ARCH-02 定位错误: %+v", issues[0])
	}

	writeFile(t, bad, `package logic

import "hotgo/addons/aaa/global"

var _ = global.GetSkeleton
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleAddonIsolation); len(got) != 0 {
		t.Fatalf("修复后 ARCH-02 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch03ThinController(t *testing.T) {
	repo := newTempRepo(t)
	ctrl := filepath.Join(repo, "server", "internal", "controller", "admin", "demo.go")
	writeFile(t, ctrl, `package admin

import (
	"hotgo/internal/dao"
	"hotgo/internal/service"
)

var (
	_ = dao.SysConfig
	_ = service.SysConfig
)
`)
	addonCtrl := filepath.Join(repo, "server", "addons", "aaa", "controller", "admin", "demo.go")
	writeFile(t, addonCtrl, `package admin

import "hotgo/internal/dao"

var _ = dao.SysConfig
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleThinController)
	if len(issues) != 2 {
		t.Fatalf("ARCH-03 期望 2 条（主模块 + 插件 controller），实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "server/addons/aaa/controller/admin/demo.go" || issues[0].Line != 3 {
		t.Fatalf("ARCH-03 插件路径定位错误: %+v", issues[0])
	}
	if issues[1].File != "server/internal/controller/admin/demo.go" || issues[1].Line != 4 {
		t.Fatalf("ARCH-03 主模块路径定位错误: %+v", issues[1])
	}

	writeFile(t, ctrl, `package admin

import (
	"hotgo/internal/service"
)

var _ = service.SysConfig
`)
	writeFile(t, addonCtrl, `package admin

import "hotgo/addons/aaa/service"

var _ = service.Model
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleThinController); len(got) != 0 {
		t.Fatalf("修复后 ARCH-03 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch04ModuleEnabledGuard(t *testing.T) {
	repo := newTempRepo(t)
	cronFile := filepath.Join(repo, "server", "addons", "aaa", "crons", "crons.go")
	writeFile(t, cronFile, `package crons

import "context"

func Execute(ctx context.Context) error {
	return nil
}
`)
	queueFile := filepath.Join(repo, "server", "addons", "aaa", "queues", "queues.go")
	writeFile(t, queueFile, `package queues

import "context"

func (q *consumer) Handle(ctx context.Context) error {
	return nil
}

type consumer struct{}
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleModuleEnabledGuard)
	if len(issues) != 2 {
		t.Fatalf("ARCH-04 期望 2 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "server/addons/aaa/crons/crons.go" || issues[0].Line != 5 {
		t.Fatalf("ARCH-04 crons 定位错误: %+v", issues[0])
	}
	if issues[1].File != "server/addons/aaa/queues/queues.go" || issues[1].Line != 5 {
		t.Fatalf("ARCH-04 queues 定位错误: %+v", issues[1])
	}

	writeFile(t, cronFile, `package crons

import (
	"context"

	"hotgo/internal/library/addons"
)

func Execute(ctx context.Context) error {
	if !addons.IsModuleEnabled(ctx, "aaa") {
		return nil
	}
	return nil
}
`)
	writeFile(t, queueFile, `package queues

import "context"

func (q *consumer) Handle(ctx context.Context) error {
	if !RequireModuleEnabled(ctx, "aaa") {
		return nil
	}
	return nil
}

func RequireModuleEnabled(ctx context.Context, name string) bool { return true }

type consumer struct{}
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleModuleEnabledGuard); len(got) != 0 {
		t.Fatalf("修复后 ARCH-04 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch05AddonScopeDeclared(t *testing.T) {
	repo := newTempRepo(t)
	mainFile := filepath.Join(repo, "server", "addons", "aaa", "main.go")
	writeFile(t, mainFile, `package aaa

import "hotgo/internal/library/addons"

func newModule() {
	skeleton := &addons.Skeleton{Name: "aaa"}
	_ = skeleton
	addons.RegisterModule(nil)
}
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleAddonScopeDeclared)
	if len(issues) != 1 {
		t.Fatalf("ARCH-05 缺 Scope 期望 1 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "server/addons/aaa/main.go" || issues[0].Line != 8 {
		t.Fatalf("ARCH-05 定位错误: %+v", issues[0])
	}

	// 非法 Scope 字面量
	writeFile(t, mainFile, `package aaa

import "hotgo/internal/library/addons"

func newModule() {
	skeleton := &addons.Skeleton{Name: "aaa", Scope: "unknown"}
	_ = skeleton
	addons.RegisterModule(nil)
}
`)
	report = mustRunDoctor(t, repo)
	issues = issuesOf(report, ArchRuleAddonScopeDeclared)
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "unknown") {
		t.Fatalf("ARCH-05 非法 Scope 未命中: %+v", issues)
	}

	// 修复：合法 Scope 常量
	writeFile(t, mainFile, `package aaa

import (
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

func newModule() {
	skeleton := &addons.Skeleton{Name: "aaa", Scope: consts.ModuleScopeTenant}
	_ = skeleton
	addons.RegisterModule(nil)
}
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleAddonScopeDeclared); len(got) != 0 {
		t.Fatalf("修复后 ARCH-05 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch06FrontendConvention(t *testing.T) {
	repo := newTempRepo(t)
	view := filepath.Join(repo, "web", "src", "views", "demo", "index.vue")
	writeFile(t, view, `<script setup lang="ts">
import axios from 'axios';
import 'element-plus/dist/index.css';

import { http } from '@/utils/http/axios';
import { NButton } from 'naive-ui';
</script>
`)
	api := filepath.Join(repo, "web", "src", "api", "demo.ts")
	writeFile(t, api, `import Antd from 'ant-design-vue';

export default Antd;
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleFrontendConvention)
	if len(issues) != 3 {
		t.Fatalf("ARCH-06 期望 3 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "web/src/api/demo.ts" || issues[0].Line != 1 {
		t.Fatalf("ARCH-06 api 定位错误: %+v", issues[0])
	}
	if issues[1].File != "web/src/views/demo/index.vue" || issues[1].Line != 2 {
		t.Fatalf("ARCH-06 vue axios 定位错误: %+v", issues[1])
	}
	if issues[2].File != "web/src/views/demo/index.vue" || issues[2].Line != 3 {
		t.Fatalf("ARCH-06 vue element-plus 定位错误: %+v", issues[2])
	}

	writeFile(t, view, `<script setup lang="ts">
import { http } from '@/utils/http/axios';
import { NButton } from 'naive-ui';
</script>
`)
	writeFile(t, api, `import { http } from '@/utils/http/axios';

export default http;
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleFrontendConvention); len(got) != 0 {
		t.Fatalf("修复后 ARCH-06 应变绿，仍有 %d 条: %+v", len(got), got)
	}
}

func TestArch06PageHeaderCardForbidden(t *testing.T) {
	repo := newTempRepo(t)
	// 干净夹具：无 n-layout-page-header 时 ARCH-06 通过。
	cleanView := filepath.Join(repo, "web", "src", "views", "clean", "index.vue")
	writeFile(t, cleanView, `<template>
  <div>
    <n-card :bordered="false" class="proCard">内容</n-card>
  </div>
</template>
`)
	cleanStyle := filepath.Join(repo, "web", "src", "styles", "common.less")
	writeFile(t, cleanStyle, `body { margin: 0; }
`)
	cleanTpl := filepath.Join(repo, "server", "resource", "generate", "default", "curd", "web.index.vue.template")
	writeFile(t, cleanTpl, `<template>
  <div>
    <n-card :bordered="false" class="proCard">内容</n-card>
  </div>
</template>
`)
	report := mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleFrontendConvention); len(got) != 0 {
		t.Fatalf("干净夹具 ARCH-06 应为 0 条，实际 %d: %+v", len(got), got)
	}

	// 三处违规：views Vue、styles less、生成模板。
	writeFile(t, cleanView, `<template>
  <div>
    <div class="n-layout-page-header">旧头部</div>
  </div>
</template>
`)
	writeFile(t, cleanStyle, `body { margin: 0; }

.n-layout-page-header {
  margin: 8px 0;
}
`)
	writeFile(t, cleanTpl, `<template>
  <div>
    <div class="n-layout-page-header">旧头部</div>
  </div>
</template>
`)
	report = mustRunDoctor(t, repo)
	if report.Passed {
		t.Fatal("存在 n-layout-page-header 时 doctor 应判定失败")
	}
	issues := issuesOf(report, ArchRuleFrontendConvention)
	if len(issues) != 3 {
		t.Fatalf("ARCH-06 期望 3 条 n-layout-page-header 问题，实际 %d: %+v", len(issues), issues)
	}
	want := map[string]int{
		"server/resource/generate/default/curd/web.index.vue.template": 3,
		"web/src/styles/common.less":                                   3,
		"web/src/views/clean/index.vue":                                3,
	}
	for _, issue := range issues {
		line, ok := want[issue.File]
		if !ok {
			t.Fatalf("ARCH-06 命中未知文件: %+v", issue)
		}
		if issue.Line != line {
			t.Fatalf("ARCH-06 行号错误 %s: got=%d want=%d", issue.File, issue.Line, line)
		}
		if issue.Severity != SeverityError || !strings.Contains(issue.FixHint, "proCard") {
			t.Fatalf("ARCH-06 严重级别/修复提示异常: %+v", issue)
		}
		delete(want, issue.File)
	}
	if len(want) != 0 {
		t.Fatalf("ARCH-06 漏报文件: %v", want)
	}

	// 修复后重新变绿。
	writeFile(t, cleanView, `<template>
  <div>
    <n-card :bordered="false" class="proCard">内容</n-card>
  </div>
</template>
`)
	writeFile(t, cleanStyle, `body { margin: 0; }
`)
	writeFile(t, cleanTpl, `<template>
  <div>
    <n-card :bordered="false" class="proCard">内容</n-card>
  </div>
</template>
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleFrontendConvention); len(got) != 0 {
		t.Fatalf("修复后 ARCH-06 应变绿，仍有 %d 条: %+v", len(got), got)
	}
}

func TestArch07MigrationPair(t *testing.T) {
	repo := newTempRepo(t)
	migrateDir := filepath.Join(repo, "server", MigrationDir)
	writeFile(t, filepath.Join(migrateDir, "p3_a_pgsql.sql"), "-- p3\n")
	writeFile(t, filepath.Join(migrateDir, "p4_b_pgsql.sql"), "-- p4\n")
	writeFile(t, filepath.Join(migrateDir, "p4_b_mysql.sql"), "-- p4\n")
	// .disabled 不参与成对校验
	writeFile(t, filepath.Join(migrateDir, "p5_c_pgsql.sql.disabled"), "-- p5\n")

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleMigrationPair)
	if len(issues) != 1 {
		t.Fatalf("ARCH-08 期望 1 条，实际 %d: %+v", len(issues), issues)
	}
	if issues[0].File != "server/storage/data/migrate/p3_a_pgsql.sql" || issues[0].Line != 1 {
		t.Fatalf("ARCH-08 定位错误: %+v", issues[0])
	}
	if !strings.Contains(issues[0].Message, "mysql") {
		t.Fatalf("ARCH-08 提示应说明缺少 mysql: %s", issues[0].Message)
	}

	writeFile(t, filepath.Join(migrateDir, "p3_a_mysql.sql"), "-- p3\n")
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleMigrationPair); len(got) != 0 {
		t.Fatalf("修复后 ARCH-08 应变绿，仍有 %d 条", len(got))
	}
}

func TestArch07BusinessMigrationPair(t *testing.T) {
	repo := newTempRepo(t)
	migrateDir := filepath.Join(repo, "server", MigrationDir)
	writeFile(t, filepath.Join(migrateDir, "p1_base_pgsql.sql"), "-- base\n")
	writeFile(t, filepath.Join(migrateDir, "p1_base_mysql.sql"), "-- base\n")
	writeFile(t, filepath.Join(migrateDir, "biz_crm_001_init_pgsql.sql"), "-- crm\n")
	writeFile(t, filepath.Join(migrateDir, "biz_crm_001_init_mysql.sql"), "-- crm\n")
	writeFile(t, filepath.Join(migrateDir, "biz_kb_001_init_pgsql.sql"), "-- kb\n")
	writeFile(t, filepath.Join(migrateDir, "biz_crm_002_only_mysql.sql"), "-- missing pgsql\n")

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleMigrationPair)
	if len(issues) != 2 {
		t.Fatalf("biz_* 应同时发现缺 pgsql/mysql，实际 %d: %+v", len(issues), issues)
	}
	for _, issue := range issues {
		if !strings.Contains(issue.Message, "biz_") || !strings.Contains(issue.FixHint, "biz_") {
			t.Errorf("biz_* 问题与修复提示应包含业务命名: %+v", issue)
		}
	}

	writeFile(t, filepath.Join(migrateDir, "biz_kb_001_init_mysql.sql"), "-- kb\n")
	writeFile(t, filepath.Join(migrateDir, "biz_crm_002_only_pgsql.sql"), "-- pair\n")
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleMigrationPair); len(got) != 0 {
		t.Fatalf("biz_* 双端补齐后应通过，仍有: %+v", got)
	}
}

// TestArch08DualPlaneBoundary 正例应通过；每类越界必须精确命中 ARCH-08。
func TestArch08DualPlaneBoundary(t *testing.T) {
	repo := newTempRepo(t)
	routerFile := filepath.Join(repo, "server", "internal", "router", "dual_plane.go")
	writeFile(t, routerFile, `package router

func Tenant(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(common.Site, admin.Member, sys.CurdDemo, genrouter.LoginRequiredRouter)
}

func Platform(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(common.Site, common.SiteAuth, sys.Tenant, sys.Package, genrouter.PlatformLoginRequiredRouter)
}
`)
	platformAddon := filepath.Join(repo, "server", "addons", "ops", "router", "admin.go")
	writeFile(t, filepath.Join(repo, "server", "addons", "ops", "main.go"), `package ops
var skeleton = struct{ Scope string }{Scope: "platform"}
`)
	writeFile(t, platformAddon, `package router

var _ = addons.PlaneRouterPrefix(ctx, consts.ModuleScopePlatform, "ops")
`)
	tenantAddon := filepath.Join(repo, "server", "addons", "shop", "router", "admin.go")
	writeFile(t, filepath.Join(repo, "server", "addons", "shop", "main.go"), `package shop
var skeleton = struct{ Scope string }{Scope: "tenant"}
`)
	writeFile(t, tenantAddon, `package router

var _ = addons.PlaneRouterPrefix(ctx, consts.ModuleScopeTenant, "shop")
`)

	report := mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleDualPlaneBoundary); len(got) != 0 {
		t.Fatalf("合法双面路由不得误报: %+v", got)
	}

	writeFile(t, routerFile, `package router

func Tenant(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(sys.Tenant, sys.CurdDemo)
}

func Platform(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(sys.CurdDemo, genrouter.LoginRequiredRouter)
}
`)
	writeFile(t, tenantAddon, `package router

func Admin() {
	group.Group("/platform/shop", func(group *ghttp.RouterGroup) {})
}
`)
	report = mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleDualPlaneBoundary)
	if len(issues) != 4 {
		t.Fatalf("ARCH-08 期望租户控制器/业务控制器/通用生成路由/插件前缀各1条，实际 %d: %+v", len(issues), issues)
	}
	wantMessages := []string{"sys.Tenant", "sys.CurdDemo", "genrouter.LoginRequiredRouter", "/platform/shop"}
	for _, message := range wantMessages {
		found := false
		for _, issue := range issues {
			if strings.Contains(issue.Message, message) && issue.File != "" && issue.Line > 0 && issue.FixHint != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("ARCH-08 未精准报告 %q: %+v", message, issues)
		}
	}
}

// TestDoctorReportShape 校验报告结构与全绿判定。
func TestDoctorReportShape(t *testing.T) {
	repo := newTempRepo(t)
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_pgsql.sql"), "-- ok\n")
	writeFile(t, filepath.Join(repo, "server", MigrationDir, "p1_ok_mysql.sql"), "-- ok\n")

	report := mustRunDoctor(t, repo)
	if !report.Passed || report.ErrorCount != 0 || len(report.Issues) != 0 {
		t.Fatalf("干净仓库应为全绿，实际 passed=%v errors=%d issues=%d", report.Passed, report.ErrorCount, len(report.Issues))
	}
	if report.SchemaVersion != DoctorSchemaVersion {
		t.Fatalf("schemaVersion 期望 %q，实际 %q", DoctorSchemaVersion, report.SchemaVersion)
	}
	if len(report.Rules) != 9 {
		t.Fatalf("rules 期望 9 条，实际 %d", len(report.Rules))
	}
	if report.SkippedCount == 0 {
		t.Fatalf("仅含迁移目录的临时仓库应对缺失目标目录的规则标记 SKIPPED: %+v", report.Rules)
	}
	passCount := 0
	for _, rule := range report.Rules {
		switch rule.Status {
		case DoctorRuleStatusPass:
			passCount++
			if !rule.Passed || rule.IssueCount != 0 {
				t.Fatalf("规则 %s 应为 PASS: %+v", rule.RuleID, rule)
			}
		case DoctorRuleStatusSkipped:
			if rule.Passed || rule.Reason == "" {
				t.Fatalf("规则 %s 应为 SKIPPED 且带 reason: %+v", rule.RuleID, rule)
			}
		default:
			t.Fatalf("干净仓库规则 %s 状态异常: %+v", rule.RuleID, rule)
		}
	}
	if passCount == 0 {
		t.Fatalf("至少应有可执行规则 PASS: %+v", report.Rules)
	}

	// 构造一条违规，验证 passed=false 且对应规则计数
	writeFile(t, filepath.Join(repo, "server", "internal", "x", "x.go"), "package x\n\nimport \"hotgo/addons/y\"\n")
	report = mustRunDoctor(t, repo)
	if report.Passed || report.ErrorCount != 1 {
		t.Fatalf("存在违规时应 passed=false errorCount=1，实际 passed=%v errors=%d", report.Passed, report.ErrorCount)
	}
	for _, rule := range report.Rules {
		if rule.RuleID == ArchRuleInternalImportAddons && (rule.Passed || rule.IssueCount != 1) {
			t.Fatalf("ARCH-01 结果错误: %+v", rule)
		}
	}
}

// TestDoctorRealRepoBaseline 当前 FireGo 仓库必须 0 ERROR（与 scripts/check-arch.sh 同源）。
func TestDoctorRealRepoBaseline(t *testing.T) {
	serverRoot := findServerRoot(t)
	report, err := RunDoctor(filepath.Dir(serverRoot))
	if err != nil {
		// 兼容独立 server 树（scripts/test-tenant.sh 副本无 web/ 与 repo/server 层级）
		report, err = RunDoctor(serverRoot)
	}
	if err != nil {
		t.Fatalf("基线体检失败: %v", err)
	}
	if !report.Passed || report.ErrorCount != 0 {
		for _, issue := range report.Issues {
			t.Logf("基线问题: %s %s:%d %s", issue.RuleID, issue.File, issue.Line, issue.Message)
		}
		t.Fatalf("当前仓库基线必须 0 ERROR，实际 %d", report.ErrorCount)
	}
}

// TestDoctorCLIJSON 端到端验证 doctor --json 的纯净输出与退出码。
func TestDoctorCLIJSON(t *testing.T) {
	serverRoot := findServerRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "main.go", "doctor", "--json")
	cmd.Dir = serverRoot
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("doctor --json 退出码非 0: %v\nstderr:\n%s", err, stderr.String())
	}

	var payload struct {
		SchemaVersion string `json:"schemaVersion"`
		Passed        bool   `json:"passed"`
		ErrorCount    int    `json:"errorCount"`
		RuleCount     int    `json:"ruleCount"`
		SkippedCount  int    `json:"skippedCount"`
		Rules         []struct {
			RuleID string `json:"ruleId"`
			Passed bool   `json:"passed"`
			Status string `json:"status"`
		} `json:"rules"`
		Issues []struct {
			RuleID string `json:"ruleId"`
		} `json:"issues"`
	}
	if err = json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("stdout 不是合法 JSON: %v\n原始输出(前500字节):\n%s", err, truncate(string(out), 500))
	}
	if payload.SchemaVersion != "1" {
		t.Fatalf("doctor --json schemaVersion 期望 \"1\"，实际 %q", payload.SchemaVersion)
	}
	if !payload.Passed || payload.ErrorCount != 0 {
		t.Fatalf("基线必须全绿: passed=%v errors=%d", payload.Passed, payload.ErrorCount)
	}
	if payload.RuleCount != 9 || len(payload.Rules) != 9 {
		t.Fatalf("规则数期望 9，实际 ruleCount=%d rules=%d", payload.RuleCount, len(payload.Rules))
	}
	for _, rule := range payload.Rules {
		if rule.Status != "PASS" && rule.Status != "FAIL" && rule.Status != "SKIPPED" && rule.Status != "ERROR" {
			t.Fatalf("规则 %s status 非法: %q", rule.RuleID, rule.Status)
		}
		if rule.Status == "PASS" && !rule.Passed {
			t.Fatalf("规则 %s PASS 时 passed 应为 true", rule.RuleID)
		}
	}
	_ = payload.SkippedCount
}

// TestArch08AddonGenrouterPlaneRegistration ARCH-08 加固（DP2-03）：
// 插件存在 router/genrouter/init.go（即承接 gen crud 生成的模块注册）但仍是旧单面
// consts.AppAdmin 注册（缺失 RegisterPlane / PlaneRouterPrefix）时必须报 ERROR——
// 双面分离后该插件的生成路由在 /tenant|/platform/<name> 全部 404；
// 已按 RegisterPlane + PlaneRouterPrefix 双面注册的插件不得误报。
func TestArch08AddonGenrouterPlaneRegistration(t *testing.T) {
	repo := newTempRepo(t)

	// 合法插件：genrouter/init.go 采用 RegisterPlane + PlaneRouterPrefix（hgexample 同构）
	writeFile(t, filepath.Join(repo, "server", "addons", "good", "main.go"), `package good

import "hotgo/internal/library/addons"

var _ = addons.Skeleton{Scope: "tenant"}
`)
	writeFile(t, filepath.Join(repo, "server", "addons", "good", "router", "genrouter", "init.go"), `package genrouter

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/good/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string) {
	prefix := addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)
	auth := service.Middleware().TenantAuth
	if scope == consts.ModuleScopePlatform {
		auth = service.Middleware().PlatformAuth
	}
	group.Group(prefix, func(group *ghttp.RouterGroup) { group.Middleware(auth) })
}
`)
	writeFile(t, filepath.Join(repo, "server", "addons", "good", "router", "admin.go"), `package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/good/router/genrouter"
)

func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	genrouter.RegisterPlane(ctx, group, "tenant")
}
`)

	// 违规插件：genrouter/init.go 只做旧 /admin 单面注册
	writeFile(t, filepath.Join(repo, "server", "addons", "bad", "main.go"), `package bad

import "hotgo/internal/library/addons"

var _ = addons.Skeleton{Scope: "tenant"}
`)
	writeFile(t, filepath.Join(repo, "server", "addons", "bad", "router", "genrouter", "init.go"), `package genrouter

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/bad/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func Register(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) { group.Middleware(service.Middleware().AdminAuth) })
}
`)
	writeFile(t, filepath.Join(repo, "server", "addons", "bad", "router", "admin.go"), `package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/bad/router/genrouter"
)

func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	genrouter.Register(ctx, group)
}
`)

	report := mustRunDoctor(t, repo)
	issues := issuesOf(report, ArchRuleDualPlaneBoundary)
	if len(issues) != 1 {
		t.Fatalf("期望仅 bad 插件命中 1 条，实际 %d: %+v", len(issues), issues)
	}
	if !strings.Contains(issues[0].File, "addons/bad/router/genrouter/init.go") {
		t.Fatalf("应定位到 bad 插件 genrouter/init.go，实际: %s", issues[0].File)
	}
	if !strings.Contains(issues[0].Message, "RegisterPlane") {
		t.Fatalf("错误信息应提示 RegisterPlane/PlaneRouterPrefix 修复方向: %s", issues[0].Message)
	}

	// 修复后应全绿
	writeFile(t, filepath.Join(repo, "server", "addons", "bad", "router", "genrouter", "init.go"), `package genrouter

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/bad/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

func RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string) {
	prefix := addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) { group.Middleware(service.Middleware().TenantAuth) })
}
`)
	report = mustRunDoctor(t, repo)
	if got := issuesOf(report, ArchRuleDualPlaneBoundary); len(got) != 0 {
		t.Fatalf("修复后 ARCH-08 应变绿，仍有 %d 条: %+v", len(got), got)
	}
}
