package aikit

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

// 插件名规则：小写字母开头，仅字母/数字/下划线，长度 2~24。
var addonNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,23}$`)

// gen CLI 统一 JSON 信封常量。
const (
	GenSchemaVersion    = "1"
	GenCodeValidation   = "VALIDATION"
	GenCodeConflict     = "CONFLICT"
	GenCodeConfig       = "CONFIG"
	GenCodeDB           = "DB"
	GenCodeSideEffect   = "SIDE_EFFECT"
	autoGenerateMarker  = "@AutoGenerate"
	genDiffContentLimit = 8192
)

// GenError 可预期失败的结构化错误，CLI 据此输出统一 JSON 信封并退出 1。
type GenError struct {
	Code    string
	Message string
	FixHint string
	Files   []GenFileResult
}

func (e *GenError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

// NewGenError 构造带错误码与修复提示的生成错误。
func NewGenError(code, message, fixHint string) *GenError {
	return &GenError{Code: code, Message: message, FixHint: fixHint}
}

// AsGenError 归一化任意 error 为 *GenError。
func AsGenError(err error, fallbackCode, fallbackHint string) *GenError {
	if err == nil {
		return nil
	}
	if ge, ok := err.(*GenError); ok {
		return ge
	}
	return &GenError{Code: fallbackCode, Message: err.Error(), FixHint: fallbackHint}
}

// GenFileResult 生成/计划文件的可审阅条目。
type GenFileResult struct {
	Key       string `json:"key,omitempty"`
	Path      string `json:"path"`
	Action    string `json:"action" dc:"动作：create|skip|cover|conflict"`
	Required  bool   `json:"required"`
	Bytes     int    `json:"bytes"`
	SHA256    string `json:"sha256"`
	Diff      string `json:"diff,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// GenSideEffect 非 dry-run 自动副作用执行结果（菜单 SQL / gen dao / gen service）。
type GenSideEffect struct {
	Name   string `json:"name"`
	Status string `json:"status" dc:"executed|skipped|failed"`
	Detail string `json:"detail,omitempty"`
	File   string `json:"file,omitempty"`
	Error  string `json:"error,omitempty"`
}

// GenEnvelope gen 子命令统一 JSON 信封（成功与失败共用字段集）。
type GenEnvelope struct {
	SchemaVersion string          `json:"schemaVersion"`
	Success       bool            `json:"success"`
	Command       string          `json:"command"`
	DryRun        bool            `json:"dryRun"`
	Code          string          `json:"code,omitempty"`
	Message       string          `json:"message,omitempty"`
	Error         string          `json:"error,omitempty"`
	FixHint       string          `json:"fixHint,omitempty"`
	Files         []GenFileResult `json:"files"`
	SideEffects   []GenSideEffect `json:"sideEffects"`
	NextSteps     []string        `json:"nextSteps"`
}

// ErrorEnvelope 由任意失败构造统一 JSON 错误信封。
func ErrorEnvelope(command string, dryRun bool, err error, fallbackCode, fallbackHint string) *GenEnvelope {
	ge := AsGenError(err, fallbackCode, fallbackHint)
	files := ge.Files
	if files == nil {
		files = []GenFileResult{}
	}
	return &GenEnvelope{
		SchemaVersion: GenSchemaVersion,
		Success:       false,
		Command:       command,
		DryRun:        dryRun,
		Code:          ge.Code,
		Message:       ge.Message,
		Error:         ge.Message,
		FixHint:       ge.FixHint,
		Files:         files,
		SideEffects:   []GenSideEffect{},
		NextSteps:     []string{},
	}
}

// NewGenFileResult 计算文件内容字节数与 sha256，并按需附带截断的新文件内容。
func NewGenFileResult(key, path, action string, required bool, content string, includeDiff bool) GenFileResult {
	sum := sha256.Sum256([]byte(content))
	res := GenFileResult{
		Key:      key,
		Path:     filepath.ToSlash(path),
		Action:   action,
		Required: required,
		Bytes:    len(content),
		SHA256:   fmt.Sprintf("%x", sum),
	}
	if includeDiff {
		if len(content) > genDiffContentLimit {
			res.Diff = content[:genDiffContentLimit] + "\n... [truncated]"
			res.Truncated = true
		} else {
			res.Diff = content
		}
	}
	return res
}

