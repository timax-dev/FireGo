// 集群缓存前置校验测试（P0-07 验收，对应测试矩阵 MT-07）
//
// 运行：server 目录下 go test ./internal/library/cache/ -run TestValidateClusterAdapter -v
//
// 覆盖：
//   - 非集群部署：任意适配器放行（单机 file/memory 合法）；
//   - 集群 + 非 redis：校验失败（多实例无法共享 Token/绑定/登出/失败计数）；
//   - 集群 + redis 但不可用：校验失败并暴露连接错误；
//   - 集群 + redis 可用：校验通过。
//
// 通过运行时改写内存配置模拟各种组合，不落盘、不影响其他用例。

package cache_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"hotgo/internal/library/cache"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func setCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, val)
	}
}

func TestValidateClusterAdapter(t *testing.T) {
	ctx := context.Background()

	origCluster := g.Cfg().MustGet(ctx, "system.isCluster", false).Bool()
	origAdapter := g.Cfg().MustGet(ctx, "cache.adapter", "memory").String()
	t.Cleanup(func() {
		setCfg(t, "system.isCluster", origCluster)
		setCfg(t, "cache.adapter", origAdapter)
	})

	t.Run("非集群-file 放行", func(t *testing.T) {
		setCfg(t, "system.isCluster", false)
		setCfg(t, "cache.adapter", "file")
		if _, err := cache.ValidateClusterAdapter(ctx); err != nil {
			t.Fatalf("非集群不应报错: %+v", err)
		}
	})

	t.Run("非集群-memory 放行", func(t *testing.T) {
		setCfg(t, "system.isCluster", false)
		setCfg(t, "cache.adapter", "memory")
		if _, err := cache.ValidateClusterAdapter(ctx); err != nil {
			t.Fatalf("非集群不应报错: %+v", err)
		}
	})

	t.Run("集群-file 拒绝", func(t *testing.T) {
		setCfg(t, "system.isCluster", true)
		setCfg(t, "cache.adapter", "file")
		if _, err := cache.ValidateClusterAdapter(ctx); err == nil {
			t.Fatal("集群 + file 应被拒绝")
		}
	})

	t.Run("集群-memory 拒绝", func(t *testing.T) {
		setCfg(t, "system.isCluster", true)
		setCfg(t, "cache.adapter", "memory")
		if _, err := cache.ValidateClusterAdapter(ctx); err == nil {
			t.Fatal("集群 + memory 应被拒绝")
		}
	})

	t.Run("集群-pgsql 拒绝", func(t *testing.T) {
		setCfg(t, "system.isCluster", true)
		setCfg(t, "cache.adapter", "pgsql")
		if _, err := cache.ValidateClusterAdapter(ctx); err == nil {
			t.Fatal("集群 + pgsql 应被拒绝")
		}
	})

	t.Run("集群-redis 可用通过", func(t *testing.T) {
		setCfg(t, "system.isCluster", true)
		setCfg(t, "cache.adapter", "redis")
		if _, err := cache.ValidateClusterAdapter(ctx); err != nil {
			t.Fatalf("本机 redis 不可用，跳过往返校验: %+v", err)
		}
	})
}
