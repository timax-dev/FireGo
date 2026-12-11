// 租户可用性短时缓存测试（G-10 验收，TU01～TU11）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantUsableCache -v
//
// 覆盖：缓存命中/失效/TTL 开关/nil 不缓存/软删排除，以及租户服务
// Status/Renew/Edit/Delete 的主动失效钩子。夹具使用 980/981 + p10use_ 前缀，
// 与统计用例的 970/971 错开；logic/admin 的解析路径用例使用 982/983，避免包间并行冲突。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	tuPrefix  = "p10use_"
	tuTenantA = int64(980)
	tuTenantB = int64(981)
)

func tuCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{tuTenantA, tuTenantB}).Delete()
	tenantconf.InvalidateTenantCache(ctx, tuTenantA)
	tenantconf.InvalidateTenantCache(ctx, tuTenantB)
}

func tuFixtureFree(ctx context.Context) bool {
	n, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{tuTenantA, tuTenantB}).Count()
	return err == nil && n == 0 && tcCount(ctx, "hg_sys_tenant", "code like ?", tuPrefix+"%") == 0
}

func tuInsertTenant(ctx context.Context, id int64, suffix string) {
	_, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": id, "name": tuPrefix + suffix, "code": tuPrefix + suffix,
		"status": consts.TenantStatusEnabled, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Insert()
	if err != nil {
		panic(err)
	}
}

func tuSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

func tuRawUpdate(ctx context.Context, id int64, data g.Map) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(data).Where("id", id).Update(); err != nil {
		panic(err)
	}
}

func tuRawUpdateUnscoped(ctx context.Context, id int64, data g.Map) {
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Data(data).Where("id", id).Update(); err != nil {
		panic(err)
	}
}

// tuBrief 缓存行摘要，nil 安全，供断言详情输出。
func tuBrief(x *entity.SysTenant) string {
	if x == nil {
		return "nil"
	}
	return fmt.Sprintf("code=%s status=%d name=%s expire=%v", x.Code, x.Status, x.Name, x.ExpireAt)
}

