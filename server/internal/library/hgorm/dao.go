// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

// dao.
import (
	"context"
	"fmt"
	"strings"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/utility/convert"
	"hotgo/utility/db"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

type daoInstance interface {
	Table() string
	Ctx(ctx context.Context) *gdb.Model
}

// Join 关联表属性
type Join struct {
	Dao    daoInstance                // 关联表dao实例
	Alias  string                     // 别名
	fields map[string]*gdb.TableField // 表字段列表
}

func LeftJoin(m *gdb.Model, masterTable, masterField, joinTable, alias, onField string) *gdb.Model {
	return m.LeftJoin(GenJoinOnRelation(masterTable, masterField, joinTable, alias, onField)...)
}

// GenJoinOnRelation 生成关联表关联条件
func GenJoinOnRelation(masterTable, masterField, joinTable, alias, onField string) []string {
	q := db.GetQuoteChar()
	relation := fmt.Sprintf("%s%s%s.%s%s%s = %s%s%s.%s%s%s", q, alias, q, q, onField, q, q, masterTable, q, q, masterField, q)
	return []string{joinTable, alias, relation}
}

func JoinFields(ctx context.Context, entity interface{}, dao daoInstance, as string) (fs string) {
	entityFs, err := convert.GetEntityFieldTags(entity)
	if err != nil {
		return
	}

	if len(entityFs) == 0 {
		return ""
	}

	fields, err := dao.Ctx(ctx).TableFields(dao.Table())
	if err != nil {
		return
	}

	var columns []string
	for _, v := range entityFs {
		if !gstr.HasPrefix(v, as) {
			continue
		}

		field := gstr.CaseSnakeFirstUpper(gstr.StrEx(v, as))
		if _, ok := fields[field]; ok {
			columns = append(columns, db.QuoteFieldAs(dao.Table(), field, v))
		}
	}

	if len(columns) > 0 {
		return gstr.Implode(",", convert.UniqueSlice(columns))
	}
	return
}

// GenJoinSelect 生成关联表select
// 这里会将实体中的字段驼峰转为下划线于数据库进行匹配，意味着数据库字段必须全部是小写字母+下划线的格式
func GenJoinSelect(ctx context.Context, entity interface{}, dao daoInstance, joins []*Join) (allFields string, err error) {
	var tmpFields []string
	if len(joins) == 0 {
		err = gerror.New("JoinFields joins len = 0")
		return
	}

	for _, v := range joins {
		v.fields, err = v.Dao.Ctx(ctx).TableFields(v.Dao.Table())
		if err != nil {
			return
		}
	}

	masterFields, err := dao.Ctx(ctx).TableFields(dao.Table())
	if err != nil {
		return
	}

	entityFields, err := convert.GetEntityFieldTags(entity)
	if err != nil {
		return
	}

	if len(entityFields) == 0 {
		return "*", nil
	}

	// 是否为关联表字段
	getJoinAttribute := func(field string) (*Join, string) {
		for _, v := range joins {
			if gstr.HasPrefix(field, v.Alias) {
				return v, gstr.CaseSnakeFirstUpper(gstr.StrEx(field, v.Alias))
			}
		}
		return nil, ""
	}

	for _, field := range entityFields {
		// 关联表
		jd, joinField := getJoinAttribute(field)
		if jd != nil {
			if _, ok := jd.fields[joinField]; ok {
				tmpFields = append(tmpFields, db.QuoteFieldAs(jd.Alias, joinField, field))
				continue
			}
		}

		// 主表
		originalField := gstr.CaseSnakeFirstUpper(field)
		if _, ok := masterFields[originalField]; ok {
			tmpFields = append(tmpFields, db.QuoteField(dao.Table(), originalField))
			continue
		}
	}
	return gstr.Implode(",", convert.UniqueSlice(tmpFields)), nil
}

// GetPkField 获取dao实例中的主键名称
func GetPkField(ctx context.Context, dao daoInstance) (string, error) {
	fields, err := dao.Ctx(ctx).TableFields(dao.Table())
	if err != nil {
		return "", err
	}
	if len(fields) == 0 {
		return "", gerror.New("field not found")
	}

	for _, field := range fields {
		if strings.ToUpper(field.Key) == "PRI" {
			return field.Name, nil
		}
	}
	return "", gerror.New("no primary key")
}

// GetFieldsToSlice 获取dao实例中的所有字段
func GetFieldsToSlice(ctx context.Context, dao daoInstance) ([]string, error) {
	fields, err := dao.Ctx(ctx).TableFields(dao.Table())
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, gerror.New("field not found")
	}

	var keys []string
	for _, field := range fields {
		keys = append(keys, field.Name)
	}
	return keys, nil
}