// HasAutoGenerateMarker 判断目标文件是否带 @AutoGenerate 标记（允许 --force 覆盖）。
func HasAutoGenerateMarker(content string) bool {
	return strings.Contains(content, autoGenerateMarker)
}

func autoGenerateContent(path, content string) string {
	if path == ".gitkeep" || strings.HasSuffix(path, "/.gitkeep") {
		if strings.Contains(content, autoGenerateMarker) {
			return content
		}
		return "// @AutoGenerate\n" + content
	}
	if strings.Contains(content, autoGenerateMarker) {
		return content
	}
	return "// @AutoGenerate\n" + content
}

// GenAddonSpec 插件骨架生成参数。
type GenAddonSpec struct {
	Name     string // 模块名（同时作为目录名与 Skeleton.Name）
	Label    string // 模块显示名
	Scope    string // 归属域 platform/tenant/account，空值默认 tenant
	Group    int    // 分组 1业务 2外部集成 3平台扩展 4开发示例
	MenuRoot string // 菜单根节点，默认等于 Name
	Repo     string // 来源仓库
	Brief    string // 简介
	Author   string // 作者
	Version  string // 版本号
	DryRun   bool   // 仅预览，不落盘
	Force    bool   // 仅覆盖带 @AutoGenerate 标记的文件
	Diff     bool   // 输出新文件内容（截断标注）
}

// GenAddonFile 拟生成/已生成文件（与统一文件结果同构）。
type GenAddonFile = GenFileResult

// GenAddonResult 插件骨架生成结果（CLI 与 --json 共用）。
type GenAddonResult struct {
	GenEnvelope
	Name     string `json:"name"     dc:"模块名"`
	Label    string `json:"label"    dc:"模块显示名"`
	Scope    string `json:"scope"    dc:"归属域"`
	Group    int    `json:"group"    dc:"分组"`
	MenuRoot string `json:"menuRoot" dc:"菜单根节点"`
	RepoRoot string `json:"repoRoot" dc:"仓库根目录"`
}

// ValidateAddonName 校验插件名。
func ValidateAddonName(name string) error {
	if !addonNameRe.MatchString(name) {
		return gerror.Newf("模块名格式不正确：%q，必须小写字母开头，仅含字母/数字/下划线，长度 2~24", name)
	}
	return nil
}

// scopeConstExpr 将归属域映射为 consts 常量表达式。
func scopeConstExpr(scope string) string {
	switch scope {
	case consts.ModuleScopePlatform:
		return "consts.ModuleScopePlatform"
	case consts.ModuleScopeAccount:
		return "consts.ModuleScopeAccount"
	default:
		return "consts.ModuleScopeTenant"
	}
}

