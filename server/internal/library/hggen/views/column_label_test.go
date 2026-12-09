package views

import (
	"testing"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// TestBuiltinColumnLabels 无注释列使用内置中文名，有注释列不被覆盖。
//
// 背景：生成器的 Dc（字段显示名）取自数据库列注释，缺注释时回落为列名，
// 导致后台列表出现满屏 created_at / status 这类技术名，对最终用户不可读。
func TestBuiltinColumnLabels(t *testing.T) {
	mk := func(name, dc string) *sysin.GenCodesColumnListModel {
		return &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				Name: name, GoName: name, TsName: name, GoType: GoTypeString, Dc: dc,
			},
		}
	}

	cases := []struct {
		name, dc, wantDc, reason string
	}{
		{"created_at", "", "创建时间", "无注释用内置名，不显示技术列名"},
		{"id", "", "ID", "id 内置名"},
		{"status", "", "状态", "status 内置名"},
		{"tenant_id", "", "租户ID", "归属列内置名"},
		{"name", "", "name", "业务字段不猜测，保持列名（要求建表写注释）"},
		{"created_at", "创建于", "创建于", "有注释时以注释为准，不被覆盖"},
	}

	for _, c := range cases {
		f := mk(c.name, c.dc)
		setDefault(f)
		if f.Dc != c.wantDc {
			t.Errorf("%s: Dc = %q, want %q", c.reason, f.Dc, c.wantDc)
		}
	}
}
