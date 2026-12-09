// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"github.com/gogf/gf/v2/text/gstr"
	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
)

// 默认表单组件映射 Ts -> 表单组件
var defaultFormModeMap = map[string]string{
	TsTypeString:  FormModeInput,
	TsTypeNumber:  FormModeInputNumber,
	TsTypeBoolean: FormModeInputNumber,
	TsTypeArray:   FormModeInputDynamic,
	TsTypeTuple:   FormModeInputDynamic,
	TsTypeAny:     FormModeInput,
}

var defaultEditFields = map[string]bool{
	"id":         false,
	"created_at": false,
	"updated_at": false,
	"deleted_at": false,
}

var defaultEditSwitch = map[string]bool{
	"id":         false,
	"level":      false,
	"tree":       false,
	"created_by": false,
	"updated_by": false,
	"deleted_by": false,
	"created_at": false,
	"updated_at": false,
	"deleted_at": false,
}

var defaultListSwitch = map[string]bool{
	// id 是自增主键，对使用者没有信息量，默认不在列表展示；
	// 行标识由表格的 row-key 使用，不依赖该列可见。
	"id":         false,
	"level":      false,
	"tree":       false,
	"deleted_at": false,
}

var defaultExportSwitch = map[string]bool{
	"id":         false,
	"level":      false,
	"tree":       false,
	"deleted_at": false,
}

var defaultQuerySwitch = map[string]bool{
	"level":      false,
	"tree":       false,
	"deleted_at": false,
}

var defaultSort = map[string]bool{
	"id":   true,
	"sort": true,
}

var defaultTreeFields = []string{"pid", "level", "tree"}

// defaultTenantFields 多租户归属字段（GoName）
// 这些字段由 hook.SaveTenant 依据上下文自动维护，需进入新增/修改字段白名单，
// 但不参与前端表单展示与提交。
//
// Deprecated: 归属列判定统一走 IsOwnerColumn / OwnerColumnPolicy（按物理列名），
// 本变量仅保留给旧代码与测试引用，新代码不得再据此判断。
var defaultTenantFields = []string{"TenantId", "MerchantId", "UserId", "AccountId"}

// DataScope 数据归属域（与 08-codegen-data-scope.md §3.1 三域模型对应）。
type DataScope string

const (
	// DataScopePlatform 平台统一维护的共享数据，无归属列，需平台守卫。
	DataScopePlatform DataScope = "platform"
	// DataScopeTenant 租户内业务数据，归属 tenant_id（可叠加 merchant_id/user_id）。
	DataScopeTenant DataScope = "tenant"
	// DataScopeAccount 跨租户属于全局账号的个人数据，归属 account_id。
	DataScopeAccount DataScope = "account"
)

// Surface 生成产物输出面。用于区分「提交类」与「展示类」的归属列策略。
type Surface string

const (
	// L1 提交类：可被前端提交或误导查询，必须恒不出现。
	SurfaceState      Surface = "state"      // model.ts 的 State 类
	SurfaceRules      Surface = "rules"      // model.ts 的表单校验规则
	SurfaceEditForm   Surface = "editForm"   // edit.vue 表单
	SurfaceSearchForm Surface = "searchForm" // model.ts 的 schemas 搜索项
	SurfaceListInp    Surface = "listInp"    // 后端 ListInp 查询入参

	// L2 展示类：默认隐藏，可由平台身份显式开启。
	SurfaceListColumns Surface = "listColumns" // 表格列
	SurfaceViewItem    Surface = "viewItem"    // 详情页
	SurfaceExportModel Surface = "exportModel" // 导出模型
	SurfaceListModel   Surface = "listModel"   // 列表返回模型
)

// OwnerPolicy 归属列在某输出面上的处理策略。
type OwnerPolicy int

const (
	// OwnerHidden 不生成该列。
	OwnerHidden OwnerPolicy = iota
	// OwnerPlatformOnly 生成但仅平台身份可见（带 isPlatformView 守卫）。
	OwnerPlatformOnly
)

// ownershipColumns 归属列定义：域 → 物理列名。
//
// 生成期（input 白名单、web 渲染、详情、导出）与测试共用，避免
// 「后端白名单」与「前端隐藏」两处漂移。
//
// 注意：created_by/updated_by/deleted_by 不在此列——它们是 FilterAuth 的数据权限
// 识别字段，放进归属列会被误隐藏，导致数据权限在界面上不可见。
var ownershipColumns = map[DataScope][]string{
	DataScopeTenant:  {"tenant_id", "merchant_id", "user_id"},
	DataScopeAccount: {"account_id"},
}

