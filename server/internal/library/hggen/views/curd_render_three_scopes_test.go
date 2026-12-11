// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gstr"
)

// findCurdTemplateDir 从当前工作目录向上查找 server 根（含 go.mod），拼出模板目录。
func findCurdTemplateDir() (string, error) {
	dir := gfile.Pwd()
	for {
		if gfile.Exists(gfile.Join(dir, "go.mod")) {
			tpl := gfile.Join(dir, "resource", "generate", "default", "curd")
			if !gfile.Exists(tpl) {
				return "", os.ErrNotExist
			}
			return tpl, nil
		}
		parent := gfile.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

// renderLogicTemplate 用真实模板文件渲染 logic.go（不查库、不落仓库）。
//
// 只渲染 logic 模板，因为它承载 platformGuard / modelHandlerOption 两个新增注入点；
// 其余模板未改动，由既有生成流程覆盖。
func renderLogicTemplate(t *testing.T, scope DataScope) string {
	return renderLogicTemplateOpt(t, scope, false)
}

// renderLogicTemplateOpt fullCRUD=true 时打开全部 CRUD 开关，用于检查写方法产物。
func renderLogicTemplateOpt(t *testing.T, scope DataScope, fullCRUD bool) string {
	t.Helper()
	ctx := context.Background()

	view := gview.New()
	// 用绝对路径：测试工作目录是 views/ 包目录，相对路径不可靠。
	tplPath, err := findCurdTemplateDir()
	if err != nil {
		t.Fatalf("定位模板目录失败: %+v", err)
	}
	if err := view.SetConfigWithMap(g.Map{
		"Paths":      tplPath,
		"Delimiters": []string{"@{", "}"},
	}); err != nil {
		t.Fatalf("初始化模板失败: %+v", err)
	}
	view.BindFuncMap(g.Map{
		"NowYear":   func() int { return 2026 },
		"ToLower":   strings.ToLower,
		"LcFirst":   gstr.LcFirst,
		"UcFirst":   gstr.UcFirst,
		"ToTSArray": ToTSArray,
	})

	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = scope
	in.options.TemplateGroup = "sysin"
	in.options.ApiPrefix = "testModule"
	in.In.VarName = "TestModule"
	in.In.DaoName = "TestModule"
	in.In.TableComment = "测试模块"
	if fullCRUD {
		in.options.Step.HasEdit = true
		in.options.Step.HasDel = true
		in.options.Step.HasView = true
		in.options.Step.HasStatus = true
		in.options.Step.HasExport = true
		in.options.Step.HasCheck = true
		in.options.Step.HasSwitch = true
		in.options.Step.HasMaxSort = true
		in.options.Step.IsTreeTable = true
	}

	// 模板需要的全局变量（与 loadView 的 Assigns 对齐，只给模板实际引用的键）
	params := gview.Params{
		"templateGroup":   in.options.TemplateGroup,
		"servFunName":     "SysTestModule",
		"nowTime":         "2026-12-09 00:00:00",
		"version":         "go1.25",
		"hgVersion":       "v3.0.0",
		"varName":         in.In.VarName,
		"tableComment":    in.In.TableComment,
		"daoName":         in.In.DaoName,
		"masterFields":    in.masterFields,
		"pk":              in.pk,
		"options":         in.options,
		"dictOptions":     in.options.DictOps,
		"importApi":       "hotgo/api/admin/sysin",
		"importInput":     "hotgo/internal/model/input/sysin",
		"importService":   "hotgo/internal/service",
		"importWebApi":    "@/api/testModule",
		"apiPrefix":       in.options.ApiPrefix,
		"componentPrefix": "testModule",
		"in":              in.In,
	}
	view.Assigns(params)

	l := &gCurd{}
	tplData, err := l.logicTplData(ctx, in)
	if err != nil {
		t.Fatalf("logicTplData: %+v", err)
	}
	for k, v := range tplData {
		view.Assigns(gview.Params{k: v})
	}

	out, err := view.Parse(ctx, "logic.go.template", tplData)
	if err != nil {
		t.Fatalf("渲染 logic.go.template 失败: %+v", err)
	}
	return out
}

// TestRenderLogicTemplate_ThreeScopes 三域各渲染一次，断言生成的 Go 代码语法合法。
//
// 这是「生成器是否符合多账户框架需求」的核心验证：
// 语法合法 + 守卫/option 注入在实际产物中正确出现，而非只测了拼装函数。
func TestRenderLogicTemplate_ThreeScopes(t *testing.T) {
	cases := []struct {
		scope DataScope
		// 必须出现
		wantContains []string
		// 必须不出现
		wantAbsent []string
	}{
		{
			scope:        DataScopeTenant,
			wantContains: []string{"func (s *sSysTestModule) Model(ctx context.Context, option ...*handler.Option) *gdb.Model", "handler.Model(dao.TestModule.Ctx(ctx), option...)"},
			wantAbsent:   []string{"RequirePlatformIdentity", "handler.Override", "RegisterAccountOwnedTable"},
		},
		{
			scope:        DataScopePlatform,
			wantContains: []string{"hgorm.RequirePlatformIdentity(ctx, \"测试模块\")"},
			wantAbsent:   []string{"handler.Override"},
		},
		{
			scope:        DataScopeAccount,
			wantContains: []string{"handler.Override(option, func(o *handler.Option) {", "o.AccountOwned = true", "o.FilterAuth = false", "hgorm.RegisterAccountOwnedTable("},
			wantAbsent:   []string{"RequirePlatformIdentity"},
		},
	}

	for _, c := range cases {
		t.Run(string(c.scope), func(t *testing.T) {
			out := renderLogicTemplate(t, c.scope)

			// 1. 语法合法性：用 go/parser 解析（比 FormatGo 更轻，不写文件）
			if _, err := parser.ParseFile(token.NewFileSet(), "logic.go", out, parser.AllErrors); err != nil {
				t.Fatalf("渲染产物语法非法（%s 域）: %+v\n----\n%s", c.scope, err, out)
			}

			// 2. 必须出现的关键产物
			for _, want := range c.wantContains {
				if !strings.Contains(out, want) {
					t.Errorf("%s 域产物缺少 %q", c.scope, want)
				}
			}

			// 3. 必须不出现（域隔离：不同域不得互相污染）
			for _, absent := range c.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("%s 域产物不应出现 %q", c.scope, absent)
				}
			}
		})
	}
}

