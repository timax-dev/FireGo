package aikit

import (
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

func TestDeriveTableNames(t *testing.T) {
	cases := []struct {
		table     string
		prefix    string
		addon     string
		daoName   string
		varName   string
		expectErr bool
	}{
		{"hg_admin_notice", "hg_", "", "AdminNotice", "AdminNotice", false},
		{"hg_addon_blog_post", "hg_", "blog", "AddonBlogPost", "Post", false},
		{"", "hg_", "", "", "", true},
		{"hg_", "hg_", "", "", "", true},
	}
	for _, tc := range cases {
		daoName, varName, err := DeriveTableNames(tc.table, tc.prefix, tc.addon)
		if tc.expectErr {
			if err == nil {
				t.Fatalf("表名 %q 期望报错", tc.table)
			}
			continue
		}
		if err != nil {
			t.Fatalf("表名 %q 失败: %v", tc.table, err)
		}
		if daoName != tc.daoName || varName != tc.varName {
			t.Fatalf("表名 %q 推导期望 (%s,%s)，实际 (%s,%s)", tc.table, tc.daoName, tc.varName, daoName, varName)
		}
	}
}

func TestSelectCrudTemplateIndex(t *testing.T) {
	templates := []*model.GenerateAppCrudTemplate{
		{Group: "default", IsAddon: false},
		{Group: "addon", IsAddon: true},
	}
	idx, err := SelectCrudTemplateIndex(templates, false)
	if err != nil || idx != 0 {
		t.Fatalf("主模块模板期望索引 0，实际 %d err=%v", idx, err)
	}
	idx, err = SelectCrudTemplateIndex(templates, true)
	if err != nil || idx != 1 {
		t.Fatalf("插件模板期望索引 1，实际 %d err=%v", idx, err)
	}
	if _, err = SelectCrudTemplateIndex(nil, true); err == nil {
		t.Fatal("缺少模板配置时必须报错")
	}
}

func TestBuildCrudGenCodes(t *testing.T) {
	spec := CrudGenSpec{
		Table:       "hg_admin_notice",
		Scope:       "tenant",
		Type:        "curd",
		VarName:     "",
		Title:       "通知",
		Db:          "default",
		GenTemplate: 0,
	}
	codes, err := BuildCrudGenCodes(spec, "hg_")
	if err != nil {
		t.Fatalf("构造生成配置失败: %v", err)
	}
	if codes.GenType != consts.GenCodesTypeCurd {
		t.Fatalf("genType 期望 %d，实际 %d", consts.GenCodesTypeCurd, codes.GenType)
	}
	if codes.TableName != "hg_admin_notice" || codes.DaoName != "AdminNotice" || codes.VarName != "AdminNotice" {
		t.Fatalf("表/DAO/实体字段错误: %+v", codes)
	}
	if codes.TableComment != "通知" {
		t.Fatalf("菜单标题期望 通知，实际 %q", codes.TableComment)
	}
	if codes.GenTemplate != 0 || codes.DbName != "default" {
		t.Fatalf("模板/库分组错误: %+v", codes)
	}
	if codes.Options == nil || codes.Options.Get("dataScope").String() != "tenant" {
		t.Fatalf("dataScope 未写入 Options: %v", codes.Options)
	}
	for _, key := range []string{"headOps", "columnOps", "autoOps", "menu", "presetStep"} {
		if codes.Options.Get(key).IsNil() {
			t.Fatalf("Options 缺少默认项 %q: %v", key, codes.Options)
		}
	}

	// 树表 + 插件
	spec.Type = "tree"
	spec.Addon = "blog"
	spec.Table = "hg_addon_blog_post"
	spec.GenTemplate = 1
	codes, err = BuildCrudGenCodes(spec, "hg_")
	if err != nil {
		t.Fatalf("树表/插件构造失败: %v", err)
	}
	if codes.GenType != consts.GenCodesTypeTree {
		t.Fatalf("genType 期望 tree，实际 %d", codes.GenType)
	}
	if codes.AddonName != "blog" || codes.VarName != "Post" || codes.DaoName != "AddonBlogPost" {
		t.Fatalf("插件表推导错误: %+v", codes)
	}

	// 非法参数
	invalid := []CrudGenSpec{
		{Table: ""},
		{Table: "t", Type: "queue"},
		{Table: "t", Scope: "global"},
		{Table: "t", VarName: "1abc"},
	}
	for _, item := range invalid {
		if _, err = BuildCrudGenCodes(item, ""); err == nil {
			t.Fatalf("非法参数 %+v 必须报错", item)
		}
	}
}

// TestBuildCrudGenCodesScopeAuto 留空 scope 时交由 hggen 按表结构推断。
func TestBuildCrudGenCodesScopeAuto(t *testing.T) {
	codes, err := BuildCrudGenCodes(CrudGenSpec{Table: "hg_admin_notice"}, "hg_")
	if err != nil {
		t.Fatal(err)
	}
	scope := codes.Options.Get("dataScope").String()
	if scope != "" {
		t.Fatalf("留空 scope 时 dataScope 应为空串（自动推断），实际 %q", scope)
	}
	if !strings.Contains(codes.Options.String(), "headOps") {
		t.Fatalf("Options 序列化异常: %s", codes.Options.String())
	}
}