// GenAddon 生成符合 UPG-M1 规范的极简插件骨架。
//
// 不依赖也不修改 server/resource/generate/default/** 模板；输出目录由 repoRoot 指定，
// 便于测试全部落在 t.TempDir()。默认 fail-closed 拒绝覆写；--force 仅允许覆盖带
// @AutoGenerate 标记或生成器可覆盖的文件，手工维护文件仍拒绝并输出 CONFLICT。
func GenAddon(ctx context.Context, repoRoot string, spec GenAddonSpec) (*GenAddonResult, error) {
	_ = ctx
	base, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, NewGenError(GenCodeConfig, fmt.Sprintf("解析仓库根目录失败：%s", repoRoot), "在包含 server/ 与 web/ 的仓库根目录执行，或检查 --repo-root")
	}

	if err = ValidateAddonName(spec.Name); err != nil {
		return nil, NewGenError(GenCodeValidation, err.Error(), "使用小写字母开头、仅含字母/数字/下划线且长度 2~24 的模块名，例如 blog")
	}
	if strings.TrimSpace(spec.Label) == "" {
		return nil, NewGenError(GenCodeValidation, "模块显示名 label 不能为空", "传入 --label 模块显示名")
	}
	scope, err := addons.NormalizeScope(spec.Scope)
	if err != nil {
		return nil, NewGenError(GenCodeValidation, err.Error(), "--scope 仅支持 tenant/platform/account")
	}
	group := spec.Group
	if group == 0 {
		group = 1
	}
	if group < 1 || group > 4 {
		return nil, NewGenError(GenCodeValidation, fmt.Sprintf("分组不合法：%d，取值范围 1..4", group), "传入 --group 1..4")
	}
	menuRoot := gstr.Trim(spec.MenuRoot)
	if menuRoot == "" {
		menuRoot = spec.Name
	}
	version := gstr.Trim(spec.Version)
	if version == "" {
		version = "v1.0.0"
	}
	author := gstr.Trim(spec.Author)
	if author == "" {
		author = "FireGo"
	}
	brief := gstr.Trim(spec.Brief)
	if brief == "" {
		brief = spec.Label
	}

	rawFiles := buildAddonFiles(spec.Name, spec.Label, menuRoot, spec.Repo, brief, author, version, scope, group)
	planned := make([]GenFileResult, 0, len(rawFiles))
	conflicts := make([]GenFileResult, 0)
	conflictPaths := make([]string, 0)
	moduleDir := filepath.Join(base, "server", "addons", spec.Name)

	for _, file := range rawFiles {
		content := autoGenerateContent(file.Path, file.content)
		action := "create"
		target := filepath.Join(base, file.Path)
		info, statErr := os.Stat(target)
		if statErr == nil && !info.IsDir() {
			if !spec.Force {
				action = "conflict"
			} else {
				existing, readErr := os.ReadFile(target)
				if readErr != nil {
					return nil, NewGenError(GenCodeSideEffect, fmt.Sprintf("读取目标文件失败：%s: %v", file.Path, readErr), "检查文件权限后重试")
				}
				if HasAutoGenerateMarker(string(existing)) || strings.HasSuffix(file.Path, ".gitkeep") {
					action = "cover"
				} else {
					action = "conflict"
				}
			}
		} else if statErr != nil && !os.IsNotExist(statErr) {
			return nil, NewGenError(GenCodeConfig, fmt.Sprintf("检查目标路径失败：%s: %v", file.Path, statErr), "检查目标目录权限后重试")
		}
		res := NewGenFileResult("", file.Path, action, true, content, spec.Diff)
		planned = append(planned, res)
		if action == "conflict" {
			conflicts = append(conflicts, res)
			conflictPaths = append(conflictPaths, file.Path)
		}
		file.GenAddonFile = res
		file.content = content
	}

	// 非 --force 时保持既有 fail-closed：同名模块目录存在即视为冲突。
	if !spec.Force && isDir(moduleDir) {
		path := filepath.ToSlash(filepath.Join("server", "addons", spec.Name))
		dup := false
		for _, p := range conflictPaths {
			if strings.HasPrefix(p, path+"/") {
				dup = true
				break
			}
		}
		if !dup {
			conflicts = append(conflicts, GenFileResult{Path: path, Action: "conflict", Required: true})
			conflictPaths = append(conflictPaths, path)
		}
	}
	if len(conflicts) > 0 {
		ge := NewGenError(GenCodeConflict,
			fmt.Sprintf("目标路径已存在且不可覆写：%s", gstr.Join(conflictPaths, ", ")),
			"使用新的模块名；如确需覆盖自动生成文件，追加 --force（仅带 @AutoGenerate 标记的文件允许覆盖）")
		ge.Files = conflicts
		return nil, ge
	}

	nextSteps := buildAddonNextSteps(spec.Name, scope)
	message := "生成成功"
	if spec.DryRun {
		message = "dry-run 完成（未写入文件）"
	}
	result := &GenAddonResult{
		GenEnvelope: GenEnvelope{
			SchemaVersion: GenSchemaVersion,
			Success:       true,
			Command:       "gen addon",
			DryRun:        spec.DryRun,
			Message:       message,
			Files:         planned,
			SideEffects:   []GenSideEffect{},
			NextSteps:     nextSteps,
		},
		Name:     spec.Name,
		Label:    spec.Label,
		Scope:    scope,
		Group:    group,
		MenuRoot: menuRoot,
		RepoRoot: base,
	}

	if spec.DryRun {
		return result, nil
	}

	type backup struct {
		path    string
		existed bool
		content []byte
	}
	created := make([]string, 0, len(planned))
	backups := make([]backup, 0)
	rollback := func() {
		for _, p := range created {
			_ = os.Remove(p)
		}
		for _, b := range backups {
			if b.existed {
				_ = os.WriteFile(b.path, b.content, 0o644)
			} else {
				_ = os.Remove(b.path)
			}
		}
	}
	for i := range planned {
		item := planned[i]
		target := filepath.Join(base, item.Path)
		if item.Action == "cover" {
			if old, readErr := os.ReadFile(target); readErr == nil {
				backups = append(backups, backup{path: target, existed: true, content: old})
			}
		}
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			rollback()
			return nil, NewGenError(GenCodeSideEffect, fmt.Sprintf("创建目录失败：%s: %v", item.Path, mkErr), "检查目录写权限后重试；本次已写入文件已回滚")
		}
		content := autoGenerateContent(item.Path, rawFiles[i].content)
		if writeErr := os.WriteFile(target, []byte(content), 0o644); writeErr != nil {
			rollback()
			return nil, NewGenError(GenCodeSideEffect, fmt.Sprintf("写入文件失败：%s: %v", item.Path, writeErr), "检查文件写权限后重试；本次已写入文件已回滚")
		}
		created = append(created, target)
	}
	return result, nil
}

