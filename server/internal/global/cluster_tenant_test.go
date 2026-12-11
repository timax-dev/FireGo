// 租户可用性缓存失效广播·订阅端测试（G-11 验收，CS01～CS06）
//
// 运行：server 目录下 go test ./internal/global/ -run TestClusterSyncTenantUsable -v
//
// 锁定订阅端 syncTenantUsable 的载荷解析与失效范围：
//   - 合法租户 ID → 精确失效该租户，不波及他租户；
//   - 载荷缺失 / 非法 / 0 / 负数 / message 为 nil → 全清兜底（宁可多清，不可漏清）；
//   - 订阅端只做本地失效，不发布消息（无回环）。
//
// 跨实例端到端收敛见双实例 HTTP smoke（evidence/2026-12-07_G-11_kr3-http-smoke.log）。
// 夹具使用 986/987 + p11gcl_ 前缀，与 tenantconf 包的 984/985（p11coh_）错开，
// 避免 go test ./... 包间并行跑同一库时互相误判占用。

package global

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gtime"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"

	"hotgo/internal/consts"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model"
)

const (
	csPrefix = "p11gcl_"
	csA      = int64(986)
	csB      = int64(987)
)

type csChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *csChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func csCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func csCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{csA, csB}).Delete()
	tenantconf.InvalidateTenantCache(ctx, csA)
	tenantconf.InvalidateTenantCache(ctx, csB)
}

func csFixtureFree(ctx context.Context) bool {
	n, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{csA, csB}).Count()
	if err != nil || n != 0 {
		return false
	}
	m, err2 := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("code like ?", csPrefix+"%").Count()
	return err2 == nil && m == 0
}

func csInsert(ctx context.Context, id int64, suffix string) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": id, "name": csPrefix + suffix, "code": csPrefix + suffix,
		"status": consts.TenantStatusEnabled, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Insert(); err != nil {
		panic(err)
	}
}

func csSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

// csRound 一轮对照：填充两租户缓存 → 直改库编码 → 投递广播消息 → 断言各自是否回源。
// clearA/clearB 表示期望该租户缓存被清掉（读到新编码）。
func csRound(ctx context.Context, c *csChecker, name, tag string, msg *gredis.Message, clearA, clearB bool) {
	tenantconf.InvalidateTenantCache(ctx, csA)
	tenantconf.InvalidateTenantCache(ctx, csB)
	a0, errA := tenantconf.GetTenantCached(ctx, csA)
	b0, errB := tenantconf.GetTenantCached(ctx, csB)
	if errA != nil || errB != nil || a0 == nil || b0 == nil {
		c.check(name, false, fmt.Sprintf("填充缓存失败 a=%v b=%v", errA, errB))
		return
	}
	newA, newB := csPrefix+"a_"+tag, csPrefix+"b_"+tag
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{"code": newA}).Where("id", csA).Update(); err != nil {
		c.check(name, false, "直改A失败: "+err.Error())
		return
	}
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{"code": newB}).Where("id", csB).Update(); err != nil {
		c.check(name, false, "直改B失败: "+err.Error())
		return
	}

	syncTenantUsable(ctx, msg)

	a1, _ := tenantconf.GetTenantCached(ctx, csA)
	b1, _ := tenantconf.GetTenantCached(ctx, csB)
	gotA := a1 != nil && a1.Code == newA
	gotB := b1 != nil && b1.Code == newB
	c.check(name, gotA == clearA && gotB == clearB,
		fmt.Sprintf("A回源=%v(期望%v) B回源=%v(期望%v)", gotA, clearA, gotB, clearB))
}

func TestClusterSyncTenantUsable(t *testing.T) {
	ctx := csCtx()
	if !csFixtureFree(ctx) {
		t.Fatal("夹具 986/987 或 p11gcl_ 已被占用，跳过以免污染现有数据")
	}
	originTTL := g.Cfg().MustGet(ctx, "multiTenant.usableCacheTTL").Int()
	t.Cleanup(func() {
		bg := context.Background()
		csCleanup(bg)
		csSetCfg(t, "multiTenant.usableCacheTTL", originTTL)
	})
	csSetCfg(t, "multiTenant.usableCacheTTL", 30)

	c := &csChecker{t: t}
	csInsert(ctx, csA, "a")
	csInsert(ctx, csB, "b")

	msg := func(payload string) *gredis.Message {
		return &gredis.Message{Channel: consts.ClusterSyncTenantUsable, Payload: payload}
	}

	csRound(ctx, c, "CS01 合法租户ID只精确失效该租户", "r1", msg(fmt.Sprint(csA)), true, false)
	csRound(ctx, c, "CS02 空载荷全清兜底", "r2", msg(""), true, true)
	csRound(ctx, c, "CS03 非法载荷全清兜底", "r3", msg("abc"), true, true)
	csRound(ctx, c, "CS04 载荷0全清兜底", "r4", msg("0"), true, true)
	csRound(ctx, c, "CS05 message为nil不panic且全清", "r5", nil, true, true)
	csRound(ctx, c, "CS06 负数载荷全清兜底", "r6", msg("-1"), true, true)

	t.Logf("G-11 集群广播订阅端断言：通过 %d，失败 %d", c.pass, c.fail)
}
