package aikit

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ProjectMap 纯静态项目地图（无需数据库/运行期注册；按需通过 inspect --map 输出）。
type ProjectMap struct {
	BusinessModules []ProjectModule `json:"businessModules"`
	Routes          []ProjectRoute  `json:"routes"`
	Tables          []ProjectTable  `json:"tables"`
	Docs            ProjectDocs     `json:"docs"`
	VerifyCommands  []string        `json:"verifyCommands"`
}

// ProjectModule 主模块静态发现结果。
type ProjectModule struct {
	Name          string   `json:"name"`
	Plane         string   `json:"plane" dc:"platform|tenant"`
	ApiPackage    string   `json:"apiPackage"`
	Controller    string   `json:"controller"`
	Routes        []string `json:"routes"`
	FrontendPaths []string `json:"frontendPaths"`
}

// ProjectRoute 从 g.Meta 提取的接口路由。
type ProjectRoute struct {
	Path    string `json:"path"`
	Method  string `json:"method"`
	Summary string `json:"summary"`
	Module  string `json:"module"`
	Plane   string `json:"plane"`
}

// ProjectTable 从 DAO 生成定义提取的静态表信息。
type ProjectTable struct {
	Table string `json:"table"`
	Dao   string `json:"dao"`
}

// ProjectDocs 文档地图（Skills 与可执行 Goal）。
type ProjectDocs struct {
	Skills []ProjectSkill `json:"skills"`
	Goals  []ProjectGoal  `json:"goals"`
}

// ProjectSkill Skill frontmatter 摘要。
type ProjectSkill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
}

// ProjectGoal Goal 文档摘要。
type ProjectGoal struct {
	File   string `json:"file"`
	GoalID string `json:"goalId"`
	Status string `json:"status,omitempty"`
}

var (
	goalIDBacktickRe = regexp.MustCompile(`(?m)\*\*Goal ID\*\*\s*[：:]\s*` + "`([^`]+)`")
	goalIDPlainRe    = regexp.MustCompile(`(?m)Goal ID\s*[：:]\s*([A-Za-z0-9_-]+)`)
	tableCommentRe   = regexp.MustCompile(`for the table ([a-zA-Z0-9_]+)`)
	tableLiteralRe   = regexp.MustCompile(`table:\s*"([^"]+)"`)
	daoStructRe      = regexp.MustCompile(`type\s+(\w+Dao)\s+struct`)
	daoPublicVarRe   = regexp.MustCompile(`(?m)^\s*([A-Z]\w+)\s*=\s*\w+Dao\{`)
)

type genrouterModule struct {
	name       string
	plane      string
	controller string // pkgAlias.Type
	apiPackage string
}

// BuildProjectMap 静态扫描仓库并构建项目地图；缺失目录返回空数组而非 nil/panic。
func BuildProjectMap(repoRoot, serverRoot string) *ProjectMap {
	pm := &ProjectMap{
		BusinessModules: make([]ProjectModule, 0),
		Routes:          make([]ProjectRoute, 0),
		Tables:          make([]ProjectTable, 0),
		Docs: ProjectDocs{
			Skills: make([]ProjectSkill, 0),
			Goals:  make([]ProjectGoal, 0),
		},
		VerifyCommands: make([]string, 0),
	}
	if serverRoot == "" || !isDir(serverRoot) {
		return pm
	}
	if repoRoot == "" || repoRoot == "." {
		repoRoot = filepath.Dir(serverRoot)
	}

	modules := discoverGenrouterModules(serverRoot)
	routes := discoverAPIRoutes(repoRoot, serverRoot)
	dualPlanes := discoverDualPlaneControllers(serverRoot)

	// 按路径首段关联路由与模块
	moduleRoutes := make(map[string][]string)
	for i := range routes {
		seg := firstPathSegment(routes[i].Path)
		modName := seg
		if mod, ok := lookupModule(modules, seg); ok {
			modName = mod.name
			routes[i].Module = mod.name
			routes[i].Plane = mod.plane
		} else {
			routes[i].Module = seg
			routes[i].Plane = planeForController(dualPlanes, seg)
		}
		if seg != "" {
			moduleRoutes[modName] = append(moduleRoutes[modName], routes[i].Path)
		}
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		if routes[i].Method != routes[j].Method {
			return routes[i].Method < routes[j].Method
		}
		return routes[i].Module < routes[j].Module
	})
	pm.Routes = routes

	// 模块排序并补齐 apiPackage/controller/routes/frontendPaths
	names := make([]string, 0, len(modules))
	for name := range modules {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		mod := modules[name]
		if pkg := findAPIPackageForModule(repoRoot, serverRoot, routes, mod.name); pkg != "" {
			mod.apiPackage = pkg
		}
		paths := moduleRoutes[mod.name]
		sort.Strings(paths)
		front := frontendPathsForModule(repoRoot, mod.name)
		pm.BusinessModules = append(pm.BusinessModules, ProjectModule{
			Name:          mod.name,
			Plane:         mod.plane,
			ApiPackage:    mod.apiPackage,
			Controller:    mod.controller,
			Routes:        paths,
			FrontendPaths: front,
		})
	}

	pm.Tables = discoverDAOTables(serverRoot)
	pm.Docs.Skills = discoverSkills(repoRoot)
	pm.Docs.Goals = discoverGoals(repoRoot)
	for _, cmd := range CLICommands() {
		if cmd.Name == "verify" {
			if cmd.Usage != "" {
				pm.VerifyCommands = append(pm.VerifyCommands, cmd.Usage)
			}
			if cmd.Example != "" {
				pm.VerifyCommands = append(pm.VerifyCommands, cmd.Example)
			}
			break
		}
	}
	sort.Strings(pm.VerifyCommands)
	return pm
}