// TestRenderLogicTemplate_PlatformGuardBeforeModel 平台守卫必须出现在 s.Model 调用之前。
//
// 若守卫被排在 Model 之后，越权请求会先发起查询再拒绝，等于泄漏数据。
func TestRenderLogicTemplate_PlatformGuardBeforeModel(t *testing.T) {
	out := renderLogicTemplate(t, DataScopePlatform)

	guardIdx := strings.Index(out, "RequirePlatformIdentity")
	if guardIdx < 0 {
		t.Fatal("platform 域产物缺少 RequirePlatformIdentity")
	}

	// List 方法中守卫必须先于 mod := s.Model(...)
	listIdx := strings.Index(out, "func (s *sSysTestModule) List")
	modelIdx := strings.Index(out[listIdx:], "mod := s.Model")
	if modelIdx < 0 {
		t.Fatal("未找到 List 中的 mod := s.Model")
	}
	modelAbs := listIdx + modelIdx
	if guardIdx > modelAbs {
		t.Errorf("List 中守卫（idx=%d）出现在 s.Model（idx=%d）之后，会先查询再拒绝", guardIdx, modelAbs)
	}
}

// TestTempGeneratePathOutsideRepo 生成临时目录必须位于系统 temp，不得落在仓库内。
func TestTempGeneratePathOutsideRepo(t *testing.T) {
	p := GetTempGeneratePath(context.Background())
	if p == "" {
		t.Fatal("临时生成目录为空")
	}
	abs := gfile.Abs(p)
	if strings.Contains(abs, "/sms/server") {
		t.Errorf("临时生成目录落在仓库内: %s", abs)
	}
}

