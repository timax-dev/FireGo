package addons

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/model/entity"
)

var moduleRuntimeCache = gcache.New()

const moduleRuntimeCacheTTL = 5 * time.Minute

func moduleRuntimeCacheKey(name string) string {
	return consts.CacheModuleRuntimeEnabledPrefix + name
}

// IsModuleEnabled 返回模块运行期状态。无记录默认启用，数据库异常时 fail-closed。
func IsModuleEnabled(ctx context.Context, name string) bool {
	if name == "" {
		return false
	}
	key := moduleRuntimeCacheKey(name)
	if value, err := moduleRuntimeCache.Get(ctx, key); err == nil && value != nil && !value.IsNil() {
		return value.Bool()
	}

	var record *entity.SysAddonsInstall
	if err := GetModel(ctx).Fields(dao.SysAddonsInstall.Columns().Status).
		Where(dao.SysAddonsInstall.Columns().Name, name).Scan(&record); err != nil {
		g.Log().Warningf(ctx, "读取模块运行状态失败 name:%s err:%v", name, err)
		return false
	}
	enabled := record == nil || record.Status != consts.AddonsInstallStatusUn
	_ = moduleRuntimeCache.Set(ctx, key, enabled, moduleRuntimeCacheTTL)
	return enabled
}

// RequireModuleEnabled 校验模块可用性，停用时返回统一的用户提示。
func RequireModuleEnabled(ctx context.Context, name string) error {
	if IsModuleEnabled(ctx, name) {
		return nil
	}
	label := name
	if module, ok := TryGetModule(name); ok {
		if skeleton := module.GetSkeleton(); skeleton != nil && skeleton.Label != "" {
			label = skeleton.Label
		}
	}
	return gerror.Newf("模块「%s」已停用或维护中", label)
}

// InvalidateModuleEnabledCache 仅失效本进程缓存；name 为空时全量清空。
func InvalidateModuleEnabledCache(ctx context.Context, name string) {
	if name != "" {
		_, _ = moduleRuntimeCache.Remove(ctx, moduleRuntimeCacheKey(name))
		return
	}
	keys, err := moduleRuntimeCache.KeyStrings(ctx)
	if err != nil {
		return
	}
	for _, key := range keys {
		if strings.HasPrefix(key, consts.CacheModuleRuntimeEnabledPrefix) {
			_, _ = moduleRuntimeCache.Remove(ctx, key)
		}
	}
}