func discoverGenrouterModules(serverRoot string) map[string]*genrouterModule {
	out := make(map[string]*genrouterModule)
	dir := filepath.Join(serverRoot, "internal", "router", "genrouter")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			continue
		}
		imports := map[string]string{}
		for _, imp := range file.Imports {
			impPath, _ := strconv.Unquote(imp.Path.Value)
			alias := filepath.Base(impPath)
			if imp.Name != nil && imp.Name.Name != "" && imp.Name.Name != "_" && imp.Name.Name != "." {
				alias = imp.Name.Name
			}
			imports[alias] = impPath
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok || ident.Name != "append" {
				return true
			}
			registry := exprName(call.Args[0])
			plane := ""
			switch registry {
			case "PlatformLoginRequiredRouter":
				plane = "platform"
			case "LoginRequiredRouter":
				plane = "tenant"
			default:
				return true
			}
			for _, arg := range call.Args[1:] {
				sel, ok := arg.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				pkgAlias := exprName(sel.X)
				controllerType := sel.Sel.Name
				if controllerType == "" {
					continue
				}
				name := lowerFirst(controllerType)
				controller := controllerType
				if pkgAlias != "" {
					controller = pkgAlias + "." + controllerType
				}
				mod := out[name]
				if mod == nil {
					mod = &genrouterModule{name: name, plane: plane, controller: controller}
					out[name] = mod
				}
				if plane == "platform" {
					mod.plane = "platform"
				} else if mod.plane == "" {
					mod.plane = "tenant"
				}
				if mod.controller == "" {
					mod.controller = controller
				}
			}
			return true
		})
	}
	return out
}

func discoverAPIRoutes(repoRoot, serverRoot string) []ProjectRoute {
	routes := make([]ProjectRoute, 0)
	apiRoots := []string{filepath.Join(serverRoot, "api", "admin")}
	addonsRoot := filepath.Join(serverRoot, "addons")
	if entries, err := os.ReadDir(addonsRoot); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || entry.Name() == "modules" {
				continue
			}
			apiRoots = append(apiRoots, filepath.Join(addonsRoot, entry.Name(), "api", "admin"))
		}
	}
	fset := token.NewFileSet()
	for _, root := range apiRoots {
		if !isDir(root) {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, parseErr := parser.ParseFile(fset, path, nil, 0)
			if parseErr != nil {
				return nil
			}
			ast.Inspect(file, func(node ast.Node) bool {
				field, ok := node.(*ast.Field)
				if !ok || field.Tag == nil {
					return true
				}
				raw, unquoteErr := strconv.Unquote(field.Tag.Value)
				if unquoteErr != nil {
					return true
				}
				tag := reflect.StructTag(raw)
				pathValue := tag.Get("path")
				if pathValue == "" {
					return true
				}
				routes = append(routes, ProjectRoute{
					Path:    pathValue,
					Method:  tag.Get("method"),
					Summary: tag.Get("summary"),
				})
				return true
			})
			_ = repoRoot
			return nil
		})
	}
	return routes
}