// IsOwnerColumn 判断某物理列是否属于指定归属域的归属列。
//
// scope 为空时按「任一域的归属列」判定，用于尚未声明域的旧配置兼容。
func IsOwnerColumn(scope DataScope, columnName string) bool {
	if columnName == "" {
		return false
	}
	if enabled, ok := ownershipColumns[scope]; ok {
		return gstr.InArray(enabled, columnName)
	}
	for _, cols := range ownershipColumns {
		if gstr.InArray(cols, columnName) {
			return true
		}
	}
	return false
}

// OwnerColumnPolicy 归属列在指定输出面的策略。
//
// 目前 L1 与 L2 的实现都是 OwnerHidden（不生成），差别在于 L2 允许后续通过
// 「平台可见」开关生成 OwnerPlatformOnly 版本。保留该枚举是为了让调用方按语义
// 判断，而不是散落 if 条件。
func OwnerColumnPolicy(scope DataScope, surface Surface) OwnerPolicy {
	switch surface {
	case SurfaceState, SurfaceRules, SurfaceEditForm, SurfaceSearchForm, SurfaceListInp:
		// 提交类：无论什么域都不得出现，归属只能由服务端写入。
		return OwnerHidden
	case SurfaceListColumns, SurfaceViewItem, SurfaceExportModel, SurfaceListModel:
		// 展示类：默认隐藏。平台可见开关当前未接入生成选项，故仍返回 OwnerHidden。
		return OwnerHidden
	default:
		return OwnerHidden
	}
}

// hideOwnerColumn 渲染层统一判定：该字段在指定输出面是否应跳过。
//
// 单点入口，所有输出面必须调用它，禁止各处自行比较列名（否则会重演
// 「后端隐藏、前端泄漏」）。
func hideOwnerColumn(scope DataScope, surface Surface, field *sysin.GenCodesColumnListModel) bool {
	if field == nil {
		return false
	}
	if !IsOwnerColumn(scope, field.Name) {
		return false
	}
	return OwnerColumnPolicy(scope, surface) == OwnerHidden
}

// 默认表单验证映射 物理类型命名识别
var defaultFormRoleMap = map[string]string{
	"mobile":    FormRolePhone,
	"qq":        FormRoleQq,
	"email":     FormRoleEmail,
	"id_card":   FormRoleIdCard,
	"bank_card": FormRoleBankCard,
	"password":  FormRolePassword,
	"pass":      FormRolePassword,
	"price":     FormRoleAmount,
}

// 默认查询条件映射 go类型识别
var defaultWhereModeMap = map[string]string{
	GoTypeString:      WhereModeLike,
	GoTypeDate:        WhereModeEq,
	GoTypeDatetime:    WhereModeEq,
	GoTypeInt:         WhereModeEq,
	GoTypeUint:        WhereModeEq,
	GoTypeInt64:       WhereModeEq,
	GoTypeUint64:      WhereModeEq,
	GoTypeIntSlice:    WhereModeIn,
	GoTypeInt64Slice:  WhereModeIn,
	GoTypeUint64Slice: WhereModeIn,
	GoTypeFloat32:     WhereModeEq,
	GoTypeFloat64:     WhereModeEq,
	GoTypeBytes:       WhereModeEq,
	GoTypeTime:        WhereModeEq,
	GoTypeGTime:       WhereModeEq,
	GoTypeJson:        WhereModeJsonContains,
}

// setDefault 设置默认属性
func setDefault(field *sysin.GenCodesColumnListModel) {
	setDefaultEdit(field)

	setDefaultFormMode(field)

	setDefaultFormRole(field)

	setDefaultDictType(field)

	setDefaultList(field)

	setDefaultExport(field)

	setDefaultQuery(field)

	setDefaultQueryWhere(field)

	setDefaultValue(field)

	if field.IsAllowNull == "NO" {
		field.Required = true
	}

	if IsIndexUNI(field.Index) {
		field.Unique = true
	}

	if df, ok := defaultSort[field.Name]; ok {
		field.IsSort = df
	}

	// 列无数据库注释时，用内置中文名兜底，而不是把技术列名（如 created_at、
	// user_id）直接当标签展示给最终用户。只在建表时漏写 COMMENT 的场景生效；
	// 有注释的列一律以注释为准，不会被覆盖。
	if field.Dc == "" {
		if label, ok := builtinColumnLabels[field.Name]; ok {
			field.Dc = label
		} else {
			field.Dc = field.Name
		}
	}
}