func TestTenantUsableCache(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过租户可用性缓存基线")
	}
	if !tuFixtureFree(ctx) {
		t.Fatal("夹具 980/981 或 p10use_ 已被占用，跳过以免污染现有数据")
	}

	originTTL := g.Cfg().MustGet(ctx, "multiTenant.usableCacheTTL").Int()
	t.Cleanup(func() {
		bg := context.Background()
		tuCleanup(bg)
		tuSetCfg(t, "multiTenant.usableCacheTTL", originTTL)
	})
	tuSetCfg(t, "multiTenant.usableCacheTTL", 30)

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	// 超管缓存为进程级数据，单独运行本用例时需显式加载（与 O/D/V 系列同口径）
	service.AdminMember().LoadSuperAdmin(platform)

	tuInsertTenant(ctx, tuTenantA, "a")
	tuInsertTenant(ctx, tuTenantB, "b")

	// ---------------- 缓存机制 ----------------
	a1, err := tenantconf.GetTenantCached(ctx, tuTenantA)
	c.check("TU01 首次读取返回DB行", err == nil && a1 != nil && a1.Code == tuPrefix+"a", fmtErr(err))

	tuRawUpdate(ctx, tuTenantA, g.Map{"code": tuPrefix + "a2"})
	a2, _ := tenantconf.GetTenantCached(ctx, tuTenantA)
	c.check("TU02 二次读取命中缓存（DB已改仍返回旧值）", a2 != nil && a2.Code == tuPrefix+"a", tuBrief(a2))

	tenantconf.InvalidateTenantCache(ctx, tuTenantA)
	a3, _ := tenantconf.GetTenantCached(ctx, tuTenantA)
	c.check("TU03 主动失效后读到新值", a3 != nil && a3.Code == tuPrefix+"a2", tuBrief(a3))

	tuSetCfg(t, "multiTenant.usableCacheTTL", 0)
	tuRawUpdate(ctx, tuTenantA, g.Map{"code": tuPrefix + "a3"})
	a4, _ := tenantconf.GetTenantCached(ctx, tuTenantA)
	c.check("TU04 TTL=0关闭缓存立即读新值", a4 != nil && a4.Code == tuPrefix+"a3", tuBrief(a4))
	tuSetCfg(t, "multiTenant.usableCacheTTL", 30)

	none, errNone := tenantconf.GetTenantCached(ctx, 98999)
	c.check("TU05 不存在租户返回nil且无错误", none == nil && errNone == nil, fmtErr(errNone))

	_, errBad := tenantconf.GetTenantCached(ctx, 0)
	c.check("TU06 无效ID返回错误", errBad != nil, fmtErr(errBad))

	// 软删排除：先失效再软删，读取必须回源且为 nil
	tenantconf.InvalidateTenantCache(ctx, tuTenantB)
	if _, err = g.DB().Model("hg_sys_tenant").Ctx(ctx).Where("id", tuTenantB).Delete(); err != nil {
		t.Fatalf("软删夹具失败: %+v", err)
	}
	b1, errDel := tenantconf.GetTenantCached(ctx, tuTenantB)
	c.check("TU07 软删租户返回nil（默认软删过滤）", b1 == nil && errDel == nil, fmtErr(errDel))
	tuRawUpdateUnscoped(ctx, tuTenantB, g.Map{"deleted_at": nil, "status": consts.TenantStatusEnabled})

	// ---------------- 服务变更主动失效 ----------------
	// 每个用例先填充缓存，再经服务变更，断言立即读到新值（失效钩子缺失时会读到陈旧缓存）
	if _, err = tenantconf.GetTenantCached(ctx, tuTenantB); err != nil {
		t.Fatalf("填充缓存失败: %+v", err)
	}
	if err = service.SysTenant().Status(platform, &sysin.TenantStatusInp{Id: tuTenantB, Status: consts.TenantStatusDisabled}); err != nil {
		t.Fatalf("停用租户失败: %+v", err)
	}
	b2, _ := tenantconf.GetTenantCached(ctx, tuTenantB)
	c.check("TU08 Status停用立即失效缓存", b2 != nil && b2.Status == consts.TenantStatusDisabled, tuBrief(b2))
	if err = service.SysTenant().Status(platform, &sysin.TenantStatusInp{Id: tuTenantB, Status: consts.TenantStatusEnabled}); err != nil {
		t.Fatalf("恢复启用失败: %+v", err)
	}

	if _, err = tenantconf.GetTenantCached(ctx, tuTenantB); err != nil {
		t.Fatalf("填充缓存失败: %+v", err)
	}
	future := gtime.Now().AddDate(0, 0, 30)
	if _, err = service.SysTenant().Renew(platform, &sysin.TenantRenewInp{Id: tuTenantB, ExpireAt: future}); err != nil {
		t.Fatalf("续期失败: %+v", err)
	}
	b3, _ := tenantconf.GetTenantCached(ctx, tuTenantB)
	c.check("TU09 Renew续期立即失效缓存", b3 != nil && b3.ExpireAt != nil && b3.ExpireAt.After(gtime.Now()), tuBrief(b3))

	if _, err = tenantconf.GetTenantCached(ctx, tuTenantB); err != nil {
		t.Fatalf("填充缓存失败: %+v", err)
	}
	editInp := &sysin.TenantEditInp{SysTenant: entity.SysTenant{
		Id: tuTenantB, Code: tuPrefix + "b", Name: tuPrefix + "b_edit", Status: consts.TenantStatusEnabled,
	}}
	if err = service.SysTenant().Edit(platform, editInp); err != nil {
		t.Fatalf("编辑租户失败: %+v", err)
	}
	b4, _ := tenantconf.GetTenantCached(ctx, tuTenantB)
	c.check("TU10 Edit修改立即失效缓存", b4 != nil && b4.Name == tuPrefix+"b_edit", tuBrief(b4))

	if err = service.SysTenant().Delete(platform, &sysin.TenantDeleteInp{Id: tuTenantB}); err != nil {
		t.Fatalf("删除租户失败: %+v", err)
	}
	b5, errDel2 := tenantconf.GetTenantCached(ctx, tuTenantB)
	c.check("TU11 Delete失效缓存且软删后返回nil", b5 == nil && errDel2 == nil, fmtErr(errDel2))

	t.Logf("G-10 租户可用性缓存断言：通过 %d，失败 %d", c.pass, c.fail)
}
