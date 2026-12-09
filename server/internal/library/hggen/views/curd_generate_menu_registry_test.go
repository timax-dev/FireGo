// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"context"
	"strings"
	"testing"
)

// TestValidatePlatformMenuRegistry 未登记的 platform/account 模块必须被拒绝生成。
//
// 这是 MT-08 §10.2 的 fail-closed 核心：目录节点 permissions 为空、name 不在登记表，
// 前缀匹配拦不住，会作为空目录泄漏给租户角色。
func TestValidatePlatformMenuRegistry(t *testing.T) {
	mkInput := func(scope DataScope, hasMenu bool, varName, apiPrefix string) *CurdPreviewInput {
		in := ownerTestInput(ownerTestFields())
		in.options.Step.DataScope = scope
		in.options.Step.HasMenu = hasMenu
		in.In.VarName = varName
		in.options.ApiPrefix = apiPrefix
		return in
	}

	cases := []struct {
		name    string
		in      *CurdPreviewInput
		wantErr bool
	}{
		{"tenant 域不校验", mkInput(DataScopeTenant, true, "AnyModule", "anyModule"), false},
		{"platform 域未生成菜单跳过", mkInput(DataScopePlatform, false, "AnyModule", "anyModule"), false},
		{"platform 域未登记拒绝", mkInput(DataScopePlatform, true, "MyDevice", "myDevice"), true},
		// 前缀 /tenant/ 已登记；目录名需与登记表 MenuNames 精确一致。
		// VarName=System_tenant 时 LcFirst 得到 system_tenant，命中登记表。
		{"已登记模块放行", mkInput(DataScopePlatform, true, "System_tenant", "tenant"), false},
	}
	for _, c := range cases {
		err := validatePlatformMenuRegistry(context.Background(), c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: validatePlatformMenuRegistry = %v, wantErr %v", c.name, err, c.wantErr)
		}
		if c.wantErr && err != nil {
			// 错误信息必须可操作：列出缺失项、指出补充位置，并给出可粘贴的登记条目。
			msg := err.Error()
			for _, want := range []string{"未登记", "PlatformOnlyModules"} {
				if !strings.Contains(msg, want) {
					t.Errorf("%s: 错误信息缺少 %q: %s", c.name, want, msg)
				}
			}
			// 必须给出可直接复制的登记条目，避免用户只知道「去改常量表」却不知怎么写。
			for _, want := range []string{"PermissionPrefix:", "MenuNames:", "Reason:"} {
				if !strings.Contains(msg, want) {
					t.Errorf("%s: 错误信息缺少可粘贴片段字段 %q: %s", c.name, want, msg)
				}
			}
		}
	}
}

// TestPlatformOnlyModuleSnippet 片段必须能被直接粘贴进登记表并保持语义。
func TestPlatformOnlyModuleSnippet(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.In.VarName = "MyDevice"
	in.In.TableComment = "我的设备"
	in.options.ApiPrefix = "myDevice"

	snippet := platformOnlyModuleSnippet(in)
	for _, want := range []string{`PermissionPrefix: "/myDevice/"`, `MenuNames: []string{"myDevice"}`, "我的设备"} {
		if !strings.Contains(snippet, want) {
			t.Errorf("片段缺少 %q: %s", want, snippet)
		}
	}
	// 片段必须是合法的 Go 复合字面量行（以 { 开头、, 结尾），可整体粘贴。
	trimmed := strings.TrimSpace(snippet)
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "},") {
		t.Errorf("片段格式不可直接粘贴: %q", trimmed)
	}
}