// normalizeEmptyColumnLabels 为「Dc 仍是技术列名」的字段补中文显示名。
//
// 场景：前端把生成配置存进 hg_sys_gen_codes.master_columns 后，重新生成时
// 直接复用该配置、不重跑 setDefault。旧配置里的 Dc 若等于列名（建表时漏写
// COMMENT 导致），重新生成仍会产出英文标签。
//
// 只处理 Dc 为空或等于列名的字段：用户显式改过的显示名（如把 name 改成
// 「商品名」）不受影响。
func normalizeEmptyColumnLabels(fields []*sysin.GenCodesColumnListModel) {
	for _, f := range fields {
		if f == nil {
			continue
		}
		if f.Dc != "" && f.Dc != f.Name {
			continue // 已有人工设置的显示名，保留
		}
		if label, ok := builtinColumnLabels[f.Name]; ok {
			f.Dc = label
		}
	}
}

// builtinColumnLabels 常见技术字段的内置中文名。
//
// 背景：生成器的 Dc（字段显示名）直接取数据库列注释，缺注释时回落为列名。
// 而 id/created_at/status 这类约定字段几乎每张表都有，漏写 COMMENT 时
// 后台列表与表单会出现满屏英文列名，对最终用户不可读。
//
// 只收录「语义唯一、无歧义」的约定字段；业务字段（如 name、price）语义
// 因表而异，不做猜测，仍要求建表时写注释。
var builtinColumnLabels = map[string]string{
	"id":          "ID",
	"created_at":  "创建时间",
	"updated_at":  "更新时间",
	"deleted_at":  "删除时间",
	"created_by":  "创建者",
	"updated_by":  "更新者",
	"deleted_by":  "删除者",
	"status":      "状态",
	"sort":        "排序",
	"remark":      "备注",
	"tenant_id":   "租户ID",
	"merchant_id": "商户ID",
	"user_id":     "用户ID",
	"account_id":  "账号ID",
}

// setDefaultEdit 设置默认编辑
func setDefaultEdit(field *sysin.GenCodesColumnListModel) {
	field.IsEdit = true

	if IsIndexPK(field.Index) {
		field.IsEdit = false
		return
	}

	if df, ok := defaultEditFields[field.Name]; ok {
		field.IsEdit = df
	}

	if df, ok := defaultEditSwitch[field.Name]; ok {
		field.IsEdit = df
	}
}

// setDefaultFormMode 设置默认表单组件
func setDefaultFormMode(field *sysin.GenCodesColumnListModel) {
	field.FormMode = FormModeInput
	if df, ok := defaultFormModeMap[field.TsType]; ok {
		field.FormMode = df
	}

	if gstr.HasSuffix(field.GoName, "Status") && IsNumberType(field.GoType) {
		field.FormMode = FormModeSelect
		return
	}

	if field.GoName == "CreatedAt" {
		field.FormMode = FormModeTimeRange
		return
	}

	if (field.GoName == "ProvinceId" || field.GoName == "CityId") && IsNumberType(field.GoType) {
		field.FormMode = FormModeCitySelector
		return
	}

	if field.DataType == "datetime" || field.DataType == "timestamp" || field.DataType == "timestamptz" {
		field.FormMode = FormModeTime
		return
	}

	if field.DataType == "date" {
		field.FormMode = FormModeDate
		return
	}

	if field.GoType == GoTypeString && field.Length >= 256 && field.Length <= 512 {
		field.FormMode = FormModeInputTextarea
		return
	}

	if field.GoType == GoTypeString && field.Length > 512 {
		field.FormMode = FormModeInputEditor
		return
	}
}

// setDefaultFormRole 设置默认表单验证
func setDefaultFormRole(field *sysin.GenCodesColumnListModel) {
	field.FormRole = FormRoleNone

	switch field.GoType {
	case GoTypeUint, GoTypeUint64:
		field.FormRole = FormRoleNum
		return
	}

	if df, ok := defaultFormRoleMap[field.Name]; ok {
		field.FormRole = df
	}
}

