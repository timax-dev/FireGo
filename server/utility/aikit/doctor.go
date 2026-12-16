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
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
)

// SeverityError 体检问题级别；当前所有规则问题均为 ERROR。
const SeverityError = "ERROR"

// Doctor 报告 schema 版本与规则状态机。
const (
	DoctorSchemaVersion     = "1"
	DoctorRuleStatusPass    = "PASS"
	DoctorRuleStatusFail    = "FAIL"
	DoctorRuleStatusSkipped = "SKIPPED"
	DoctorRuleStatusError   = "ERROR"
)

// DoctorIssue 单条体检问题，带精确行号与修复提示，AI 可按行号直接修复。
type DoctorIssue struct {
	RuleID   string `json:"ruleId"   dc:"规则ID，如 ARCH-01"`
	Severity string `json:"severity" dc:"级别：ERROR"`
	File     string `json:"file"     dc:"仓库相对路径"`
	Line     int    `json:"line"     dc:"行号"`
	Message  string `json:"message"  dc:"问题描述"`
	FixHint  string `json:"fixHint"  dc:"修复提示"`
	// CheckError 标记解析/读取等工具链错误（转为 issue 后仍保证 JSON 可输出，不计入普通违规语义）。
	CheckError bool `json:"-"`
}

// DoctorRuleResult 单条规则执行结果。
type DoctorRuleResult struct {
	RuleID      string `json:"ruleId"      dc:"规则ID"`
	Name        string `json:"name"        dc:"规则名称"`
	Description string `json:"description" dc:"规则说明"`
	IssueCount  int    `json:"issueCount"  dc:"命中问题数"`
	Passed      bool   `json:"passed"      dc:"是否通过（SKIPPED/FAIL/ERROR 均为 false）"`
	Status      string `json:"status"      dc:"规则状态：PASS|FAIL|SKIPPED|ERROR"`
	Reason      string `json:"reason,omitempty" dc:"SKIPPED/ERROR 时的原因说明"`
}

// DoctorReport 架构体检报告。
type DoctorReport struct {
	SchemaVersion string             `json:"schemaVersion" dc:"报告 schema 版本"`
	Passed        bool               `json:"passed"        dc:"是否全绿（无 ERROR）"`
	ErrorCount    int                `json:"errorCount"    dc:"ERROR 问题总数"`
	RuleCount     int                `json:"ruleCount"     dc:"规则总数"`
	SkippedCount  int                `json:"skippedCount"  dc:"SKIPPED 规则数"`
	Rules         []DoctorRuleResult `json:"rules"         dc:"逐规则结果"`
	Issues        []DoctorIssue      `json:"issues"        dc:"问题清单"`
}

type doctorRule struct {
	id          string
	name        string
	description string
	check       func(serverRoot, webRoot string) ([]DoctorIssue, error)
}

var doctorRules = []doctorRule{
	{ArchRuleInternalImportAddons, "内核单向依赖", "server/internal/** 非测试文件禁止 import hotgo/addons/", checkInternalImportAddons},
	{ArchRuleAddonIsolation, "插件完全隔离", "server/addons/<A>/** 非测试文件禁止 import 其他插件 hotgo/addons/<B>（B != A）", checkAddonIsolation},
	{ArchRuleThinController, "薄控制器分层", "controller/** 非测试文件禁止 import hotgo/internal/dao", checkThinController},
	{ArchRuleModuleEnabledGuard, "模块运行期熔断", "插件 crons/queues 的 Execute/Handle 首行必须调用 IsModuleEnabled/RequireModuleEnabled", checkModuleEnabledGuard},
	{ArchRuleAddonScopeDeclared, "归属域显式声明", "插件 main.go 注册 Skeleton 必须显式声明合法 Scope", checkAddonScopeDeclared},
	{ArchRuleFrontendConvention, "前端 HTTP/UI 规范", "web/src/views 与 web/src/api 禁止裸 axios/element-plus/ant-design-vue；views/styles 与生成模板禁止 n-layout-page-header", checkFrontendConvention},
	{ArchRuleMigrationPair, "双端迁移成对", "storage/data/migrate 下 p<N> 与 biz_* 的 pgsql 与 mysql 脚本必须按基名成对存在", checkMigrationPair},
	{ArchRuleDualPlaneBoundary, "双面边界隔离", "平台控制器不得进入 Tenant，租户业务/通用生成路由不得进入 Platform，非平台插件禁止注册 /platform", checkDualPlaneBoundary},
	{ArchRuleDocsTruth, "文档路径真实性", "AGENTS.md 存在且 ≤290 行；AGENTS.md 与 .agents/skills/**/SKILL.md 的现行仓库路径引用存在（跳过含 < { * 的占位/通配写法，不扫描历史文档/evidence）", checkDocsTruth},
}

