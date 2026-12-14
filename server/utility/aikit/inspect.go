// Package aikit 提供 FireGo 的 AI-Native 工程底座能力：
// 框架实时自省（inspect）与 AST 架构体检（doctor）。
//
// 本包只做只读聚合与静态分析，不写数据库、不写业务源码；
// 代码生成写盘由 CLI（internal/cmd）调用既有 hggen 引擎完成。
//
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package aikit

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/tenantconf"
)

// doctor 规则 ID（单一事实来源，inspect 的 hardRules 与 doctor 的规则共用）。
const (
	ArchRuleInternalImportAddons = "ARCH-01"
	ArchRuleAddonIsolation       = "ARCH-02"
	ArchRuleThinController       = "ARCH-03"
	ArchRuleModuleEnabledGuard   = "ARCH-04"
	ArchRuleAddonScopeDeclared   = "ARCH-05"
	ArchRuleFrontendConvention   = "ARCH-06"
	ArchRuleMigrationPair        = "ARCH-07"
	ArchRuleDualPlaneBoundary    = "ARCH-08"
)

// MigrationGlobSuffix 双端迁移脚本后缀。
const (
	migrationPgSuffix    = "_pgsql.sql"
	migrationMysqlSuffix = "_mysql.sql"
	// MigrationDir 迁移脚本目录，相对 server 根。
	MigrationDir = "storage/data/migrate"
)

// ModuleInfo 编译期注册模块的实时快照。
type ModuleInfo struct {
	Name     string `json:"name"     dc:"模块名"`
	Label    string `json:"label"    dc:"模块标识"`
	Scope    string `json:"scope"    dc:"归属域：platform/tenant/account"`
	MenuRoot string `json:"menuRoot" dc:"后台菜单根节点"`
	Group    int    `json:"group"    dc:"分组：1业务 2外部集成 3平台扩展 4开发示例"`
	Version  string `json:"version"  dc:"版本号"`
	Repo     string `json:"repo"     dc:"来源仓库"`
	Brief    string `json:"brief"    dc:"简介"`
}

// PlatformOnlyModuleInfo 平台专属模块登记项。
type PlatformOnlyModuleInfo struct {
	PermissionPrefix string   `json:"permissionPrefix" dc:"权限前缀"`
	MenuNames        []string `json:"menuNames"       dc:"页面级菜单名"`
	Reason           string   `json:"reason"          dc:"不得授予租户的原因"`
}

// SharedTableInfo 共享表白名单项。
type SharedTableInfo struct {
	Table  string `json:"table"  dc:"表名"`
	Reason string `json:"reason" dc:"共享理由"`
}

// DictInfo 可用字典项（枚举字典与方法字典）。
type DictInfo struct {
	Key   string `json:"key"   dc:"字典key"`
	Label string `json:"label" dc:"字典名称"`
	Kind  string `json:"kind"  dc:"类型：enum/func"`
}

// MigrationSummary 迁移脚本实时摘要。
type MigrationSummary struct {
	LatestNumber int      `json:"latestNumber" dc:"当前最大编号（数值序）"`
	LatestFile   string   `json:"latestFile"   dc:"当前最大编号的 pgsql 脚本"`
	NextPrefix   string   `json:"nextPrefix"   dc:"下一可用编号前缀，如 p19_"`
	Total        int      `json:"total"        dc:"脚本总数（双端合计，排除 .disabled）"`
	Files        []string `json:"files"        dc:"脚本文件名（升序）"`
}

// CLIArgSpec CLI 参数说明。
type CLIArgSpec struct {
	Name        string `json:"name"        dc:"参数名"`
	Description string `json:"description" dc:"说明"`
	Required    bool   `json:"required"    dc:"是否必填"`
}

// CLICommandSpec CLI 命令的结构化定义（供前端命令构建器与 AI 读取）。
type CLICommandSpec struct {
	Name           string       `json:"name"           dc:"命令名，如 gen addon"`
	Summary        string       `json:"summary"        dc:"一句话说明"`
	Usage          string       `json:"usage"          dc:"完整用法"`
	Example        string       `json:"example"        dc:"可复制示例"`
	Args           []CLIArgSpec `json:"args"           dc:"参数清单"`
	WritesFiles    bool         `json:"writesFiles"    dc:"是否写源码文件"`
	SupportsDryRun bool         `json:"supportsDryRun" dc:"是否支持 --dry-run"`
	SupportsJSON   bool         `json:"supportsJson"   dc:"是否支持 --json"`
}

