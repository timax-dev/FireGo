package sys

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const platformConfigGuardModule = "platform_config_guard"

var errAddonsConfigTenantRollback = errors.New("addons config tenant test rollback")

type platformConfigGuardTestModule struct {
	skeleton *addons.Skeleton
	ctx      context.Context
}

func (m *platformConfigGuardTestModule) Start(option *addons.Option) error { return nil }
func (m *platformConfigGuardTestModule) Stop() error                       { return nil }
func (m *platformConfigGuardTestModule) Ctx() context.Context              { return m.ctx }
func (m *platformConfigGuardTestModule) GetSkeleton() *addons.Skeleton     { return m.skeleton }
func (m *platformConfigGuardTestModule) Install(context.Context) error     { return nil }
func (m *platformConfigGuardTestModule) Upgrade(context.Context) error     { return nil }
func (m *platformConfigGuardTestModule) UnInstall(context.Context) error   { return nil }

func requireAddonsConfigVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("addons_config 写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func addonsConfigCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func addonsConfigOnTx(ctx, identity context.Context) context.Context {
	return context.WithValue(ctx, consts.ContextHTTPKey, contexts.Get(identity))
}

func addonsConfigValue(ctx context.Context, addonName, key string) (string, error) {
	res, err := service.SysAddonsConfig().GetConfigByGroup(ctx, &sysin.GetAddonsConfigInp{AddonName: addonName, Group: "basic"})
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", nil
	}
	return g.NewVar(res.List[key]).String(), nil
}

