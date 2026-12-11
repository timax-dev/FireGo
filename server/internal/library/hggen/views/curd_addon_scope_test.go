// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gfile"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

// fakeScopeModule 注册进 addons 模块表的假模块：验证 TryGetModule 优先路径。
type fakeScopeModule struct {
	scope string
}

func (m *fakeScopeModule) Start(option *addons.Option) (err error)                  { return }
func (m *fakeScopeModule) Stop() (err error)                                        { return }
func (m *fakeScopeModule) Ctx() context.Context                                     { return context.Background() }
func (m *fakeScopeModule) GetSkeleton() *addons.Skeleton {
	return &addons.Skeleton{Name: "dp2fakeplat", Scope: m.scope}
}
func (m *fakeScopeModule) Install(ctx context.Context) (err error)   { return }
func (m *fakeScopeModule) Upgrade(ctx context.Context) (err error)   { return }
func (m *fakeScopeModule) UnInstall(ctx context.Context) (err error) { return }

// addonScopeTestInput 构造插件内生成 CRUD 的校验输入。
func addonScopeTestInput(scope DataScope) *CurdPreviewInput {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.IsAddon = true
	in.options.Step.DataScope = scope
	return in
}

// writeTempAddon 在临时仓库写一个最小插件 main.go（未编译注册，仅落盘声明）。
func writeTempAddon(t *testing.T, repoServerDir, name, scopeExpr string) {
	t.Helper()
	main := `package ` + name + `

import (
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/addons/` + name + `/global"
	"hotgo/internal/library/addons"
)

func init() {
	addons.RegisterModule(&module{skeleton: &addons.Skeleton{
		Label: "临时验证",
		Name:  "` + name + `",
		Scope: ` + scopeExpr + `,
	}, ctx: gctx.New()})
}

type module struct {
	skeleton *addons.Skeleton
	ctx      context.Context
}
`
	if err := os.MkdirAll(filepath.Join(repoServerDir, "addons", name), 0o755); err != nil {
		t.Fatalf("创建临时插件目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoServerDir, "addons", name, "main.go"), []byte(main), 0o644); err != nil {
		t.Fatalf("写入临时插件 main.go 失败: %v", err)
	}
}

// newTempAddonRepo 构造带 go.mod 的临时 server 目录并切换测试工作目录（t.Chdir 自动还原）。
func newTempAddonRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	serverDir := filepath.Join(repo, "server")
	if err := os.MkdirAll(serverDir, 0o755); err != nil {
		t.Fatalf("创建临时 server 目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(serverDir, "go.mod"), []byte("module hotgo\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatalf("写入临时 go.mod 失败: %v", err)
	}
	t.Chdir(serverDir)
	return serverDir
}

// TestValidateAddonDataScope 插件 Scope 与表 DataScope 同面校验矩阵（DP2-02，fail-closed）：
//   - platform 插件只允许 platform 表；
//   - tenant/account 插件禁止 platform 表（跨面一律拒绝并给出明确中文提示）；
//   - 插件 Scope 解析优先取已注册模块，未编译时回退解析 addons/<name>/main.go。
func TestValidateAddonDataScope(t *testing.T) {
	ctx := gctx.New()

	t.Run("主模块不校验", func(t *testing.T) {
		in := ownerTestInput(ownerTestFields())
		in.options.Step.IsAddon = false
		in.options.Step.DataScope = DataScopePlatform
		if err := validateAddonDataScope(ctx, in); err != nil {
			t.Fatalf("主模块生成不应被插件校验拦截: %v", err)
		}
	})

	t.Run("已注册模块路径", func(t *testing.T) {
		addons.RegisterModule(&fakeScopeModule{scope: consts.ModuleScopePlatform})
		in := addonScopeTestInput(DataScopeTenant)
		in.In.AddonName = "dp2fakeplat"
		err := validateAddonDataScope(ctx, in)
		if err == nil {
			t.Fatal("platform 插件 + tenant 表必须拒绝")
		}
		if !strings.Contains(err.Error(), "dp2fakeplat") {
			t.Fatalf("错误信息应包含插件名，实际: %v", err)
		}
	})

	// 未编译落盘的新插件目录：仅存在 addons/<name>/main.go 也能读取 Scope 并校验。
	serverDir := newTempAddonRepo(t)
	writeTempAddon(t, serverDir, "dp2tmpplat", `consts.ModuleScopePlatform`)
	writeTempAddon(t, serverDir, "dp2tmpten", `"tenant"`)

	cases := []struct {
		name      string
		addon     string
		scope     DataScope
		wantErr   bool
		wantWords []string
	}{
		{"tenant插件加tenant表放行", "dp2tmpten", DataScopeTenant, false, nil},
		{"tenant插件加account表放行", "dp2tmpten", DataScopeAccount, false, nil},
		{"tenant插件加platform表拒绝", "dp2tmpten", DataScopePlatform, true, []string{"跨面", "tenant"}},
		{"platform插件加platform表放行", "dp2tmpplat", DataScopePlatform, false, nil},
		{"platform插件加tenant表拒绝", "dp2tmpplat", DataScopeTenant, true, []string{"跨面", "platform"}},
		{"常量与字面量等价", "dp2tmpplat", DataScopeTenant, true, []string{"跨面"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := addonScopeTestInput(c.scope)
			in.In.AddonName = c.addon
			err := validateAddonDataScope(ctx, in)
			if (err != nil) != c.wantErr {
				t.Fatalf("validateAddonDataScope(addon=%s, scope=%s) = %v, wantErr %v", c.addon, c.scope, err, c.wantErr)
			}
			for _, word := range c.wantWords {
				if err != nil && !strings.Contains(err.Error(), word) {
					t.Errorf("错误信息应包含 %q，实际: %v", word, err)
				}
			}
		})
	}
}

// TestValidateAddonDataScopeMissingAddon 插件目录不存在时必须给出明确指引（先执行 gen addon）。
func TestValidateAddonDataScopeMissingAddon(t *testing.T) {
	_ = newTempAddonRepo(t)
	in := addonScopeTestInput(DataScopeTenant)
	in.In.AddonName = "notgenedyet"
	err := validateAddonDataScope(gctx.New(), in)
	if err == nil {
		t.Fatal("插件目录不存在必须拒绝")
	}
	if !strings.Contains(err.Error(), "gen addon") {
		t.Fatalf("错误信息应提示先执行 gen addon，实际: %v", err)
	}
}

// TestFindAddonsRoot 定位逻辑：从工作目录向上找 go.mod，再取同级 addons 目录。
func TestFindAddonsRoot(t *testing.T) {
	serverDir := newTempAddonRepo(t)
	got := findAddonsRoot()
	if want := gfile.Join(serverDir, "addons"); got != want {
		t.Fatalf("findAddonsRoot = %q, want %q", got, want)
	}
}
