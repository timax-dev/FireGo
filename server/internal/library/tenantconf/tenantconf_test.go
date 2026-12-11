// 租户级配置与字典覆盖测试（实施清单 P3-4 验收，对应测试矩阵 T19 系列）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantConf -v
//
// 依赖标准种子数据（平台 admin=1、租户A 负责人=8）。夹具使用 910 系列，
// 与 hgorm 隔离基线的 900 系列错开，避免同库并行相互污染；用完即删。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"

	_ "hotgo/internal/logic/admin"
	_ "hotgo/internal/logic/sys"
)

const (
	tcTenantB = int64(910) // 夹具租户B
	tcTenantA = int64(8)   // 种子租户A
)

type tcChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *tcChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func tcCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func tcMustBind(t *testing.T, name string, id int64) context.Context {
	ctx := tcCtx()
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: id, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定 %s 失败: %+v", name, err)
	}
	return ctx
}

// tcTenantOf 读取已绑定上下文的租户ID（平台身份为0），用于断言归属解析结果。
func tcTenantOf(ctx context.Context) int64 {
	return contexts.GetTenantId(ctx)
}

// modelIdentity 构造管理员身份声明指针，供 BindUserContext 直接调用（与 tcMustBind 同口径）。
func modelIdentity(id int64) *model.Identity {
	return &model.Identity{Id: id, App: consts.AppAdmin, LoginAt: gtime.Now()}
}

func tcCount(ctx context.Context, table string, where ...any) int {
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

// tcOpsCount 走平台运维跨租户入口统计（P0-03：平台超管显式跨租户）。
func tcOpsCount(ctx context.Context, table string, where ...any) int {
	m := handler.Model(g.DB().Model(table).Ctx(ctx), handler.PlatformOpsOption())
	if len(where) > 0 {
		m = m.Where(where[0], where[1:]...)
	}
	n, err := m.Count()
	if err != nil {
		return -1
	}
	return n
}

func tcSeedReady(ctx context.Context) bool {
	return tcCount(ctx, "hg_admin_member", gdbMap("id", 1, "tenant_id", 0)) == 1 &&
		tcCount(ctx, "hg_admin_member", gdbMap("id", 8, "tenant_id", 8)) == 1 &&
		tcCount(ctx, "hg_admin_dept", "id", 100) == 1 &&
		tcCount(ctx, "hg_admin_role", "id", 200) == 1 &&
		tcCount(ctx, "hg_sys_config", gdbMap("key", "basicName", "tenant_id", 0)) == 1
}

func gdbMap(kv ...any) g.Map {
	m := g.Map{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[fmt.Sprint(kv[i])] = kv[i+1]
	}
	return m
}

func tcFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id", tcTenantB) == 0 &&
		tcCount(ctx, "hg_admin_dept", "id", tcTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "id", tcTenantB) == 0 &&
		tcCount(ctx, "hg_sys_config", "tenant_id", tcTenantB) == 0 &&
		tcCount(ctx, "hg_sys_dict_data", "type", "p3tc_type") == 0 &&
		tcCount(ctx, "hg_sys_dict_type", "type", "p3tc_type") == 0
}

func tcSetup(ctx context.Context) error {
	salt := "p3salt"
	pwd := gmd5.MustEncryptString("123456" + salt)

	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": tcTenantB, "name": "P3配置测试租户B", "code": "p3_tenant_b", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": tcTenantB, "pid": 100, "type": consts.DeptTypeTenant, "name": "P3配置测试租户B",
		"level": 2, "tree": "tr_100", "tenant_id": tcTenantB, "status": 1,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": tcTenantB, "username": "p3_tenant_b", "real_name": "P3租户B负责人", "dept_id": tcTenantB,
		"role_id": 200, "tenant_id": tcTenantB, "pid": 1, "level": 2, "tree": "tr_1",
		"salt": salt, "password_hash": pwd, "status": 1,
	}).Save(); err != nil {
		return err
	}

	// 平台默认字典夹具：同一类型下两条平台数据
	if _, err := g.DB().Model("hg_sys_dict_type").Ctx(ctx).Data(g.Map{
		"pid": 0, "name": "P3配置测试字典", "type": "p3tc_type", "status": 1, "tenant_id": 0,
	}).Insert(); err != nil {
		return err
	}
	for i, label := range []string{"平台选项一", "平台选项二"} {
		if _, err := g.DB().Model("hg_sys_dict_data").Ctx(ctx).Data(g.Map{
			"type": "p3tc_type", "label": label, "value": fmt.Sprintf("p%d", i+1),
			"value_type": "string", "sort": i + 1, "status": 1, "tenant_id": 0,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

func tcCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_dict_data").Ctx(ctx).Where("type", "p3tc_type").Delete()
	_, _ = g.DB().Model("hg_sys_dict_type").Ctx(ctx).Where("type", "p3tc_type").Delete()
	_, _ = g.DB().Model("hg_sys_config").Ctx(ctx).WhereIn("tenant_id", []int64{tcTenantB, tcTenantA}).Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", tcTenantB).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", tcTenantB).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", tcTenantB).Delete()
	tenantconf.Invalidate(ctx, 0)
}

// tcBasicName 读取指定身份下生效的站点名称
func tcBasicName(ctx context.Context) (string, error) {
	res, err := service.SysConfig().GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		return "", err
	}
	return g.NewVar(res.List["basicName"]).String(), nil
}