// setDefaultDictType 设置默认字典类型
func setDefaultDictType(field *sysin.GenCodesColumnListModel) {
	if gstr.HasSuffix(field.GoName, "Status") && IsNumberType(field.GoType) {
		field.DictType = 3 // 默认系统状态ID
		return
	}
}

// setDefaultList 设置默认列表
func setDefaultList(field *sysin.GenCodesColumnListModel) {
	field.IsList = true
	switch field.GoType {
	case GoTypeIntSlice, GoTypeInt64Slice, GoTypeUint64Slice, GoTypeBytes, GoTypeJson:
		field.IsList = false
		return
	}

	if field.Length >= 500 {
		field.IsList = false
		return
	}

	if df, ok := defaultListSwitch[field.Name]; ok {
		field.IsList = df
	}
}

// setDefaultExport 设置默认导出
func setDefaultExport(field *sysin.GenCodesColumnListModel) {
	field.IsExport = true
	switch field.GoType {
	case GoTypeIntSlice, GoTypeInt64Slice, GoTypeUint64Slice, GoTypeBytes, GoTypeJson:
		field.IsExport = false
		return
	}

	if field.Length >= 500 {
		field.IsExport = false
		return
	}

	if df, ok := defaultExportSwitch[field.Name]; ok {
		field.IsExport = df
	}
}

// setDefaultQuery 设置默认查询
func setDefaultQuery(field *sysin.GenCodesColumnListModel) {
	// 默认不查询，再按下列规则放开。
	//
	// 设计取舍：主键 id 不进搜索区——自增 ID 对使用者没有检索价值，
	// 出现在搜索栏既占位也容易误导；其余可检索字段默认全部放开，
	// 让搜索区默认提供尽量多的查询条件。
	field.IsQuery = false

	// 主键（含 id）不参与查询
	if IsIndexPK(field.Index) {
		return
	}

	// 显式关掉的字段（树等级、关系树、软删时间等内部字段）不参与查询
	if df, ok := defaultQuerySwitch[field.Name]; ok && !df {
		return
	}

	// 归属列（tenant_id/merchant_id/user_id/account_id）由服务端按上下文
	// 维护，前端不展示也不提交，绝不能出现在搜索条件里。
	// 若放开会生成 in.TenantId 之类的入参引用，而归属列又被前端隐藏，
	// 结果就是 ListInp 里有字段、页面上没有输入框，甚至编译失败。
	if IsOwnerColumn("", field.Name) {
		return
	}

	// 复杂类型不适合做等值/模糊查询
	switch field.GoType {
	case GoTypeJson, GoTypeIntSlice, GoTypeInt64Slice, GoTypeUint64Slice, GoTypeBytes:
		return
	}

	// 长文本（富文本/大字段）不作为查询条件，避免生成无意义的模糊匹配
	if field.Length >= 500 {
		return
	}

	field.IsQuery = true
}

// setDefaultQueryWhere 设置默认查询条件
func setDefaultQueryWhere(field *sysin.GenCodesColumnListModel) {
	field.QueryWhere = WhereModeEq

	if field.GoName == "CreatedAt" {
		field.QueryWhere = WhereModeBetween
		return
	}

	if field.Length >= 500 {
		field.QueryWhere = WhereModeLikeAll
		return
	}

	if df, ok := defaultWhereModeMap[field.GoType]; ok {
		field.QueryWhere = df
	}
}

// setDefaultValue 设置默认value
func setDefaultValue(field *sysin.GenCodesColumnListModel) {
	var value interface{}
	if field.DefaultValue == nil {
		switch field.GoType {
		case GoTypeString, GoTypeBytes, GoTypeDate, GoTypeDatetime, GoTypeTime, GoTypeGTime:
			value = ""
		case GoTypeIntSlice, GoTypeInt64Slice, GoTypeUint64Slice, GoTypeJson:
			value = nil
		case GoTypeInt, GoTypeUint, GoTypeInt64, GoTypeUint64:
			value = 0
		case GoTypeBool:
			value = false
		}
	} else {
		value = consts.ConvType(field.DefaultValue, field.GoType)
	}

	// 时间类型不做默认值处理
	if field.GoType == GoTypeGTime {
		value = ""
	}

	field.DefaultValue = value
}
