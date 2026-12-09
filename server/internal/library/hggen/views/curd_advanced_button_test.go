package views

import (
	"testing"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// TestSearchDefaultsQueryable 搜索区默认放开尽量多的字段，且 id 不参与查询。
func TestSearchDefaultsQueryable(t *testing.T) {
	mk := func(name, goName, goType string, isPK bool, index string) *sysin.GenCodesColumnListModel {
		return &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				Name: name, GoName: goName, GoType: goType, Index: index,
				TsName: name, TsType: "string", Dc: name,
			},
		}
	}
	cases := []struct {
		name  string
		field *sysin.GenCodesColumnListModel
		want  bool
		desc  string
	}{
		{"主键id不查询", mk("id", "Id", GoTypeInt64, true, "PRI"), false, "主键不进搜索区"},
		{"字符串可查询", mk("name", "Name", GoTypeString, false, ""), true, "业务字符串默认查询"},
		{"数字可查询", mk("price", "Price", GoTypeFloat64, false, ""), true, "数字默认查询"},
		{"状态可查询", mk("status", "Status", GoTypeInt, false, ""), true, "状态默认查询"},
		{"内部字段level不查询", mk("level", "Level", GoTypeInt, false, ""), false, "树内部字段"},
		{"软删时间不查询", mk("deleted_at", "DeletedAt", GoTypeGTime, false, ""), false, "软删字段"},
	}
	for _, c := range cases {
		setDefaultQuery(c.field)
		if c.field.IsQuery != c.want {
			t.Errorf("%s(%s): IsQuery=%v, want %v", c.name, c.desc, c.field.IsQuery, c.want)
		}
	}
}

// TestIdHiddenInList 主键 id 默认不在列表与导出中展示。
func TestIdHiddenInList(t *testing.T) {
	idField := &sysin.GenCodesColumnListModel{
		GenCodesColumn: model.GenCodesColumn{
			Name: "id", GoName: "Id", GoType: GoTypeInt64, Index: "PRI",
			TsName: "id", TsType: "number", Dc: "ID",
		},
	}
	setDefaultList(idField)
	if idField.IsList {
		t.Error("id 默认不应出现在列表列中")
	}
	setDefaultExport(idField)
	if idField.IsExport {
		t.Error("id 默认不应出现在导出中")
	}
}

// TestOwnerColumnsNotQueryable 归属列不得成为查询条件。
//
// 归属列（tenant_id/merchant_id/user_id/account_id）由服务端按登录上下文
// 维护，前端不展示也不提交。若放开为查询项，会生成 in.TenantId 之类的
// 入参引用，而页面上没有对应输入框，最终表现为编译失败或永远查空。
func TestOwnerColumnsNotQueryable(t *testing.T) {
	cols := []string{"tenant_id", "merchant_id", "user_id", "account_id"}
	for _, name := range cols {
		f := &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				Name: name, GoName: "X", GoType: GoTypeInt64,
				TsName: name, TsType: "number", Dc: name,
			},
		}
		setDefaultQuery(f)
		if f.IsQuery {
			t.Errorf("归属列 %s 不应成为查询条件", name)
		}
	}
}