func discoverDualPlaneControllers(serverRoot string) map[string]map[string]bool {
	out := make(map[string]map[string]bool)
	path := filepath.Join(serverRoot, "internal", "router", "dual_plane.go")
	if !fileExists(path) {
		return out
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return out
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || (fn.Name.Name != "Platform" && fn.Name.Name != "Tenant") {
			continue
		}
		plane := strings.ToLower(fn.Name.Name)
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Bind" {
				return true
			}
			for _, arg := range call.Args {
				ast.Inspect(arg, func(argNode ast.Node) bool {
					if s, ok := argNode.(*ast.SelectorExpr); ok {
						name := lowerFirst(s.Sel.Name)
						if out[name] == nil {
							out[name] = make(map[string]bool)
						}
						out[name][plane] = true
					}
					return true
				})
			}
			return true
		})
	}
	return out
}

func planeForController(planes map[string]map[string]bool, module string) string {
	if p, ok := planes[module]; ok {
		if p["platform"] && !p["tenant"] {
			return "platform"
		}
		if p["tenant"] {
			return "tenant"
		}
	}
	return "tenant"
}

func lookupModule(modules map[string]*genrouterModule, name string) (*genrouterModule, bool) {
	if m, ok := modules[name]; ok {
		return m, true
	}
	if m, ok := modules[lowerFirst(name)]; ok {
		return m, true
	}
	for key, m := range modules {
		if strings.EqualFold(key, name) {
			return m, true
		}
	}
	return nil, false
}

func findAPIPackageForModule(repoRoot, serverRoot string, routes []ProjectRoute, moduleName string) string {
	_ = repoRoot
	modPath := readGoModulePath(filepath.Join(serverRoot, "go.mod"))
	if modPath == "" {
		modPath = "hotgo"
	}
	targets := make(map[string]bool)
	for i := range routes {
		if routes[i].Module == moduleName {
			targets[`path:"`+routes[i].Path+`"`] = true
		}
	}
	apiRoots := []string{filepath.Join(serverRoot, "api", "admin")}
	addonsRoot := filepath.Join(serverRoot, "addons")
	if entries, err := os.ReadDir(addonsRoot); err == nil {
		for _, entry := range entries {
			if entry.IsDir() && entry.Name() != "modules" {
				apiRoots = append(apiRoots, filepath.Join(addonsRoot, entry.Name(), "api", "admin"))
			}
		}
	}
	stop := errors.New("found")
	foundDir := ""
	for _, root := range apiRoots {
		if !isDir(root) {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || foundDir != "" {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			src, readErr := os.ReadFile(path)
			if readErr != nil {
				return nil
			}
			content := string(src)
			for marker := range targets {
				if strings.Contains(content, marker) {
					foundDir = filepath.Dir(path)
					return stop
				}
			}
			return nil
		})
		if foundDir != "" {
			break
		}
	}
	if foundDir == "" {
		lowerTarget := strings.ToLower(moduleName)
		for _, root := range apiRoots {
			entries, err := os.ReadDir(root)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				if entry.IsDir() && strings.ToLower(entry.Name()) == lowerTarget {
					foundDir = filepath.Join(root, entry.Name())
					break
				}
			}
			if foundDir != "" {
				break
			}
		}
	}
	if foundDir == "" {
		return ""
	}
	rel, relErr := filepath.Rel(serverRoot, foundDir)
	if relErr != nil {
		return ""
	}
	return modPath + "/" + filepath.ToSlash(rel)
}

