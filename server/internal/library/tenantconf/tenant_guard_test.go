// 租户管理接口平台守卫测试（G-04 验收，对应 DoD-3「可防越权」）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantGuard -v
//
// 核心命题：租户主数据为平台级且 Model 跳过租户过滤，一旦 casbin 误将 /tenant/*
// 授给租户角色即可读写全部租户。本测试证明 logic 层显式守卫不依赖菜单授权：
//  1. 租户身份调用全部管理接口被拒（即使 casbin 已误授权）；
//  2. 身份未加载时 fail-closed（GetTenantId 对无身份返回 0，不能误当平台）；
//  3. 平台身份与租户端只读 Info 不受影响（正向对照）。
//
// 依赖标准种子数据（平台 admin=1、租户A 负责人=8、角色 200 key=tenant）。
// 误授权夹具用完即删并重建 casbin 策略，不污染 344 条基线。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/casbin"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// guardMenuNames 租户管理按钮菜单 name（种子 p1_tenant_menu + p3_tenant_open_menu）。
//
// G-06：刻意不硬编码菜单 id。种子用 ALTER SEQUENCE ... RESTART 后按 name 插入菜单、
// 不指定 id，故全新安装与既有开发库的 id 可能整体错位（实测全新库页面 2431、
// 按钮 2432~2439，开发库页面 2432、按钮 2433~2440）。产品侧迁移与前端均按
// name/component 定位，不受影响；测试若硬编码 id 会在全新库上误授错菜单。
var guardMenuNames = []string{
	"/tenant/list", "/tenant/view", "/tenant/edit", "/tenant/delete",
	"/tenant/status", "/tenant/export", "/tenant/open", "/tenant/renew",
}

// guardResolveMenuIds 按 name 解析按钮菜单 id，缺失即致命失败（避免静默少授权导致假阴性）。
func guardResolveMenuIds(ctx context.Context, t *testing.T) []int64 {
	t.Helper()
	vals, err := g.DB().Model("hg_admin_menu").Ctx(ctx).
		Fields("id").WhereIn("name", guardMenuNames).Where("permissions != ''").Array()
	if err != nil {
		t.Fatalf("解析租户管理菜单 id 失败: %+v", err)
	}
	if len(vals) != len(guardMenuNames) {
		t.Fatalf("租户管理按钮菜单不全：got=%d want=%d（种子迁移未完整执行？）", len(vals), len(guardMenuNames))
	}
	ids := make([]int64, 0, len(vals))
	for _, v := range vals {
		ids = append(ids, v.Int64())
	}
	return ids
}

// guardField 读取租户8的指定字段值（夹具核对用，忽略错误时返回零值）。
func guardField(ctx context.Context, field string) string {
	v, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Where("id", tcTenantA).Fields(field).Value()
	return v.String()
}