// DoctorRuleCount 返回 doctor 规则总数（帮助文案与校验共用，避免硬编码）。
func DoctorRuleCount() int {
	return len(doctorRules)
}

// RunDoctor 执行全部确定性架构规则。
//
// repoRoot 为仓库根（含 server/ 与 web/）。全部规则为纯静态分析，
// 不连接数据库、不写文件；测试使用 t.TempDir() 构造违规夹具。
// 解析/读取错误会转成带 file/line/fixHint 的 issue，不会中止其余规则。
func RunDoctor(repoRoot string) (*DoctorReport, error) {
	serverRoot, webRoot, err := resolveDoctorRoots(repoRoot)
	if err != nil {
		return nil, err
	}
	repoBase := filepath.Dir(serverRoot)

	report := &DoctorReport{
		SchemaVersion: DoctorSchemaVersion,
		RuleCount:     len(doctorRules),
		Rules:         make([]DoctorRuleResult, 0, len(doctorRules)),
		Issues:        make([]DoctorIssue, 0),
	}

	for _, rule := range doctorRules {
		if missingPath := missingRuleTarget(rule.id, serverRoot, webRoot); missingPath != "" {
			report.SkippedCount++
			report.Rules = append(report.Rules, DoctorRuleResult{
				RuleID:      rule.id,
				Name:        rule.name,
				Description: rule.description,
				IssueCount:  0,
				Passed:      false,
				Status:      DoctorRuleStatusSkipped,
				Reason:      fmt.Sprintf("目标目录不存在：%s", missingPath),
			})
			continue
		}

		found, checkErr := rule.check(serverRoot, webRoot)
		if checkErr != nil {
			found = append(found, newCheckErrorIssue(rule.id, repoBase, checkErr))
		}
		hasCheckError := false
		for i := range found {
			if found[i].RuleID == "" {
				found[i].RuleID = rule.id
			}
			if found[i].Severity == "" {
				found[i].Severity = SeverityError
			}
			if found[i].FixHint == "" {
				found[i].FixHint = defaultRuleFixHint(rule.id)
			}
			if found[i].Line < 1 {
				found[i].Line = 1
			}
			if found[i].CheckError {
				hasCheckError = true
			}
			if found[i].Severity == SeverityError {
				report.ErrorCount++
			}
		}

		status := DoctorRuleStatusPass
		reason := ""
		if hasCheckError || checkErr != nil {
			status = DoctorRuleStatusError
			reason = "规则执行时遇到 Go 语法/文件读取错误，详见 issues"
		} else if len(found) > 0 {
			status = DoctorRuleStatusFail
		}
		report.Issues = append(report.Issues, found...)
		report.Rules = append(report.Rules, DoctorRuleResult{
			RuleID:      rule.id,
			Name:        rule.name,
			Description: rule.description,
			IssueCount:  len(found),
			Passed:      status == DoctorRuleStatusPass,
			Status:      status,
			Reason:      reason,
		})
	}

	sort.SliceStable(report.Issues, func(i, j int) bool {
		if report.Issues[i].RuleID != report.Issues[j].RuleID {
			return report.Issues[i].RuleID < report.Issues[j].RuleID
		}
		if report.Issues[i].File != report.Issues[j].File {
			return report.Issues[i].File < report.Issues[j].File
		}
		return report.Issues[i].Line < report.Issues[j].Line
	})

	report.Passed = report.ErrorCount == 0
	for _, rule := range report.Rules {
		if rule.Status == DoctorRuleStatusError {
			report.Passed = false
		}
	}
	return report, nil
}

// missingRuleTarget 判断规则依赖的目标目录是否存在；不存在时返回路径供 SKIPPED 原因使用。
func missingRuleTarget(ruleID, serverRoot, webRoot string) string {
	exists := func(path string) bool { return isDir(path) }
	switch ruleID {
	case ArchRuleInternalImportAddons:
		dir := filepath.Join(serverRoot, "internal")
		if !exists(dir) {
			return "server/internal/"
		}
	case ArchRuleAddonIsolation, ArchRuleModuleEnabledGuard, ArchRuleAddonScopeDeclared:
		dir := filepath.Join(serverRoot, "addons")
		if !exists(dir) {
			return "server/addons/"
		}
	case ArchRuleThinController:
		if !exists(filepath.Join(serverRoot, "internal", "controller")) && !exists(filepath.Join(serverRoot, "addons")) {
			return "server/internal/controller/ 与 server/addons/"
		}
	case ArchRuleFrontendConvention:
		if !exists(webRoot) {
			return "web/"
		}
	case ArchRuleMigrationPair:
		dir := filepath.Join(serverRoot, MigrationDir)
		if !exists(dir) {
			return "server/" + MigrationDir + "/"
		}
	case ArchRuleDualPlaneBoundary:
		if !exists(filepath.Join(serverRoot, "internal", "router")) && !exists(filepath.Join(serverRoot, "addons")) {
			return "server/internal/router/ 与 server/addons/"
		}
	}
	return ""
}

