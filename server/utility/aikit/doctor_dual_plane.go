package aikit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var platformOnlyControllerNames = map[string]bool{
	"sys.Tenant": true, "sys.Package": true, "sys.Addons": true,
	"sys.AiCode": true, "sys.GenCodes": true, "sys.Cron": true,
	"sys.CronGroup": true, "sys.Blacklist": true, "sys.ServeLicense": true,
	"admin.Monitor": true, "admin.Menu": true,
}

var tenantOnlyControllerNames = map[string]bool{
	"sys.TenantWorkspace": true, "sys.CurdDemo": true, "sys.NormalTreeDemo": true,
	"sys.OptionTreeDemo": true, "sys.TestCategory": true,
	"admin.Order": true, "admin.CreditsLog": true, "admin.Cash": true, "pay.Refund": true,
}

// ARCH-08：路由函数与插件 Scope 共同决定平面归属，违规必须 fail-closed。
func checkDualPlaneBoundary(serverRoot, _ string) ([]DoctorIssue, error) {
	issues, err := checkDualPlaneRouterFunctions(serverRoot)
	if err != nil {
		return nil, err
	}
	addonIssues, err := checkAddonPlaneRoutePrefixes(serverRoot)
	if err != nil {
		return nil, err
	}
	issues = append(issues, addonIssues...)
	registrationIssues, err := checkAddonPlaneRegistration(serverRoot)
	if err != nil {
		return nil, err
	}
	return append(issues, registrationIssues...), nil
}

// checkAddonPlaneRegistration 校验插件生成路由已按双面规范注册（DP2-03 加固）。
//
// 插件存在 router/genrouter/init.go（承接 gen crud --addon 的模块注册）时，该文件
// 必须使用 RegisterPlane / PlaneRouterPrefix 完成双面注册；若仍只注册旧
// consts.AppAdmin 单面路由，双面分离后生成路由在 /tenant|/platform/<name> 全部 404。
// 已按规范注册的插件（如 hgexample）不会误报。
func checkAddonPlaneRegistration(serverRoot string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	addonsRoot := filepath.Join(serverRoot, "addons")
	entries, err := os.ReadDir(addonsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return issues, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "modules" {
			continue
		}
		genInit := filepath.Join(addonsRoot, entry.Name(), "router", "genrouter", "init.go")
		if !fileExists(genInit) {
			continue
		}
		src, err := os.ReadFile(genInit)
		if err != nil {
			return nil, err
		}
		content := string(src)
		if strings.Contains(content, "RegisterPlane") || strings.Contains(content, "PlaneRouterPrefix") {
			continue
		}
		line := 1
		for i, text := range strings.Split(content, "\n") {
			if strings.Contains(text, "RouterPrefix") {
				line = i + 1
				break
			}
		}
		issues = append(issues, DoctorIssue{
			RuleID:   ArchRuleDualPlaneBoundary,
			Severity: SeverityError,
			File:     relFile(repoBase, genInit),
			Line:     line,
			Message: fmt.Sprintf("插件 %s 的 genrouter 仅注册旧 /admin 单面路由，缺失 RegisterPlane/PlaneRouterPrefix 双面注册，"+
				"生成路由在 /tenant|/platform/%s 下不可达（404）", entry.Name(), entry.Name()),
			FixHint: "对齐 hgexample：genrouter/init.go 提供 RegisterPlane（addons.PlaneRouterPrefix + PlatformAuth/TenantAuth），router/admin.go 调用 RegisterPlane 并以 router.admin.legacyCompat 条件保留 Register 过渡",
		})
	}
	return issues, nil
}

