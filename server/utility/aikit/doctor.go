package aikit

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
)

// SeverityError 体检问题级别；当前 8 条规则均为 ERROR。
const SeverityError = "ERROR"

// DoctorIssue 单条体检问题，带精确行号与修复提示，AI 可按行号直接修复。
type DoctorIssue struct {
	RuleID   string `json:"ruleId"   dc:"规则ID，如 ARCH-01"`
	Severity string `json:"severity" dc:"级别：ERROR"`
	File     string `json:"file"     dc:"仓库相对路径"`
	Line     int    `json:"line"     dc:"行号"`
	Message  string `json:"message"  dc:"问题描述"`
	FixHint  string `json:"fixHint"  dc:"修复提示"`
}

// DoctorRuleResult 单条规则执行结果。
type DoctorRuleResult struct {
	RuleID      string `json:"ruleId"      dc:"规则ID"`
	Name        string `json:"name"        dc:"规则名称"`
	Description string `json:"description" dc:"规则说明"`
	IssueCount  int    `json:"issueCount"  dc:"命中问题数"`
	Passed      bool   `json:"passed"      dc:"是否通过"`
}

// DoctorReport 架构体检报告。
type DoctorReport struct {
	Passed     bool               `json:"passed"     dc:"是否全绿"`
	ErrorCount int                `json:"errorCount" dc:"ERROR 问题总数"`
	RuleCount  int                `json:"ruleCount"  dc:"规则总数"`
	Rules      []DoctorRuleResult `json:"rules"      dc:"逐规则结果"`
	Issues     []DoctorIssue      `json:"issues"     dc:"问题清单"`
}

type doctorRule struct {
	id          string
	name        string
	description string
}

var doctorRules = []doctorRule{
	{ArchRuleInternalImportAddons, "内核单向依赖", "server/internal/** 非测试文件禁止 import hotgo/addons/"},
	{ArchRuleAddonIsolation, "插件完全隔离", "server/addons/<A>/** 非测试文件禁止 import 其他插件 hotgo/addons/<B>（B != A）"},
	{ArchRuleThinController, "薄控制器分层", "controller/** 非测试文件禁止 import hotgo/internal/dao"},
	{ArchRuleModuleEnabledGuard, "模块运行期熔断", "插件 crons/queues 的 Execute/Handle 必须调用 IsModuleEnabled/RequireModuleEnabled"},
	{ArchRuleAddonScopeDeclared, "归属域显式声明", "插件 main.go 注册 Skeleton 必须显式声明合法 Scope"},
	{ArchRuleFrontendConvention, "前端 HTTP/UI 规范", "web/src/views 与 web/src/api 禁止裸 axios/element-plus/ant-design-vue"},
	{ArchRuleMigrationPair, "双端迁移成对", "storage/data/migrate 下 p<N> 与 biz_* 的 pgsql 与 mysql 脚本必须按基名成对存在"},
	{ArchRuleDualPlaneBoundary, "双面边界隔离", "平台控制器不得进入 Tenant，租户业务/通用生成路由不得进入 Platform，非平台插件禁止注册 /platform"},
}

// RunDoctor 执行 8 条确定性架构规则。
//
// repoRoot 为仓库根（含 server/ 与 web/）。全部规则为纯静态分析，
// 不连接数据库、不写文件；测试使用 t.TempDir() 构造违规夹具。
func RunDoctor(repoRoot string) (*DoctorReport, error) {
	serverRoot, webRoot, err := resolveDoctorRoots(repoRoot)
	if err != nil {
		return nil, err
	}

	issues := make([]DoctorIssue, 0)
	checks := []func(string, string) ([]DoctorIssue, error){
		checkInternalImportAddons,
		checkAddonIsolation,
		checkThinController,
		checkModuleEnabledGuard,
		checkAddonScopeDeclared,
		checkFrontendConvention,
		checkMigrationPair,
		checkDualPlaneBoundary,
	}
	for _, check := range checks {
		found, err := check(serverRoot, webRoot)
		if err != nil {
			return nil, err
		}
		issues = append(issues, found...)
	}

	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].RuleID != issues[j].RuleID {
			return issues[i].RuleID < issues[j].RuleID
		}
		if issues[i].File != issues[j].File {
			return issues[i].File < issues[j].File
		}
		return issues[i].Line < issues[j].Line
	})

	report := &DoctorReport{
		RuleCount: len(doctorRules),
		Issues:    issues,
	}
	counts := make(map[string]int, len(doctorRules))
	for _, issue := range issues {
		counts[issue.RuleID]++
		report.ErrorCount++
	}
	for _, rule := range doctorRules {
		count := counts[rule.id]
		report.Rules = append(report.Rules, DoctorRuleResult{
			RuleID:      rule.id,
			Name:        rule.name,
			Description: rule.description,
			IssueCount:  count,
			Passed:      count == 0,
		})
	}
	report.Passed = report.ErrorCount == 0
	return report, nil
}

