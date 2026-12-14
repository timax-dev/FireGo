package aikit

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeA3File(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}
}

func newProjectMapFixture(t *testing.T) (repo, serverRoot string) {
	t.Helper()
	repo = t.TempDir()
	serverRoot = filepath.Join(repo, "server")
	writeA3File(t, filepath.Join(serverRoot, "go.mod"), "module hotgo\n\ngo 1.25\n")
	writeA3File(t, filepath.Join(serverRoot, MigrationDir, "p1_ok_pgsql.sql"), "-- ok\n")
	writeA3File(t, filepath.Join(serverRoot, MigrationDir, "p1_ok_mysql.sql"), "-- ok\n")
	writeA3File(t, filepath.Join(serverRoot, "internal", "router", "genrouter", "demo.go"), `package genrouter

import "hotgo/internal/controller/admin/sys"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, sys.Demo)
}
`)
	writeA3File(t, filepath.Join(serverRoot, "internal", "router", "genrouter", "admin_demo.go"), `package genrouter

import "hotgo/internal/controller/admin/sys"

func init() {
	PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter, sys.AdminDemo)
}
`)
	writeA3File(t, filepath.Join(serverRoot, "api", "admin", "demo", "demo.go"), `package demo

import "github.com/gogf/gf/v2/frame/g"

type ListReq struct {
	g.Meta `+"`"+`path:"/demo/list" method:"get" summary:"demo list"`+"`"+`
}

type EditReq struct {
	g.Meta `+"`"+`path:"/demo/edit" method:"post" summary:"demo edit"`+"`"+`
}
`)
	writeA3File(t, filepath.Join(serverRoot, "api", "admin", "admindemo", "admindemo.go"), `package admindemo

import "github.com/gogf/gf/v2/frame/g"

type ListReq struct {
	g.Meta `+"`"+`path:"/adminDemo/list" method:"get" summary:"admin demo list"`+"`"+`
}
`)
	writeA3File(t, filepath.Join(serverRoot, "internal", "dao", "internal", "demo.go"), `package internal

// DemoDao is the data access object for the table hg_demo.
type DemoDao struct {
	table string
}

func NewDemoDao() *DemoDao {
	return &DemoDao{table: "hg_demo"}
}
`)
	writeA3File(t, filepath.Join(serverRoot, "internal", "dao", "demo.go"), `package dao

import "hotgo/internal/dao/internal"

type demoDao struct {
	*internal.DemoDao
}

var (
	Demo = demoDao{internal.NewDemoDao()}
)
`)
	writeA3File(t, filepath.Join(repo, ".agents", "skills", "test-skill", "SKILL.md"), `---
name: test-skill
description: 测试技能
---

# test
`)
	writeA3File(t, filepath.Join(repo, "docs", "framework-upgrade", "99-demo-goal-executable.md"), `# Demo Goal
- **Goal ID**：`+"`"+`FG-DEMO-2026Q4`+"`"+`
`)
	writeA3File(t, filepath.Join(repo, "web", "src", "views", "demo", "index.vue"), "<template><div /></template>\n")
	writeA3File(t, filepath.Join(repo, "web", "src", "api", "demo", "index.ts"), "export {};\n")
	return repo, serverRoot
}

func TestBuildProjectMapFixture(t *testing.T) {
	_, serverRoot := newProjectMapFixture(t)
	report, err := Inspect(context.Background(), serverRoot, WithProjectMap())
	if err != nil {
		t.Fatalf("Inspect --map 失败: %v", err)
	}
	if report.SchemaVersion != "1" {
		t.Fatalf("schemaVersion 期望 1，实际 %q", report.SchemaVersion)
	}
	pm := report.ProjectMap
	if pm == nil {
		t.Fatal("--map 必须输出 projectMap")
	}
	if len(pm.BusinessModules) != 2 {
		t.Fatalf("businessModules 期望 2，实际 %d: %+v", len(pm.BusinessModules), pm.BusinessModules)
	}
	byName := map[string]ProjectModule{}
	for _, m := range pm.BusinessModules {
		byName[m.Name] = m
	}
	demo, ok := byName["demo"]
	if !ok || demo.Plane != "tenant" {
		t.Fatalf("demo 模块/plane 错误: %+v", demo)
	}
	if !strings.Contains(demo.ApiPackage, "api/admin/demo") {
		t.Fatalf("demo apiPackage 错误: %q", demo.ApiPackage)
	}
	if !strings.Contains(demo.Controller, "Demo") && demo.Controller != "sys.Demo" {
		t.Fatalf("demo controller 错误: %q", demo.Controller)
	}
	if len(demo.Routes) != 2 || demo.Routes[0] != "/demo/edit" || demo.Routes[1] != "/demo/list" {
		t.Fatalf("demo routes 排序/内容错误: %v", demo.Routes)
	}
	if len(demo.FrontendPaths) != 2 || demo.FrontendPaths[0] != "web/src/api/demo" || demo.FrontendPaths[1] != "web/src/views/demo" {
		t.Fatalf("demo frontendPaths 错误: %v", demo.FrontendPaths)
	}
	admin, ok := byName["adminDemo"]
	if !ok || admin.Plane != "platform" {
		t.Fatalf("adminDemo 模块/plane 错误: %+v", admin)
	}
	if len(pm.Routes) != 3 {
		t.Fatalf("routes 期望 3，实际 %d", len(pm.Routes))
	}
	foundRoute := false
	for _, r := range pm.Routes {
		if r.Path == "/demo/list" && r.Method == "get" && r.Summary == "demo list" && r.Module == "demo" && r.Plane == "tenant" {
			foundRoute = true
		}
	}
	if !foundRoute {
		t.Fatalf("projectMap.routes 缺少 /demo/list 关联信息: %+v", pm.Routes)
	}
	if len(pm.Tables) != 1 || pm.Tables[0].Table != "hg_demo" || pm.Tables[0].Dao != "Demo" {
		t.Fatalf("tables 解析错误: %+v", pm.Tables)
	}
	if len(pm.Docs.Skills) != 1 || pm.Docs.Skills[0].Name != "test-skill" || pm.Docs.Skills[0].Description != "测试技能" {
		t.Fatalf("skills 解析错误: %+v", pm.Docs.Skills)
	}
	if len(pm.Docs.Goals) != 1 || pm.Docs.Goals[0].GoalID != "FG-DEMO-2026Q4" {
		t.Fatalf("goals 解析错误: %+v", pm.Docs.Goals)
	}

	// 两次构建序列化必须字节级一致（排序确定）
	b1, _ := json.Marshal(report)
	again, err := Inspect(context.Background(), serverRoot, WithProjectMap())
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := json.Marshal(again)
	if string(b1) != string(b2) {
		t.Fatal("projectMap 输出不确定：两次序列化不一致")
	}
}

