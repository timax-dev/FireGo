// 租户主数据短时缓存（G-10：停用/到期中间件校验降本）。
//
// 背景：每请求身份绑定（BindUserContext → resolveTenant）都要校验租户
// 存在 + 启用 + 未到期，高并发下逐请求查 hg_sys_tenant 成本高。
// 本缓存以短 TTL 缓存租户主数据行，安全口径如下：
//
//  1. 到期实时判定：缓存的是实体（含 expire_at），每次命中后由调用方
//     checkTenantUsable 以当前时间重新比较，自然到期即时生效，不受 TTL 影响。
//  2. 状态变更主动失效：Edit/Status/Delete/Renew 成功后调用 InvalidateTenantCache，
//     处理变更的实例立即生效。**集群其他实例由失效广播收敛（G-11）**：
//     逻辑层在本地失效后发布 consts.ClusterSyncTenantUsable，各节点订阅后调用
//     本包的本地失效函数。本包刻意只做本地失效、不发布消息——一是避免
//     library→global→service→logic→library 的导入环，二是避免订阅端再次广播形成回环。
//     未开启集群（system.isCluster=false）或 redis 不可用时，退化为 TTL 内兜底收敛。
//  3. fail-closed：缓存未命中回源 DB；DB 失败返回错误且不缓存错误；
//     缓存读取失败仅降级为 DB 查询，不影响鉴权。租户不存在（nil）不缓存，
//     避免软删/恢复切换期读到陈旧的空结果。
//  4. 登录与代管切换不走缓存（低频、敏感，恒 DB）；仅每请求路径使用。
//  5. TTL 由 multiTenant.usableCacheTTL 配置（秒），显式 0 或负数关闭缓存，
//     未配置默认 30 秒。与 multiTenant.enable 回滚开关相互独立。
//
// 缓存值为共享只读实体，调用方不得修改返回的 *entity.SysTenant。
package tenantconf

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/model/entity"
)

// usableCache 租户可用性缓存。独立实例，避免与配置缓存/业务缓存互相干扰。
var usableCache = gcache.New()

const (
	usableCachePrefix = "tenantconf:usable:"
	defaultUsableTTL  = 30 * time.Second
)

func usableCacheKey(tenantId int64) string {
	return usableCachePrefix + strconv.FormatInt(tenantId, 10)
}

// usableTTL 读取缓存 TTL。未配置按安全默认 30 秒；显式 0/负数关闭缓存。
// 注意不能用 gvar.IsEmpty 判空——它把数值 0 视为空，会把「显式关闭」误判成「未配置」。
func usableTTL(ctx context.Context) time.Duration {
	v, err := g.Cfg().Get(ctx, "multiTenant.usableCacheTTL")
	if err != nil || v == nil || v.String() == "" {
		return defaultUsableTTL
	}
	n := v.Int()
	if n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

// GetTenantCached 读取租户主数据行（默认软删过滤，已删租户返回 nil）。
// 租户不存在时返回 (nil, nil)，由调用方决定拒绝文案；DB 错误原样包装返回。
// 返回的实体为缓存共享只读对象，调用方不得修改。
func GetTenantCached(ctx context.Context, tenantId int64) (*entity.SysTenant, error) {
	if tenantId <= 0 {
		return nil, gerror.New("租户ID无效")
	}

	ttl := usableTTL(ctx)
	key := usableCacheKey(tenantId)
	if ttl > 0 {
		if v, err := usableCache.Get(ctx, key); err == nil && v != nil && !v.IsEmpty() {
			if cached, ok := v.Val().(*entity.SysTenant); ok {
				return cached, nil
			}
		}
		// 缓存读取失败/类型不符：降级回源 DB，不阻断鉴权
	}

	var tenant *entity.SysTenant
	if err := dao.SysTenant.Ctx(ctx).WherePri(tenantId).Scan(&tenant); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	// nil 不缓存：租户不存在/已软删时每次回源，保证恢复后立即可见
	if tenant != nil && ttl > 0 {
		_ = usableCache.Set(ctx, key, tenant, ttl)
	}
	return tenant, nil
}

// InvalidateTenantCache 失效指定租户的可用性缓存（**仅本进程**）。
// 租户 Edit/Status/Delete/Renew 成功后必须调用，使停用/删除即时生效；
// 集群广播由调用方（逻辑层）负责，见包注释第 2 条。
// 本函数也是集群订阅端的落点，故绝不可在其中发布消息。
func InvalidateTenantCache(ctx context.Context, tenantId int64) {
	if tenantId <= 0 {
		return
	}
	_, _ = usableCache.Remove(ctx, usableCacheKey(tenantId))
}

// ClearTenantCache 清空本进程全部租户的可用性缓存（G-11）。
// 用于集群广播载荷缺失/非法时的兜底：宁可多清一次重新回源，不可漏清导致停用不生效。
func ClearTenantCache(ctx context.Context) {
	keys, err := usableCache.KeyStrings(ctx)
	if err != nil {
		return
	}
	for _, k := range keys {
		if strings.HasPrefix(k, usableCachePrefix) {
			_, _ = usableCache.Remove(ctx, k)
		}
	}
}