func buildAddonNextSteps(name, scope string) []string {
	planePath := "/tenant/" + name + "/"
	if scope == consts.ModuleScopePlatform {
		planePath = "/platform/" + name + "/"
	}
	steps := []string{
		fmt.Sprintf("双面路由：本插件归属 %s 域，生成路由经 genrouter.RegisterPlane 注册到 %s...（legacyCompat=true 时保留 /admin/%s/ 过渡）", scope, planePath, name),
		fmt.Sprintf("cd server && go run main.go gen crud --table <你的表名> --addon %s --scope %s --dry-run --json", name, scope),
		"cd server && go run main.go doctor",
		"bash scripts/test-tenant.sh --fresh",
	}
	if scope == consts.ModuleScopePlatform {
		steps = append([]string{
			fmt.Sprintf("在 server/internal/consts/tenant.go 的 PlatformOnlyModules 登记 {PermissionPrefix: \"/%s/\", MenuNames: []string{\"%s\"}, Reason: ...}", name, name),
		}, steps...)
	}
	return steps
}

type addonFile struct {
	GenAddonFile
	content string
}

// buildAddonFiles 返回骨架文件清单（路径相对于 repoRoot）。
func buildAddonFiles(name, label, menuRoot, repo, brief, author, version, scope string, group int) []addonFile {
	q := strconv.Quote
	scopeExpr := scopeConstExpr(scope)

	mainGo := fmt.Sprintf(`// Package %s 插件入口：注册模块骨架并挂载后台路由。
package %s

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/addons/%s/global"
	_ "hotgo/addons/%s/logic"
	"hotgo/addons/%s/router"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

type module struct {
	skeleton *addons.Skeleton
	ctx      context.Context
	sync.Mutex
}

func init() { newModule() }

func newModule() {
	m := &module{
		skeleton: &addons.Skeleton{
			Label:    %s,
			Name:     %s,
			Scope:    %s,
			MenuRoot: %s,
			Group:    %d,
			Repo:     %s,
			Brief:    %s,
			Author:   %s,
			Version:  %s,
		},
		ctx: gctx.New(),
	}
	addons.RegisterModule(m)
}

// Start 启动模块：挂载统一熔断中间件与后台路由。
func (m *module) Start(option *addons.Option) (err error) {
	global.Init(m.ctx, m.skeleton)
	option.Server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(service.Middleware().Addon)
		router.Admin(m.ctx, group)
	})
	return
}

// Stop 停止模块。
func (m *module) Stop() (err error) { return }

// Ctx 模块上下文。
func (m *module) Ctx() context.Context { return m.ctx }

// GetSkeleton 模块骨架。
func (m *module) GetSkeleton() *addons.Skeleton { return m.skeleton }

// Install 安装模块（默认空实现）。
func (m *module) Install(ctx context.Context) (err error) { return }

// Upgrade 升级模块（默认空实现）。
func (m *module) Upgrade(ctx context.Context) (err error) { return }

// UnInstall 卸载模块（默认空实现）。
func (m *module) UnInstall(ctx context.Context) (err error) { return }
`, name, name, name, name, name,
		q(label), q(name), scopeExpr, q(menuRoot), group, q(repo), q(brief), q(author), q(version))

	globalFile := `// Package global 插件级全局变量。
package global

import "hotgo/internal/library/addons"

var (
	skeleton *addons.Skeleton // 插件骨架
)
`

	globalInit := `// Package global 插件全局初始化。
package global

import (
	"context"

	"hotgo/internal/library/addons"
)

// Init 注入模块骨架。
func Init(ctx context.Context, sk *addons.Skeleton) {
	skeleton = sk
}

// GetSkeleton 获取模块骨架。
func GetSkeleton() *addons.Skeleton {
	if skeleton == nil {
		panic("addon skeleton not initialized.")
	}
	return skeleton
}
`

	routerAdmin := fmt.Sprintf(`// Package router 插件路由注册：按 Skeleton.Scope 双面分流。
package router

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/%s/global"
	"hotgo/addons/%s/router/genrouter"
)

// Admin 注册插件路由：
//   - 生成路由经 RegisterPlane 按归属域进入 /platform/<name> 或 /tenant/<name>；
//   - legacyCompat=true 时保留旧 /admin/<name> 过渡注册。
func Admin(ctx context.Context, group *ghttp.RouterGroup) {
	skeleton := global.GetSkeleton()
	genrouter.RegisterPlane(ctx, group, skeleton.Scope)

	if !g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool() {
		return
	}
	genrouter.Register(ctx, group)
}
`, name, name)

	genrouterInit := fmt.Sprintf(`// Package genrouter 代码生成路由的插件版注册器（双面分流，DP2-03）。
package genrouter

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/addons/%s/global"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/service"
)

var (
	NoLoginRouter       []interface{} // 无需登录
	LoginRequiredRouter []interface{} // 需要登录（gen crud --addon 生成的模块在 init() 中追加）
)

// RegisterPlane 按插件归属域注册生成路由：
// platform 域挂 /platform/<name>（PlatformAuth），tenant/account 域挂 /tenant/<name>（TenantAuth）。
func RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string) {
	prefix := addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)
	auth := service.Middleware().TenantAuth
	if scope == consts.ModuleScopePlatform {
		auth = service.Middleware().PlatformAuth
	}
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(auth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}

// Register 注册旧 /admin/<name> 生成路由（legacyCompat=true 过渡期兼容入口）。
func Register(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppAdmin, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		if len(NoLoginRouter) > 0 {
			group.Bind(NoLoginRouter...)
		}
		group.Middleware(service.Middleware().AdminAuth)
		if len(LoginRequiredRouter) > 0 {
			group.Bind(LoginRequiredRouter...)
		}
	})
}
`, name)

	logicFile := `// Package logic 汇总插件业务实现，由匿名导入触发 init() 注册。
package logic
`

	serviceDoc := `// Package service 插件内接口声明与注册。
//
// 新增业务后在本目录声明 ISysXxx 接口，由 logic 层注册；
// 插件 service 与主模块 service 相互独立，协作一律经主模块 service。
package service
`

	moduleFile := fmt.Sprintf(`package modules

import _ "hotgo/addons/%s"
`, name)

	files := []addonFile{
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "main.go")), Action: "create"}, mainGo},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "global", "global.go")), Action: "create"}, globalFile},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "global", "init.go")), Action: "create"}, globalInit},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "router", "admin.go")), Action: "create"}, routerAdmin},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "router", "genrouter", "init.go")), Action: "create"}, genrouterInit},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "logic", "logic.go")), Action: "create"}, logicFile},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", name, "service", "doc.go")), Action: "create"}, serviceDoc},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("server", "addons", "modules", name+".go")), Action: "create"}, moduleFile},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("web", "src", "api", "addons", name, ".gitkeep")), Action: "create"}, ""},
		{GenAddonFile{Path: filepath.ToSlash(filepath.Join("web", "src", "views", "addons", name, ".gitkeep")), Action: "create"}, ""},
	}
	for i := range files {
		files[i].Required = true
		files[i].content = autoGenerateContent(files[i].Path, files[i].content)
	}
	return files
}
