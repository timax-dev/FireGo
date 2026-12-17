// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts

import (
	"strings"
	"time"

	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("tenantStatus", "租户状态选项", TenantStatusOptions)
}

// 租户状态
const (
	TenantStatusEnabled  int = 1 // 启用
	TenantStatusDisabled int = 2 // 停用
)

// TenantStatusSlice 租户状态可选值
var TenantStatusSlice = []int{TenantStatusEnabled, TenantStatusDisabled}

// TenantStatusOptions 租户状态选项
var TenantStatusOptions = []*model.Option{
	dict.GenSuccessOption(TenantStatusEnabled, "启用"),
	dict.GenErrorOption(TenantStatusDisabled, "停用"),
}

// PlatformTenantId 平台租户ID（平台用户/平台数据固定为0）
// 租户ID字段名复用 consts.TenantId（见 debris.go）
const PlatformTenantId int64 = 0

const (
	HandoffModeSuper    = "super"
	HandoffModeReadonly = "readonly"

	CacheTenantHandoffPrefix = "tenant:handoff:"
	TenantHandoffTTL         = 30 * time.Second
)

// PlatformOnlyModule 平台专属模块登记项（单一事实来源）。
//
// 背景：平台专属判定此前散落在四处——前缀清单（本文件）、package.go 的
// IsPlatformOnlyPermission(r.Name) 调用、tenant.go resolveOpenMenuIds 里硬编码的
// "system_tenant"、以及各 logic 层手写的 RequirePlatformIdentity。
// 其中页面级菜单判定因 name 不带 "/" 前缀，IsPlatformOnlyPermission 永远返回 false，
// 属死代码。收敛为登记表后，开通裁剪、套餐授权校验与代码生成器共用同一份清单。
type PlatformOnlyModule struct {
	PermissionPrefix string   // 按钮/权限路径前缀，如 "/tenant/"
	MenuNames        []string // 页面级菜单 name（permissions 为空），如 "system_tenant"
	Reason           string   // 为何不得授予租户角色
}

// PlatformOnlyModules 平台专属模块登记表。
//
// 新增平台级模块时必须在此登记，否则：
//   - 开通租户时该模块的目录节点会被复制给租户角色（目录权限为空，前缀匹配不到）；
//   - 套餐授权可把该模块纳入租户套餐。
//
// 代码生成器在 platform/account 域构建时会查本表，缺失即拒绝生成（fail-closed）。
var PlatformOnlyModules = []PlatformOnlyModule{
	{PermissionPrefix: "/tenant/", MenuNames: []string{"system_tenant"}, Reason: "租户主数据平台级，租户获得即可读写全部租户"},
	{PermissionPrefix: "/menu/", MenuNames: []string{"permission_menu", "Permission"}, Reason: "菜单树平台统一维护，租户角色仅授权引用"},
	{PermissionPrefix: "/cron/", Reason: "定时任务定义平台级调度元数据"},
	{PermissionPrefix: "/cronGroup/", Reason: "定时任务分组平台级调度元数据"},
	{PermissionPrefix: "/blacklist/", Reason: "IP/访问黑名单平台级安全配置"},
	{PermissionPrefix: "/genCodes/", MenuNames: []string{"Develops", "doc", "develop_code", "develop_code_deploy"}, Reason: "代码生成配置平台开发工具数据"},
	{PermissionPrefix: "/addons/", MenuNames: []string{"system_module", "develop_addons"}, Reason: "模块运行状态平台级"},
	{PermissionPrefix: "/serveLicense/", Reason: "服务许可证平台级"},
	{PermissionPrefix: "/package/", MenuNames: []string{"/package"}, Reason: "套餐档案平台级主数据"},
	{PermissionPrefix: "/aiCode/", MenuNames: []string{"develop_ai_code"}, Reason: "AI 代码工作台暴露框架元数据与架构体检，仅限平台开发使用"},
	{PermissionPrefix: "/monitor/", MenuNames: []string{"Monitors", "monitor_online", "monitor_serve_monitor", "monitor_netconn", "system_cron", "system_blacklist", "apidocs"}, Reason: "服务运行状态与 API 元数据仅限平台运维"},
	{PermissionPrefix: "/serveLog/", MenuNames: []string{"monitor_serve_log"}, Reason: "平台运行日志包含跨租户请求与堆栈"},
	{PermissionPrefix: "/smsLog/", MenuNames: []string{"sms_log"}, Reason: "平台短信记录含验证码与其他租户手机号"},
	{MenuNames: []string{"generateDemo"}, Reason: "代码生成演示属于租户样例数据，不得成为平台超管死菜单"},
	// DP3-03：hg_sys_provinces 为全局共享表（无 tenant_id），仅平台可改删；
	// 三个写操作按精确路径登记（前缀匹配只命中自身），只读选择器 /provinces/tree|select|cityLabel 等保持开放。
	{MenuNames: []string{"apply_provinces", "provincesEdit", "provincesDelete"}, Reason: "省市区共享表写权限平台级，租户仅可使用只读选择器"},
	{PermissionPrefix: "/provinces/edit", Reason: "省市区写：新增/编辑仅平台"},
	{PermissionPrefix: "/provinces/delete", Reason: "省市区写：删除仅平台"},
	{PermissionPrefix: "/provinces/status", Reason: "省市区写：状态切换仅平台"},
}