func defaultRuleFixHint(ruleID string) string {
	switch ruleID {
	case ArchRuleInternalImportAddons:
		return "在 internal/library/addons 暴露抽象接口，由插件反向依赖内核；内核不得 import hotgo/addons/**"
	case ArchRuleAddonIsolation:
		return "插件间完全隔离；跨插件协作请通过主模块 service 通信"
	case ArchRuleThinController:
		return "把查询下沉到 service/logic，controller 只做参数透传"
	case ArchRuleModuleEnabledGuard:
		return "在入口函数首行加入：if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }"
	case ArchRuleAddonScopeDeclared:
		return "为 Skeleton 增加 Scope 字段：consts.ModuleScopePlatform/Tenant/Account"
	case ArchRuleFrontendConvention:
		return "统一使用 @/utils/http/axios 的 http.request；UI 仅使用 Naive UI"
	case ArchRuleMigrationPair:
		return "补齐同名 p<N> 或 biz_<domain>_<NNN>_* 双端 pgsql/mysql 脚本"
	case ArchRuleDualPlaneBoundary:
		return "平台治理仅走 /platform；租户/账号业务仅走 /tenant，插件按 Skeleton.Scope 使用 PlaneRouterPrefix 分流"
	}
	return "按规则说明修复后重新运行 doctor"
}

var parseErrorLineRe = regexp.MustCompile(`:(\d+):(\d+):`)

func parseErrorLine(err error) int {
	if err == nil {
		return 1
	}
	m := parseErrorLineRe.FindStringSubmatch(err.Error())
	if len(m) >= 2 {
		if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > 0 {
			return n
		}
	}
	return 1
}

func newParseIssue(ruleID, repoBase, path string, err error) DoctorIssue {
	return DoctorIssue{
		RuleID:     ruleID,
		Severity:   SeverityError,
		File:       relFile(repoBase, path),
		Line:       parseErrorLine(err),
		Message:    fmt.Sprintf("解析 Go 文件失败：%v", err),
		FixHint:    "修复该文件的 Go 语法错误后重新运行 doctor --json",
		CheckError: true,
	}
}

func newCheckErrorIssue(ruleID, repoBase string, err error) DoctorIssue {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return DoctorIssue{
		RuleID:     ruleID,
		Severity:   SeverityError,
		File:       "",
		Line:       1,
		Message:    fmt.Sprintf("规则执行失败：%s", msg),
		FixHint:    "检查目标目录权限与文件可读性后重新运行 doctor --json",
		CheckError: true,
	}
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
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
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
			issues = append(issues, newParseIssue(ArchRuleInternalImportAddons, repoBase, path, err))
			return nil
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
				issues = append(issues, newParseIssue(ArchRuleAddonIsolation, repoBase, path, err))
				return nil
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
				issues = append(issues, newParseIssue(ArchRuleThinController, repoBase, path, err))
				return nil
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
					if item.FixHint == "" {
						item.FixHint = "在入口函数首行加入：if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }"
					}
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

// checkGuardInFile 检查文件中 Execute/Handle 函数体起始位置是否包含启停守卫调用。
func checkGuardInFile(path string, guardNames map[string]bool) ([]DoctorIssue, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return []DoctorIssue{{
			Line:       parseErrorLine(err),
			Message:    fmt.Sprintf("解析 Go 文件失败：%v", err),
			FixHint:    "修复该文件的 Go 语法错误后重新运行 doctor --json",
			CheckError: true,
		}}, nil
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
		if astStartsWithGuard(decl.Body, guardNames) {
			return true
		}
		issues = append(issues, DoctorIssue{
			Line:    fset.Position(decl.Pos()).Line,
			Message: fmt.Sprintf("%s 方法入口首行缺少模块启停守卫", decl.Name.Name),
			FixHint: "把模块启停守卫放到入口函数第一行：if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }",
		})
		return true
	})
	return issues, nil
}

// astStartsWithGuard 仅接受入口函数起始语句即为模块启停守卫（收紧 ARCH-04 口径）。
func astStartsWithGuard(body *ast.BlockStmt, names map[string]bool) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	first := body.List[0]
	switch stmt := first.(type) {
	case *ast.IfStmt:
		return astContainsCallInNode(stmt.Cond, names)
	case *ast.ExprStmt:
		return astContainsCallInNode(stmt, names)
	}
	return false
}

// astContainsCall 判断函数体内是否调用了指定名称的函数。
func astContainsCall(body *ast.BlockStmt, names map[string]bool) bool {
	return astContainsCallInNode(body, names)
}

