package views

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

func a3View(t *testing.T) *gview.View {
	t.Helper()
	tplPath, err := findCurdTemplateDir()
	if err != nil {
		t.Fatalf("定位模板目录失败: %v", err)
	}
	v := gview.New()
	if err = v.SetConfigWithMap(g.Map{"Paths": tplPath, "Delimiters": []string{"@{", "}"}}); err != nil {
		t.Fatalf("初始化模板失败: %v", err)
	}
	v.BindFuncMap(g.Map{
		"NowYear":   func() int { return 2026 },
		"ToLower":   strings.ToLower,
		"LcFirst":   gstr.LcFirst,
		"UcFirst":   gstr.UcFirst,
		"ToTSArray": ToTSArray,
	})
	return v
}

func a3Params(in *CurdPreviewInput) gview.Params {
	return gview.Params{
		"templateGroup":   "sysin",
		"servFunName":     "SysTestModule",
		"nowTime":         "2026-12-14 00:00:00",
		"version":         "go1.25",
		"hgVersion":       "v3.3.0",
		"varName":         in.In.VarName,
		"tableComment":    in.In.TableComment,
		"daoName":         in.In.DaoName,
		"masterFields":    in.masterFields,
		"pk":              in.pk,
		"options":         in.options,
		"dictOptions":     in.options.DictOps,
		"importApi":       "hotgo/api/admin/sysin",
		"importInput":     "hotgo/internal/model/input/sysin",
		"importService":   "hotgo/internal/service",
		"importWebApi":    "@/api/testModule",
		"apiPrefix":       "testModule",
		"componentPrefix": "testModule",
		"in":              in.In,
	}
}

func renderA3Template(t *testing.T, v *gview.View, name string, params gview.Params, extra g.Map) string {
	t.Helper()
	v.Assigns(params)
	for k, val := range extra {
		v.Assigns(gview.Params{k: val})
	}
	out, err := v.Parse(context.Background(), name, extra)
	if err != nil {
		t.Fatalf("渲染 %s 失败: %v", name, err)
	}
	return out
}

