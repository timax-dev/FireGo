// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"bytes"
	"context"
	"testing"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// scopeField 构造字段。
func scopeField(name string) *sysin.GenCodesColumnListModel {
	return &sysin.GenCodesColumnListModel{
		GenCodesColumn: model.GenCodesColumn{
			Name: name, GoName: name, TsName: name, GoType: GoTypeInt64,
			TsType: "number", Dc: name, IsEdit: true, IsList: true, IsExport: true,
			FormMode: FormModeInputNumber,
		},
	}
}

// TestInferDataScope 推断规则矩阵（MT-08 §6.1）。
func TestInferDataScope(t *testing.T) {
	cases := []struct {
		name     string
		declared string
		fields   []string
		want     DataScope
	}{
		{"显式 platform 优先", "platform", []string{"tenant_id"}, DataScopePlatform},
		{"显式 tenant 优先", "tenant", []string{"account_id"}, DataScopeTenant},
		{"显式 account 优先", "account", []string{"tenant_id"}, DataScopeAccount},
		{"account_id 无 tenant_id", "", []string{"id", "account_id"}, DataScopeAccount},
		{"含 tenant_id", "", []string{"id", "tenant_id"}, DataScopeTenant},
		{"两者都有按 tenant", "", []string{"id", "tenant_id", "account_id"}, DataScopeTenant},
		{"无归属列按 platform", "", []string{"id", "name"}, DataScopePlatform},
		{"非法声明值按推断", "bogus", []string{"id", "tenant_id"}, DataScopeTenant},
	}
	for _, c := range cases {
		var fields []*sysin.GenCodesColumnListModel
		for _, n := range c.fields {
			fields = append(fields, scopeField(n))
		}
		got, _ := inferDataScope(c.declared, fields)
		if got != c.want {
			t.Errorf("%s: inferDataScope(%q, %v) = %v, want %v", c.name, c.declared, c.fields, got, c.want)
		}
	}
}

// TestValidateDataScope account 域在运行时未就绪时必须拒绝（fail-closed）。
func TestValidateDataScope(t *testing.T) {
	tenantFields := []*sysin.GenCodesColumnListModel{scopeField("id"), scopeField("tenant_id")}
	accountFields := []*sysin.GenCodesColumnListModel{scopeField("id"), scopeField("account_id")}
	bothFields := []*sysin.GenCodesColumnListModel{scopeField("id"), scopeField("tenant_id"), scopeField("account_id")}
	plainFields := []*sysin.GenCodesColumnListModel{scopeField("id"), scopeField("name")}

	cases := []struct {
		name    string
		scope   DataScope
		fields  []*sysin.GenCodesColumnListModel
		wantErr bool
	}{
		{"tenant 域合法", DataScopeTenant, tenantFields, false},
		{"tenant 域缺 tenant_id", DataScopeTenant, plainFields, true},
		{"platform 域合法", DataScopePlatform, plainFields, false},
		{"platform 域含 tenant_id 矛盾", DataScopePlatform, tenantFields, true},
		{"account 域能力就绪后可生成", DataScopeAccount, accountFields, false},
		{"account 域含 tenant_id 拒绝", DataScopeAccount, bothFields, true},
		{"account 域缺 account_id", DataScopeAccount, plainFields, true},
	}
	for _, c := range cases {
		err := validateDataScope(c.scope, c.fields)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: validateDataScope = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}
}

// TestAccountScopeSupportedR1toR4 能力探测：R1～R4 全部落地后应返回 true。
//
// 若任一能力回退（如删除 FilterAccount 或 R4 唯一性边界），必须同步改此断言并置 false，
// 否则生成器会产出跑不起来的 account 域代码。
func TestAccountScopeSupportedR1toR4(t *testing.T) {
	if !AccountScopeSupported() {
		t.Error("R1～R4 已交付，AccountScopeSupported 应为 true")
	}
}

// TestGenerateLogicPlatformGuard 仅 platform 域产出守卫语句。
func TestGenerateLogicPlatformGuard(t *testing.T) {
	l := &gCurd{}
	ctx := context.Background()

	for _, c := range []struct {
		scope DataScope
		want  bool
	}{
		{DataScopePlatform, true},
		{DataScopeTenant, false},
		{DataScopeAccount, false},
	} {
		in := ownerTestInput(ownerTestFields())
		in.options.Step.DataScope = c.scope
		out := l.generateLogicPlatformGuard(ctx, in)
		if got := out != ""; got != c.want {
			t.Errorf("scope=%v 守卫生成 = %v, want %v", c.scope, got, c.want)
		}
		if c.want && !bytes.Contains([]byte(out), []byte("hgorm.RequirePlatformIdentity")) {
			t.Errorf("platform 守卫缺少 RequirePlatformIdentity 调用: %s", out)
		}
	}
}

// TestGenerateModelHandlerOption account 域强制 FilterAuth=false 且用 Override。
func TestGenerateModelHandlerOption(t *testing.T) {
	l := &gCurd{}
	ctx := context.Background()

	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = DataScopeAccount
	out := l.generateModelHandlerOption(ctx, in)
	for _, want := range []string{"handler.Override", "o.AccountOwned = true", "o.FilterAuth = false"} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Errorf("account 域 Model option 缺少 %q:\n%s", want, out)
		}
	}
	// 禁止 append 写法（会被 opt[0] 语义吞掉）
	if bytes.Contains([]byte(out), []byte("append(")) {
		t.Error("account 域不得使用 append(option, ...)：handler.Model 只读 opt[0]")
	}

	// tenant 域不得注入
	in2 := ownerTestInput(ownerTestFields())
	in2.options.Step.DataScope = DataScopeTenant
	if got := l.generateModelHandlerOption(ctx, in2); got != "" {
		t.Errorf("tenant 域不应注入 Model option 覆盖，实际: %s", got)
	}
}

// TestMenuPermissionPrefix 权限前缀推导（平台专属登记校验用）。
func TestMenuPermissionPrefix(t *testing.T) {
	cases := []struct{ in, want string }{
		{"myDevice", "/myDevice/"},
		{"/myDevice", "/myDevice/"},
		{"myDevice/", "/myDevice/"},
		{"", ""},
	}
	for _, c := range cases {
		if got := menuPermissionPrefix(c.in); got != c.want {
			t.Errorf("menuPermissionPrefix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestModuleMenuNames 菜单名推导必须包含目录与列表页（目录是空权限节点，最易漏登记）。
func TestModuleMenuNames(t *testing.T) {
	step := &CurdStep{HasEdit: true, HasDel: true, HasExport: true}
	names := moduleMenuNames("MyDevice", step)

	want := map[string]bool{"myDevice": false, "myDeviceIndex": false, "myDeviceEdit": false, "myDeviceDelete": false, "myDeviceExport": false}
	for _, n := range names {
		if _, ok := want[n]; ok {
			want[n] = true
		}
	}
	for n, seen := range want {
		if !seen {
			t.Errorf("菜单名推导缺少 %q（实际: %v）", n, names)
		}
	}
	if got := moduleMenuNames("", step); got != nil {
		t.Errorf("空 varName 应返回 nil, got %v", got)
	}
}
