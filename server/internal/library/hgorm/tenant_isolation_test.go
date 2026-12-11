// Package hgorm_test
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	addonsysin "hotgo/addons/hgexample/model/input/sysin"
	addonservice "hotgo/addons/hgexample/service"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"

	_ "hotgo/addons/hgexample/logic/sys"
	_ "hotgo/internal/logic/admin"
	_ "hotgo/internal/logic/sys"
)

// 跨租户读写隔离测试基线（实施清单 P0 顺延项 / P2 验收，对应测试矩阵 T01～T17）
//
// 运行：server 目录下 go test ./internal/library/hgorm/ -run TestTenantIsolation -v
//
// 依赖标准种子数据（平台 admin、租户A 负责人/用户、租户/商户/用户角色）。
// 种子数据或夹具ID被占用时自动跳过，不会在其他环境误报失败。
// 自建夹具（id=900 系列）用完即删；配置改写仅在内存中生效并在用例结束后恢复。

const isoOrderTable = "hg_addon_hgexample_tenant_order"

// isoChecker 断言收集器
type isoChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *isoChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-46s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-46s %s", name, detail)
}

func isoCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func isoBind(ctx context.Context, id int64) error {
	return service.AdminSite().BindUserContext(ctx, &model.Identity{Id: id, App: consts.AppAdmin, LoginAt: gtime.Now()})
}

func isoMustBind(t *testing.T, name string, id int64) context.Context {
	ctx := isoCtx()
	if err := isoBind(ctx, id); err != nil {
		t.Fatalf("绑定 %s 失败: %+v", name, err)
	}
	return ctx
}

// isoOrderModel 走生产同款入口 handler.Model（默认开启租户过滤）
func isoOrderModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(isoOrderTable).Ctx(ctx).Safe())
}

// isoOrderModelOps 平台超管显式跨租户读取（P0-03 运维视图）
func isoOrderModelOps(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(isoOrderTable).Ctx(ctx).Safe(), handler.PlatformOpsOption())
}

func isoCaptureSQL(m *gdb.Model) (*gdb.Model, *string) {
	captured := new(string)
	return m.Hook(gdb.HookHandler{
		Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			*captured = in.Sql
			return nil, nil
		},
	}), captured
}

// isoSetCfg 运行时改写配置（AdapterFile.Set 仅改内存，不落盘）
func isoSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

// isoOrderRow 读取整行（Value() 仅返回首字段标量，多字段校验须用 One()）
func isoOrderRow(ctx context.Context, sn string) (gdb.Record, error) {
	return g.DB().Model(isoOrderTable).Ctx(ctx).Where("order_sn", sn).One()
}

func isoCount(ctx context.Context, table string, where ...any) int {
	m := g.DB().Model(table).Ctx(ctx)
	if len(where) > 0 {
		m = m.Where(where[0], where[1:]...)
	}
	n, err := m.Count()
	if err != nil {
		return -1
	}
	return n
}

// isoSeedReady 校验标准种子数据是否就绪
func isoSeedReady(ctx context.Context) bool {
	n := isoCount(ctx, "hg_admin_member", "id", []int64{1, 8, 13})
	if n != 3 {
		return false
	}
	if isoCount(ctx, "hg_admin_role", "id", []int64{200, 209, 210}) != 3 {
		return false
	}
	if isoCount(ctx, "hg_admin_dept", "id", 100) != 1 {
		return false
	}
	// 租户A 归属必须已按 P1 回填
	return isoCount(ctx, "hg_admin_member", "id", 8) == 1 &&
		isoCount(ctx, "hg_admin_member", gdb.Map{"id": 8, "tenant_id": 8}) == 1 &&
		isoCount(ctx, "hg_admin_member", gdb.Map{"id": 13, "tenant_id": 8}) == 1 &&
		isoCount(ctx, "hg_admin_member", gdb.Map{"id": 1, "tenant_id": 0}) == 1
}