func frontendPathsForModule(repoRoot, moduleName string) []string {
	candidates := []string{
		filepath.Join("web", "src", "views", moduleName),
		filepath.Join("web", "src", "views", "addons", moduleName),
		filepath.Join("web", "src", "api", moduleName),
		filepath.Join("web", "src", "api", "addons", moduleName),
	}
	out := make([]string, 0, len(candidates))
	for _, rel := range candidates {
		if isDir(filepath.Join(repoRoot, rel)) {
			out = append(out, filepath.ToSlash(rel))
		}
	}
	// 兼容目录大小写与模块名大小写差异
	viewsRoot := filepath.Join(repoRoot, "web", "src", "views")
	if entries, err := os.ReadDir(viewsRoot); err == nil {
		for _, entry := range entries {
			if entry.IsDir() && strings.EqualFold(entry.Name(), moduleName) {
				rel := filepath.ToSlash(filepath.Join("web", "src", "views", entry.Name()))
				if !containsString(out, rel) {
					out = append(out, rel)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func discoverDAOTables(serverRoot string) []ProjectTable {
	tables := make([]ProjectTable, 0)
	internalDir := filepath.Join(serverRoot, "internal", "dao", "internal")
	if !isDir(internalDir) {
		return tables
	}
	publicDir := filepath.Join(serverRoot, "internal", "dao")
	_ = filepath.WalkDir(internalDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		content := string(src)
		table := ""
		if m := tableLiteralRe.FindStringSubmatch(content); len(m) == 2 {
			table = m[1]
		} else if m := tableCommentRe.FindStringSubmatch(content); len(m) == 2 {
			table = m[1]
		}
		if table == "" {
			return nil
		}
		dao := ""
		if m := daoStructRe.FindStringSubmatch(content); len(m) == 2 {
			dao = strings.TrimSuffix(m[1], "Dao")
		}
		// 优先读取 public dao 自定义 var 名
		publicFile := filepath.Join(publicDir, strings.TrimSuffix(filepath.Base(path), ".go")+".go")
		if pubb, e := os.ReadFile(publicFile); e == nil {
			if m := daoPublicVarRe.FindStringSubmatch(string(pubb)); len(m) == 2 {
				dao = m[1]
			}
		}
		if dao == "" {
			dao = strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".go"), "Dao")
		}
		tables = append(tables, ProjectTable{Table: table, Dao: dao})
		return nil
	})
	sort.Slice(tables, func(i, j int) bool {
		if tables[i].Table != tables[j].Table {
			return tables[i].Table < tables[j].Table
		}
		return tables[i].Dao < tables[j].Dao
	})
	return dedupTables(tables)
}

func dedupTables(in []ProjectTable) []ProjectTable {
	out := make([]ProjectTable, 0, len(in))
	seen := make(map[string]bool)
	for _, t := range in {
		key := t.Table + "|" + t.Dao
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}

func discoverSkills(repoRoot string) []ProjectSkill {
	skills := make([]ProjectSkill, 0)
	root := filepath.Join(repoRoot, ".agents", "skills")
	if !isDir(root) {
		return skills
	}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() != "SKILL.md" {
			return nil
		}
		src, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		name, desc := parseSkillFrontmatter(string(src))
		if name == "" {
			name = filepath.Base(filepath.Dir(path))
		}
		rel, relErr := filepath.Rel(repoRoot, path)
		if relErr != nil {
			rel = path
		}
		skills = append(skills, ProjectSkill{
			Name:        name,
			Description: desc,
			Path:        filepath.ToSlash(rel),
		})
		return nil
	})
	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Path != skills[j].Path {
			return skills[i].Path < skills[j].Path
		}
		return skills[i].Name < skills[j].Name
	})
	return skills
}

func parseSkillFrontmatter(content string) (name, description string) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", ""
	}
	for _, line := range lines[1:] {
		trim := strings.TrimSpace(line)
		if trim == "---" {
			break
		}
		if strings.HasPrefix(trim, "name:") {
			name = strings.TrimSpace(strings.TrimPrefix(trim, "name:"))
			name = strings.Trim(name, `"'`)
		} else if strings.HasPrefix(trim, "description:") {
			description = strings.TrimSpace(strings.TrimPrefix(trim, "description:"))
			description = strings.Trim(description, `"'`)
		}
	}
	return name, description
}

func discoverGoals(repoRoot string) []ProjectGoal {
	goals := make([]ProjectGoal, 0)
	dir := filepath.Join(repoRoot, "docs", "framework-upgrade")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return goals
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.Contains(name, "goal-executable") || !strings.HasSuffix(name, ".md") {
			continue
		}
		src, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr != nil {
			continue
		}
		content := string(src)
		goalID := ""
		if m := goalIDBacktickRe.FindStringSubmatch(content); len(m) == 2 {
			goalID = strings.TrimSpace(m[1])
		} else if m := goalIDPlainRe.FindStringSubmatch(content); len(m) == 2 {
			goalID = strings.TrimSpace(m[1])
		}
		status := ""
		if regexp.MustCompile(`\|\s*A3-01\s*\|\s*DONE`).MatchString(content) {
			status = "DONE"
		}
		goals = append(goals, ProjectGoal{File: name, GoalID: goalID, Status: status})
	}
	sort.Slice(goals, func(i, j int) bool { return goals[i].File < goals[j].File })
	return goals
}

func readGoModulePath(goMod string) string {
	src, err := os.ReadFile(goMod)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(src), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "module "))
		}
	}
	return ""
}

func exprName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}
	return ""
}

func lowerFirst(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] = r[0] + ('a' - 'A')
	}
	return string(r)
}

func firstPathSegment(path string) string {
	path = strings.TrimPrefix(path, "/")
	if idx := strings.Index(path, "/"); idx >= 0 {
		return path[:idx]
	}
	return path
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
