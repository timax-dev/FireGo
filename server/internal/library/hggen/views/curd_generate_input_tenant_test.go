package views

import (
	"testing"

	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

// TestTenantFieldsInWriteWhitelist 校验多租户归属字段进入新增/修改字段白名单。
// hook.SaveTenant 只处理白名单内出现的字段，遗漏会导致 tenant_id 不被自动维护。
func TestTenantFieldsInWriteWhitelist(t *testing.T) {
	var (
		l  = &gCurd{}
		in = &CurdPreviewInput{options: &CurdOptions{Step: &CurdStep{}}}
	)

	newField := func(goName, name string, isEdit bool) *sysin.GenCodesColumnListModel {
		return &sysin.GenCodesColumnListModel{
			GenCodesColumn: model.GenCodesColumn{
				GoName: goName,
				Name:   name,
				GoType: "int64",
				TsName: name,
				Dc:     goName,
				IsEdit: isEdit,
			},
		}
	}

	// 归属字段即使未勾选“编辑”，也必须进入白名单（前端不展示、不提交）
	for _, goName := range defaultTenantFields {
		for _, inputType := range []int{InputTypeInsertFields, InputTypeUpdateFields} {
			row := l.generateStructFieldDefinition(in, newField(goName, "tenant_id", false), inputType, true)
			if row == nil {
				t.Errorf("归属字段 %s 未进入白名单(inputType=%d)", goName, inputType)
			}
		}
	}

	// 非归属且未勾选编辑的字段不应进入白名单
	for _, inputType := range []int{InputTypeInsertFields, InputTypeUpdateFields} {
		row := l.generateStructFieldDefinition(in, newField("CreatedAt", "created_at", false), inputType, true)
		if row != nil {
			t.Errorf("非编辑字段 CreatedAt 不应进入白名单(inputType=%d)", inputType)
		}
	}

	// 关联表（非主表）行为保持不变：仅按 IsEdit 决定
	row := l.generateStructFieldDefinition(in, newField("TenantId", "tenant_id", false), InputTypeInsertFields, false)
	if row != nil {
		t.Error("关联表未勾选编辑的归属字段不应进入白名单")
	}
}
