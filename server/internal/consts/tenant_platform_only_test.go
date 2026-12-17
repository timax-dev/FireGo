// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts_test

import (
	"testing"

	"hotgo/internal/consts"
)

// TestIsPlatformOnlyPermission_ExistingPrefixesUnchanged 锁定既有 9 个前缀行为不变。
// 收敛为登记表后，前缀匹配语义必须与原实现逐项一致，否则会改变全平台授权边界。
func TestIsPlatformOnlyPermission_ExistingPrefixesUnchanged(t *testing.T) {
	// 既有 9 个前缀各取一个典型权限串
	cases := []struct {
		permission string
		want       bool
	}{
		{"/tenant/list", true},
		{"/menu/edit", true},
		{"/cron/edit", true},
		{"/cronGroup/edit", true},
		{"/blacklist/edit", true},
		{"/genCodes/edit", true},
		{"/addons/install", true},
		{"/serveLicense/edit", true},
		{"/package/edit", true},
	}
	for _, c := range cases {
		if got := consts.IsPlatformOnlyPermission(c.permission); got != c.want {
			t.Errorf("IsPlatformOnlyPermission(%q) = %v, want %v", c.permission, got, c.want)
		}
	}
}

// TestIsPlatformOnlyPermission_TenantAllowed 租户可自管模块不得被判为平台专属。
func TestIsPlatformOnlyPermission_TenantAllowed(t *testing.T) {
	cases := []string{
		"/member/edit", "/role/edit", "/dept/edit", "/notice/edit", "/attachment/list", "/dictData/edit",
	}
	for _, p := range cases {
		if consts.IsPlatformOnlyPermission(p) {
			t.Errorf("IsPlatformOnlyPermission(%q) = true, want false（租户可自管）", p)
		}
	}
}

