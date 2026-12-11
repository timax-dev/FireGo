// 租户缓存集群一致性·本地失效语义测试（G-11 验收，CC01～CC05）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantClusterCache -v
//
// G-11 的跨实例收敛由「逻辑层发布 consts.ClusterSyncTenantUsable + 各节点订阅后本地失效」
// 完成，端到端证明见双实例 HTTP smoke（evidence/2026-12-07_G-11_kr3-http-smoke.log）。
// 本文件只锁定订阅端所依赖的**本地失效语义**：
//   - 精确失效只清指定租户，不引起全族抖动；
//   - 全清兜底（载荷缺失/非法时）确实清掉所有租户；
//   - 非法 ID 是 no-op，订阅端必须改用全清而不是传 0；
//   - 全清幂等、且不会把 nil 结果写进缓存。
//
// 夹具使用 984/985 + p11coh_ 前缀，与 G-10 的 980～983 错开；
// global 包的订阅端用例使用 986/987 + p11gcl_，避免包间并行冲突。

package tenantconf_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/tenantconf"
)

const (
	ccPrefix  = "p11coh_"
	ccTenantA = int64(984)
	ccTenantB = int64(985)
)

func ccCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{ccTenantA, ccTenantB}).Delete()
	tenantconf.InvalidateTenantCache(ctx, ccTenantA)
	tenantconf.InvalidateTenantCache(ctx, ccTenantB)
}

func ccFixtureFree(ctx context.Context) bool {
	n, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{ccTenantA, ccTenantB}).Count()
	return err == nil && n == 0 && tcCount(ctx, "hg_sys_tenant", "code like ?", ccPrefix+"%") == 0
}

func ccInsert(ctx context.Context, id int64, suffix string) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": id, "name": ccPrefix + suffix, "code": ccPrefix + suffix,
		"status": consts.TenantStatusEnabled, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Insert(); err != nil {
		panic(err)
	}
}

// ccPrime 以 DB 当前值填充缓存，返回填充时的 code（后续读到的若仍是它，说明命中缓存）。
func ccPrime(ctx context.Context, id int64) string {
	tenantconf.InvalidateTenantCache(ctx, id)
	x, err := tenantconf.GetTenantCached(ctx, id)
	if err != nil || x == nil {
		panic("填充缓存失败: " + fmtErr(err))
	}
	return x.Code
}

// ccRawCode 绕过服务层直改编码，用于制造「DB 已变、缓存未失效」的可观测差异。
func ccRawCode(ctx context.Context, id int64, code string) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{"code": code}).Where("id", id).Update(); err != nil {
		panic(err)
	}
}

func ccCode(ctx context.Context, id int64) string {
	x, err := tenantconf.GetTenantCached(ctx, id)
	if err != nil || x == nil {
		return "nil(" + fmtErr(err) + ")"
	}
	return x.Code
}

func TestTenantClusterCache(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过集群缓存本地语义基线")
	}
	if !ccFixtureFree(ctx) {
		t.Fatal("夹具 984/985 或 p11coh_ 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { ccCleanup(context.Background()) })

	c := &tcChecker{t: t}
	ccInsert(ctx, ccTenantA, "a")
	ccInsert(ctx, ccTenantB, "b")

	// ---------------- CC01 全清兜底 ----------------
	a0 := ccPrime(ctx, ccTenantA)
	b0 := ccPrime(ctx, ccTenantB)
	ccRawCode(ctx, ccTenantA, ccPrefix+"a1")
	ccRawCode(ctx, ccTenantB, ccPrefix+"b1")
	tenantconf.ClearTenantCache(ctx)
	gotA, gotB := ccCode(ctx, ccTenantA), ccCode(ctx, ccTenantB)
	c.check("CC01 ClearTenantCache全清后两租户均回源",
		gotA == ccPrefix+"a1" && gotB == ccPrefix+"b1",
		"prime="+a0+"/"+b0+" got="+gotA+"/"+gotB)

	// ---------------- CC02 精确失效不波及他租户 ----------------
	ccPrime(ctx, ccTenantA)
	ccPrime(ctx, ccTenantB)
	ccRawCode(ctx, ccTenantA, ccPrefix+"a2")
	ccRawCode(ctx, ccTenantB, ccPrefix+"b2")
	tenantconf.InvalidateTenantCache(ctx, ccTenantA)
	gotA, gotB = ccCode(ctx, ccTenantA), ccCode(ctx, ccTenantB)
	c.check("CC02 精确失效只清本租户，他租户仍命中缓存",
		gotA == ccPrefix+"a2" && gotB == ccPrefix+"b1",
		"got="+gotA+"/"+gotB)

	// ---------------- CC03 非法ID为no-op ----------------
	primedB := ccPrime(ctx, ccTenantB)
	ccRawCode(ctx, ccTenantB, ccPrefix+"b3")
	tenantconf.InvalidateTenantCache(ctx, 0)
	tenantconf.InvalidateTenantCache(ctx, -1)
	gotB = ccCode(ctx, ccTenantB)
	c.check("CC03 InvalidateTenantCache(0/负数)不清任何键",
		gotB == primedB, "got="+gotB+" prime="+primedB+"（订阅端遇非法载荷须改用ClearTenantCache）")

	// ---------------- CC04 全清幂等 ----------------
	tenantconf.ClearTenantCache(ctx)
	tenantconf.ClearTenantCache(ctx)
	gotA, gotB = ccCode(ctx, ccTenantA), ccCode(ctx, ccTenantB)
	c.check("CC04 重复全清安全且读到DB现值",
		gotA == ccPrefix+"a2" && gotB == ccPrefix+"b3", "got="+gotA+"/"+gotB)

	// ---------------- CC05 全清不缓存nil ----------------
	tenantconf.InvalidateTenantCache(ctx, ccTenantB)
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Where("id", ccTenantB).Delete(); err != nil {
		t.Fatalf("软删夹具失败: %+v", err)
	}
	tenantconf.ClearTenantCache(ctx)
	if x, err := tenantconf.GetTenantCached(ctx, ccTenantB); x != nil || err != nil {
		t.Fatalf("软删后应返回nil，got=%v err=%v", x, err)
	}
	// 恢复后不做任何失效，直接读：若 nil 被缓存过，这里会读到 nil
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		Data(g.Map{"deleted_at": nil, "status": consts.TenantStatusEnabled}).
		Where("id", ccTenantB).Update(); err != nil {
		t.Fatalf("恢复夹具失败: %+v", err)
	}
	gotB = ccCode(ctx, ccTenantB)
	c.check("CC05 全清后nil结果不缓存，恢复即时可见",
		gotB == ccPrefix+"b3", "got="+gotB)

	t.Logf("G-11 集群缓存本地语义断言：通过 %d，失败 %d", c.pass, c.fail)
}