// HardRuleSpec 架构硬约束与对应 doctor 规则。
type HardRuleSpec struct {
	ID           string `json:"id"           dc:"硬约束编号，如 HARD-01"`
	Title        string `json:"title"        dc:"约束标题"`
	Rule         string `json:"rule"         dc:"约束内容"`
	DoctorRuleID string `json:"doctorRuleId" dc:"对应 doctor 规则ID"`
}

// PlaneSpec 单面路由拓扑说明（architecture.planes 元素）。
type PlaneSpec struct {
	Plane   string `json:"plane"   dc:"面标识：platform/tenant/legacy"`
	Prefix  string `json:"prefix"  dc:"API 前缀"`
	Entry   string `json:"entry"   dc:"前端入口参数"`
	Auth    string `json:"auth"    dc:"入口鉴权中间件"`
	Router  string `json:"router"  dc:"路由注册表"`
	Purpose string `json:"purpose" dc:"用途"`
	Note    string `json:"note"    dc:"边界说明（Handoff、legacyCompat 等）"`
}

// ArchitectureSummary 架构心智模型摘要：C 架构、双面拓扑与三域默认值，
// 让新 AI 一条命令建立准确认知，避免按单用户 RBAC 或错面开发。
type ArchitectureSummary struct {
	AccountModel          string            `json:"accountModel"          dc:"账号与成员模型"`
	TenantHierarchy       []string          `json:"tenantHierarchy"       dc:"租户层级"`
	Planes                []PlaneSpec       `json:"planes"                dc:"双面路由拓扑"`
	CoreTables            map[string]string `json:"coreTables"            dc:"C 架构核心表说明"`
	TenantOverridableKeys []string          `json:"tenantOverridableKeys" dc:"允许租户覆盖的系统配置键（来自 tenantconf.OverridableKeys，升序）"`
	DefaultBusinessScope  string            `json:"defaultBusinessScope"  dc:"新业务模块默认归属域"`
	HandoffModes          []string          `json:"handoffModes"          dc:"平台进租户跳转模式"`
}

// InspectReport 框架实时自省报告（CLI 与 HTTP 共用同一份数据）。
type InspectReport struct {
	SchemaVersion       string                   `json:"schemaVersion"       dc:"报告 schema 版本"`
	AppVersion          string                   `json:"appVersion"          dc:"FireGo 版本"`
	GoVersion           string                   `json:"goVersion"           dc:"Go 运行时版本"`
	ServerRoot          string                   `json:"serverRoot"          dc:"server 根目录"`
	Modules             []ModuleInfo             `json:"modules"             dc:"已注册模块"`
	PlatformOnlyModules []PlatformOnlyModuleInfo `json:"platformOnlyModules" dc:"平台专属模块清单"`
	SharedTables        []SharedTableInfo        `json:"sharedTables"        dc:"共享表白名单"`
	Dicts               []DictInfo               `json:"dicts"               dc:"可用字典"`
	Migrations          MigrationSummary         `json:"migrations"          dc:"迁移脚本摘要"`
	CLICommands         []CLICommandSpec         `json:"cliCommands"         dc:"CLI 能力清单"`
	HardRules           []HardRuleSpec           `json:"hardRules"           dc:"架构硬约束"`
	Architecture        *ArchitectureSummary     `json:"architecture"        dc:"架构心智模型（C 架构/双面拓扑/默认业务域）"`
	// ProjectMap 项目地图默认不输出（保持 --json 精简）；仅 inspect --map 时按需附加。
	ProjectMap *ProjectMap `json:"projectMap,omitempty" dc:"项目地图（--map 时输出：主模块/路由/表/文档）"`
}

// InspectOption 控制 Inspect 的按需扩展输出。
type InspectOption func(*inspectOptions)

type inspectOptions struct {
	withProjectMap bool
}

// WithProjectMap 请求输出全量项目地图（重型字段，仅 inspect --map 使用）。
func WithProjectMap() InspectOption {
	return func(o *inspectOptions) { o.withProjectMap = true }
}