// renderRouterTemplate 用真实 router.go.template 渲染路由注册文件（不查库、不落仓库）。
// isAddon=true 模拟插件模板分组（importController 指向插件 controller 包）。
func renderRouterTemplate(t *testing.T, scope DataScope, isAddon bool) string {
	t.Helper()
	ctx := context.Background()

	view := gview.New()
	tplPath, err := findCurdTemplateDir()
	if err != nil {
		t.Fatalf("定位模板目录失败: %+v", err)
	}
	if err := view.SetConfigWithMap(g.Map{
		"Paths":      tplPath,
		"Delimiters": []string{"@{", "}"},
	}); err != nil {
		t.Fatalf("初始化模板失败: %+v", err)
	}
	view.BindFuncMap(g.Map{
		"NowYear":   func() int { return 2026 },
		"ToLower":   strings.ToLower,
		"LcFirst":   gstr.LcFirst,
		"UcFirst":   gstr.UcFirst,
		"ToTSArray": ToTSArray,
	})

	importController := "hotgo/internal/controller/admin/sys"
	if isAddon {
		importController = "hotgo/addons/blog/controller/admin/sys"
	}
	view.Assigns(gview.Params{
		"templateGroup":    "sys",
		"hgVersion":        "v3.0.0",
		"varName":          "TestModule",
		"tableComment":     "测试模块",
		"importController": importController,
		"options":          &CurdOptions{Step: &CurdStep{DataScope: scope, IsAddon: isAddon}},
	})

	out, err := view.Parse(ctx, "router.go.template", g.Map{})
	if err != nil {
		t.Fatalf("渲染 router.go.template 失败: %+v", err)
	}
	return out
}

// TestRenderRouterTemplateDualPlane 路由模板按域分流（DP2-02）：
//   - 主模块 platform → 追加 PlatformLoginRequiredRouter（进 /platform 面）；
//   - 主模块 tenant/account 与全部插件 → 追加 LoginRequiredRouter（插件包内不存在
//     PlatformLoginRequiredRouter，误生成会直接编译失败）；
//   - 全部产物必须 go/parser 语法合法。
func TestRenderRouterTemplateDualPlane(t *testing.T) {
	cases := []struct {
		name         string
		scope        DataScope
		isAddon      bool
		wantContains string
		wantAbsent   []string
	}{
		{
			name:         "主模块platform进平台面",
			scope:        DataScopePlatform,
			isAddon:      false,
			wantContains: "PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter",
			wantAbsent:   []string{"append(LoginRequiredRouter"},
		},
		{
			name:         "主模块tenant进租户面",
			scope:        DataScopeTenant,
			isAddon:      false,
			wantContains: "LoginRequiredRouter = append(LoginRequiredRouter",
			wantAbsent:   []string{"PlatformLoginRequiredRouter"},
		},
		{
			name:         "主模块account进租户面",
			scope:        DataScopeAccount,
			isAddon:      false,
			wantContains: "LoginRequiredRouter = append(LoginRequiredRouter",
			wantAbsent:   []string{"PlatformLoginRequiredRouter"},
		},
		{
			name:         "插件platform走插件注册表",
			scope:        DataScopePlatform,
			isAddon:      true,
			wantContains: "LoginRequiredRouter = append(LoginRequiredRouter",
			wantAbsent:   []string{"PlatformLoginRequiredRouter"},
		},
		{
			name:         "插件tenant走插件注册表",
			scope:        DataScopeTenant,
			isAddon:      true,
			wantContains: "LoginRequiredRouter = append(LoginRequiredRouter",
			wantAbsent:   []string{"PlatformLoginRequiredRouter"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := renderRouterTemplate(t, c.scope, c.isAddon)

			if _, err := parser.ParseFile(token.NewFileSet(), "router.go", out, parser.AllErrors); err != nil {
				t.Fatalf("渲染产物语法非法（%s）: %+v\n----\n%s", c.name, err, out)
			}
			if !strings.Contains(out, c.wantContains) {
				t.Errorf("%s 产物缺少 %q\n----\n%s", c.name, c.wantContains, out)
			}
			for _, absent := range c.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("%s 产物不应出现 %q\n----\n%s", c.name, absent, out)
				}
			}
		})
	}
}
