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

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// ---- 归属列判定单元测试 ----

// TestIsOwnerColumn 三域 × 归属列矩阵，并断言 created_by 不被误判。
func TestIsOwnerColumn(t *testing.T) {
	cases := []struct {
		scope  DataScope
		column string
		want   bool
	}{
		// tenant 域
		{DataScopeTenant, "tenant_id", true},
		{DataScopeTenant, "merchant_id", true},
		{DataScopeTenant, "user_id", true},
		{DataScopeTenant, "account_id", false},
		// account 域
		{DataScopeAccount, "account_id", true},
		{DataScopeAccount, "tenant_id", false},
		// 关键负向：created_by 是 FilterAuth 的识别字段，不能被当作归属列隐藏
		{DataScopeTenant, "created_by", false},
		{DataScopeTenant, "updated_by", false},
		{DataScopeTenant, "deleted_by", false},
		// 普通业务列
		{DataScopeTenant, "product_name", false},
		{DataScopeAccount, "order_sn", false},
		// 空域按全部归属列判定
		{"", "tenant_id", true},
		{"", "account_id", true},
		{"", "product_name", false},
	}
	for _, c := range cases {
		if got := IsOwnerColumn(c.scope, c.column); got != c.want {
			t.Errorf("IsOwnerColumn(%q, %q) = %v, want %v", c.scope, c.column, got, c.want)
		}
	}
}

// TestOwnerColumnPolicy 两级策略：L1 恒隐藏，L2 默认隐藏。
func TestOwnerColumnPolicy(t *testing.T) {
	l1 := []Surface{
		SurfaceState, SurfaceRules, SurfaceEditForm, SurfaceSearchForm, SurfaceListInp,
	}
	for _, s := range l1 {
		if got := OwnerColumnPolicy(DataScopeTenant, s); got != OwnerHidden {
			t.Errorf("L1 面 %v 策略 = %v, want %v", s, got, OwnerHidden)
		}
	}
	l2 := []Surface{
		SurfaceListColumns, SurfaceViewItem, SurfaceExportModel, SurfaceListModel,
	}
	for _, s := range l2 {
		if got := OwnerColumnPolicy(DataScopeTenant, s); got != OwnerHidden {
			t.Errorf("L2 面 %v 默认策略 = %v, want %v（默认隐藏，平台可见为显式开启）", s, got, OwnerHidden)
		}
	}
}

// ---- 输出面零泄漏测试 ----

// ownerTestFields 构造含全部归属列与一个普通列的字段集。
func ownerTestFields() []*sysin.GenCodesColumnListModel {
	mk := func(name, goName, tsName, goType string, isEdit, isList, isExport, isQuery bool) *sysin.GenCodesColumnListModel {
		return &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				Name:     name,
				GoName:   goName,
				TsName:   tsName,
				GoType:   goType,
				TsType:   "number",
				Dc:       goName,
				IsEdit:   isEdit,
				IsList:   isList,
				IsExport: isExport,
				IsQuery:  isQuery,
				FormMode: FormModeInputNumber,
			},
		}
	}
	return []*sysin.GenCodesColumnListModel{
		mk("id", "Id", "id", GoTypeInt64, false, true, true, true),
		mk("tenant_id", "TenantId", "tenantId", GoTypeInt64, true, true, true, true),
		mk("merchant_id", "MerchantId", "merchantId", GoTypeInt64, true, true, true, true),
		mk("user_id", "UserId", "userId", GoTypeInt64, true, true, true, true),
		mk("account_id", "AccountId", "accountId", GoTypeInt64, true, true, true, true),
		mk("created_by", "CreatedBy", "createdBy", GoTypeInt64, true, true, true, false),
		mk("product_name", "ProductName", "productName", GoTypeString, true, true, true, true),
	}
}

// ownerTestInput 构造最小可用的生成输入，不查数据库、不落盘。
func ownerTestInput(fields []*sysin.GenCodesColumnListModel) *CurdPreviewInput {
	in := &CurdPreviewInput{
		In: &sysin.GenCodesPreviewInp{},
		options: &CurdOptions{
			Step:          &CurdStep{},
			dictMap:       g.Map{},
			TemplateGroup: "sysin",
			ApiPrefix:     "testModule",
		},
		masterFields: fields,
	}
	in.In.VarName = "TestModule"
	in.In.DaoName = "TestModule"
	in.In.TableComment = "测试模块"
	in.pk = fields[0]
	return in
}