func TestAddonsConfigTenantIsolation(t *testing.T) {
	requireAddonsConfigVerifyDB(t)
	_, hasTenantId := reflect.TypeOf(entity.SysAddonsConfig{}).FieldByName("TenantId")
	addonsConfigCheck(t, "AC01 addons_config 模型包含 tenant_id", hasTenantId, "SysAddonsConfig.TenantId")
	addonsConfigCheck(t, "AC02 addons_config 移出共享表白名单", !hgorm.IsSharedTable("hg_sys_addons_config"), "shared=false")
	if !hasTenantId {
		return
	}
	if _, ok := addons.TryGetModule(platformConfigGuardModule); !ok {
		addons.RegisterModule(&platformConfigGuardTestModule{
			skeleton: &addons.Skeleton{Name: platformConfigGuardModule, Label: "平台配置守卫", Scope: consts.ModuleScopePlatform},
			ctx:      context.Background(),
		})
	}

	platform := addonsModuleIdentityCtx(0, consts.DeptTypeCompany, 0)
	tenantA := addonsModuleIdentityCtx(8, consts.DeptTypeTenant, 0)
	tenantB := addonsModuleIdentityCtx(9, consts.DeptTypeTenant, 0)
	impersonatingA := addonsModuleIdentityCtx(0, consts.DeptTypeCompany, 8)
	transactionErr := g.DB().Transaction(platform, func(ctx context.Context, tx gdb.TX) error {
		platform = addonsConfigOnTx(ctx, platform)
		tenantA = addonsConfigOnTx(ctx, tenantA)
		tenantB = addonsConfigOnTx(ctx, tenantB)
		impersonatingA = addonsConfigOnTx(ctx, impersonatingA)
		if _, err := tx.Model("hg_sys_addons_config").Ctx(ctx).Data(g.Map{
			"tenant_id": 0, "addon_name": platformConfigGuardModule, "group": "basic", "name": "平台密钥",
			"type": "string", "key": "secret", "value": "safe", "default_value": "safe", "sort": 1, "status": 1,
		}).Insert(); err != nil {
			t.Errorf("创建平台域配置夹具失败: %v", err)
			return errAddonsConfigTenantRollback
		}

		_, readErr := service.SysAddonsConfig().GetConfigByGroup(tenantA, &sysin.GetAddonsConfigInp{AddonName: platformConfigGuardModule, Group: "basic"})
		addonsConfigCheck(t, "AC03 租户读取 platform 域配置被拒", readErr != nil, fmt.Sprint(readErr))
		writeErr := service.SysAddonsConfig().UpdateConfigByGroup(tenantA, &sysin.UpdateAddonsConfigInp{AddonName: platformConfigGuardModule, Group: "basic", List: g.Map{"secret": "hacked"}})
		addonsConfigCheck(t, "AC04 租户写入 platform 域配置被拒", writeErr != nil, fmt.Sprint(writeErr))

		newDefault := "platform-default-v2"
		platformUpdateErr := service.SysAddonsConfig().UpdateConfigByGroup(ctx, &sysin.UpdateAddonsConfigInp{AddonName: "hgexample", Group: "basic", List: g.Map{"basicTest": newDefault}})
		addonsConfigCheck(t, "AC05 平台更新默认配置成功", platformUpdateErr == nil, fmt.Sprint(platformUpdateErr))
		platformValue, platformErr := addonsConfigValue(ctx, "hgexample", "basicTest")
		aDefault, aDefaultErr := addonsConfigValue(tenantA, "hgexample", "basicTest")
		bDefault, bDefaultErr := addonsConfigValue(tenantB, "hgexample", "basicTest")
		addonsConfigCheck(t, "AC06 平台读回新默认值", platformErr == nil && platformValue == newDefault, fmt.Sprintf("value=%q err=%v", platformValue, platformErr))
		addonsConfigCheck(t, "AC07 租户 A 回退平台默认值", aDefaultErr == nil && aDefault == newDefault, fmt.Sprintf("value=%q err=%v", aDefault, aDefaultErr))
		addonsConfigCheck(t, "AC08 租户 B 回退平台默认值", bDefaultErr == nil && bDefault == newDefault, fmt.Sprintf("value=%q err=%v", bDefault, bDefaultErr))

		tenantValue := "tenant-a-override"
		tenantUpdateErr := service.SysAddonsConfig().UpdateConfigByGroup(tenantA, &sysin.UpdateAddonsConfigInp{AddonName: "hgexample", Group: "basic", List: g.Map{"basicTest": tenantValue}})
		addonsConfigCheck(t, "AC09 租户 A 创建覆盖成功", tenantUpdateErr == nil, fmt.Sprint(tenantUpdateErr))
		aOverride, aOverrideErr := addonsConfigValue(tenantA, "hgexample", "basicTest")
		platformAfter, platformAfterErr := addonsConfigValue(ctx, "hgexample", "basicTest")
		bAfter, bAfterErr := addonsConfigValue(tenantB, "hgexample", "basicTest")
		addonsConfigCheck(t, "AC10 租户 A 读回自己的覆盖", aOverrideErr == nil && aOverride == tenantValue, fmt.Sprintf("value=%q err=%v", aOverride, aOverrideErr))
		addonsConfigCheck(t, "AC11 租户覆盖不污染平台", platformAfterErr == nil && platformAfter == newDefault, fmt.Sprintf("value=%q err=%v", platformAfter, platformAfterErr))
		addonsConfigCheck(t, "AC12 租户覆盖不污染租户 B", bAfterErr == nil && bAfter == newDefault, fmt.Sprintf("value=%q err=%v", bAfter, bAfterErr))

		var platformRows, tenantARows, tenantBRows int
		// 同一键必须同时保留平台默认行与 A 的覆盖行，且 B 不得生成覆盖行。
		platformRows, _ = tx.Model("hg_sys_addons_config").Ctx(ctx).Where("addon_name", "hgexample").Where("key", "basicTest").Where("tenant_id", 0).Where("value", newDefault).Count()
		tenantARows, _ = tx.Model("hg_sys_addons_config").Ctx(ctx).Where("addon_name", "hgexample").Where("key", "basicTest").Where("tenant_id", 8).Where("value", tenantValue).Count()
		tenantBRows, _ = tx.Model("hg_sys_addons_config").Ctx(ctx).Where("addon_name", "hgexample").Where("key", "basicTest").Where("tenant_id", 9).Count()
		addonsConfigCheck(t, "AC13 覆盖物理行严格按租户隔离", platformRows == 1 && tenantARows == 1 && tenantBRows == 0, fmt.Sprintf("platform=%d A=%d B=%d", platformRows, tenantARows, tenantBRows))

		impersonatedValue, impersonatedErr := addonsConfigValue(impersonatingA, "hgexample", "basicTest")
		addonsConfigCheck(t, "AC14 平台代管读取租户 A 覆盖", impersonatedErr == nil && impersonatedValue == tenantValue, fmt.Sprintf("value=%q err=%v", impersonatedValue, impersonatedErr))
		impersonatedWriteErr := service.SysAddonsConfig().UpdateConfigByGroup(impersonatingA, &sysin.UpdateAddonsConfigInp{AddonName: "hgexample", Group: "basic", List: g.Map{"basicTest": "impersonation-write"}})
		addonsConfigCheck(t, "AC15 平台只读代管写配置被拒", impersonatedWriteErr != nil, fmt.Sprint(impersonatedWriteErr))

		invalidKeyErr := service.SysAddonsConfig().UpdateConfigByGroup(tenantA, &sysin.UpdateAddonsConfigInp{AddonName: "hgexample", Group: "basic", List: g.Map{"notInTemplate": "blocked"}})
		addonsConfigCheck(t, "AC16 租户覆盖非默认模板 key 被拒", invalidKeyErr != nil && strings.Contains(invalidKeyErr.Error(), "平台默认"), fmt.Sprint(invalidKeyErr))

		brokenTenant := addonsModuleIdentityCtx(0, consts.DeptTypeMerchant, 0)
		_, brokenErr := service.SysAddonsConfig().GetConfigByGroup(brokenTenant, &sysin.GetAddonsConfigInp{AddonName: "hgexample", Group: "basic"})
		addonsConfigCheck(t, "AC17 非平台缺租户身份读取 fail-closed", brokenErr != nil, fmt.Sprint(brokenErr))

		platformDomainUpdateErr := service.SysAddonsConfig().UpdateConfigByGroup(ctx, &sysin.UpdateAddonsConfigInp{AddonName: platformConfigGuardModule, Group: "basic", List: g.Map{"secret": "platform-only"}})
		platformDomainValue, platformDomainReadErr := addonsConfigValue(ctx, platformConfigGuardModule, "secret")
		addonsConfigCheck(t, "AC18 平台可维护 platform 域默认配置", platformDomainUpdateErr == nil && platformDomainReadErr == nil && platformDomainValue == "platform-only", fmt.Sprintf("value=%q writeErr=%v readErr=%v", platformDomainValue, platformDomainUpdateErr, platformDomainReadErr))
		return errAddonsConfigTenantRollback
	})
	addonsConfigCheck(t, "AC19 addons_config 集成夹具事务回滚", errors.Is(transactionErr, errAddonsConfigTenantRollback), fmt.Sprint(transactionErr))
}