func TestTenantConf(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪（需 admin=1 / 租户A负责人=8 / 平台 basicName 配置），跳过 P3-4 基线")
	}
	if !tcFixtureFree(ctx) {
		t.Fatal("夹具 910 或 p3tc_type 已被占用，跳过 P3-4 基线以免污染现有数据")
	}
	t.Cleanup(func() { tcCleanup(context.Background()) })
	if err := tcSetup(ctx); err != nil {
		t.Fatalf("夹具创建失败: %+v", err)
	}

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	bLeader := tcMustBind(t, "p3_tenant_b(910)", tcTenantB)

	platformName, err := tcBasicName(platform)
	c.check("T19a 平台身份读到平台默认站点名称", err == nil && platformName != "", fmt.Sprintf("name=%q err=%v", platformName, err))

	// ---------------- 平台默认回退 ----------------
	aName0, err := tcBasicName(aLeader)
	c.check("T19b 租户无覆盖时回退平台默认（不读空）", err == nil && aName0 == platformName, fmt.Sprintf("got=%q want=%q err=%v", aName0, platformName, err))

	bName0, err := tcBasicName(bLeader)
	c.check("T19c 另一租户同样回退平台默认", err == nil && bName0 == platformName, fmt.Sprintf("got=%q err=%v", bName0, err))

	// ---------------- 白名单守卫 ----------------
	err = service.SysConfig().UpdateConfigByGroup(bLeader, &sysin.UpdateConfigInp{
		Group: "basic", List: g.Map{"basicSystemOpen": false},
	})
	c.check("T19d 非白名单键拒绝租户覆盖（站点开关）", err != nil, fmt.Sprintf("err=%v", err))

	err = service.SysConfig().UpdateConfigByGroup(bLeader, &sysin.UpdateConfigInp{
		Group: "pay", List: g.Map{"payAlipayAppId": "hacked"},
	})
	c.check("T19e 非白名单分组拒绝租户覆盖（支付）", err != nil, fmt.Sprintf("err=%v", err))

	_, err = tenantconf.EnsureTenantOverride(ctx, tcTenantB, []string{"basicDomain"})
	c.check("T19f 覆盖接口拒绝非白名单键（域名）", err != nil, fmt.Sprintf("err=%v", err))

	// ---------------- 租户覆盖生效且不影响平台 ----------------
	wantB := "P3租户B站点"
	err = service.SysConfig().UpdateConfigByGroup(bLeader, &sysin.UpdateConfigInp{
		Group: "basic", List: g.Map{"basicName": wantB},
	})
	c.check("T19g 租户可保存白名单展示项", err == nil, fmt.Sprintf("err=%v", err))

	bName1, err := tcBasicName(bLeader)
	c.check("T19h 租户读到自己的覆盖值", err == nil && bName1 == wantB, fmt.Sprintf("got=%q want=%q err=%v", bName1, wantB, err))

	pName1, err := tcBasicName(platform)
	c.check("T19i 平台默认值未被租户改写", err == nil && pName1 == platformName, fmt.Sprintf("got=%q want=%q err=%v", pName1, platformName, err))

	aName1, err := tcBasicName(aLeader)
	c.check("T19j 其他租户不受影响（缓存按租户隔离）", err == nil && aName1 == platformName, fmt.Sprintf("got=%q want=%q err=%v", aName1, platformName, err))

	nPlatformRow := tcCount(ctx, "hg_sys_config", gdbMap("key", "basicName", "tenant_id", 0, "value", platformName))
	nBRow := tcCount(ctx, "hg_sys_config", gdbMap("key", "basicName", "tenant_id", tcTenantB, "value", wantB))
	c.check("T19k 覆盖以新增租户行实现，平台行原值保留", nPlatformRow == 1 && nBRow == 1, fmt.Sprintf("platformRow=%d tenantRow=%d", nPlatformRow, nBRow))

	// ---------------- 进程级全局单例不被污染 ----------------
	payConf, err := service.SysConfig().GetPay(bLeader)
	payOK := err == nil && payConf != nil
	if payOK {
		// 租户上下文下取到的支付配置必须与平台一致
		payPlatform, e2 := service.SysConfig().GetPay(platform)
		payOK = e2 == nil && gjson.MustEncodeString(payConf) == gjson.MustEncodeString(payPlatform)
	}
	c.check("T19l 支付全局单例在租户上下文仍取平台值", payOK, fmt.Sprintf("err=%v", err))

	wxConf, errWx := service.SysConfig().GetWechat(bLeader)
	wxPlatform, errWxP := service.SysConfig().GetWechat(platform)
	c.check("T19m 微信全局单例在租户上下文仍取平台值",
		errWx == nil && errWxP == nil && gjson.MustEncodeString(wxConf) == gjson.MustEncodeString(wxPlatform),
		fmt.Sprintf("err=%v", errWx))

	// ---------------- 字典整类覆盖 ----------------
	aOpts, err := service.SysDictData().Select(aLeader, &sysin.DataSelectInp{Type: "p3tc_type"})
	c.check("T19n 租户无字典覆盖时回退平台默认", err == nil && len(aOpts) == 2, fmt.Sprintf("n=%d err=%v", len(aOpts), err))

	// 租户B 新增自己的字典类型与数据，形成整类覆盖
	typeID, err := g.DB().Model("hg_sys_dict_type").Ctx(ctx).Data(g.Map{
		"pid": 0, "name": "P3租户B字典", "type": "p3tc_type", "status": 1, "tenant_id": tcTenantB,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("租户字典类型创建失败: %+v", err)
	}
	if _, err = g.DB().Model("hg_sys_dict_data").Ctx(ctx).Data(g.Map{
		"type": "p3tc_type", "label": "租户B选项", "value": "b1",
		"value_type": "string", "sort": 1, "status": 1, "tenant_id": tcTenantB,
	}).Insert(); err != nil {
		t.Fatalf("租户字典数据创建失败: %+v", err)
	}
	_ = typeID

	bOpts, err := service.SysDictData().Select(bLeader, &sysin.DataSelectInp{Type: "p3tc_type"})
	bOnly := err == nil && len(bOpts) == 1
	if bOnly {
		bOnly = g.NewVar(bOpts[0].Value).String() == "b1"
	}
	c.check("T19o 租户整类覆盖后只见自己的字典项", bOnly, fmt.Sprintf("n=%d err=%v", len(bOpts), err))

	aOpts2, err := service.SysDictData().Select(aLeader, &sysin.DataSelectInp{Type: "p3tc_type"})
	c.check("T19p 其他租户字典不受影响", err == nil && len(aOpts2) == 2, fmt.Sprintf("n=%d err=%v", len(aOpts2), err))

	// ---------------- 租户不得改平台字典 ----------------
	platformDataID, err := g.DB().Model("hg_sys_dict_data").Ctx(ctx).
		Fields("id").Where(gdbMap("type", "p3tc_type", "tenant_id", 0)).OrderAsc("id").Value()
	if err != nil {
		t.Fatalf("读取平台字典ID失败: %+v", err)
	}
	err = service.SysDictData().Delete(bLeader, &sysin.DictDataDeleteInp{Id: platformDataID.Int64()})
	c.check("T19q 租户不能删除平台默认字典数据", err != nil, fmt.Sprintf("err=%v", err))

	nPlatformData := tcCount(ctx, "hg_sys_dict_data", gdbMap("type", "p3tc_type", "tenant_id", 0))
	c.check("T19r 平台字典数据条数未变", nPlatformData == 2, fmt.Sprintf("n=%d want=2", nPlatformData))

	// ---------------- 缺租户身份 fail-closed ----------------
	broken := tcCtx()
	if err := service.AdminSite().BindUserContext(broken, &model.Identity{Id: 8, App: consts.AppAdmin, LoginAt: gtime.Now()}); err == nil {
		// 人为抹掉租户归属，模拟元数据缺失
		if uc := contexts.Get(broken); uc != nil && uc.User != nil {
			uc.User.TenantId = 0
			uc.User.DeptType = consts.DeptTypeMerchant
			_, err := tenantconf.EffectiveRows(broken, "basic")
			c.check("T19s 非平台身份缺租户时拒绝读取（fail-closed）", err != nil, fmt.Sprintf("err=%v", err))
		}
	}

	t.Logf("P3-4 配置与字典覆盖断言：通过 %d，失败 %d", c.pass, c.fail)
}