func checkDualPlaneRouterFunctions(serverRoot string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	err := walkGoFiles(filepath.Join(serverRoot, "internal", "router"), false, func(path string) error {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			issues = append(issues, newParseIssue(ArchRuleDualPlaneBoundary, repoBase, path, err))
			return nil
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || (fn.Name.Name != "Platform" && fn.Name.Name != "Tenant") {
				continue
			}
			plane := fn.Name.Name
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if name := qualifiedSelector(call.Fun); plane == "Platform" && (name == "genrouter.Register" || name == "genrouter.RegisterTenant") {
					issues = append(issues, newDualPlaneIssue(repoBase, path, fset.Position(call.Pos()).Line,
						"平台面禁止调用通用业务路由注册函数 "+name))
				}
				bind, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || bind.Sel.Name != "Bind" {
					return true
				}
				for _, arg := range call.Args {
					ast.Inspect(arg, func(argNode ast.Node) bool {
						name := qualifiedSelector(argNode)
						forbidden := (plane == "Tenant" && platformOnlyControllerNames[name]) ||
							(plane == "Platform" && (tenantOnlyControllerNames[name] || name == "genrouter.LoginRequiredRouter"))
						if forbidden {
							issues = append(issues, newDualPlaneIssue(repoBase, path, fset.Position(argNode.Pos()).Line,
								fmt.Sprintf("%s 面禁止绑定 %s", plane, name)))
						}
						return true
					})
				}
				return true
			})
		}
		return nil
	})
	return issues, err
}

func qualifiedSelector(node ast.Node) string {
	selector, ok := node.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return pkg.Name + "." + selector.Sel.Name
}

func newDualPlaneIssue(repoBase, path string, line int, message string) DoctorIssue {
	return DoctorIssue{
		RuleID: ArchRuleDualPlaneBoundary, Severity: SeverityError,
		File: relFile(repoBase, path), Line: line, Message: message,
		FixHint: "平台治理仅走 /platform；租户/账号业务仅走 /tenant，插件按 Skeleton.Scope 使用 PlaneRouterPrefix 分流",
	}
}

func checkAddonPlaneRoutePrefixes(serverRoot string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	addonsRoot := filepath.Join(serverRoot, "addons")
	entries, err := os.ReadDir(addonsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return issues, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "modules" {
			continue
		}
		mainPath := filepath.Join(addonsRoot, entry.Name(), "main.go")
		scope, ok, err := readAddonRouteScope(mainPath)
		if err != nil {
			issues = append(issues, newParseIssue(ArchRuleDualPlaneBoundary, repoBase, mainPath, err))
			continue
		}
		if !ok || scope == "platform" {
			continue
		}
		err = walkGoFiles(filepath.Join(addonsRoot, entry.Name(), "router"), false, func(path string) error {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				issues = append(issues, newParseIssue(ArchRuleDualPlaneBoundary, repoBase, path, err))
				return nil
			}
			ast.Inspect(file, func(node ast.Node) bool {
				line := 0
				value := ""
				switch n := node.(type) {
				case *ast.BasicLit:
					if n.Kind != token.STRING {
						return true
					}
					value, _ = strconv.Unquote(n.Value)
					if value != "/platform" && !strings.HasPrefix(value, "/platform/") {
						return true
					}
					line = fset.Position(n.Pos()).Line
				case *ast.SelectorExpr:
					if qualifiedSelector(n) != "consts.AppPlatform" {
						return true
					}
					value = "consts.AppPlatform"
					line = fset.Position(n.Pos()).Line
				default:
					return true
				}
				issues = append(issues, newDualPlaneIssue(repoBase, path, line,
					fmt.Sprintf("非 platform 插件 %s 的路由不得进入平台面：%s", entry.Name(), value)))
				return true
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return issues, nil
}

func readAddonRouteScope(path string) (string, bool, error) {
	if !fileExists(path) {
		return "", false, nil
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return "", false, err
	}
	scope := ""
	ast.Inspect(file, func(node ast.Node) bool {
		field, ok := node.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok || key.Name != "Scope" {
			return true
		}
		switch value := field.Value.(type) {
		case *ast.BasicLit:
			scope = strings.Trim(value.Value, `"`)
		case *ast.SelectorExpr:
			switch value.Sel.Name {
			case "ModuleScopePlatform":
				scope = "platform"
			case "ModuleScopeTenant":
				scope = "tenant"
			case "ModuleScopeAccount":
				scope = "account"
			}
		}
		return true
	})
	return scope, scope != "", nil
}