// Inspect 实时聚合框架元数据。
//
// serverRoot 为 server 根目录（含 storage/data/migrate），由调用方传入，
// 便于单测使用 t.TempDir() 与 HTTP 接口按运行根解析。
func Inspect(ctx context.Context, serverRoot string, opts ...InspectOption) (*InspectReport, error) {
	root, err := ResolveServerRoot(serverRoot)
	if err != nil {
		return nil, err
	}

	options := &inspectOptions{}
	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}

	migrations, err := ScanMigrations(root)
	if err != nil {
		return nil, err
	}

	report := &InspectReport{
		SchemaVersion:       DoctorSchemaVersion,
		AppVersion:          consts.VersionApp,
		GoVersion:           runtime.Version(),
		ServerRoot:          root,
		Modules:             collectModules(),
		PlatformOnlyModules: collectPlatformOnlyModules(),
		SharedTables:        collectSharedTables(),
		Dicts:               collectDicts(),
		Migrations:          migrations,
		CLICommands:         CLICommands(),
		HardRules:           HardRules(),
		Architecture:        collectArchitecture(),
	}
	if options.withProjectMap {
		report.ProjectMap = BuildProjectMap(filepath.Dir(root), root)
	}
	_ = ctx
	return report, nil
}

// collectArchitecture 聚合架构心智模型。
//
// 全部取自运行期真实注册（consts / dao / tenantconf），不维护第二份清单；
// 不读配置文件与数据库，保证全新检出（无 config.yaml、无数据库）也能输出。
// 中间件名与路由注册表名是 Go 标识符，无字符串常量可引用，按 genrouter 与
// router/dual_plane.go 的真实绑定如实书写。
func collectArchitecture() *ArchitectureSummary {
	keys := tenantconf.OverridableKeys()
	sort.Strings(keys)

	handoffModes := []string{consts.HandoffModeSuper, consts.HandoffModeReadonly}

	return &ArchitectureSummary{
		AccountModel:          "account",
		TenantHierarchy:       []string{consts.DeptTypeTenant, consts.DeptTypeMerchant, consts.DeptTypeUser},
		Planes:                planeSpecs(handoffModes),
		CoreTables:            coreTables(),
		TenantOverridableKeys: keys,
		DefaultBusinessScope:  consts.ModuleScopeTenant,
		HandoffModes:          handoffModes,
	}
}

// planeSpecs 双面路由拓扑与旧 /admin 兼容入口说明。
func planeSpecs(handoffModes []string) []PlaneSpec {
	return []PlaneSpec{
		{
			Plane:   consts.AppPlatform,
			Prefix:  "/" + consts.AppPlatform,
			Entry:   "?plane=" + consts.AppPlatform,
			Auth:    "PlatformAuth",
			Router:  "PlatformLoginRequiredRouter",
			Purpose: "控制面：仅租户/套餐/模块/菜单/运维/开发工具等平台治理",
		},
		{
			Plane:   consts.AppTenant,
			Prefix:  "/" + consts.AppTenant,
			Entry:   "?plane=" + consts.AppTenant,
			Auth:    "TenantAuth",
			Router:  "LoginRequiredRouter",
			Purpose: "业务面：全部租户业务研发与 AI 调试的默认入口",
			Note: fmt.Sprintf("平台→租户：租户列表签发 %.0fs 一次性 Handoff 票据（%s 双模式，独立标签页 sessionStorage 隔离）",
				consts.TenantHandoffTTL.Seconds(), strings.Join(handoffModes, "/")),
		},
		{
			Plane:   "legacy",
			Prefix:  "/" + consts.AppAdmin,
			Entry:   "未带 ?plane 参数时回落",
			Auth:    "AdminAuth",
			Router:  "Admin 入口路由 + genrouter.Register",
			Purpose: "过渡兼容入口",
			Note:    "仅 router.admin.legacyCompat=true 时保留；禁止作为新业务开发/验证入口",
		},
	}
}

// coreTables C 架构三张核心表（账号 ↔ 成员关系 ↔ 租户）。
func coreTables() map[string]string {
	return map[string]string{
		dao.AdminAccount.Table(): "全局自然人账号：登录名全局唯一，手机号非空时全局唯一；不含租户归属",
		dao.AdminMember.Table():  "租户内成员关系：account_id 关联全局账号，含 tenant_id/dept_id/role_id；一个账号可加入多个租户",
		dao.SysTenant.Table():    "租户实体",
	}
}

// ResolveServerRoot 从给定路径向上查找 server 根（包含 storage/data/migrate 的目录）。
func ResolveServerRoot(start string) (string, error) {
	if start == "" {
		start = gfile.Pwd()
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", gerror.Wrapf(err, "解析 server 根目录失败：%s", start)
	}
	dir := abs
	for {
		if gfile.Exists(filepath.Join(dir, MigrationDir)) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", gerror.Newf("未找到 server 根目录（缺少 %s）：%s", MigrationDir, start)
		}
		dir = parent
	}
}

