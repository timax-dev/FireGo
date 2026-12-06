// 租户级字典读取：平台默认 + 租户覆盖。
//
// 与配置项的「按键覆盖」不同，字典采用「整类覆盖」语义：
// 某字典类型只要租户维护了自己的数据行，就整套使用租户的，不与平台默认混合。
// 逐条混合会让同一枚举里出现语义不一致的选项（例如平台状态码与租户状态码混排），
// 整类替换更可预期，也便于租户完整维护自己的枚举。
//
// 可见范围条件直接下推到 SQL，保证分页与计数仍在数据库内完成。

package tenantconf

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm/handler"
)

// overrideScope 给查询加上「平台默认 + 本租户覆盖」的可见范围。
//
// overridden 为本租户已自行维护的字典类型标识：这些类型不再回退平台默认行。
// 必须配合 SkipFilterTenant 使用——默认过滤只放行本租户行，会滤掉平台默认行。
// 生成的 SQL 含 tenant_id 比较条件，可被 Select 兜底审计正确识别。
func overrideScope(m *gdb.Model, tenantId int64, typeCol string, overridden []string) *gdb.Model {
	if tenantId == 0 {
		return m.Where("tenant_id", 0)
	}
	if len(overridden) == 0 {
		return m.WhereIn("tenant_id", []int64{0, tenantId})
	}
	// 必须自带外层括号：gf 不会为原始条件字符串自动加括号，
	// 缺少括号时 OR 会与调用方后续追加的 AND 条件错误结合，导致越权读到全部平台行。
	return m.Where("((tenant_id = ? AND "+typeCol+" NOT IN (?)) OR tenant_id = ?)", 0, overridden, tenantId)
}

// distinctTypes 查询本租户在指定表中已自行维护的字典类型标识。
func distinctTypes(ctx context.Context, table, typeCol, tenantCol string, tenantId int64) ([]string, error) {
	vals, err := handler.Model(g.DB().Model(table).Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(typeCol).
		Where(tenantCol, tenantId).
		Group(typeCol).
		Array()
	if err != nil {
		return nil, err
	}
	return g.NewVar(vals).Strings(), nil
}

// DictTypeModel 返回字典类型的可见范围查询入口（平台默认 + 租户覆盖）。
// 调用方在其上继续追加业务过滤条件。
func DictTypeModel(ctx context.Context) (*gdb.Model, error) {
	tenantId, err := currentTenantId(ctx)
	if err != nil {
		return nil, err
	}
	cols := dao.SysDictType.Columns()
	m := handler.Model(dao.SysDictType.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true})

	var overridden []string
	if tenantId > 0 {
		overridden, err = distinctTypes(ctx, dao.SysDictType.Table(), cols.Type, cols.TenantId, tenantId)
		if err != nil {
			return nil, err
		}
	}
	return overrideScope(m, tenantId, cols.Type, overridden), nil
}

// DictDataModel 返回字典数据的可见范围查询入口（平台默认 + 租户整类覆盖）。
func DictDataModel(ctx context.Context) (*gdb.Model, error) {
	tenantId, err := currentTenantId(ctx)
	if err != nil {
		return nil, err
	}
	cols := dao.SysDictData.Columns()
	m := handler.Model(dao.SysDictData.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true})

	var overridden []string
	if tenantId > 0 {
		overridden, err = distinctTypes(ctx, dao.SysDictData.Table(), cols.Type, cols.TenantId, tenantId)
		if err != nil {
			return nil, err
		}
	}
	return overrideScope(m, tenantId, cols.Type, overridden), nil
}