// tenantUniqueScope 为唯一性校验追加租户边界。
//
// 租户判定口径与 handler.FilterTenant 保持一致（无身份放行、开关关闭放行、
// 表不含 tenant_id 放行），但**失败语义相反**：查询可以加 1=0 拒绝读取，
// 唯一性校验若加 1=0 会让 Exist() 返回 false 从而放行写入，属 fail-open，
// 因此这里元数据不可用或身份缺租户时必须返回错误以拒绝本次写入。
//
// 平台身份（company）的租户ID 为 0，校验落在平台默认行命名空间，
// 这样平台可以保有某 key，同时允许租户建立同名覆盖行，互不冲突。
func tenantUniqueScope(ctx context.Context, m *gdb.Model) (*gdb.Model, error) {
	identity := contexts.GetUser(ctx)
	// 无身份上下文属系统内部调用，保持全局校验（更严格的方向）
	if identity == nil {
		return m, nil
	}

	// 回滚开关：关闭后等同单租户行为
	if !GetTenantConfig(ctx).Enable {
		return m, nil
	}

	fields, err := TableFieldsSafe(m)
	if err != nil {
		return nil, gerror.Wrap(err, "校验唯一性时获取表字段元数据失败，已拒绝本次操作")
	}

	// 账号归属表（P8，MT-08 §5 R4）：唯一性边界为 account_id。
	//
	// 判定依据只用字段形态（含 account_id、不含 tenant_id），不依赖表名：
	// Model 未导出表名访问器，且「account_id 且无 tenant_id」本身就是账号归属域的
	// 建表约定（validateDataScope 强制校验），足以区分。
	//
	// 若仍按 tenant_id 校验，同一账号在不同租户可重复插入；
	// 而无 tenant_id 时原逻辑退化为全局校验，会把其他账号的行算作冲突。
	if gstr.InArray(fields, consts.AccountId) && !gstr.InArray(fields, consts.TenantId) {
		accountId := contexts.GetAccountId(ctx)
		if accountId <= 0 {
			return nil, gerror.Newf("校验唯一性时账号身份缺少账号ID，已拒绝本次操作: memberId=%v", identity.Id)
		}
		return m.Where(consts.AccountId, accountId), nil
	}

	// 不含 tenant_id 的表为平台共享数据（如租户主数据），唯一性保持全局
	if !gstr.InArray(fields, consts.TenantId) {
		return m, nil
	}

	// 不含 tenant_id 的表为平台共享数据（如租户主数据），唯一性保持全局
	if !gstr.InArray(fields, consts.TenantId) {
		return m, nil
	}

	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 && !contexts.IsCompanyDept(ctx) {
		return nil, gerror.Newf("校验唯一性时非平台身份缺少租户ID，已拒绝本次操作: memberId=%v deptType=%v",
			identity.Id, identity.DeptType)
	}

	return m.Where(consts.TenantId, tenantId), nil
}

// IsUnique 是否唯一
func IsUnique(ctx context.Context, dao daoInstance, where g.Map, message string, pkId ...interface{}) error {
	if len(where) == 0 {
		return gerror.New("where condition cannot be empty")
	}

	m := dao.Ctx(ctx).Where(where)

	// P3：唯一性校验必须与读取隔离同边界。角色 key、字典 type、配置 key 等已改为
	// 租户内唯一（uk_admin_role_tenant_key 等），若继续全局校验，租户就无法建立
	// 与平台默认行同名的覆盖行。此处只追加租户边界，不叠加商户/用户边界——
	// 用户名、编码这类业务唯一性是租户级的，而非商户级或用户级。
	m, err := tenantUniqueScope(ctx, m)
	if err != nil {
		return err
	}

	if len(pkId) > 0 {
		field, err := GetPkField(ctx, dao)
		if err != nil {
			return err
		}
		m = m.WhereNot(field, pkId[0])
	}

	exist, err := m.Exist()
	if err != nil {
		return err
	}

	if exist {
		if message == "" {
			for k := range where {
				message = fmt.Sprintf("in the table：%s, %v not uniqued", dao.Table(), where[k])
				break
			}
		}
		return gerror.New(message)
	}
	return nil
}

// FilterKeywordsWithOr 多条件关键词OR查询
func FilterKeywordsWithOr(m *gdb.Model, filterColumns map[string]string, keyword string) *gdb.Model {
	if filterColumns == nil || len(filterColumns) == 0 {
		return m
	}

	conditions := make([]string, 0)
	args := make([]interface{}, 0)

	for col, operator := range filterColumns {
		val := keyword
		var condition string
		switch operator {
		case "LIKE":
			condition = fmt.Sprintf("%s LIKE ?", col)
			val = "%" + keyword + "%"
		default:
			condition = fmt.Sprintf("%s = ?", col)
		}

		conditions = append(conditions, condition)
		args = append(args, val)
	}

	filter := fmt.Sprintf("(%s)", strings.Join(conditions, " OR "))
	return m.Where(filter, args...)
}
