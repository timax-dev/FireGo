package addons

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
)

var errModuleRuntimeTestRollback = errors.New("module runtime test rollback")

func requireModuleRuntimeVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("模块运行期写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func moduleRuntimeCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func TestModuleRuntimeStatusAndInvalidation(t *testing.T) {
	requireModuleRuntimeVerifyDB(t)
	ctx := context.Background()
	transactionErr := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		nameA := "runtime_contract_a"
		nameB := "runtime_contract_b"
		moduleRuntimeCheck(t, "MR01 无状态记录默认启用", IsModuleEnabled(ctx, nameA), nameA)

		cols := dao.SysAddonsInstall.Columns()
		if _, err := GetModel(ctx).Data(g.Map{cols.Name: nameA, cols.Version: "v1.0.0", cols.Status: consts.AddonsInstallStatusUn}).Insert(); err != nil {
			t.Errorf("写入停用夹具失败: %v", err)
			return errModuleRuntimeTestRollback
		}
		InvalidateModuleEnabledCache(ctx, nameA)
		moduleRuntimeCheck(t, "MR02 停用记录回源后熔断", !IsModuleEnabled(ctx, nameA), nameA)
		moduleRuntimeCheck(t, "MR03 停用错误面向用户", RequireModuleEnabled(ctx, nameA) != nil && strings.Contains(RequireModuleEnabled(ctx, nameA).Error(), "已停用或维护中"), fmt.Sprint(RequireModuleEnabled(ctx, nameA)))

		if _, err := GetModel(ctx).Where(cols.Name, nameA).Data(g.Map{cols.Status: consts.AddonsInstallStatusOk}).Update(); err != nil {
			t.Errorf("更新启用夹具失败: %v", err)
			return errModuleRuntimeTestRollback
		}
		moduleRuntimeCheck(t, "MR04 未失效前保留停用缓存", !IsModuleEnabled(ctx, nameA), nameA)
		InvalidateModuleEnabledCache(ctx, nameA)
		moduleRuntimeCheck(t, "MR05 指定模块失效后立即启用", IsModuleEnabled(ctx, nameA), nameA)

		moduleRuntimeCheck(t, "MR06 第二模块无记录默认启用", IsModuleEnabled(ctx, nameB), nameB)
		if _, err := GetModel(ctx).Data(g.Map{cols.Name: nameB, cols.Version: "v1.0.0", cols.Status: consts.AddonsInstallStatusUn}).Insert(); err != nil {
			t.Errorf("写入第二停用夹具失败: %v", err)
			return errModuleRuntimeTestRollback
		}
		if _, err := GetModel(ctx).Where(cols.Name, nameA).Data(g.Map{cols.Status: consts.AddonsInstallStatusUn}).Update(); err != nil {
			t.Errorf("更新第一停用夹具失败: %v", err)
			return errModuleRuntimeTestRollback
		}
		InvalidateModuleEnabledCache(ctx, "")
		moduleRuntimeCheck(t, "MR07 全量失效后停用 A", !IsModuleEnabled(ctx, nameA), nameA)
		moduleRuntimeCheck(t, "MR08 全量失效后停用 B", !IsModuleEnabled(ctx, nameB), nameB)
		return errModuleRuntimeTestRollback
	})
	moduleRuntimeCheck(t, "MR09 运行期测试事务回滚", errors.Is(transactionErr, errModuleRuntimeTestRollback), fmt.Sprint(transactionErr))
}