// ScanMigrations 扫描双端迁移脚本并按数值序计算最大编号与下一前缀。
//
// 关键点：必须按数值排序，避免 p9 排在 p17 之后；.disabled 脚本一律排除。
func ScanMigrations(serverRoot string) (MigrationSummary, error) {
	summary := MigrationSummary{Files: []string{}}
	dir := filepath.Join(serverRoot, MigrationDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return summary, gerror.Wrapf(err, "读取迁移目录失败：%s", dir)
	}

	latest := -1
	latestPgNumber := -1
	latestPgFile := ""
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".disabled") {
			continue
		}
		number, dialect, ok := parseMigrationName(name)
		if !ok {
			continue
		}
		summary.Files = append(summary.Files, name)
		if number > latest {
			latest = number
		}
		// nextPrefix 以 pgsql 脚本为准（PostgreSQL 为验收库），同编号取字典序最小者保证确定性。
		if dialect == "pgsql" && (number > latestPgNumber || (number == latestPgNumber && name < latestPgFile)) {
			latestPgNumber = number
			latestPgFile = name
		}
	}

	sort.Slice(summary.Files, func(i, j int) bool {
		ni, nj := migrationNumber(summary.Files[i]), migrationNumber(summary.Files[j])
		if ni != nj {
			return ni < nj
		}
		return summary.Files[i] < summary.Files[j]
	})

	summary.Total = len(summary.Files)
	if latest < 0 {
		summary.NextPrefix = "p1_"
		return summary, nil
	}
	summary.LatestNumber = latest
	summary.LatestFile = latestPgFile
	summary.NextPrefix = fmt.Sprintf("p%d_", latest+1)
	return summary, nil
}

var migrationFileRe = regexp.MustCompile(`^p(\d+)_.*_(pgsql|mysql)\.sql$`)

// parseMigrationName 解析迁移文件名中的编号与方言。
func parseMigrationName(name string) (number int, dialect string, ok bool) {
	m := migrationFileRe.FindStringSubmatch(name)
	if len(m) != 3 {
		return 0, "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, "", false
	}
	return n, m[2], true
}

// migrationNumber 返回文件名中的编号，无法解析时返回 -1。
func migrationNumber(name string) int {
	n, _, ok := parseMigrationName(name)
	if !ok {
		return -1
	}
	return n
}