func TestTenantGuard(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过平台守卫基线")
	}

	service.AdminMember().LoadSuperAdmin(ctx)
	casbin.InitEnforcer(ctx)
	guardMenuIds := guardResolveMenuIds(ctx, t)

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	tenant := tcMustBind(t, "ameng(8)", tcTenantA)
	noIdentity := tcCtx() // 刻意不绑定身份

	// 误授权夹具清理：删除授予角色200的租户管理菜单并重建策略
	t.Cleanup(func() {
		bg := context.Background()
		if _, err := g.DB().Model("hg_admin_role_menu").Ctx(bg).
			Where("role_id", 200).WhereIn("menu_id", guardMenuIds).Delete(); err != nil {
			t.Errorf("清理误授权夹具失败: %+v", err)
		}
		if casbin.Enforcer != nil {
			if err := casbin.Refresh(bg); err != nil {
				t.Errorf("清理后重建 casbin 策略失败: %+v", err)
			}
		}
	})

	// ---------------- 租户身份：全部管理接口被拒 ----------------
	_, _, errList := service.SysTenant().List(tenant, &sysin.TenantListInp{})
	c.check("G01 租户调 List 被拒", errList != nil, fmt.Sprintf("err=%v", errList))
	c.check("G02 List 拒绝码为62(非服务器错误)",
		gerror.Code(errList) == gcode.CodeSecurityReason, fmt.Sprintf("code=%v", gerror.Code(errList)))

	_, errView := service.SysTenant().View(tenant, &sysin.TenantViewInp{Id: tcTenantA})
	c.check("G03 租户调 View 被拒", errView != nil, fmt.Sprintf("err=%v", errView))

	nameBefore := guardField(ctx, "name")
	errEdit := service.SysTenant().Edit(tenant, &sysin.TenantEditInp{
		SysTenant: entity.SysTenant{Id: tcTenantA, Name: "越权改名", Code: "tenant_102"},
	})
	nameAfter := guardField(ctx, "name")
	c.check("G04 租户调 Edit 被拒", errEdit != nil, fmt.Sprintf("err=%v", errEdit))
	c.check("G05 Edit 被拒后数据未被改动", nameBefore == nameAfter, nameBefore+" -> "+nameAfter)

	errDel := service.SysTenant().Delete(tenant, &sysin.TenantDeleteInp{Id: tcTenantA})
	c.check("G06 租户调 Delete 被拒", errDel != nil, fmt.Sprintf("err=%v", errDel))
	c.check("G07 Delete 被拒后租户仍存在",
		tcCount(ctx, "hg_sys_tenant", "id", tcTenantA) == 1, "")

	statusBefore := guardField(ctx, "status")
	errStatus := service.SysTenant().Status(tenant, &sysin.TenantStatusInp{Id: tcTenantA, Status: 2})
	statusAfter := guardField(ctx, "status")
	c.check("G08 租户调 Status 被拒", errStatus != nil, fmt.Sprintf("err=%v", errStatus))
	c.check("G09 Status 被拒后状态未变", statusBefore == statusAfter, statusBefore+" -> "+statusAfter)

	errExport := service.SysTenant().Export(tenant, &sysin.TenantListInp{})
	c.check("G10 租户调 Export 被拒", errExport != nil, fmt.Sprintf("err=%v", errExport))

	_, errOpen := service.SysTenant().Open(tenant, &sysin.TenantOpenInp{
		Name: "越权开通", Code: "p4guard_x", Username: "p4guard_u", Password: "x123456",
	})
	c.check("G11 租户调 Open 被拒", errOpen != nil, fmt.Sprintf("err=%v", errOpen))

	_, errRenew := service.SysTenant().Renew(tenant, &sysin.TenantRenewInp{Id: tcTenantA})
	c.check("G12 租户调 Renew 被拒", errRenew != nil, fmt.Sprintf("err=%v", errRenew))

	// ---------------- 身份未加载：fail-closed ----------------
	_, _, errNoId := service.SysTenant().List(noIdentity, &sysin.TenantListInp{})
	c.check("G13 无身份调 List 被拒(fail-closed)", errNoId != nil, fmt.Sprintf("err=%v", errNoId))

	errNoIdEdit := service.SysTenant().Edit(noIdentity, &sysin.TenantEditInp{
		SysTenant: entity.SysTenant{Id: tcTenantA, Name: "无身份改名", Code: "tenant_102"},
	})
	c.check("G14 无身份调 Edit 被拒(fail-closed)", errNoIdEdit != nil, fmt.Sprintf("err=%v", errNoIdEdit))

	// ---------------- 正向对照：平台身份与租户端只读不受影响 ----------------
	_, total, errPlatform := service.SysTenant().List(platform, &sysin.TenantListInp{})
	c.check("G15 平台调 List 成功", errPlatform == nil && total >= 1,
		fmt.Sprintf("err=%v total=%d", errPlatform, total))

	viewRes, errPView := service.SysTenant().View(platform, &sysin.TenantViewInp{Id: tcTenantA})
	c.check("G16 平台调 View 成功", errPView == nil && viewRes != nil, fmt.Sprintf("err=%v", errPView))

	infoRes, errInfo := service.SysTenant().Info(tenant)
	c.check("G17 租户调 Info 仍可只读本租户",
		errInfo == nil && infoRes != nil && infoRes.Id == tcTenantA && !infoRes.IsPlatform,
		fmt.Sprintf("err=%v", errInfo))

	pInfo, errPInfo := service.SysTenant().Info(platform)
	c.check("G18 平台调 Info 返回 IsPlatform",
		errPInfo == nil && pInfo != nil && pInfo.IsPlatform, fmt.Sprintf("err=%v", errPInfo))

	// ---------------- 核心：casbin 误授权后仍被 logic 守卫拒绝 ----------------
	// 模拟运维误操作：把租户管理全部按钮授给租户角色200，重建策略使授权真实生效。
	rows := make(g.List, 0, len(guardMenuIds))
	for _, id := range guardMenuIds {
		rows = append(rows, g.Map{"role_id": 200, "menu_id": id})
	}
	if _, err := g.DB().Model("hg_admin_role_menu").Ctx(ctx).Data(rows).Insert(); err != nil {
		t.Fatalf("构造误授权夹具失败: %+v", err)
	}
	if err := casbin.Refresh(ctx); err != nil {
		t.Fatalf("误授权后重建策略失败: %+v", err)
	}

	// 先证明误授权确实生效（否则下面的拒绝可能只是 casbin 本来就没授权）
	allowed, errEnforce := casbin.Enforcer.Enforce(casbin.Subject(tcTenantA, "tenant"), "/tenant/list", "GET")
	c.check("G19 误授权已生效(casbin 放行)", errEnforce == nil && allowed,
		fmt.Sprintf("allowed=%v err=%v", allowed, errEnforce))

	_, _, errMis := service.SysTenant().List(tenant, &sysin.TenantListInp{})
	c.check("G20 误授权下 List 仍被 logic 守卫拒绝", errMis != nil, fmt.Sprintf("err=%v", errMis))

	_, errMisView := service.SysTenant().View(tenant, &sysin.TenantViewInp{Id: tcTenantA})
	c.check("G21 误授权下 View 仍被拒绝", errMisView != nil, fmt.Sprintf("err=%v", errMisView))

	errMisEdit := service.SysTenant().Edit(tenant, &sysin.TenantEditInp{
		SysTenant: entity.SysTenant{Id: tcTenantA, Name: "误授权改名", Code: "tenant_102"},
	})
	c.check("G22 误授权下 Edit 仍被拒绝", errMisEdit != nil, fmt.Sprintf("err=%v", errMisEdit))

	errMisDel := service.SysTenant().Delete(tenant, &sysin.TenantDeleteInp{Id: tcTenantA})
	c.check("G23 误授权下 Delete 仍被拒绝", errMisDel != nil, fmt.Sprintf("err=%v", errMisDel))

	// 数据完好性终检
	c.check("G24 全部越权尝试后租户数据完好",
		tcCount(ctx, "hg_sys_tenant", "id", tcTenantA) == 1 && guardField(ctx, "name") == nameBefore,
		"name="+nameBefore)

	if c.fail > 0 {
		t.Errorf("平台守卫断言失败 %d 项（通过 %d 项）", c.fail, c.pass)
	}
}
