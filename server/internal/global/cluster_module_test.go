package global

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/addons"
)

var errClusterModuleTestRollback = errors.New("cluster module test rollback")

func requireClusterModuleVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("模块集群缓存写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func clusterModuleCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func TestClusterSyncModuleRuntime(t *testing.T) {
	requireClusterModuleVerifyDB(t)
	ctx := context.Background()
	transactionErr := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		nameA := "cluster_runtime_a"
		nameB := "cluster_runtime_b"
		cols := dao.SysAddonsInstall.Columns()
		for _, name := range []string{nameA, nameB} {
			if _, err := addons.GetModel(ctx).Data(g.Map{cols.Name: name, cols.Version: "v1.0.0", cols.Status: consts.AddonsInstallStatusOk}).Insert(); err != nil {
				t.Errorf("写入集群模块夹具失败: %v", err)
				return errClusterModuleTestRollback
			}
		}
		clusterModuleCheck(t, "CM01 集群测试缓存 A 预热", addons.IsModuleEnabled(ctx, nameA), nameA)
		clusterModuleCheck(t, "CM02 集群测试缓存 B 预热", addons.IsModuleEnabled(ctx, nameB), nameB)
		if _, err := addons.GetModel(ctx).WhereIn(cols.Name, []string{nameA, nameB}).Data(g.Map{cols.Status: consts.AddonsInstallStatusUn}).Update(); err != nil {
			t.Errorf("更新集群停用夹具失败: %v", err)
			return errClusterModuleTestRollback
		}

		syncModuleRuntime(ctx, &gredis.Message{Channel: consts.ClusterSyncModuleRuntime, Payload: nameA})
		clusterModuleCheck(t, "CM03 广播精确失效 A 并回源停用", !addons.IsModuleEnabled(ctx, nameA), nameA)
		clusterModuleCheck(t, "CM04 广播不误清 B 的本地缓存", addons.IsModuleEnabled(ctx, nameB), nameB)

		resyncModuleRuntime(ctx)
		clusterModuleCheck(t, "CM05 Resync 全清后 B 回源停用", !addons.IsModuleEnabled(ctx, nameB), nameB)

		if _, err := addons.GetModel(ctx).WhereIn(cols.Name, []string{nameA, nameB}).Data(g.Map{cols.Status: consts.AddonsInstallStatusOk}).Update(); err != nil {
			t.Errorf("恢复集群启用夹具失败: %v", err)
			return errClusterModuleTestRollback
		}
		addons.InvalidateModuleEnabledCache(ctx, "")
		clusterModuleCheck(t, "CM06 全清后 A 恢复启用", addons.IsModuleEnabled(ctx, nameA), nameA)
		clusterModuleCheck(t, "CM07 全清后 B 恢复启用", addons.IsModuleEnabled(ctx, nameB), nameB)
		_, _ = addons.GetModel(ctx).WhereIn(cols.Name, []string{nameA, nameB}).Data(g.Map{cols.Status: consts.AddonsInstallStatusUn}).Update()
		syncModuleRuntime(ctx, nil)
		clusterModuleCheck(t, "CM08 空广播全清兜底 A", !addons.IsModuleEnabled(ctx, nameA), nameA)
		clusterModuleCheck(t, "CM09 空广播全清兜底 B", !addons.IsModuleEnabled(ctx, nameB), nameB)
		return errClusterModuleTestRollback
	})
	clusterModuleCheck(t, "CM10 集群缓存测试事务回滚", errors.Is(transactionErr, errClusterModuleTestRollback), fmt.Sprint(transactionErr))
}