// isoFixtureFree 校验夹具ID未被占用
func isoFixtureFree(ctx context.Context) bool {
	ids := []int64{900, 901, 902}
	return isoCount(ctx, "hg_sys_tenant", "id", 900) == 0 &&
		isoCount(ctx, "hg_admin_dept", "id", ids) == 0 &&
		isoCount(ctx, "hg_admin_member", "id", ids) == 0 &&
		isoCount(ctx, isoOrderTable, "id", 900) == 0
}

func isoSetup(ctx context.Context) error {
	salt := "p2salt"
	pwd := gmd5.MustEncryptString("123456" + salt)

	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": 900, "name": "P2测试租户B", "code": "p2_tenant_b", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		return err
	}

	depts := []g.Map{
		{"id": 900, "pid": 100, "type": consts.DeptTypeTenant, "name": "P2测试租户B", "level": 2, "tree": "tr_100", "tenant_id": 900, "status": 1},
		{"id": 901, "pid": 900, "type": consts.DeptTypeMerchant, "name": "P2商户B", "level": 3, "tree": "tr_100 tr_900", "tenant_id": 900, "status": 1},
		{"id": 902, "pid": 901, "type": consts.DeptTypeUser, "name": "P2用户B", "level": 4, "tree": "tr_100 tr_900 tr_901", "tenant_id": 900, "status": 1},
	}
	for _, d := range depts {
		if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(d).Save(); err != nil {
			return err
		}
	}

	members := []g.Map{
		{"id": 900, "username": "p2_tenant_b", "real_name": "P2租户B负责人", "dept_id": 900, "role_id": 200, "tenant_id": 900, "pid": 1, "level": 2, "tree": "tr_1", "salt": salt, "password_hash": pwd, "status": 1},
		{"id": 901, "username": "p2_merchant_b", "real_name": "P2商户B", "dept_id": 901, "role_id": 209, "tenant_id": 900, "pid": 900, "level": 3, "tree": "tr_1 tr_900", "salt": salt, "password_hash": pwd, "status": 1},
		{"id": 902, "username": "p2_user_b", "real_name": "P2用户B", "dept_id": 902, "role_id": 210, "tenant_id": 900, "pid": 901, "level": 4, "tree": "tr_1 tr_900 tr_901", "salt": salt, "password_hash": pwd, "status": 1},
	}
	for _, m := range members {
		if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(m).Save(); err != nil {
			return err
		}
	}

	_, err := g.DB().Model(isoOrderTable).Ctx(ctx).Data(g.Map{
		"id": 900, "tenant_id": 900, "merchant_id": 901, "user_id": 902,
		"product_name": "P2租户B订单", "order_sn": "P2TESTB0001", "money": 1.00, "status": 1,
	}).Save()
	return err
}

func isoCleanup(ctx context.Context) {
	_, _ = g.DB().Model(isoOrderTable).Ctx(ctx).WhereLike("order_sn", "P2TEST%").Delete()
	_, _ = g.DB().Model(isoOrderTable).Ctx(ctx).Where("id", 900).Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("id", []int64{900, 901, 902}).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).WhereIn("id", []int64{900, 901, 902}).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", 900).Delete()
}

