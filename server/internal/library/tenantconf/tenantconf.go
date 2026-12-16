// Package tenantconf 租户级配置读取
//
// 多租户 P3：让租户覆盖属于自己业务展示的配置项（站点名称、Logo、主题等），
// 同时保证含密钥的进程级配置不被租户改写。
//
// 设计要点（对应实施清单 P3-4）：
//  1. 生效配置 = 平台默认（tenant_id=0） + 本租户覆盖，同键以租户值优先。
//     租户无需复制整套配置，只覆盖关心的几项即可。
//  2. 仅白名单内的键允许租户覆盖。支付、短信、邮件、存储、微信等含密钥的配置
//     会灌入进程级全局单例（payment/sms/storager/wechat），一旦按租户覆盖就会
//     被最后一个访问的租户污染，造成跨租户串用凭据，故一律只读平台值。
//  3. 缓存键必须带 tenant_id，否则不同租户会互相读到对方的缓存。
package tenantconf

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcache"

	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
)

// cache 生效配置缓存。使用独立实例，避免与业务缓存互相干扰。
var cache = gcache.New()

// overridableKeys 允许租户覆盖的配置键白名单。
//
// 只放业务展示类：改了不影响其他租户，也不进入进程级全局单例。
// 刻意排除：
//   - basicSystemOpen / basicWsAddr / basicDomain：站点运行开关与地址，属平台运维范畴
//   - pay* / sms* / smtp* / upload* / wechat* / geo* / login* / cash*：含密钥或驱动全局单例
var overridableKeys = map[string]struct{}{
	"basicName":      {},
	"basicLogo":      {},
	"basicCopyright": {},
	"basicIcpCode":   {},
	"basicCloseText": {},
	"themeAppTheme":  {},
	"themeDarkTheme": {},
	"themeNavTheme":  {},
	// UPG-UX1：纯前端布局展示键（按 Scoped Goal 授权追加，仅影响租户自身界面外观）
	"themeNavMode":          {},
	"themeHeaderFixed":      {},
	"themeHeaderReload":     {},
	"themeMultiTabsShow":    {},
	"themeMultiTabsFixed":   {},
	"themeCrumbsShow":       {},
	"themeCrumbsShowIcon":   {},
	"themeIsPageAnimate":    {},
	"themePageAnimateType":  {},
}

// IsOverridable 判断某配置键是否允许租户覆盖。
func IsOverridable(key string) bool {
	_, ok := overridableKeys[key]
	return ok
}

// OverridableKeys 返回允许租户覆盖的键列表（供前端渲染可编辑项）。
func OverridableKeys() []string {
	keys := make([]string, 0, len(overridableKeys))
	for k := range overridableKeys {
		keys = append(keys, k)
	}
	return keys
}

const (
	cachePrefix = "tenantconf:effective:"
	cacheTTL    = 60 * time.Second // 配置改动会主动失效，TTL 只作兜底
)

func cacheKey(tenantId int64, group string) string {
	return cachePrefix + strconv.FormatInt(tenantId, 10) + ":" + group
}

// Invalidate 失效生效配置缓存（**仅本进程**）。
// 租户保存配置后传本租户 ID；平台修改默认值时传 0，
// 此时所有租户的合并结果都可能变化，故清空本前缀下全部缓存。
//
// 集群一致性（G-11）：本函数不发布消息，广播由逻辑层负责
// （UpdateConfigByGroup 成功后发布 consts.ClusterSyncSysconfig，
// 各节点 sSysConfig.ClusterSync 收到后调用本函数传 0 全清）。
// 订阅端不再广播，避免回环。
func Invalidate(ctx context.Context, tenantId int64) {
	keys, err := cache.KeyStrings(ctx)
	if err != nil {
		return
	}
	prefix := cachePrefix
	if tenantId != 0 {
		prefix = cachePrefix + strconv.FormatInt(tenantId, 10) + ":"
	}
	for _, k := range keys {
		if strings.HasPrefix(k, prefix) {
			_, _ = cache.Remove(ctx, k)
		}
	}
}

// currentTenantId 解析当前身份的租户归属。
// 平台身份与无身份（系统任务/队列）均按平台默认处理；
// 非平台身份缺租户时返回错误，不猜测归属也不回退平台默认（fail-closed）。
// 平台超管代管某租户时按目标租户解析，使配置/字典与代管视图一致（G-07）。
func currentTenantId(ctx context.Context) (int64, error) {
	// 无 model.Context（启动引导、定时任务、队列消费者）视为平台默认，不 panic。
	if c := contexts.Get(ctx); c == nil || c.User == nil {
		return 0, nil
	}
	if contexts.IsCompanyDept(ctx) {
		return contexts.GetViewTenantId(ctx), nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return 0, gerror.New("当前身份缺少租户信息，无法读取租户配置")
	}
	return tenantId, nil
}