// TestIsPlatformOnlyMenuName 页面级菜单（permissions 为空）按 name 精确匹配。
//
// 背景：package.go 原先用 IsPlatformOnlyPermission(r.Name) 判定页面级菜单，
// 但页面菜单 name='system_tenant' 不以 "/tenant/" 开头，永远返回 false（死代码）。
// 本用例锁定修复：必须用 name 精确匹配能力。
func TestIsPlatformOnlyMenuName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"system_tenant", true},        // 页面级菜单
		{"system_module", true},        // 模块中心仅平台可用
		{"develop_addons", true},       // 旧插件管理仅平台可用
		{"/tenant/list", false},        // 按钮存的是权限路径，不是菜单名
		{"hotgo_index", false},         // 普通租户业务菜单
		{"", false},                    // 空值
		{"system_tenant_extra", false}, // 精确匹配，不做前缀匹配
	}
	for _, c := range cases {
		if got := consts.IsPlatformOnlyMenuName(c.name); got != c.want {
			t.Errorf("IsPlatformOnlyMenuName(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestPlatformOnlyModules_ProvincesRegistered DP3-03：省市区共享表写权限平台独占登记。
//
// hg_sys_provinces 无 tenant_id，任何租户角色都不得改删；但表单里的省市区
// 只读选择器（tree/select/cityLabel 等）必须继续对租户开放。
// 因此登记必须是「精确写权限 + 管理菜单名」，绝不能登记泛前缀 /provinces/。
func TestPlatformOnlyModules_ProvincesRegistered(t *testing.T) {
	// 写权限：登记为平台专属
	for _, perm := range []string{"/provinces/edit", "/provinces/delete", "/provinces/status"} {
		if !consts.IsPlatformOnlyPermission(perm) {
			t.Errorf("IsPlatformOnlyPermission(%q) = false, want true（省市区写权限应平台独占）", perm)
		}
	}
	// 只读选择器：绝不能被判为平台专属（否则租户表单选择器 403）
	for _, perm := range []string{
		"/provinces/tree", "/provinces/select", "/provinces/cityLabel",
		"/provinces/list", "/provinces/view", "/provinces/childrenList",
		"/provinces/uniqueId", "/provinces/maxSort",
	} {
		if consts.IsPlatformOnlyPermission(perm) {
			t.Errorf("IsPlatformOnlyPermission(%q) = true, want false（只读选择器必须对租户开放）", perm)
		}
	}
	// 管理菜单与写按钮：登记为平台专属菜单名
	for _, name := range []string{"apply_provinces", "provincesEdit", "provincesDelete"} {
		if !consts.IsPlatformOnlyMenuName(name) {
			t.Errorf("IsPlatformOnlyMenuName(%q) = false, want true（管理菜单应平台独占）", name)
		}
	}
	// 反向锁定：登记表中不得出现泛前缀 /provinces/（会误杀只读选择器）
	for _, m := range consts.PlatformOnlyModules {
		if m.PermissionPrefix == "/provinces/" {
			t.Errorf("PlatformOnlyModules 不得登记泛前缀 /provinces/，会误杀 /provinces/tree 等只读选择器")
		}
	}
}

// TestPlatformOnlyModules_Registered 登记表必须覆盖既有 9 个前缀与 system_tenant 菜单名。
func TestPlatformOnlyModules_Registered(t *testing.T) {
	prefixes := []string{
		"/tenant/", "/menu/", "/cron/", "/cronGroup/", "/blacklist/",
		"/genCodes/", "/addons/", "/serveLicense/", "/package/",
	}
	for _, p := range prefixes {
		found := false
		for _, m := range consts.PlatformOnlyModules {
			if m.PermissionPrefix == p {
				found = true
				if m.Reason == "" {
					t.Errorf("登记项 %q 缺少 Reason 说明", p)
				}
				break
			}
		}
		if !found {
			t.Errorf("登记表缺少既有前缀 %q，收敛不完整", p)
		}
	}

	foundTenant := false
	for _, m := range consts.PlatformOnlyModules {
		for _, n := range m.MenuNames {
			if n == "system_tenant" {
				foundTenant = true
			}
		}
	}
	if !foundTenant {
		t.Error("登记表缺少页面级菜单名 system_tenant")
	}
}

// TestPlatformOnlyPermissionPrefixes_BackCompat 兼容导出变量与登记表同源。
// 该变量是对外契约（可能被插件引用），收敛后必须仍能反映全部前缀。
func TestPlatformOnlyPermissionPrefixes_BackCompat(t *testing.T) {
	var fromRegistry int
	for _, m := range consts.PlatformOnlyModules {
		if m.PermissionPrefix != "" {
			fromRegistry++
		}
	}
	if len(consts.PlatformOnlyPermissionPrefixes) != fromRegistry {
		t.Errorf("PlatformOnlyPermissionPrefixes 长度 %d 与登记表前缀数 %d 不一致（必须同源）",
			len(consts.PlatformOnlyPermissionPrefixes), fromRegistry)
	}
}

// TestPlatformOnlyModules_AiCodeRegistered AI 代码工作台必须登记为平台专属。
//
// 依据 UPG-A1：/aiCode/* 暴露框架元数据与架构体检，租户获得即可看到平台源码结构；
// develop_ai_code 页面级菜单同样禁止进入租户套餐与开通授权。
func TestPlatformOnlyModules_AiCodeRegistered(t *testing.T) {
	if !consts.IsPlatformOnlyPermission("/aiCode/inspect") {
		t.Error("IsPlatformOnlyPermission(/aiCode/inspect) = false, want true")
	}
	if !consts.IsPlatformOnlyPermission("/aiCode/doctor") {
		t.Error("IsPlatformOnlyPermission(/aiCode/doctor) = false, want true")
	}
	if !consts.IsPlatformOnlyMenuName("develop_ai_code") {
		t.Error("IsPlatformOnlyMenuName(develop_ai_code) = false, want true")
	}
	// 相邻前缀不得被误伤；代码生成另有独立的平台专属登记。
	if consts.IsPlatformOnlyPermission("/aiCodex/list") {
		t.Error("前缀匹配误伤 /aiCodex/，必须按 /aiCode/ 精确前缀匹配")
	}

	var found bool
	for _, m := range consts.PlatformOnlyModules {
		if m.PermissionPrefix != "/aiCode/" {
			continue
		}
		found = true
		if m.Reason == "" {
			t.Error("AI 代码登记项缺少 Reason 说明")
		}
		hasMenu := false
		for _, n := range m.MenuNames {
			if n == "develop_ai_code" {
				hasMenu = true
			}
			if n == "develop_code" {
				t.Error("AI 代码条目误包含独立的代码生成菜单 develop_code")
			}
		}
		if !hasMenu {
			t.Error("AI 代码登记项缺少 MenuNames: develop_ai_code")
		}
	}
	if !found {
		t.Error("PlatformOnlyModules 缺少 /aiCode/ 登记项")
	}
}

// TestIsPlatformOnlyMenuPermissions 逗号分隔菜单权限判定：
//   - home_account 携带租户只读 /tenant/info 不得误伤；
//   - 混合串中一旦包含其它平台专属前缀（/tenant/list、/menu/edit 等）必须拒绝。
func TestIsPlatformOnlyMenuPermissions(t *testing.T) {
	cases := []struct {
		perms string
		want  bool
	}{
		{"", false},
		{"/member/info,/member/updateProfile,/member/updatePwd,/tenant/info", false},
		{"/tenant/info", false},
		{"/member/info,/tenant/list", true},
		{"/member/info, /menu/edit", true},
		{"/tenant/auth/get,/tenant/auth/update,/tenant/auth/moduleGroups", true},
		{"/role/list,/role/edit", false},
	}
	for _, c := range cases {
		if got := consts.IsPlatformOnlyMenuPermissions(c.perms); got != c.want {
			t.Errorf("IsPlatformOnlyMenuPermissions(%q) = %v, want %v", c.perms, got, c.want)
		}
	}
}