func TestTenantIsolation(t *testing.T) {
	ctx := isoCtx()

	if !isoSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪（需平台admin/租户A负责人8/用户13及角色200/209/210），跳过跨租户基线")
	}
	if !isoFixtureFree(ctx) {
		t.Fatal("夹具ID 900/901/902 已被占用，跳过跨租户基线以免污染现有数据")
	}

	// 存量基线（不硬编码具体条数，适配不同环境的数据量）
	aBase := isoCount(ctx, isoOrderTable, "tenant_id", 8)
	totalBase := isoCount(ctx, isoOrderTable)
	cTotal := isoCount(ctx, "hg_admin_credits_log")
	cA := isoCount(ctx, "hg_admin_credits_log", "tenant_id", 8)
	cB := isoCount(ctx, "hg_admin_credits_log", "tenant_id", 900)

	if err := isoSetup(ctx); err != nil {
		t.Fatalf("夹具创建失败: %+v", err)
	}
	t.Cleanup(func() { isoCleanup(context.Background()) })
	// 配置改写在用例结束后恢复，避免影响同包其他用例
	t.Cleanup(func() {
		isoSetCfg(t, "multiTenant.enable", true)
		isoSetCfg(t, "multiTenant.blockOnMissing", false)
	})

	c := &isoChecker{t: t}
	total0 := totalBase + 1 // 加入租户B夹具订单
	c.check("夹具就绪（租户B/3部门/3成员/1订单）", true, fmt.Sprintf("aBase=%d totalBase=%d", aBase, totalBase))

	// ---------------- 读隔离 ----------------
	platform := isoMustBind(t, "admin(1)", 1)
	aLeader := isoMustBind(t, "ameng(8)", 8)
	aUser := isoMustBind(t, "user123(13)", 13)
	bLeader := isoMustBind(t, "p2_tenant_b(900)", 900)
	bMerchant := isoMustBind(t, "p2_merchant_b(901)", 901)
	bUser := isoMustBind(t, "p2_user_b(902)", 902)

	// ---------------- 平台身份范围（P0-03） ----------------
	// 平台超管显式跨租户（运维视图）可见全部；平台默认范围仅 tenant_id=0。
	n, err := isoOrderModelOps(platform).Count()
	c.check("T03 平台超管显式跨租户可见全部订单", err == nil && n == total0, fmt.Sprintf("count=%d want=%d err=%v", n, total0, err))

	// 平台默认范围（不显式跨租户）只读 tenant_id=0
	platformDefault := isoCount(ctx, isoOrderTable, "tenant_id", 0)
	n, err = isoOrderModel(platform).Count()
	c.check("T03b 平台默认范围只读平台数据(P0-03)", err == nil && n == platformDefault,
		fmt.Sprintf("count=%d want=%d err=%v", n, platformDefault, err))

	n, err = isoOrderModel(aLeader).Count()
	c.check("T01 租户A负责人只见本租户", err == nil && n == aBase, fmt.Sprintf("count=%d want=%d err=%v", n, aBase, err))

	n, err = isoOrderModel(bLeader).Count()
	c.check("T02 租户B负责人只见本租户(1条)", err == nil && n == 1, fmt.Sprintf("count=%d err=%v", n, err))

	var got []entity.AddonHgexampleTenantOrder
	err = isoOrderModel(bLeader).Scan(&got)
	c.check("T02b 租户B结果不含租户A数据",
		err == nil && len(got) == 1 && got[0].TenantId == 900, fmt.Sprintf("len=%d err=%v", len(got), err))

	m, sql := isoCaptureSQL(isoOrderModel(bMerchant))
	_, _ = m.Count()
	c.check("T04 商户身份叠加 tenant_id+merchant_id",
		strings.Contains(*sql, `"tenant_id"`) && strings.Contains(*sql, `"merchant_id"`), *sql)

	m, sql = isoCaptureSQL(isoOrderModel(bUser))
	_, _ = m.Count()
	c.check("T05 用户身份叠加 tenant_id+user_id",
		strings.Contains(*sql, `"tenant_id"`) && strings.Contains(*sql, `"user_id"`), *sql)

	n, err = isoOrderModel(aUser).Count()
	c.check("T06 租户A用户(user123)不见他人订单", err == nil && n == 0, fmt.Sprintf("count=%d err=%v", n, err))

	m, sql = isoCaptureSQL(isoOrderModel(aLeader))
	_, _ = m.Count()
	c.check("T01b 租户A按 tenant_id 过滤", strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- 系统调用与异常身份 ----------------
	// P0-01：无身份上下文不再隐式全量。未声明 SystemScope 时必须 fail-closed。
	m, sql = isoCaptureSQL(isoOrderModel(isoCtx()))
	_, _ = m.Count()
	c.check("T11 无身份缺 SystemScope 时 fail-closed(P0-01)",
		strings.Contains(*sql, "1=0"), *sql)

	// 显式全租户作用域：等价旧「跨租户批处理」语义，且带用途审计
	m, sql = isoCaptureSQL(isoOrderModel(contexts.WithSystemScope(isoCtx(), contexts.NewAllScope("test:batch"))))
	_, _ = m.Count()
	c.check("T11b 显式 all 作用域跨租户放行(P0-01)",
		!strings.Contains(*sql, "1=0") && !strings.Contains(*sql, `"tenant_id"`), *sql)

	// 指定租户作用域：仅该租户
	m, sql = isoCaptureSQL(isoOrderModel(contexts.WithSystemScope(isoCtx(), contexts.NewTenantScope(8, "test:tenant"))))
	_, _ = m.Count()
	c.check("T11c 显式 tenant 作用域收敛到指定租户(P0-01)",
		strings.Contains(*sql, `"tenant_id"`) && !strings.Contains(*sql, "1=0"), *sql)

	// 平台作用域：仅 tenant_id=0
	m, sql = isoCaptureSQL(isoOrderModel(contexts.WithSystemScope(isoCtx(), contexts.NewPlatformScope("test:platform"))))
	_, _ = m.Count()
	c.check("T11d 显式 platform 作用域只读平台数据(P0-01)",
		strings.Contains(*sql, `"tenant_id"`), *sql)

	// 已绑定身份的上下文不得通过 SystemScope 绕过身份隔离
	bypassCtx := contexts.WithSystemScope(aUser, contexts.NewAllScope("test:forge"))
	m, sql = isoCaptureSQL(isoOrderModel(bypassCtx))
	_, _ = m.Count()
	c.check("T11e 已认证身份不可用 SystemScope 提权(P0-01)",
		strings.Contains(*sql, `"tenant_id"`), *sql)

	badCtx := isoCtx()
	contexts.SetUser(badCtx, &model.Identity{Id: 999, DeptType: consts.DeptTypeTenant, TenantId: 0})
	m, sql = isoCaptureSQL(isoOrderModel(badCtx))
	_, _ = m.Count()
	c.check("非平台身份缺租户ID时 fail-closed", strings.Contains(*sql, "1=0"), *sql)

	m, sql = isoCaptureSQL(handler.Model(g.DB().Model("hg_p2_not_exist").Ctx(bLeader).Safe()))
	_, _ = m.Count()
	c.check("T10 元数据缺失 fail-closed 且不 panic", strings.Contains(*sql, "1=0"), *sql)

	m, sql = isoCaptureSQL(handler.Model(g.DB().Model("hg_sys_tenant").Ctx(bLeader).Safe()))
	_, _ = m.Count()
	c.check("平台共享表对租户身份放行",
		!strings.Contains(*sql, "1=0") && !strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- 租户关系解析 ----------------
	tr, err := hgorm.GetTenantRelation(ctx, 13)
	c.check("T12 user123(member.tree缺失)可解析",
		err == nil && tr != nil && tr.TenantId == 8 && tr.MerchantId == 11 && tr.UserId == 13,
		fmt.Sprintf("tr=%+v err=%v", tr, err))

	tr, err = hgorm.GetTenantRelation(ctx, 900)
	c.check("租户B负责人 TenantId=900", err == nil && tr != nil && tr.TenantId == 900, fmt.Sprintf("tr=%+v err=%v", tr, err))

	tr, err = hgorm.GetTenantRelation(ctx, 1)
	c.check("平台admin TenantId=0", err == nil && tr != nil && tr.TenantId == 0, fmt.Sprintf("tr=%+v err=%v", tr, err))

	// ---------------- 写隔离 ----------------
	insertOrder := func(cc context.Context, data g.Map) error {
		_, e := handler.Model(g.DB().Model(isoOrderTable).Ctx(cc).Safe()).Hook(hook.SaveTenant).Data(data).Insert()
		return e
	}

	err = insertOrder(bLeader, g.Map{
		"tenant_id": 8, "merchant_id": 901, "user_id": 902,
		"product_name": "跨租户注入", "order_sn": "P2TESTX0001", "money": 1, "status": 1,
	})
	c.check("T07 租户B提交tenant_id=8被拒绝",
		err != nil && strings.Contains(err.Error(), "跨租户"), fmt.Sprintf("err=%v", err))

	// merchant_id/user_id 为订单表 NOT NULL 列，须由业务显式提供
	err = insertOrder(bLeader, g.Map{
		"merchant_id": 901, "user_id": 902,
		"product_name": "P2自动归属", "order_sn": "P2TESTB0002", "money": 2, "status": 1,
	})
	c.check("T08 租户B写入成功", err == nil, fmt.Sprintf("err=%v", err))

	v, e := g.DB().Model(isoOrderTable).Ctx(ctx).Fields("tenant_id").Where("order_sn", "P2TESTB0002").Value()
	c.check("T08b 自动填充 tenant_id=900", e == nil && v.Int64() == 900, fmt.Sprintf("tenant_id=%v err=%v", v, e))

	err = insertOrder(bLeader, g.Map{
		"tenant_id": 0, "merchant_id": 901, "user_id": 902,
		"product_name": "P2伪造0", "order_sn": "P2TESTB0003", "money": 3, "status": 1,
	})
	v, e = g.DB().Model(isoOrderTable).Ctx(ctx).Fields("tenant_id").Where("order_sn", "P2TESTB0003").Value()
	c.check("T08c 提交tenant_id=0被覆盖为900", err == nil && e == nil && v.Int64() == 900,
		fmt.Sprintf("tenant_id=%v err=%v/%v", v, err, e))

	err = insertOrder(bMerchant, g.Map{
		"user_id": 902, "product_name": "P2商户写入", "order_sn": "P2TESTB0004", "money": 6, "status": 1,
	})
	rec, e := isoOrderRow(ctx, "P2TESTB0004")
	c.check("T08d 商户写入自动填充 tenant_id/merchant_id",
		err == nil && e == nil && rec != nil && rec["tenant_id"].Int64() == 900 && rec["merchant_id"].Int64() == 901,
		fmt.Sprintf("row=%v err=%v/%v", rec, err, e))

	err = insertOrder(bUser, g.Map{
		"merchant_id": 11, "product_name": "P2用户伪造商户", "order_sn": "P2TESTB0005", "money": 7, "status": 1,
	})
	c.check("T08e 用户伪造他租户merchant_id被拒绝",
		err != nil && strings.Contains(err.Error(), "关系不匹配"), fmt.Sprintf("err=%v", err))

	err = insertOrder(bUser, g.Map{
		"product_name": "P2用户写入", "order_sn": "P2TESTB0006", "money": 8, "status": 1,
	})
	rec, e = isoOrderRow(ctx, "P2TESTB0006")
	c.check("T08f 用户写入自动填充三级归属",
		err == nil && e == nil && rec != nil && rec["tenant_id"].Int64() == 900 &&
			rec["merchant_id"].Int64() == 901 && rec["user_id"].Int64() == 902,
		fmt.Sprintf("row=%v err=%v/%v", rec, err, e))

	err = insertOrder(bMerchant, g.Map{
		"tenant_id": 8, "user_id": 902, "product_name": "P2商户跨租户", "order_sn": "P2TESTB0007", "money": 9, "status": 1,
	})
	c.check("T07b 商户提交tenant_id=8被拒绝",
		err != nil && strings.Contains(err.Error(), "跨租户"), fmt.Sprintf("err=%v", err))

	err = insertOrder(platform, g.Map{
		"tenant_id": 8, "merchant_id": 11, "user_id": 12,
		"product_name": "P2平台代写", "order_sn": "P2TESTP0001", "money": 4, "status": 1,
	})
	c.check("T09 平台代写tenant_id=8成功", err == nil, fmt.Sprintf("err=%v", err))

	err = insertOrder(platform, g.Map{
		"tenant_id": 900, "merchant_id": 11, "user_id": 12,
		"product_name": "P2关系错配", "order_sn": "P2TESTP0002", "money": 5, "status": 1,
	})
	c.check("T09b 平台代写租户/商户关系错配被拒绝", err != nil, fmt.Sprintf("err=%v", err))

	// 夹具1条 + 租户B成功写入4条（B0002/B0003/B0004/B0006）
	n, err = isoOrderModel(bLeader).Count()
	c.check("T02c 写入后租户B仍只见本租户(5条)", err == nil && n == 5, fmt.Sprintf("count=%d err=%v", n, err))
	n, err = isoOrderModel(aLeader).Count()
	c.check("T01c 写入后租户A仍只见本租户", err == nil && n == aBase+1, fmt.Sprintf("count=%d want=%d err=%v", n, aBase+1, err))

	total1 := totalBase + 6 // 夹具1 + 租户B4 + 平台代写1

	// ---------------- Select 兜底审计 ----------------
	bypass := func(cc context.Context) *gdb.Model {
		return handler.Model(g.DB().Model(isoOrderTable).Ctx(cc).Safe(), &handler.Option{SkipFilterTenant: true})
	}

	// 显式设定两种配置分别验证，使断言不依赖环境默认值（默认值可能随收编进度调整为 true）
	isoSetCfg(t, "multiTenant.blockOnMissing", false)
	n, err = bypass(bLeader).Count()
	c.check("T15a blockOnMissing=false 时绕过仅告警不阻断", err == nil && n == total1, fmt.Sprintf("count=%d want=%d err=%v", n, total1, err))

	isoSetCfg(t, "multiTenant.blockOnMissing", true)
	n, err = bypass(bLeader).Count()
	c.check("T15b blockOnMissing=true 时阻断绕过查询",
		err != nil && strings.Contains(err.Error(), "多租户审计拦截"), fmt.Sprintf("count=%d err=%v", n, err))

	n, err = isoOrderModel(bLeader).Count()
	c.check("T15f 正常隔离查询不被审计误伤", err == nil && n == 5, fmt.Sprintf("count=%d err=%v", n, err))

	_, err = handler.Model(g.DB().Model("hg_sys_tenant").Ctx(bLeader).Safe(), &handler.Option{SkipFilterTenant: true}).Count()
	c.check("T15c 平台共享表不触发审计阻断", err == nil, fmt.Sprintf("err=%v", err))

	_, err = bypass(isoCtx()).Count()
	c.check("T15d 无身份上下文不审计", err == nil, fmt.Sprintf("err=%v", err))

	_, err = bypass(platform).Count()
	c.check("T15e 平台身份不审计", err == nil, fmt.Sprintf("err=%v", err))
	isoSetCfg(t, "multiTenant.blockOnMissing", false)

	// ---------------- 总开关回滚 ----------------
	isoSetCfg(t, "multiTenant.enable", false)
	n, err = isoOrderModel(bLeader).Count()
	c.check("T16a 关闭后不做行级过滤", err == nil && n == total1, fmt.Sprintf("count=%d want=%d err=%v", n, total1, err))

	err = insertOrder(bLeader, g.Map{
		"tenant_id": 8, "merchant_id": 11, "user_id": 12,
		"product_name": "P2回滚写入", "order_sn": "P2TESTRB0001", "money": 1, "status": 1,
	})
	c.check("T16b 关闭后不介入归属校验与填充", err == nil, fmt.Sprintf("err=%v", err))

	isoSetCfg(t, "multiTenant.enable", true)
	n, err = isoOrderModel(bLeader).Count()
	c.check("T16c 重新开启后恢复隔离(5条)", err == nil && n == 5, fmt.Sprintf("count=%d err=%v", n, err))

	// ---------------- P2-8 核心业务表 ----------------
	p2Tables := []string{
		"hg_admin_order", "hg_admin_cash", "hg_admin_credits_log", "hg_pay_log", "hg_pay_refund",
		"hg_sys_attachment", "hg_sys_log", "hg_sys_login_log", "hg_sys_sms_log", "hg_sys_ems_log",
	}
	var badTables []string
	for _, tb := range p2Tables {
		mm, ss := isoCaptureSQL(handler.Model(g.DB().Model(tb).Ctx(bLeader).Safe(), &handler.Option{FilterAuth: false}))
		_, _ = mm.Count()
		if !strings.Contains(*ss, `"tenant_id"`) {
			badTables = append(badTables, tb)
		}
	}
	c.check("T17a 10张核心表均按 tenant_id 过滤", len(badTables) == 0, fmt.Sprintf("未过滤=%v", badTables))

	credits := func(cc context.Context) *gdb.Model {
		return handler.Model(g.DB().Model("hg_admin_credits_log").Ctx(cc).Safe(),
			&handler.Option{FilterAuth: false, CrossTenant: true})
	}
	n, err = credits(platform).Count()
	c.check("T17b 平台超管跨租户可见全部资金流水", err == nil && n == cTotal, fmt.Sprintf("count=%d want=%d err=%v", n, cTotal, err))
	n, err = credits(aLeader).Count()
	c.check("T17c 租户A只见本租户流水", err == nil && n == cA, fmt.Sprintf("count=%d want=%d err=%v", n, cA, err))
	n, err = credits(bLeader).Count()
	c.check("T17d 租户B只见本租户流水(存量已正确回填)", err == nil && n == cB, fmt.Sprintf("count=%d want=%d err=%v", n, cB, err))

	// ---------------- 租户生命周期 ----------------
	_, err = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", 900).Data("status", consts.TenantStatusDisabled).Update()
	c.check("停用租户B", err == nil, fmt.Sprintf("err=%v", err))
	// 直改库绕过租户服务的主动失效钩子，需手动失效短时缓存（G-10），
	// 否则 TTL 内身份绑定仍命中旧缓存。生产路径经 service.Status 自动失效。
	tenantconf.InvalidateTenantCache(ctx, 900)
	err = isoBind(isoCtx(), 900)
	c.check("T13 停用后租户B负责人绑定被拒",
		err != nil && strings.Contains(err.Error(), "停用"), fmt.Sprintf("err=%v", err))
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", 900).Data("status", consts.TenantStatusEnabled).Update()
	tenantconf.InvalidateTenantCache(ctx, 900)

	// ---------------- 时区 ----------------
	// 夹具租户由 ORM 于数秒前写入，校验绝对时间与本地渲染均无 8 小时偏差
	var tn *entity.SysTenant
	if err = dao.SysTenant.Ctx(ctx).WherePri(900).Scan(&tn); err == nil && tn != nil && tn.CreatedAt != nil {
		diff := time.Since(tn.CreatedAt.Time)
		if diff < 0 {
			diff = -diff
		}
		c.check("T14a created_at 绝对时间无时区偏差", diff < 5*time.Minute, fmt.Sprintf("diff=%v", diff))
		want := tn.CreatedAt.Time.In(time.Local).Format("2006-01-02 15:04:05")
		c.check("T14b created_at 按本地墙钟渲染", tn.CreatedAt.String() == want,
			fmt.Sprintf("got=%v want=%v", tn.CreatedAt.String(), want))
	} else {
		c.check("T14 读取夹具租户", false, fmt.Sprintf("err=%v", err))
	}

	// ---------------- 清理核对 ----------------
	isoCleanup(ctx)
	left := isoCount(ctx, isoOrderTable, "order_sn like ?", "P2TEST%")
	mleft := isoCount(ctx, "hg_admin_member", "id", []int64{900, 901, 902})
	dleft := isoCount(ctx, "hg_admin_dept", "id", []int64{900, 901, 902})
	tleft := isoCount(ctx, "hg_sys_tenant", "id", 900)
	total := isoCount(ctx, isoOrderTable)
	c.check("夹具已清理且基线复原",
		left == 0 && mleft == 0 && dleft == 0 && tleft == 0 && total == totalBase,
		fmt.Sprintf("order=%d member=%d dept=%d tenant=%d total=%d want=%d", left, mleft, dleft, tleft, total, totalBase))

	t.Logf("==== 跨租户基线结果：PASS=%d FAIL=%d ====", c.pass, c.fail)
}

// TestTenantIsolationLogicLayer 经真实 logic 层（Fields/分页/排序/ScanAndCount + FilterAuth + 审计钩子）
// 验证读隔离，避免只覆盖 ORM 层而遗漏业务入口的组合行为。只读，不产生数据。
func TestTenantIsolationLogicLayer(t *testing.T) {
	ctx := isoCtx()
	if !isoSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过 logic 层隔离验证")
	}

	aBase := isoCount(ctx, isoOrderTable, "tenant_id", 8)
	totalBase := isoCount(ctx, isoOrderTable)

	list := func(c context.Context) (int, []*addonsysin.TenantOrderListModel, error) {
		in := &addonsysin.TenantOrderListInp{}
		in.Page = 1
		in.PerPage = 20
		l, n, err := addonservice.SysTenantOrder().List(c, in)
		return n, l, err
	}

	platform := isoMustBind(t, "admin(1)", 1)
	n, rows, err := list(platform)
	if err != nil {
		t.Fatalf("平台列表查询失败: %+v", err)
	}
	// P0-03：业务模块平台默认只读 tenant_id=0，不再隐式跨租户。
	platformBase := isoCount(ctx, isoOrderTable, "tenant_id", 0)
	if n != platformBase {
		t.Errorf("平台默认范围应只见平台订单: got=%d want=%d", n, platformBase)
	}
	t.Logf("平台默认列表 totalCount=%d rows=%d", n, len(rows))

	// 平台超管运维视图（显式跨租户）可见全部
	nOps, errOps := isoOrderModelOps(platform).Count()
	if errOps != nil || nOps != totalBase {
		t.Errorf("平台超管运维视图应可见全部订单: got=%d want=%d err=%v", nOps, totalBase, errOps)
	}

	aLeader := isoMustBind(t, "ameng(8)", 8)
	n, rows, err = list(aLeader)
	if err != nil {
		t.Fatalf("租户A列表查询失败: %+v", err)
	}
	if n != aBase {
		t.Errorf("租户A应只见本租户订单: got=%d want=%d", n, aBase)
	}
	for _, r := range rows {
		if r.TenantId != 8 {
			t.Errorf("租户A列表混入他租户数据: tenantId=%d", r.TenantId)
		}
	}

	aUser := isoMustBind(t, "user123(13)", 13)
	n, _, err = list(aUser)
	if err != nil {
		t.Fatalf("租户A用户列表查询失败: %+v", err)
	}
	if n != 0 {
		t.Errorf("租户A用户不应见他人订单: got=%d want=0", n)
	}

	// 客户端伪造他租户ID 时，请求模型不接收归属字段，仍只返回本租户数据。
	in := &addonsysin.TenantOrderListInp{}
	in.Page = 1
	in.PerPage = 20
	if err = gconv.Scan(g.Map{"tenantId": 999, "merchantId": 999, "userId": 999}, in); err != nil {
		t.Fatalf("构造伪造归属过滤请求失败: %+v", err)
	}
	_, n, err = addonservice.SysTenantOrder().List(aLeader, in)
	if err != nil {
		t.Fatalf("带伪造归属字段的列表查询失败: %+v", err)
	}
	if n != aBase {
		t.Errorf("伪造归属字段不得改变本租户查询范围: got=%d want=%d", n, aBase)
	}
}