func TestWebTemplateStatusDictNotHardcoded(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = DataScopeTenant
	in.options.Step.HasStatus = true
	in.options.Step.HasDict = true
	in.options.DictOps.Has = true
	in.options.StatusDictType = "custom_status_dict"
	in.options.Tree = &OptionsTree{}
	l := &gCurd{}
	data, err := l.webIndexTplData(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := renderA3Template(t, a3View(t), "web.index.vue.template", a3Params(in), data)
	if !strings.Contains(out, "custom_status_dict") {
		t.Errorf("状态列表模板未使用实际字典类型 custom_status_dict")
	}
	if strings.Contains(out, "sys_normal_disable") {
		t.Errorf("列表模板不得硬编码 sys_normal_disable:\n%s", out)
	}
	if strings.Contains(out, "style=") {
		t.Errorf("列表模板不得含内联 style")
	}
	if strings.Contains(out, "console.log") {
		t.Errorf("列表模板不得含 console.log")
	}
}

func TestTreeTemplateUsesConfiguredTitleAndPid(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = DataScopeTenant
	in.options.Step.IsTreeTable = true
	in.options.Step.IsOptionTreeTable = true
	in.options.Step.HasEdit = true
	in.options.Tree = &OptionsTree{
		TitleColumn: "nodeName",
		TitleField:  &sysin.GenCodesColumnListModel{GenCodesColumn: model.GenCodesColumn{Name: "node_name", TsName: "nodeName"}},
		PidColumn:   "parentId",
		PidField:    &sysin.GenCodesColumnListModel{GenCodesColumn: model.GenCodesColumn{Name: "parent_id", TsName: "parentId"}},
	}
	l := &gCurd{}
	data, err := l.webIndexTplData(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := renderA3Template(t, a3View(t), "web.index.vue.template", a3Params(in), data)
	for _, want := range []string{"selectedState.nodeName", "state.parentId", `label-field="nodeName"`} {
		if !strings.Contains(out, want) {
			t.Errorf("树模板缺少配置字段渲染 %q", want)
		}
	}
	for _, bad := range []string{"selectedState.title", "state.pid"} {
		if strings.Contains(out, bad) {
			t.Errorf("树模板仍硬编码 %q", bad)
		}
	}
}

func assertIndexTemplateNoPageHeader(t *testing.T, out, wantPrefix string) {
	t.Helper()
	if strings.Contains(out, "n-layout-page-header") {
		t.Fatalf("index.vue 模板不得再产出 n-layout-page-header:\n%s", out)
	}
	body := strings.TrimSpace(out)
	body = strings.TrimSpace(strings.TrimPrefix(body, "<template>"))
	body = strings.TrimSpace(strings.TrimPrefix(body, "<div>"))
	for strings.HasPrefix(body, "<!--") {
		end := strings.Index(body, "-->")
		if end < 0 {
			break
		}
		body = strings.TrimSpace(body[end+3:])
	}
	if !strings.HasPrefix(body, wantPrefix) {
		t.Fatalf("index.vue 首行主容器应以 %q 开头，实际:\n%s", wantPrefix, body[:minInt(len(body), 160)])
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestWebIndexTemplateHasNoPageHeaderCard(t *testing.T) {
	t.Run("普通 CRUD 列表", func(t *testing.T) {
		in := ownerTestInput(ownerTestFields())
		in.options.Step.DataScope = DataScopeTenant
		in.options.Step.IsOptionTreeTable = false
		l := &gCurd{}
		data, err := l.webIndexTplData(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		out := renderA3Template(t, a3View(t), "web.index.vue.template", a3Params(in), data)
		assertIndexTemplateNoPageHeader(t, out, `<n-card :bordered="false" class="proCard">`)
	})

	t.Run("选项树表", func(t *testing.T) {
		in := ownerTestInput(ownerTestFields())
		in.options.Step.DataScope = DataScopeTenant
		in.options.Step.IsTreeTable = true
		in.options.Step.IsOptionTreeTable = true
		in.options.Step.HasEdit = true
		in.options.Tree = &OptionsTree{
			TitleColumn: "nodeName",
			TitleField:  &sysin.GenCodesColumnListModel{GenCodesColumn: model.GenCodesColumn{Name: "node_name", TsName: "nodeName"}},
			PidColumn:   "parentId",
			PidField:    &sysin.GenCodesColumnListModel{GenCodesColumn: model.GenCodesColumn{Name: "parent_id", TsName: "parentId"}},
		}
		l := &gCurd{}
		data, err := l.webIndexTplData(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		out := renderA3Template(t, a3View(t), "web.index.vue.template", a3Params(in), data)
		assertIndexTemplateNoPageHeader(t, out, `<n-grid cols="1 s:1 m:1 l:4 xl:4 2xl:4"`)
	})
}

func TestWebApiTemplateTyped(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.HasDel = true
	in.options.Step.HasEdit = true
	in.options.Step.HasView = true
	in.options.Step.HasStatus = true
	in.options.Step.HasSwitch = true
	in.options.Step.HasMaxSort = true
	in.options.Step.HasExport = true
	in.options.Step.IsTreeTable = true
	out := renderA3Template(t, a3View(t), "web.api.ts.template", a3Params(in), g.Map{})
	for _, want := range []string{"interface ListParams", "interface EditParams", "interface DeleteParams", "function List(params: ListParams)", "Promise<PageResult>"} {
		if !strings.Contains(out, want) {
			t.Errorf("web.api 模板缺少类型化契约 %q:\n%s", want, out)
		}
	}
	for _, bad := range []string{"function List(params)", "function Edit(params)", "function Delete(params)"} {
		if strings.Contains(out, bad) {
			t.Errorf("web.api 模板仍存在无类型参数 %q", bad)
		}
	}
}

func TestWebModelStateIncludesJoinFieldsAndCustomDict(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = DataScopeTenant
	joinCol := scopeField("test_category_name")
	joinCol.TsName = "testCategoryName"
	joinCol.Dc = "关联分类"
	in.options.Join = []*CurdOptionsJoin{{
		Uuid:        "u1",
		LinkTable:   "hg_sys_test_category",
		Alias:       "c",
		LinkMode:    1,
		Field:       "id",
		MasterField: "category_id",
		DaoName:     "SysTestCategory",
		Columns:     []*sysin.GenCodesColumnListModel{joinCol},
	}}
	l := &gCurd{}
	items := l.generateWebModelStateItems(context.Background(), in)
	found := false
	for _, item := range items {
		if strings.HasPrefix(item.Name, "testCategoryName") {
			found = true
		}
	}
	if !found {
		t.Fatalf("join 字段 testCategoryName 未进入 State: %+v", items)
	}
	data, err := l.webModelTplData(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	out := renderA3Template(t, a3View(t), "web.model.ts.template", a3Params(in), data)
	if !strings.Contains(out, "public testCategoryName") {
		t.Errorf("model 模板 State 未包含 join 字段:\n%s", out)
	}

	// 自定义字典类型不得被 sys_normal_disable 覆盖
	in2 := ownerTestInput(ownerTestFields())
	in2.options.dictMap["status"] = "custom_status_dict"
	status := scopeField("status")
	status.FormMode = FormModeSelect
	var buf bytes.Buffer
	if err = l.generateWebModelColumnsEach(&buf, in2, []*sysin.GenCodesColumnListModel{status}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "custom_status_dict") || strings.Contains(buf.String(), "sys_normal_disable") {
		t.Errorf("字典列渲染未使用配置字典类型: %s", buf.String())
	}
}

func TestWebEditViewTemplatesNoInlineStyle(t *testing.T) {
	in := ownerTestInput(ownerTestFields())
	in.options.Step.DataScope = DataScopeTenant
	in.options.Step.HasEdit = true
	in.options.Step.HasView = true
	in.options.Step.HasRules = true
	// 覆盖 Editor/YAML/Upload 等易产生内联 style 的组件
	fields := []*sysin.GenCodesColumnListModel{
		scopeField("id"),
	}
	title := scopeField("title")
	title.FormMode = FormModeInputEditor
	title.IsEdit = true
	fields = append(fields, title)
	yamlField := scopeField("config")
	yamlField.FormMode = FormModeInputYaml
	yamlField.IsEdit = true
	fields = append(fields, yamlField)
	img := scopeField("image")
	img.FormMode = FormModeUploadImage
	img.IsEdit = true
	fields = append(fields, img)
	doc := scopeField("attachfile")
	doc.FormMode = FormModeUploadFile
	doc.IsEdit = true
	fields = append(fields, doc)
	in.masterFields = fields
	in.pk = fields[0]
	in.options.Tree = &OptionsTree{}
	in.options.PresetStep = &PresetStep{FormGridCols: 1}

	l := &gCurd{}
	editData, err := l.webEditTplData(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	editOut := renderA3Template(t, a3View(t), "web.edit.vue.template", a3Params(in), editData)
	if strings.Contains(editOut, "style=") || strings.Contains(editOut, ":style=") {
		t.Errorf("生成 edit 模板含内联 style:\n%s", editOut)
	}
	viewData, err := l.webViewTplData(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	viewOut := renderA3Template(t, a3View(t), "web.view.vue.template", a3Params(in), viewData)
	if strings.Contains(viewOut, "style=") || strings.Contains(viewOut, ":style=") {
		t.Errorf("生成 view 模板含内联 style:\n%s", viewOut)
	}
}
