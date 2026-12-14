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

// TestBuildCrudGenCodesMenuTreeForce A3-04：树标题/菜单参数/no-menu/force 进入生成配置。
func TestBuildCrudGenCodesMenuTreeForce(t *testing.T) {
	spec := CrudGenSpec{
		Table:     "hg_sys_gen_tree_demo",
		Type:      "tree",
		TreeTitle: "title",
		MenuPid:   102,
		MenuIcon:  "FolderOutlined",
		MenuSort:  7,
		NoMenu:    true,
		Force:     true,
	}
	codes, err := BuildCrudGenCodes(spec, "hg_")
	if err != nil {
		t.Fatalf("构造失败: %v", err)
	}
	if got := codes.Options.Get("tree.titleColumn").String(); got != "title" {
		t.Fatalf("tree.titleColumn 期望 title，实际 %q", got)
	}
	if got := codes.Options.Get("menu.pid").Int(); got != 102 {
		t.Fatalf("menu.pid 期望 102，实际 %d", got)
	}
	if got := codes.Options.Get("menu.icon").String(); got != "FolderOutlined" {
		t.Fatalf("menu.icon 期望 FolderOutlined，实际 %q", got)
	}
	if got := codes.Options.Get("menu.sort").Int(); got != 7 {
		t.Fatalf("menu.sort 期望 7，实际 %d", got)
	}
	autoOps := codes.Options.Get("autoOps").Strings()
	for _, op := range autoOps {
		if op == "genMenuPermissions" {
			t.Fatalf("--no-menu 时 autoOps 不应包含 genMenuPermissions: %v", autoOps)
		}
	}
	hasForce := false
	for _, op := range autoOps {
		if op == "forcedCover" {
			hasForce = true
		}
	}
	if !hasForce {
		t.Fatalf("--force 时 autoOps 应包含 forcedCover: %v", autoOps)
	}
}

// TestResolveCrudScope 与 views.inferDataScope 口径一致。
func TestResolveCrudScope(t *testing.T) {
	cases := []struct {
		declared string
		cols     []string
		want     string
	}{
		{"tenant", []string{"id"}, consts.ModuleScopeTenant},
		{"", []string{"id", "tenant_id"}, consts.ModuleScopeTenant},
		{"", []string{"id", "account_id"}, consts.ModuleScopeAccount},
		{"", []string{"id", "tenant_id", "account_id"}, consts.ModuleScopeTenant},
		{"", []string{"id", "name"}, consts.ModuleScopePlatform},
	}
	for _, c := range cases {
		if got := ResolveCrudScope(c.declared, c.cols); got != c.want {
			t.Fatalf("ResolveCrudScope(%q,%v)=%q，期望 %q", c.declared, c.cols, got, c.want)
		}
	}
}

// TestResolveTreeTitleColumn 显式优先、自动推断 name/title、缺失报错提示 --tree-title。
func TestResolveTreeTitleColumn(t *testing.T) {
	if got, err := ResolveTreeTitleColumn([]string{"id", "title"}, ""); err != nil || got != "title" {
		t.Fatalf("自动推断 title 失败: got=%q err=%v", got, err)
	}
	if got, err := ResolveTreeTitleColumn([]string{"id", "name"}, ""); err != nil || got != "name" {
		t.Fatalf("自动推断 name 失败: got=%q err=%v", got, err)
	}
	if got, err := ResolveTreeTitleColumn([]string{"id", "node_label"}, "node_label"); err != nil || got != "node_label" {
		t.Fatalf("显式 tree-title 失败: got=%q err=%v", got, err)
	}
	if _, err := ResolveTreeTitleColumn([]string{"id", "code"}, ""); err == nil || !strings.Contains(err.Error(), "--tree-title") {
		t.Fatalf("无法推断时必须报错并提示 --tree-title，实际 %v", err)
	}
	if _, err := ResolveTreeTitleColumn([]string{"id", "title"}, "missing"); err == nil {
		t.Fatal("显式指定不存在的列必须报错")
	}
	codes, err := BuildCrudGenCodes(CrudGenSpec{Table: "hg_sys_gen_tree_demo", Type: "tree"}, "hg_")
	if err != nil {
		t.Fatal(err)
	}
	title, err := ApplyTreeTitleColumn(codes, []string{"id", "name"}, "")
	if err != nil || title != "name" {
		t.Fatalf("ApplyTreeTitleColumn 失败: title=%q err=%v", title, err)
	}
	if got := codes.Options.Get("tree.titleColumn").String(); got != "name" {
		t.Fatalf("ApplyTreeTitleColumn 未写入配置: %q", got)
	}
}