func collectModules() []ModuleInfo {
	skeletons := addons.GetSkeletons()
	out := make([]ModuleInfo, 0, len(skeletons))
	for _, sk := range skeletons {
		out = append(out, ModuleInfo{
			Name:     sk.Name,
			Label:    sk.Label,
			Scope:    sk.Scope,
			MenuRoot: sk.MenuRoot,
			Group:    sk.Group,
			Version:  sk.Version,
			Repo:     sk.Repo,
			Brief:    sk.Brief,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func collectPlatformOnlyModules() []PlatformOnlyModuleInfo {
	out := make([]PlatformOnlyModuleInfo, 0, len(consts.PlatformOnlyModules))
	for _, m := range consts.PlatformOnlyModules {
		names := make([]string, len(m.MenuNames))
		copy(names, m.MenuNames)
		out = append(out, PlatformOnlyModuleInfo{
			PermissionPrefix: m.PermissionPrefix,
			MenuNames:        names,
			Reason:           m.Reason,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].PermissionPrefix < out[j].PermissionPrefix
	})
	return out
}

func collectSharedTables() []SharedTableInfo {
	tables := hgorm.SharedTables()
	out := make([]SharedTableInfo, 0, len(tables))
	for table, reason := range tables {
		out = append(out, SharedTableInfo{Table: table, Reason: reason})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Table < out[j].Table })
	return out
}

func collectDicts() []DictInfo {
	enums := dict.GetAllEnums()
	funcs := dict.GetAllFunc()
	out := make([]DictInfo, 0, len(enums)+len(funcs))
	for key, item := range enums {
		out = append(out, DictInfo{Key: key, Label: item.Label, Kind: "enum"})
	}
	for key, item := range funcs {
		out = append(out, DictInfo{Key: key, Label: item.Label, Kind: "func"})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Key != out[j].Key {
			return out[i].Key < out[j].Key
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

// HardRules 架构硬约束清单，与 doctor 规则 ID 同源。
func HardRules() []HardRuleSpec {
	return []HardRuleSpec{
		{ID: "HARD-01", Title: "内核单向依赖", Rule: "server/internal/** 禁止 import hotgo/addons/**", DoctorRuleID: ArchRuleInternalImportAddons},
		{ID: "HARD-02", Title: "插件完全隔离", Rule: "插件禁止 import 其他插件的包，跨插件协作只能经主模块 service", DoctorRuleID: ArchRuleAddonIsolation},
		{ID: "HARD-03", Title: "薄控制器分层", Rule: "controller 只做参数透传，禁止直接 import hotgo/internal/dao", DoctorRuleID: ArchRuleThinController},
		{ID: "HARD-04", Title: "模块运行期熔断", Rule: "插件 crons/queues 的 Execute/Handle 首行必须判断 IsModuleEnabled", DoctorRuleID: ArchRuleModuleEnabledGuard},
		{ID: "HARD-05", Title: "归属域显式声明", Rule: "插件 main.go 注册 Skeleton 必须显式声明合法 Scope", DoctorRuleID: ArchRuleAddonScopeDeclared},
		{ID: "HARD-06", Title: "前端 HTTP/UI 规范", Rule: "views/api 禁止裸 axios，禁止引入 Naive UI 之外的 UI 库", DoctorRuleID: ArchRuleFrontendConvention},
		{ID: "HARD-07", Title: "双端迁移成对", Rule: "storage/data/migrate 下 p<N> 的 pgsql 与 mysql 脚本必须成对存在", DoctorRuleID: ArchRuleMigrationPair},
		{ID: "HARD-08", Title: "双面边界隔离", Rule: "平台治理仅走 /platform，租户与账号业务仅走 /tenant，禁止跨面注册控制器与插件路由", DoctorRuleID: ArchRuleDualPlaneBoundary},
		{ID: "HARD-09", Title: "文档路径真实性", Rule: "AGENTS.md 存在且 ≤290 行，AGENTS.md 与 .agents/skills/**/SKILL.md 的现行仓库路径引用必须存在（占位/通配路径除外）", DoctorRuleID: ArchRuleDocsTruth},
	}
}

// CLICommands 单一注册表：CLI 能力清单（inspect/gen/doctor）。
func CLICommands() []CLICommandSpec {
	return []CLICommandSpec{
		{
			Name:         "inspect",
			Summary:      "实时输出框架元数据（架构拓扑/模块/平台专属/共享表/字典/迁移号/CLI/硬约束）",
			Usage:        "go run main.go inspect [--json] [--map]",
			Example:      "cd server && go run main.go inspect --json",
			SupportsJSON: true,
			Args: []CLIArgSpec{
				{Name: "--json", Description: "输出纯净 JSON 到 stdout"},
				{Name: "--map", Description: "按需输出全量 projectMap（主模块/路由/表/文档技能与 Goal）"},
			},
		},
		{
			Name:         "doctor",
			Summary:      "执行 9 条架构规则静态体检，有 ERROR 时退出码非 0",
			Usage:        "go run main.go doctor [--json]",
			Example:      "cd server && go run main.go doctor --json",
			SupportsJSON: true,
			Args: []CLIArgSpec{
				{Name: "--json", Description: "输出纯净 JSON 到 stdout"},
			},
		},
		{
			Name:         "verify",
			Summary:      "统一验证入口：fast/full 门禁（含前端 typecheck/单测）与机器可读报告（scripts/verify.sh 薄封装）",
			Usage:        "bash scripts/verify.sh [--fast|--full] [--json]",
			Example:      "bash scripts/verify.sh --fast --json",
			SupportsJSON: true,
			Args: []CLIArgSpec{
				{Name: "--fast", Description: "快速门禁：arch-doctor/go-build/go-vet/web-build/frontend-typecheck/frontend-unit-test（默认）"},
				{Name: "--full", Description: "完整门禁：fast + tenant-regression + git-diff-check"},
				{Name: "--json", Description: "stdout 仅输出合法 JSON，并写入 server/.temp/verify-report.json"},
			},
		},
		{
			Name:           "gen addon",
			Summary:        "生成符合 UPG-M1 规范的插件模块骨架（统一 JSON 信封与可审阅 dry-run）",
			Usage:          "go run main.go gen addon --name <name> --label <label> [--scope tenant|platform|account] [--group 1..4] [--menu-root <root>] [--repo <url>] [--brief <text>] [--author <name>] [--version <v>] [--force] [--diff] [--dry-run] [--json]",
			Example:        "cd server && go run main.go gen addon --name blog --label 博客 --scope tenant --dry-run --json",
			WritesFiles:    true,
			SupportsDryRun: true,
			SupportsJSON:   true,
			Args: []CLIArgSpec{
				{Name: "--name", Description: "模块名，^[a-z][a-z0-9_]{1,23}$", Required: true},
				{Name: "--label", Description: "模块显示名", Required: true},
				{Name: "--scope", Description: "归属域 tenant/platform/account，默认 tenant"},
				{Name: "--group", Description: "分组 1..4，默认 1"},
				{Name: "--menu-root", Description: "菜单根节点，默认等于 name"},
				{Name: "--repo", Description: "来源仓库地址"},
				{Name: "--brief", Description: "模块简介"},
				{Name: "--author", Description: "模块作者"},
				{Name: "--version", Description: "模块版本号，默认 v1.0.0"},
				{Name: "--force", Description: "仅覆盖带 @AutoGenerate 标记的文件"},
				{Name: "--diff", Description: "输出新文件内容（超限截断标注）"},
				{Name: "--dry-run", Description: "只输出拟创建文件清单与 action/bytes/sha256，不写盘"},
				{Name: "--json", Description: "输出统一结构化 JSON 信封"},
			},
		},
		{
			Name:           "gen crud",
			Summary:        "基于数据库表生成三域 CRUD 骨架（统一 JSON 信封、可审阅 dry-run 与副作用报告）",
			Usage:          "go run main.go gen crud --table <table> [--scope tenant|platform|account] [--type curd|tree] [--addon <name>] [--var-name <Var>] [--title <title>] [--db default] [--tree-title <column>] [--menu-pid <id>] [--menu-icon <icon>] [--menu-sort <n>] [--no-menu] [--force] [--diff] [--dry-run] [--json]",
			Example:        "cd server && go run main.go gen crud --table hg_sys_gen_curd_demo --scope tenant --dry-run --json",
			WritesFiles:    true,
			SupportsDryRun: true,
			SupportsJSON:   true,
			Args: []CLIArgSpec{
				{Name: "--table", Description: "数据库表名", Required: true},
				{Name: "--scope", Description: "归属域 tenant/platform/account（留空按表结构推断）"},
				{Name: "--type", Description: "生成类型 curd/tree，默认 curd"},
				{Name: "--addon", Description: "插件名，指定后使用插件模板"},
				{Name: "--var-name", Description: "实体命名，默认由表名推导"},
				{Name: "--title", Description: "菜单标题，默认取实体名（表注释需显式传 --title）"},
				{Name: "--db", Description: "数据库分组，默认 default"},
				{Name: "--tree-title", Description: "树表标题字段（缺省自动推断 title/name 列）"},
				{Name: "--menu-pid", Description: "菜单父级 ID，默认 0（顶层）"},
				{Name: "--menu-icon", Description: "菜单图标，默认 MenuOutlined"},
				{Name: "--menu-sort", Description: "菜单排序，默认 0"},
				{Name: "--no-menu", Description: "不生成菜单权限与菜单 SQL"},
				{Name: "--force", Description: "仅允许覆盖带 @AutoGenerate 标记的文件"},
				{Name: "--diff", Description: "输出新文件内容（超限截断标注）"},
				{Name: "--dry-run", Description: "只输出拟生成文件清单与 action/scopeResolved/sha256，不落盘"},
				{Name: "--json", Description: "输出统一结构化 JSON 信封"},
			},
		},
		{
			Name:           "gen dao",
			Summary:        "生成 entity/do/dao/internal/dao",
			Usage:          "go run main.go gen dao [--dry-run] [--json]",
			Example:        "cd server && go run main.go gen dao --dry-run --json",
			WritesFiles:    true,
			SupportsDryRun: true,
			SupportsJSON:   true,
			Args: []CLIArgSpec{
				{Name: "--dry-run", Description: "只输出将写/跳过的文件清单，不落盘"},
				{Name: "--json", Description: "输出统一结构化 JSON 信封"},
			},
		},
		{
			Name:           "gen service",
			Summary:        "扫描 logic 生成 service 接口",
			Usage:          "go run main.go gen service [--addon <name>] [--dry-run] [--json]",
			Example:        "cd server && go run main.go gen service --dry-run --json",
			WritesFiles:    true,
			SupportsDryRun: true,
			SupportsJSON:   true,
			Args: []CLIArgSpec{
				{Name: "--addon", Description: "插件名，指定后生成到插件的 logic/service"},
				{Name: "--dry-run", Description: "只输出将写/跳过的文件清单，不落盘"},
				{Name: "--json", Description: "输出统一结构化 JSON 信封"},
			},
		},
	}
}