// ResolveRepoRoot 从给定路径向上查找仓库根（含 server/ 与 web/）。
func ResolveRepoRoot(start string) (string, error) {
	if start == "" {
		start = "."
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", gerror.Wrapf(err, "解析仓库根目录失败：%s", start)
	}
	dir := abs
	for {
		if isDir(filepath.Join(dir, "server")) && isDir(filepath.Join(dir, "web")) {
			return dir, nil
		}
		// 兼容直接传入 server 根的场景
		if isDir(filepath.Join(dir, MigrationDir)) && isDir(filepath.Join(dir, "internal")) {
			return filepath.Dir(dir), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", gerror.Newf("未找到仓库根目录（需包含 server/ 与 web/）：%s", start)
		}
		dir = parent
	}
}

// resolveDoctorRoots 归一化 server 与 web 根目录。
func resolveDoctorRoots(repoRoot string) (serverRoot, webRoot string, err error) {
	abs, e := filepath.Abs(repoRoot)
	if e != nil {
		return "", "", gerror.Wrapf(e, "解析仓库根目录失败：%s", repoRoot)
	}
	serverRoot = filepath.Join(abs, "server")
	if !isDir(serverRoot) {
		// 兼容直接传入 server 根
		if isDir(filepath.Join(abs, MigrationDir)) {
			serverRoot = abs
			abs = filepath.Dir(abs)
		} else {
			return "", "", gerror.Newf("仓库根缺少 server/ 目录：%s", repoRoot)
		}
	}
	webRoot = filepath.Join(abs, "web")
	return serverRoot, webRoot, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// walkGoFiles 遍历目录下 .go 文件；includeTests=false 时跳过 _test.go。
func walkGoFiles(root string, includeTests bool, fn func(path string) error) error {
	if !isDir(root) {
		return nil
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			// 跳过隐藏目录与构建产物
			if path != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		return fn(path)
	})
}

// parseImports 仅解析 import 段，返回导入路径与行号。
func parseImports(path string) ([]importSpec, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, gerror.Wrapf(err, "解析 Go 文件失败：%s", path)
	}
	specs := make([]importSpec, 0, len(file.Imports))
	for _, imp := range file.Imports {
		specs = append(specs, importSpec{
			path: strings.Trim(imp.Path.Value, `"`),
			line: fset.Position(imp.Pos()).Line,
		})
	}
	return specs, nil
}

type importSpec struct {
	path string
	line int
}

