package aikit

import (
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
)

// 实体命名规则，与 sysin.genFilter 保持一致。
var crudVarNameRe = regexp.MustCompile(`^[a-zA-Z]\w{1,23}$`)

// addonTablePrefixRe 插件表前缀，如 addon_blog_（与代码生成器网页版一致）。
var addonTablePrefixRe = regexp.MustCompile(`addon_\w+_`)

// CrudGenSpec gen crud 参数（纯数据，不依赖 HTTP / 数据库）。
type CrudGenSpec struct {
	Table       string // 数据库表名
	Scope       string // 归属域 platform/tenant/account，空值由表结构推断
	Type        string // curd/tree，默认 curd
	Addon       string // 插件名，非空时使用插件模板
	VarName     string // 实体命名，空值由表名推导
	Title       string // 菜单标题，空值取实体名
	Db          string // 数据库分组，默认 default
	GenTemplate int    // 模板索引，由 SelectCrudTemplateIndex 计算
}

// DeriveTableNames 由表名推导 DAO 名与默认实体名（与网页版 TableSelect 同源）。
//
// tablePrefix 为数据库表前缀（来自 database 配置），插件表还会额外去掉 addon_<name>_。
func DeriveTableNames(table, tablePrefix, addon string) (daoName, varName string, err error) {
	table = gstr.Trim(table)
	if table == "" {
		return "", "", gerror.New("表名不能为空")
	}
	base := table
	if tablePrefix != "" {
		base = strings.TrimPrefix(base, tablePrefix)
	}
	if base == "" {
		return "", "", gerror.Newf("表名 %q 去掉前缀 %q 后为空，请检查数据库前缀配置", table, tablePrefix)
	}
	daoName = gstr.CaseCamel(base)
	varName = daoName
	if addon != "" {
		varName = gstr.CaseCamel(addonTablePrefixRe.ReplaceAllString(base, ""))
	}
	if daoName == "" || varName == "" {
		return "", "", gerror.Newf("无法从表名 %q 推导 DAO/实体名，请使用 --var-name 指定", table)
	}
	return daoName, varName, nil
}

// SelectCrudTemplateIndex 按是否插件选择 CRUD 模板索引（0 主模块 / 1 插件）。
func SelectCrudTemplateIndex(templates []*model.GenerateAppCrudTemplate, isAddon bool) (int, error) {
	for i, tpl := range templates {
		if tpl != nil && tpl.IsAddon == isAddon {
			return i, nil
		}
	}
	kind := "主模块"
	if isAddon {
		kind = "插件"
	}
	return -1, gerror.Newf("hggen 配置中未找到%s CRUD 模板（application.crud.templates）", kind)
}

// BuildCrudGenCodes 在内存中构造生成配置，不写 hg_sys_gen_codes。
//
// 仅产出 entity.SysGenCodes；字段读取（MasterColumns）与预览/落盘由调用方复用
// hggen.TableColumns / hggen.Preview / hggen.Build 完成。
func BuildCrudGenCodes(in CrudGenSpec, tablePrefix string) (*entity.SysGenCodes, error) {
	table := gstr.Trim(in.Table)
	if table == "" {
		return nil, gerror.New("--table 不能为空")
	}

	genType := consts.GenCodesTypeCurd
	switch strings.ToLower(gstr.Trim(in.Type)) {
	case "", "curd":
		genType = consts.GenCodesTypeCurd
	case "tree":
		genType = consts.GenCodesTypeTree
	default:
		return nil, gerror.Newf("--type 不合法：%q，仅支持 curd/tree", in.Type)
	}

	db := gstr.Trim(in.Db)
	if db == "" {
		db = "default"
	}

	scope := strings.ToLower(gstr.Trim(in.Scope))
	switch scope {
	case "", consts.ModuleScopePlatform, consts.ModuleScopeTenant, consts.ModuleScopeAccount:
	default:
		return nil, gerror.Newf("--scope 不合法：%q，仅支持 platform/tenant/account（留空按表结构推断）", in.Scope)
	}

	addon := gstr.Trim(in.Addon)
	daoName, defVarName, err := DeriveTableNames(table, tablePrefix, addon)
	if err != nil {
		return nil, err
	}

	varName := gstr.Trim(in.VarName)
	if varName == "" {
		varName = defVarName
	}
	if !crudVarNameRe.MatchString(varName) {
		return nil, gerror.Newf("实体命名 %q 格式不正确：字母开头，仅字母/数字/下划线，长度 2~24", varName)
	}

	title := gstr.Trim(in.Title)
	if title == "" {
		title = varName
	}

	options := g.Map{
		"headOps":   []string{"add", "batchDel", "export"},
		"columnOps": []string{"edit", "del", "view", "status", "check"},
		"autoOps":   []string{"genMenuPermissions", "runDao", "runService"},
		"join":      []any{},
		"menu": g.Map{
			"pid":  0,
			"icon": "MenuOutlined",
			"sort": 0,
		},
		"tree": g.Map{
			"titleColumn": nil,
			"styleType":   consts.GenCodesTreeStyleTypeNormal,
		},
		"funcDict": g.Map{
			"valueColumn": nil,
			"labelColumn": nil,
		},
		"presetStep": g.Map{
			"formGridCols": 1,
		},
		"dataScope": scope,
	}

	codes := &entity.SysGenCodes{
		GenType:      genType,
		GenTemplate:  in.GenTemplate,
		VarName:      varName,
		Options:      gjson.New(options),
		DbName:       db,
		TableName:    table,
		TableComment: title,
		DaoName:      daoName,
		AddonName:    addon,
	}
	return codes, nil
}
