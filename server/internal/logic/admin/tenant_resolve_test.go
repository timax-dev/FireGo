// 租户解析路径缓存语义测试（G-10 验收，TU12～TU17）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestResolveTenantCache -v
//
// resolveTenant 为包内方法，故用内部测试包直接验证 useCache 两条路径：
// 每请求路径（true）走短时缓存，登录路径（false）恒查库；到期按当前时间实时判定。
// 夹具使用 982/983 + p10res_ 前缀（tenantconf 包用 980/981 + p10use_，错开避免包间并行冲突）。

package admin

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gtime"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"

	"hotgo/internal/consts"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
)

const (
	trPrefix  = "p10res_"
	trTenantC = int64(982)
	trTenantD = int64(983)
)

type trChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *trChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func trCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func trCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{trTenantC, trTenantD}).Delete()
	tenantconf.InvalidateTenantCache(ctx, trTenantC)
	tenantconf.InvalidateTenantCache(ctx, trTenantD)
}

func trFixtureFree(ctx context.Context) bool {
	n, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{trTenantC, trTenantD}).Count()
	return err == nil && n == 0
}

func trInsertTenant(ctx context.Context, id int64, suffix string, expireAt *gtime.Time) {
	data := g.Map{
		"id": id, "name": trPrefix + suffix, "code": trPrefix + suffix,
		"status": consts.TenantStatusEnabled, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}
	if expireAt != nil {
		data["expire_at"] = expireAt
	}
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(data).Insert(); err != nil {
		panic(err)
	}
}

func trSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

func TestResolveTenantCache(t *testing.T) {
	ctx := trCtx()
	if !trFixtureFree(ctx) {
		t.Fatal("夹具 982/983 已被占用，跳过以免污染现有数据")
	}

	originTTL := g.Cfg().MustGet(ctx, "multiTenant.usableCacheTTL").Int()
	t.Cleanup(func() {
		bg := context.Background()
		trCleanup(bg)
		trSetCfg(t, "multiTenant.usableCacheTTL", originTTL)
	})
	trSetCfg(t, "multiTenant.usableCacheTTL", 30)

	c := &trChecker{t: t}
	s := NewAdminSite()

	trInsertTenant(ctx, trTenantC, "c", nil)
	trInsertTenant(ctx, trTenantD, "d", gtime.Now().Add(time.Second))

	mbC := &entity.AdminMember{TenantId: trTenantC}
	mbD := &entity.AdminMember{TenantId: trTenantD}
	deptC := &entity.AdminDept{Type: consts.DeptTypeTenant, TenantId: trTenantC}
	deptD := &entity.AdminDept{Type: consts.DeptTypeTenant, TenantId: trTenantD}

	// ---------------- 请求路径缓存 vs 登录路径恒查库 ----------------
	idC, codeC, errC := s.resolveTenant(ctx, mbC, deptC, true)
	c.check("TU12a 请求路径首次解析成功（填充缓存）", errC == nil && idC == trTenantC && codeC == trPrefix+"c",
		fmt.Sprintf("err=%v", errC))

	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).
		Data("status", consts.TenantStatusDisabled).Where("id", trTenantC).Update(); err != nil {
		t.Fatalf("制造停用状态失败: %+v", err)
	}
	idC2, _, errC2 := s.resolveTenant(ctx, mbC, deptC, true)
	c.check("TU12b 请求路径命中短时缓存（直改停用后仍解析）", errC2 == nil && idC2 == trTenantC,
		fmt.Sprintf("err=%v", errC2))

	_, _, errC3 := s.resolveTenant(ctx, mbC, deptC, false)
	c.check("TU13 登录路径恒查库（停用立即拒绝）",
		errC3 != nil && strings.Contains(errC3.Error(), "停用"), fmt.Sprintf("err=%v", errC3))

	tenantconf.InvalidateTenantCache(ctx, trTenantC)
	_, _, errC4 := s.resolveTenant(ctx, mbC, deptC, true)
	c.check("TU14 失效后请求路径同样拒绝",
		errC4 != nil && strings.Contains(errC4.Error(), "停用"), fmt.Sprintf("err=%v", errC4))

	// ---------------- 到期实时判定（缓存命中仍按当前时间比较） ----------------
	_, _, errD1 := s.resolveTenant(ctx, mbD, deptD, true)
	c.check("TU15a 到期前解析成功（填充缓存）", errD1 == nil, fmt.Sprintf("err=%v", errD1))
	time.Sleep(1200 * time.Millisecond)
	_, _, errD2 := s.resolveTenant(ctx, mbD, deptD, true)
	c.check("TU15b 到期实时判定（缓存命中仍拒绝到期）",
		errD2 != nil && strings.Contains(errD2.Error(), "到期"), fmt.Sprintf("err=%v", errD2))

	// ---------------- 平台短路与未关联租户 ----------------
	// TU16 收口：平台身份必须「部门 type=company」且「成员/部门 tenant_id=0」三者自洽。
	// 仅部门类型写成 company、但成员仍挂在租户下，属于伪造平台身份，必须拒绝（不得短路返回0）。
	idP, codeP, errP := s.resolveTenant(ctx, &entity.AdminMember{TenantId: 0}, &entity.AdminDept{Type: consts.DeptTypeCompany, TenantId: 0}, true)
	c.check("TU16 合法平台身份短路返回0（不查库不走缓存）",
		errP == nil && idP == consts.PlatformTenantId && codeP == "", fmt.Sprintf("err=%v", errP))

	_, _, errFake := s.resolveTenant(ctx, &entity.AdminMember{TenantId: trTenantC}, &entity.AdminDept{Type: consts.DeptTypeCompany, TenantId: trTenantC}, true)
	c.check("TU16b 租户成员伪造 company 部门类型被拒（提权防护）",
		errFake != nil, fmt.Sprintf("err=%v", errFake))

	_, _, errMix := s.resolveTenant(ctx, &entity.AdminMember{TenantId: 0}, &entity.AdminDept{Type: consts.DeptTypeCompany, TenantId: trTenantC}, true)
	c.check("TU16c 平台成员挂他租户 company 部门被拒",
		errMix != nil, fmt.Sprintf("err=%v", errMix))

	_, _, errDeptMix := s.resolveTenant(ctx, &entity.AdminMember{TenantId: trTenantC}, &entity.AdminDept{Type: consts.DeptTypeTenant, TenantId: trTenantD}, true)
	c.check("TU16d 成员与部门跨租户不一致被拒",
		errDeptMix != nil, fmt.Sprintf("err=%v", errDeptMix))

	_, _, errU := s.resolveTenant(ctx, &entity.AdminMember{TenantId: 0}, deptC, true)
	c.check("TU17 未关联租户拒绝（fail-closed）", errU != nil, fmt.Sprintf("err=%v", errU))

	t.Logf("G-10 租户解析路径断言：通过 %d，失败 %d", c.pass, c.fail)
}