// relFile 返回仓库相对路径（统一使用 /）。
func relFile(repoBase, path string) string {
	rel, err := filepath.Rel(repoBase, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

// ARCH-01：server/internal/** 非测试文件禁止 import hotgo/addons/。
func checkInternalImportAddons(serverRoot, _ string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	err := walkGoFiles(filepath.Join(serverRoot, "internal"), false, func(path string) error {
		specs, err := parseImports(path)
		if err != nil {
			return err
		}
		for _, spec := range specs {
			if strings.HasPrefix(spec.path, "hotgo/addons/") {
				issues = append(issues, DoctorIssue{
					RuleID:   ArchRuleInternalImportAddons,
					Severity: SeverityError,
					File:     relFile(repoBase, path),
					Line:     spec.line,
					Message:  fmt.Sprintf("内核禁止反向依赖插件：import %q", spec.path),
					FixHint:  "在 internal/library/addons 暴露抽象接口，由插件反向依赖内核；内核不得 import hotgo/addons/**",
				})
			}
		}
		return nil
	})
	return issues, err
}

// ARCH-02：server/addons/<A>/** 非测试文件禁止 import 其他插件。
func checkAddonIsolation(serverRoot, _ string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	addonsRoot := filepath.Join(serverRoot, "addons")
	entries, err := os.ReadDir(addonsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return issues, nil
		}
		return nil, gerror.Wrapf(err, "读取插件目录失败：%s", addonsRoot)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		current := entry.Name()
		// modules 为插件注册聚合目录，不属于具体插件
		if current == "modules" {
			continue
		}
		moduleRoot := filepath.Join(addonsRoot, current)
		err = walkGoFiles(moduleRoot, false, func(path string) error {
			specs, err := parseImports(path)
			if err != nil {
				return err
			}
			for _, spec := range specs {
				if !strings.HasPrefix(spec.path, "hotgo/addons/") {
					continue
				}
				target := strings.Split(strings.TrimPrefix(spec.path, "hotgo/addons/"), "/")[0]
				if target == current || target == "modules" {
					continue
				}
				issues = append(issues, DoctorIssue{
					RuleID:   ArchRuleAddonIsolation,
					Severity: SeverityError,
					File:     relFile(repoBase, path),
					Line:     spec.line,
					Message:  fmt.Sprintf("插件 %s 禁止直接依赖插件 %s：import %q", current, target, spec.path),
					FixHint:  "插件间完全隔离；跨插件协作请通过主模块 service 通信",
				})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return issues, nil
}

// ARCH-03：controller/** 非测试文件禁止 import hotgo/internal/dao。
func checkThinController(serverRoot, _ string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)

	roots := []string{filepath.Join(serverRoot, "internal", "controller")}
	addonDirs, err := os.ReadDir(filepath.Join(serverRoot, "addons"))
	if err == nil {
		for _, entry := range addonDirs {
			if entry.IsDir() {
				roots = append(roots, filepath.Join(serverRoot, "addons", entry.Name(), "controller"))
			}
		}
	}

	for _, root := range roots {
		err := walkGoFiles(root, false, func(path string) error {
			specs, err := parseImports(path)
			if err != nil {
				return err
			}
			for _, spec := range specs {
				if spec.path == "hotgo/internal/dao" || strings.HasPrefix(spec.path, "hotgo/internal/dao/") {
					issues = append(issues, DoctorIssue{
						RuleID:   ArchRuleThinController,
						Severity: SeverityError,
						File:     relFile(repoBase, path),
						Line:     spec.line,
						Message:  fmt.Sprintf("控制器禁止直接访问 dao：import %q", spec.path),
						FixHint:  "把查询下沉到 service/logic，controller 只做参数透传",
					})
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return issues, nil
}

// ARCH-04：插件 crons/queues 的 Execute/Handle 必须带模块启停守卫。
func checkModuleEnabledGuard(serverRoot, _ string) ([]DoctorIssue, error) {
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

	guardNames := map[string]bool{"IsModuleEnabled": true, "RequireModuleEnabled": true}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "modules" {
			continue
		}
		for _, sub := range []string{"crons", "queues"} {
			dir := filepath.Join(addonsRoot, entry.Name(), sub)
			err = walkGoFiles(dir, false, func(path string) error {
				found, err := checkGuardInFile(path, guardNames)
				if err != nil {
					return err
				}
				for _, item := range found {
					item.RuleID = ArchRuleModuleEnabledGuard
					item.Severity = SeverityError
					item.File = relFile(repoBase, path)
					item.FixHint = "在执行入口首行加入：if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }"
					issues = append(issues, item)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	}
	return issues, nil
}

// checkGuardInFile 检查文件中 Execute/Handle 函数体是否包含启停守卫调用。
func checkGuardInFile(path string, guardNames map[string]bool) ([]DoctorIssue, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, gerror.Wrapf(err, "解析 Go 文件失败：%s", path)
	}

	var issues []DoctorIssue
	ast.Inspect(file, func(node ast.Node) bool {
		decl, ok := node.(*ast.FuncDecl)
		if !ok || decl.Body == nil {
			return true
		}
		if decl.Name.Name != "Execute" && decl.Name.Name != "Handle" {
			return true
		}
		if astContainsCall(decl.Body, guardNames) {
			return true
		}
		issues = append(issues, DoctorIssue{
			Line:    fset.Position(decl.Pos()).Line,
			Message: fmt.Sprintf("%s 方法缺少模块启停守卫", decl.Name.Name),
		})
		return true
	})
	return issues, nil
}

// astContainsCall 判断函数体内是否调用了指定名称的函数。
func astContainsCall(body *ast.BlockStmt, names map[string]bool) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if found {
			return false
		}
		switch n := node.(type) {
		case *ast.CallExpr:
			switch fn := n.Fun.(type) {
			case *ast.SelectorExpr:
				if names[fn.Sel.Name] {
					found = true
				}
			case *ast.Ident:
				if names[fn.Name] {
					found = true
				}
			}
		}
		return true
	})
	return found
}

// ARCH-05：插件 main.go 注册 Skeleton 必须显式声明合法 Scope。
func checkAddonScopeDeclared(serverRoot, _ string) ([]DoctorIssue, error) {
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

	validScopes := map[string]bool{"platform": true, "tenant": true, "account": true}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "modules" {
			continue
		}
		path := filepath.Join(addonsRoot, entry.Name(), "main.go")
		if !fileExists(path) {
			continue
		}
		issue, err := checkScopeInMain(path, validScopes)
		if err != nil {
			return nil, err
		}
		if issue != nil {
			issue.File = relFile(repoBase, path)
			issues = append(issues, *issue)
		}
	}
	return issues, nil
}

func checkScopeInMain(path string, validScopes map[string]bool) (*DoctorIssue, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, gerror.Wrapf(err, "解析 Go 文件失败：%s", path)
	}

	registerLine := 0
	scopeFound := false
	badScope := ""
	scopeLine := 0

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "RegisterModule" {
				registerLine = fset.Position(n.Pos()).Line
			}
		case *ast.KeyValueExpr:
			key, ok := n.Key.(*ast.Ident)
			if !ok || key.Name != "Scope" {
				return true
			}
			scopeFound = true
			scopeLine = fset.Position(n.Pos()).Line
			if lit, ok := n.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				value := strings.Trim(lit.Value, `"`)
				if !validScopes[value] {
					badScope = value
				}
			}
		}
		return true
	})

	if registerLine == 0 {
		return nil, nil
	}
	if !scopeFound {
		return &DoctorIssue{
			RuleID:   ArchRuleAddonScopeDeclared,
			Severity: SeverityError,
			Line:     registerLine,
			Message:  "RegisterModule 的 Skeleton 未显式声明 Scope",
			FixHint:  "为 Skeleton 增加 Scope 字段：consts.ModuleScopePlatform/Tenant/Account",
		}, nil
	}
	if badScope != "" {
		return &DoctorIssue{
			RuleID:   ArchRuleAddonScopeDeclared,
			Severity: SeverityError,
			Line:     scopeLine,
			Message:  fmt.Sprintf("非法模块归属域 Scope=%q", badScope),
			FixHint:  "Scope 只能是 platform / tenant / account",
		}, nil
	}
	return nil, nil
}

var (
	fromImportRe   = regexp.MustCompile(`\bfrom\s+['"]([^'"]+)['"]`)
	bareImportRe   = regexp.MustCompile(`\bimport\s+['"]([^'"]+)['"]`)
	forbiddenSpecs = []string{"axios", "element-plus", "ant-design-vue"}
)

// ARCH-06：前端 views/api 禁止裸 axios 与其他 UI 库。
func checkFrontendConvention(_, webRoot string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	if !isDir(webRoot) {
		return issues, nil
	}
	repoBase := filepath.Dir(webRoot)

	for _, sub := range []string{"src/views", "src/api"} {
		root := filepath.Join(webRoot, sub)
		if !isDir(root) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".ts" && ext != ".tsx" && ext != ".js" && ext != ".jsx" && ext != ".vue" {
				return nil
			}
			found, err := scanForbiddenImports(path)
			if err != nil {
				return err
			}
			for _, item := range found {
				item.RuleID = ArchRuleFrontendConvention
				item.Severity = SeverityError
				item.File = relFile(repoBase, path)
				item.FixHint = "统一使用 @/utils/http/axios 的 http.request；UI 仅使用 Naive UI"
				issues = append(issues, item)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return issues, nil
}

func scanForbiddenImports(path string) ([]DoctorIssue, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开前端文件失败：%s", path)
	}
	defer file.Close()

	var issues []DoctorIssue
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		trimmed := strings.TrimSpace(text)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "/*") {
			continue
		}
		specs := make([]string, 0, 2)
		for _, re := range []*regexp.Regexp{fromImportRe, bareImportRe} {
			for _, m := range re.FindAllStringSubmatch(text, -1) {
				if len(m) == 2 {
					specs = append(specs, m[1])
				}
			}
		}
		for _, spec := range specs {
			for _, forbidden := range forbiddenSpecs {
				if spec == forbidden || strings.HasPrefix(spec, forbidden+"/") {
					issues = append(issues, DoctorIssue{
						Line:    line,
						Message: fmt.Sprintf("禁止直接引入 %q", spec),
					})
				}
			}
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, gerror.Wrapf(err, "读取前端文件失败：%s", path)
	}
	return issues, nil
}

var businessMigrationPairRe = regexp.MustCompile(`^(biz_[a-z][a-z0-9]*_\d{3}_.+)_(pgsql|mysql)\.sql$`)

func migrationPairName(name string) (base, dialect string, ok bool) {
	if _, dialect, ok := parseMigrationName(name); ok {
		base = strings.TrimSuffix(strings.TrimSuffix(name, ".sql"), "_"+dialect)
		return base, dialect, true
	}
	match := businessMigrationPairRe.FindStringSubmatch(name)
	if len(match) != 3 {
		return "", "", false
	}
	return match[1], match[2], true
}

// ARCH-07：双端迁移脚本必须成对存在。
func checkMigrationPair(serverRoot, _ string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	repoBase := filepath.Dir(serverRoot)
	dir := filepath.Join(serverRoot, MigrationDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return issues, nil
		}
		return nil, gerror.Wrapf(err, "读取迁移目录失败：%s", dir)
	}

	type pair struct {
		pgsql string
		mysql string
	}
	pairs := make(map[string]*pair)
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".disabled") {
			continue
		}
		base, dialect, ok := migrationPairName(entry.Name())
		if !ok {
			continue
		}
		if pairs[base] == nil {
			pairs[base] = &pair{}
		}
		if dialect == "pgsql" {
			pairs[base].pgsql = entry.Name()
		} else {
			pairs[base].mysql = entry.Name()
		}
	}

	bases := make([]string, 0, len(pairs))
	for base := range pairs {
		bases = append(bases, base)
	}
	sort.Strings(bases)

	for _, base := range bases {
		p := pairs[base]
		if p.pgsql == "" {
			issues = append(issues, DoctorIssue{
				RuleID:   ArchRuleMigrationPair,
				Severity: SeverityError,
				File:     relFile(repoBase, filepath.Join(dir, p.mysql)),
				Line:     1,
				Message:  fmt.Sprintf("迁移 %s 缺少 pgsql 脚本（仅有 %s）", base, p.mysql),
				FixHint:  "补充同名 p<N> 或 biz_<domain>_<NNN>_*_pgsql.sql；PostgreSQL 为验收库必须维护",
			})
		}
		if p.mysql == "" {
			issues = append(issues, DoctorIssue{
				RuleID:   ArchRuleMigrationPair,
				Severity: SeverityError,
				File:     relFile(repoBase, filepath.Join(dir, p.pgsql)),
				Line:     1,
				Message:  fmt.Sprintf("迁移 %s 缺少 mysql 脚本（仅有 %s）", base, p.pgsql),
				FixHint:  "补充同名 p<N> 或 biz_<domain>_<NNN>_*_mysql.sql，保持 MySQL 迁移同步维护",
			})
		}
	}
	return issues, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