func TestInspectDefaultCompactAndMissingDirs(t *testing.T) {
	_, serverRoot := newProjectMapFixture(t)
	report, err := Inspect(context.Background(), serverRoot)
	if err != nil {
		t.Fatal(err)
	}
	if report.ProjectMap != nil {
		t.Fatal("默认 inspect 不应输出重型 projectMap")
	}
	raw, _ := json.Marshal(report)
	if strings.Contains(string(raw), `"projectMap"`) {
		t.Fatal("默认 inspect JSON 不应包含 projectMap")
	}

	// 缺失 addons/web 等目录时 --map 返回空数组且不 panic
	empty := t.TempDir()
	writeA3File(t, filepath.Join(empty, "server", MigrationDir, "p1_ok_pgsql.sql"), "-- ok\n")
	writeA3File(t, filepath.Join(empty, "server", MigrationDir, "p1_ok_mysql.sql"), "-- ok\n")
	rep2, err := Inspect(context.Background(), filepath.Join(empty, "server"), WithProjectMap())
	if err != nil {
		t.Fatalf("空仓库 --map 失败: %v", err)
	}
	if rep2.ProjectMap == nil {
		t.Fatal("空仓库也应输出 projectMap 对象")
	}
	raw2, _ := json.Marshal(rep2)
	var decoded map[string]any
	if err = json.Unmarshal(raw2, &decoded); err != nil {
		t.Fatal(err)
	}
	pm := decoded["projectMap"].(map[string]any)
	for _, key := range []string{"businessModules", "routes", "tables"} {
		if _, ok := pm[key].([]any); !ok {
			t.Fatalf("projectMap.%s 应为数组而非 null: %s", key, raw2)
		}
	}
	docs := pm["docs"].(map[string]any)
	for _, key := range []string{"skills", "goals"} {
		if _, ok := docs[key].([]any); !ok {
			t.Fatalf("projectMap.docs.%s 应为数组而非 null", key)
		}
	}
}

func TestProjectMapRealRepoBaseline(t *testing.T) {
	serverRoot := findServerRoot(t)
	report, err := Inspect(context.Background(), serverRoot, WithProjectMap())
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	pm := report.ProjectMap
	if pm == nil {
		t.Fatal("projectMap 缺失")
	}
	var curd *ProjectModule
	for i := range pm.BusinessModules {
		if pm.BusinessModules[i].Name == "curdDemo" {
			curd = &pm.BusinessModules[i]
		}
	}
	if curd == nil || curd.Plane != "tenant" {
		t.Fatalf("curdDemo 应以 tenant 域出现在 businessModules: %+v", curd)
	}
	foundRoute := false
	for _, r := range pm.Routes {
		if r.Path == "/curdDemo/list" {
			foundRoute = true
		}
	}
	if !foundRoute {
		t.Fatal("projectMap.routes 缺少 /curdDemo/list")
	}
	foundTable := false
	for _, tb := range pm.Tables {
		if tb.Table == "hg_sys_gen_curd_demo" {
			foundTable = true
		}
	}
	if !foundTable {
		t.Fatal("projectMap.tables 缺少 hg_sys_gen_curd_demo")
	}
	if len(pm.Docs.Skills) < 4 {
		t.Fatalf("docs.skills 应包含现有 4+ skill，实际 %d", len(pm.Docs.Skills))
	}
	if len(pm.Docs.Goals) == 0 {
		t.Fatal("docs.goals 不应为空")
	}
	for _, m := range report.Modules {
		if m.Name == "hgexample" {
			t.Fatal("hgexample 不应列入运行期 modules")
		}
	}
}