// PlatformOnlyPermissionPrefixes 平台专属权限前缀（租户角色不得获得）。
//
// 由 PlatformOnlyModules 派生，保持对外契约不变。请勿直接修改本变量，
// 新增登记项请改 PlatformOnlyModules。
//
// 这些模块操作的是平台统一维护的共享数据（多数表不含 tenant_id，读写不受租户过滤约束），
// 一旦授予租户角色，租户即可改动影响所有租户的配置（定时任务、黑名单、菜单、代码生成、
// 插件安装、服务许可证、套餐档案）。
//
// 同时用于两处：
//   - 开通租户时的菜单授权裁剪（resolveOpenMenuIds），从源头不授予；
//   - 逻辑层守卫 hgorm.RequirePlatformIdentity，防止菜单/casbin 被误配置后越权。
//
// 注意：/role、/dept、/member 等属于租户可自管的业务模块，不在此列。
var PlatformOnlyPermissionPrefixes = buildPlatformOnlyPrefixes()

// buildPlatformOnlyPrefixes 从登记表派生前缀清单，保证同源。
func buildPlatformOnlyPrefixes() []string {
	out := make([]string, 0, len(PlatformOnlyModules))
	for _, m := range PlatformOnlyModules {
		if m.PermissionPrefix != "" {
			out = append(out, m.PermissionPrefix)
		}
	}
	return out
}

// PlatformOnlyMenuNames 平台专属页面级菜单名（permissions 为空的目录/页面节点）。
func PlatformOnlyMenuNames() []string {
	var out []string
	for _, m := range PlatformOnlyModules {
		out = append(out, m.MenuNames...)
	}
	return out
}

// IsPlatformOnlyPermission 判断权限标识是否属于平台专属模块（前缀匹配）。
func IsPlatformOnlyPermission(permission string) bool {
	for _, prefix := range PlatformOnlyPermissionPrefixes {
		if len(permission) >= len(prefix) && permission[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// IsPlatformOnlyMenuPermissions 判断菜单的 permissions 字段（支持逗号分隔多项）是否包含平台专属权限。
// 特例：/tenant/info 是租户面只读接口（挂在个人设置 home_account 上），不视为平台专属菜单权限；
// 写操作仍由 DualPlaneAuth 中间件按 HTTP Method 拒绝。
func IsPlatformOnlyMenuPermissions(permissions string) bool {
	if permissions == "" {
		return false
	}
	for _, part := range strings.Split(permissions, ",") {
		p := strings.TrimSpace(part)
		if p == "" || p == "/tenant/info" {
			continue
		}
		if IsPlatformOnlyPermission(p) {
			return true
		}
	}
	return false
}

// IsPlatformOnlyMenuName 判断菜单 name 是否为平台专属页面级菜单（精确匹配）。
//
// 页面级菜单 permissions 为空，无法用前缀判定；必须按 name 精确匹配。
// package.go 原用 IsPlatformOnlyPermission(r.Name) 判定此类菜单，因 name 不以
// "/" 开头而恒为 false（死代码），本函数修复该缺陷。
func IsPlatformOnlyMenuName(name string) bool {
	if name == "" {
		return false
	}
	for _, m := range PlatformOnlyModules {
		for _, n := range m.MenuNames {
			if n == name {
				return true
			}
		}
	}
	return false
}

// ---- 品牌常量（FireGo / 火狗）----
//
// 品牌名必须单点定义：此前「HotGo管理系统」硬编码在 controller、
// DB basicName 与前端 .env 三处，改名时极易遗漏导致展示不一致。
// 所有用户可见品牌文案统一引用这里，改名只改常量。
const (
	// BrandName 品牌英文名（用于 logo alt、版权行等）
	BrandName = "FireGo"
	// BrandNameCN 品牌中文名
	BrandNameCN = "火狗"
	// BrandAppName 产品全称（页签/登录页/侧边栏标题）
	BrandAppName = "FireGo管理系统"
	// BrandAppNameEN 英文产品名
	BrandAppNameEN = "FireGo Admin"
	// BrandAppNameTW 繁体产品名
	BrandAppNameTW = "FireGo管理系統"
)