func astContainsCallInNode(root ast.Node, names map[string]bool) bool {
	found := false
	ast.Inspect(root, func(node ast.Node) bool {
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
			issues = append(issues, newParseIssue(ArchRuleAddonScopeDeclared, repoBase, path, err))
			continue
		}
		if issue != nil {
			issue.RuleID = ArchRuleAddonScopeDeclared
			issue.Severity = SeverityError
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
		return &DoctorIssue{
			Line:       parseErrorLine(err),
			Message:    fmt.Sprintf("解析 Go 文件失败：%v", err),
			FixHint:    "修复该文件的 Go 语法错误后重新运行 doctor --json",
			CheckError: true,
		}, nil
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
			switch value := n.Value.(type) {
			case *ast.BasicLit:
				if value.Kind == token.STRING {
					literal := strings.Trim(value.Value, `"`)
					if !validScopes[literal] {
						badScope = literal
					}
				} else {
					badScope = value.Value
				}
			case *ast.SelectorExpr:
				switch value.Sel.Name {
				case "ModuleScopePlatform":
					// 合法常量
				case "ModuleScopeTenant":
					// 合法常量
				case "ModuleScopeAccount":
					// 合法常量
				default:
					badScope = value.Sel.Name
				}
			default:
				badScope = "<非字面量 Scope>"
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

const (
	forbiddenPageHeaderToken = "n-layout-page-header"
	pageHeaderFixHint        = "移除冗余顶部说明卡片 `n-layout-page-header`，列表/配置页直接以 `<n-card :bordered=\"false\" class=\"proCard\">` 承接主内容"
)

// ARCH-06：前端 views/api 禁止裸 axios 与其他 UI 库；页面/样式/生成模板禁止 n-layout-page-header。
func checkFrontendConvention(serverRoot, webRoot string) ([]DoctorIssue, error) {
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
				issues = append(issues, DoctorIssue{
					RuleID:     ArchRuleFrontendConvention,
					Severity:   SeverityError,
					File:       relFile(repoBase, path),
					Line:       1,
					Message:    fmt.Sprintf("读取前端文件失败：%v", err),
					FixHint:    "检查文件权限/编码后重新运行 doctor --json",
					CheckError: true,
				})
				return nil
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

	// 禁止冗余顶部说明卡片 n-layout-page-header：页面 Vue、全局样式与代码生成模板。
	pageHeaderIssues, err := scanPageHeaderCard(repoBase, serverRoot, webRoot)
	if err != nil {
		return nil, err
	}
	issues = append(issues, pageHeaderIssues...)
	return issues, nil
}

// scanPageHeaderCard 扫描页面、样式与生成模板中的 n-layout-page-header 残留。
func scanPageHeaderCard(repoBase, serverRoot, webRoot string) ([]DoctorIssue, error) {
	var issues []DoctorIssue
	targets := []struct {
		root string
		exts map[string]bool
		all  bool
	}{
		{root: filepath.Join(webRoot, "src", "views"), exts: map[string]bool{".vue": true}},
		{root: filepath.Join(webRoot, "src", "styles"), exts: map[string]bool{".less": true, ".css": true, ".scss": true}},
		{root: filepath.Join(serverRoot, "resource", "generate", "default"), all: true},
	}
	for _, target := range targets {
		if !isDir(target.root) {
			continue
		}
		err := filepath.WalkDir(target.root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != target.root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			if !target.all {
				ext := strings.ToLower(filepath.Ext(path))
				if !target.exts[ext] {
					return nil
				}
			}
			found, scanErr := scanTokenInFile(path, forbiddenPageHeaderToken, pageHeaderFixHint)
			if scanErr != nil {
				issues = append(issues, DoctorIssue{
					RuleID:     ArchRuleFrontendConvention,
					Severity:   SeverityError,
					File:       relFile(repoBase, path),
					Line:       1,
					Message:    fmt.Sprintf("读取文件失败：%v", scanErr),
					FixHint:    "检查文件权限/编码后重新运行 doctor --json",
					CheckError: true,
				})
				return nil
			}
			for _, item := range found {
				item.RuleID = ArchRuleFrontendConvention
				item.Severity = SeverityError
				item.File = relFile(repoBase, path)
				item.FixHint = pageHeaderFixHint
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

// scanTokenInFile 逐行扫描禁用标记，返回精确行号问题。
func scanTokenInFile(path, token, message string) ([]DoctorIssue, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开文件失败：%s", path)
	}
	defer file.Close()
	var issues []DoctorIssue
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		if strings.Contains(scanner.Text(), token) {
			issues = append(issues, DoctorIssue{
				Line:    line,
				Message: fmt.Sprintf("禁止使用冗余顶部说明卡片 %q", token),
			})
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, gerror.Wrapf(err, "读取文件失败：%s", path)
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
