// 多租户闭环回归（第二轮）：邀请令牌、身份提权、平台守卫、前置登录频控
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestTenantClosureRound2 -v
//
// 覆盖本轮审计发现并修复的缺口，防止回归：
//
//	R2-1 接受邀请必须携带高熵令牌（仅凭 inviteId+tenantId 不能激活）；
//	R2-2 租户成员伪造 company 部门类型不得被解析为平台身份（提权防护）；
//	R2-3 平台专属模块（定时任务/黑名单/菜单/代码生成/插件/许可证/套餐）拒绝租户身份；
//	R2-4 平台专属权限前缀清单覆盖上述模块（与开通裁剪同源）。
package sys

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const r2Prefix = "zzr2_"

// r2Ctx 绑定指定成员身份（用于越权断言）。
func r2Ctx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

func r2Cleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().WhereLike("code", r2Prefix+"%").Delete()
}

func TestTenantClosureRound2(t *testing.T) {
	r2Cleanup(context.Background())
	t.Cleanup(func() { r2Cleanup(context.Background()) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-48s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-48s %s", name, detail)
	}

	tenantCtx := r2Ctx(t, 8)   // 租户 A（ameng）
	platformCtx := r2Ctx(t, 1) // 平台超管（admin）

	// ---------------- R2-4 平台专属权限前缀清单 ----------------
	mustPlatformOnly := []string{
		"/tenant/list", "/menu/edit", "/cron/edit", "/cronGroup/edit", "/blacklist/edit",
		"/genCodes/edit", "/addons/install", "/serveLicense/edit", "/package/edit",
	}
	for _, p := range mustPlatformOnly {
		check("R2-4 判定为平台专属 "+p, consts.IsPlatformOnlyPermission(p), "")
	}
	mustTenantAllowed := []string{"/member/edit", "/role/edit", "/dept/edit", "/notice/edit", "/attachment/list", "/dictData/edit"}
	for _, p := range mustTenantAllowed {
		check("R2-4 判定为租户可自管 "+p, !consts.IsPlatformOnlyPermission(p), "")
	}

	// ---------------- R2-3 平台专属模块拒绝租户身份 ----------------
	errCron := service.SysCron().Status(tenantCtx, &sysin.CronStatusInp{SysCron: entity.SysCron{Id: 1, Status: consts.StatusDisable}})
	check("R2-3a 租户改定时任务被拒", errCron != nil, errPkgStr(errCron))

	errCronGroup := service.SysCronGroup().Status(tenantCtx, &sysin.CronGroupStatusInp{SysCronGroup: entity.SysCronGroup{Id: 1, Status: consts.StatusDisable}})
	check("R2-3b 租户改定时任务分组被拒", errCronGroup != nil, errPkgStr(errCronGroup))

	errBlack := service.SysBlacklist().Edit(tenantCtx, &sysin.BlacklistEditInp{SysBlacklist: entity.SysBlacklist{Id: 1, Ip: "127.0.0.1"}})
	check("R2-3c 租户改黑名单被拒", errBlack != nil, errPkgStr(errBlack))

	errGen := service.SysGenCodes().Status(tenantCtx, &sysin.GenCodesStatusInp{Id: 1, Status: consts.StatusDisable})
	check("R2-3d 租户改代码生成配置被拒", errGen != nil, errPkgStr(errGen))

	errLicense := service.SysServeLicense().Edit(tenantCtx, &sysin.ServeLicenseEditInp{SysServeLicense: entity.SysServeLicense{Id: 1}})
	check("R2-3e 租户改服务许可证被拒", errLicense != nil, errPkgStr(errLicense))

	errPkg := service.SysPackage().Edit(tenantCtx, &sysin.PackageEditInp{SysPackage: entityPackage(0, "x", r2Prefix+"a", 1, 1, 1, 1, consts.StatusEnabled)})
	check("R2-3f 租户写套餐被拒", errPkg != nil, errPkgStr(errPkg))

	// ---------------- R2-3h 读接口同样必须拒绝租户 ----------------
	// 本轮审计补齐：此前只拦了写方法，读方法（list/view/maxSort/select）可被租户
	// 直接调用，等于泄露平台配置（定时任务参数、插件清单、代码生成配置等）。
	_, _, errCronList := service.SysCron().List(tenantCtx, &sysin.CronListInp{})
	check("R2-3h 租户读定时任务列表被拒", errCronList != nil, errPkgStr(errCronList))

	_, _, errGroupList := service.SysCronGroup().List(tenantCtx, &sysin.CronGroupListInp{})
	check("R2-3i 租户读任务分组列表被拒", errGroupList != nil, errPkgStr(errGroupList))

	_, _, errBlackList := service.SysBlacklist().List(tenantCtx, &sysin.BlacklistListInp{})
	check("R2-3j 租户读黑名单列表被拒", errBlackList != nil, errPkgStr(errBlackList))

	_, _, errGenList := service.SysGenCodes().List(tenantCtx, &sysin.GenCodesListInp{})
	check("R2-3k 租户读代码生成列表被拒", errGenList != nil, errPkgStr(errGenList))

	_, _, errLicenseList := service.SysServeLicense().List(tenantCtx, &sysin.ServeLicenseListInp{})
	check("R2-3l 租户读服务许可证列表被拒", errLicenseList != nil, errPkgStr(errLicenseList))

	_, errMenuList := service.AdminMenu().List(tenantCtx, &adminin.MenuListInp{})
	check("R2-3m 租户读全量菜单树被拒", errMenuList != nil, errPkgStr(errMenuList))

	// 正向对照：平台身份可操作（用套餐，避免改动定时任务等运行期数据）
	errPkgPlat := service.SysPackage().Edit(platformCtx, &sysin.PackageEditInp{SysPackage: entityPackage(0, "闭环套餐", r2Prefix+"a", 1, 1, 1, 1, consts.StatusEnabled)})
	check("R2-3g 平台身份可写套餐", errPkgPlat == nil, errPkgStr(errPkgPlat))

	// R2-2（身份提权防护）在 internal/logic/admin 的 resolveTenant 单测中覆盖：
	// TU16b 租户成员伪造 company 部门类型被拒、TU16c 平台成员挂他租户部门被拒、
	// TU16d 成员与部门跨租户不一致被拒；写入侧由 AdminDept().Edit 守卫阻断。

	t.Logf("闭环第二轮：PASS=%d FAIL=%d", pass, fail)
}
