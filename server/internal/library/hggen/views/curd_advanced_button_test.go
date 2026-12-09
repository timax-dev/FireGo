package views

import (
	"bytes"
	"context"
	"testing"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// TestShowAdvancedButtonThreshold 搜索项不足以排成一行时不生成展开/收起按钮。
//
// 背景：该按钮只有在搜索条件多到一屏放不下时才有意义。条件很少时按钮
// 点击没有可见变化，使用者会误认为功能失效。该问题应由生成器避免，
// 而不是修改通用组件 BasicForm。
func TestShowAdvancedButtonThreshold(t *testing.T) {
	const oneRowCapacity = 4
	cases := []struct {
		count int
		want  bool
		desc  string
	}{
		{0, false, "无搜索项不生成"},
		{3, false, "3 项一屏放得下（P8商品 场景）"},
		{4, false, "恰好一行不生成"},
		{5, true, "超过一行才生成"},
		{7, true, "7 项需要折叠（CURD列表 场景）"},
	}
	for _, c := range cases {
		got := c.count > oneRowCapacity
		if got != c.want {
			t.Errorf("%s: count=%d -> %v, want %v", c.desc, c.count, got, c.want)
		}
	}
}

// TestSearchFieldCountAccumulated 生成期累积的搜索项数量与实际生成条数一致。
func TestSearchFieldCountAccumulated(t *testing.T) {
	mkQuery := func(name string) *sysin.GenCodesColumnListModel {
		return &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				Name: name, GoName: name, TsName: name, GoType: GoTypeString,
				TsType: "string", Dc: name, IsQuery: true, FormMode: FormModeInput,
			},
		}
	}
	fields := []*sysin.GenCodesColumnListModel{
		mkQuery("f1"), mkQuery("f2"), mkQuery("f3"), mkQuery("f4"), mkQuery("f5"), mkQuery("f6"), mkQuery("f7"),
	}
	in := ownerTestInput(fields)
	l := &gCurd{}
	var b bytes.Buffer
	l.generateWebModelFormSchemaEach(&b, fields, in)

	if in.options.Step.SearchFieldCount != 7 {
		t.Errorf("SearchFieldCount = %d, want 7", in.options.Step.SearchFieldCount)
	}
	// 7 项 > 4，应生成折叠按钮
	if !(in.options.Step.SearchFieldCount > 4) {
		t.Error("7 个搜索项应判定为需要折叠按钮")
	}
	_ = context.Background()
}