// ownerLeak 断言某个输出里不含归属列标识。
func ownerLeak(t *testing.T, surface string, out string) {
	t.Helper()
	for _, bad := range []string{"tenant_id", "tenantId", "TenantId", "merchant_id", "merchantId", "MerchantId", "user_id", "userId", "UserId", "account_id", "accountId", "AccountId"} {
		if bytes.Contains([]byte(out), []byte(bad)) {
			t.Errorf("%s 泄漏归属列标识 %q\n输出片段:\n%s", surface, bad, out)
		}
	}
}

// TestOwnerColumn_NoLeak_InL1Surfaces L1 五个提交类输出面恒不含归属列。
func TestOwnerColumn_NoLeak_InL1Surfaces(t *testing.T) {
	ctx := context.Background()
	in := ownerTestInput(ownerTestFields())
	l := &gCurd{}

	t.Run("State", func(t *testing.T) {
		var b bytes.Buffer
		for _, item := range l.generateWebModelStateItems(ctx, in) {
			b.WriteString(item.Name + "\n")
		}
		ownerLeak(t, "State", b.String())
		if !bytes.Contains(b.Bytes(), []byte("productName")) {
			t.Error("State 应保留普通业务列 productName")
		}
		if !bytes.Contains(b.Bytes(), []byte("createdBy")) {
			t.Error("State 应保留 created_by（FilterAuth 字段不得被误隐藏）")
		}
	})

	t.Run("Rules", func(t *testing.T) {
		out := l.generateWebModelRules(ctx, in)
		ownerLeak(t, "Rules", out)
	})

	t.Run("EditForm", func(t *testing.T) {
		out := l.generateWebEditFormItem(ctx, in)
		ownerLeak(t, "EditForm", out)
		if !bytes.Contains([]byte(out), []byte("productName")) {
			t.Error("EditForm 应保留普通业务列 productName")
		}
	})

	t.Run("SearchForm", func(t *testing.T) {
		var b bytes.Buffer
		l.generateWebModelFormSchemaEach(&b, in.masterFields, in)
		ownerLeak(t, "SearchForm", b.String())
	})

	t.Run("ListInp", func(t *testing.T) {
		out := l.generateInputListColumns(ctx, in, InputTypeListInp)
		ownerLeak(t, "ListInp", out)
	})
}

// TestOwnerColumn_NoLeak_InL2Surfaces L2 四个展示类输出面默认不含归属列。
func TestOwnerColumn_NoLeak_InL2Surfaces(t *testing.T) {
	ctx := context.Background()
	in := ownerTestInput(ownerTestFields())
	l := &gCurd{}

	t.Run("ListColumns", func(t *testing.T) {
		var b bytes.Buffer
		if err := l.generateWebModelColumnsEach(&b, in, in.masterFields); err != nil {
			t.Fatalf("generateWebModelColumnsEach: %+v", err)
		}
		ownerLeak(t, "ListColumns", b.String())
	})

	t.Run("ViewItem", func(t *testing.T) {
		out, _ := l.generateWebViewItem(ctx, in)
		ownerLeak(t, "ViewItem", out)
	})

	t.Run("ExportModel", func(t *testing.T) {
		out := l.generateInputListColumns(ctx, in, InputTypeExportModel)
		ownerLeak(t, "ExportModel", out)
	})

	t.Run("ListModel", func(t *testing.T) {
		out := l.generateInputListColumns(ctx, in, InputTypeListModel)
		ownerLeak(t, "ListModel", out)
	})
}

// TestOwnerColumn_StillInWriteWhitelist 归属列必须仍在新增/修改白名单内。
// 若为隐藏而把 IsEdit 置 false，会导致 hook.SaveTenant 不维护归属 -> 写入归零。
func TestOwnerColumn_StillInWriteWhitelist(t *testing.T) {
	ctx := context.Background()
	in := ownerTestInput(ownerTestFields())
	l := &gCurd{}

	for _, tc := range []struct {
		name string
		typ  int
	}{
		{"InsertFields", InputTypeInsertFields},
		{"UpdateFields", InputTypeUpdateFields},
	} {
		out := l.generateInputListColumns(ctx, in, tc.typ)
		for _, want := range []string{"TenantId", "MerchantId", "UserId", "AccountId"} {
			if !bytes.Contains([]byte(out), []byte(want)) {
				t.Errorf("%s 缺少归属列 %s（归属维护会失效）", tc.name, want)
			}
		}
	}
}