// queryRows 按租户范围读取指定分组的配置行。
//
// 必须显式放开自动租户过滤再自行限定范围：默认过滤只放行本租户行，
// 会把平台默认行（tenant_id=0）一并滤掉，导致租户读到空配置。
// 显式 WHERE/IN 条件可被 Select 兜底审计识别，不会误报绕过。
func queryRows(ctx context.Context, tenantId int64, group string) ([]*entity.SysConfig, error) {
	cols := dao.SysConfig.Columns()
	m := handler.Model(dao.SysConfig.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(cols.Id, cols.Key, cols.Group, cols.Value, cols.Type, cols.TenantId).
		Where(cols.Group, group)

	if tenantId == 0 {
		m = m.Where(cols.TenantId, 0)
	} else {
		m = m.WhereIn(cols.TenantId, []int64{0, tenantId}).OrderAsc(cols.TenantId)
	}

	var rows []*entity.SysConfig
	if err := m.Scan(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// mergeRows 合并平台默认与租户覆盖行，同键取租户值。
// 非白名单键即使存在租户行也不采纳，防止越权覆盖进程级配置。
func mergeRows(rows []*entity.SysConfig) []*entity.SysConfig {
	index := make(map[string]int, len(rows))
	out := make([]*entity.SysConfig, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		pos, ok := index[row.Key]
		if !ok {
			index[row.Key] = len(out)
			out = append(out, row)
			continue
		}
		if out[pos].TenantId == 0 && row.TenantId != 0 && IsOverridable(row.Key) {
			out[pos] = row
		}
	}
	return out
}

// EffectiveRows 返回当前身份在指定分组下生效的配置行（平台默认 + 本租户覆盖）。
// 供管理界面与按请求读取的配置使用。
func EffectiveRows(ctx context.Context, group string) ([]*entity.SysConfig, error) {
	if group == "" {
		return nil, gerror.New("分组不能为空")
	}
	tenantId, err := currentTenantId(ctx)
	if err != nil {
		return nil, err
	}

	// 平台身份没有覆盖行，直接返回平台默认，不占用缓存
	if tenantId == 0 {
		return queryRows(ctx, 0, group)
	}

	key := cacheKey(tenantId, group)
	if v, err := cache.Get(ctx, key); err == nil && v != nil && !v.IsEmpty() {
		if cached, ok := v.Val().([]*entity.SysConfig); ok {
			return cached, nil
		}
	}

	rows, err := queryRows(ctx, tenantId, group)
	if err != nil {
		return nil, err
	}
	merged := mergeRows(rows)
	_ = cache.Set(ctx, key, merged, cacheTTL)
	return merged, nil
}

// PlatformRows 只读平台默认配置（tenant_id=0）。
//
// 供灌入进程级全局单例的加载器使用（微信/支付/存储/短信）：
// 这些配置必须始终取平台值，若走 EffectiveRows，租户请求就会把租户值
// 写进全局单例，污染其他租户。白名单之外再加这道显式防线。
func PlatformRows(ctx context.Context, group string) ([]*entity.SysConfig, error) {
	if group == "" {
		return nil, gerror.New("分组不能为空")
	}
	return queryRows(ctx, 0, group)
}

// EnsureTenantOverride 确保租户拥有可覆盖键的自有配置行，返回键到行 ID 的映射。
//
// 租户首次修改某展示项时，从平台默认行复制出一条归属本租户的行；
// 已存在则直接复用。非白名单键返回错误，避免租户写入进程级配置。
// 调用方需在事务内执行，并在成功后调用 Invalidate。
func EnsureTenantOverride(ctx context.Context, tenantId int64, keys []string) (map[string]int64, error) {
	if tenantId <= 0 {
		return nil, gerror.New("租户ID无效，不能创建租户配置")
	}
	if len(keys) == 0 {
		return map[string]int64{}, nil
	}
	for _, k := range keys {
		if !IsOverridable(k) {
			return nil, gerror.Newf("配置项[%v]属于平台统一配置，不支持租户单独设置", k)
		}
	}

	cols := dao.SysConfig.Columns()
	var rows []*entity.SysConfig
	if err := handler.Model(dao.SysConfig.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		WhereIn(cols.Key, keys).
		WhereIn(cols.TenantId, []int64{0, tenantId}).
		Scan(&rows); err != nil {
		return nil, err
	}

	var (
		platform = make(map[string]*entity.SysConfig, len(keys))
		owned    = make(map[string]int64, len(keys))
	)
	for _, row := range rows {
		if row == nil {
			continue
		}
		if row.TenantId == tenantId {
			owned[row.Key] = row.Id
			continue
		}
		if row.TenantId == 0 {
			platform[row.Key] = row
		}
	}

	for _, k := range keys {
		if _, ok := owned[k]; ok {
			continue
		}
		src, ok := platform[k]
		if !ok {
			return nil, gerror.Newf("配置项[%v]在平台默认配置中不存在，无法为租户创建覆盖", k)
		}
		id, err := dao.SysConfig.Ctx(ctx).Data(gdb.Map{
			cols.TenantId:     tenantId,
			cols.Group:        src.Group,
			cols.Key:          src.Key,
			cols.Name:         src.Name,
			cols.Value:        src.Value,
			cols.DefaultValue: src.DefaultValue,
			cols.Type:         src.Type,
			cols.Sort:         src.Sort,
			cols.Tip:          src.Tip,
			cols.IsDefault:    src.IsDefault,
			cols.Status:       src.Status,
		}).InsertAndGetId()
		if err != nil {
			return nil, err
		}
		owned[k] = id
	}
	return owned, nil
}
