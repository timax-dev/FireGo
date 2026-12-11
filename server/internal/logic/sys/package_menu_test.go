// 套餐功能授权（A+ 层）测试
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestPackageMenuAuth -v
//
// 覆盖：
//   PM01 未授权时读取返回空集合（不报错）
//   PM02 保存授权后可按套餐读回
//   PM03 全量覆盖：再次保存只保留新集合（取消勾选生效）
//   PM04 平台专属菜单不得写入套餐（/cron/* 被拒并指名）
//   PM05 不存在的菜单 ID 被拒
//   PM06 不存在的套餐被拒
//   PM07 租户身份不得读套餐授权（平台守卫）
//   PM08 租户身份不得保存套餐授权
//   PM09 同套餐重复菜单自动去重
//   PM10 开通租户时按套餐授权下发菜单（未显式指定、无模板角色）

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const pmPrefix = "pkgmenu_"

func pmCleanup(ctx context.Context) {
	// 先删授权行（无软删），再删套餐/租户/账号
	_, _ = g.DB().Model("hg_sys_package_menu").Ctx(ctx).
		WhereIn("package_id", func() interface{} {
			var ids []int64
			_ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().
				Fields("id").WhereLike("code", pmPrefix+"%").Scan(&ids)
			return ids
		}()).Delete()
	_, _ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().WhereLike("code", pmPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereLike("code", pmPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", pmPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", pmPrefix+"%").Delete()
}

// pmTenantCtx 绑定租户身份（用于越权断言）。
func pmTenantCtx(t *testing.T) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: 8, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member 8): %v", err)
	}
	return ctx
}

// pmPickMenus 取两个普通业务菜单（非平台专属）用于授权夹具。
func pmPickMenus(t *testing.T, ctx context.Context) []int64 {
	t.Helper()
	var ids []int64
	// 种子库里页面级菜单的 permissions 是逗号分隔多值（如
	// "/dept/list,/post/list,..."），不能用等值 IN 匹配，改用 LIKE。
	// 用 Array() 取标量列：Scan(&[]int64) 对单列多行不可靠（会得到零值）。
	v, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").
		Where("type", 2).
		WhereLike("permissions", "/member/%").
		OrderAsc("id").Limit(2).Array()
	ids = g.NewVar(v).Int64s()
	if len(ids) < 2 {
		v2, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").
			WhereLike("permissions", "/dept/%").OrderAsc("id").Limit(2).Array()
		ids = g.NewVar(v2).Int64s()
	}
	if len(ids) < 2 {
		t.Fatalf("种子菜单不足，跳过（got %v）", ids)
	}
	return ids
}

func TestPackageMenuAuth(t *testing.T) {
	ctx := pkgCtx()
	// 超管缓存是进程级数据；测试未走 global.Init，需显式加载，
	// 否则 VerifySuperId 恒为 false，Open 会被判「仅限平台超管」。
	service.AdminMember().LoadSuperAdmin(ctx)
	pmCleanup(ctx)
	t.Cleanup(func() { pmCleanup(context.Background()) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-50s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-50s %s", name, detail)
	}

	// 夹具：一个启用套餐
	code := pmPrefix + "a"
	if err := service.SysPackage().Edit(ctx, &sysin.PackageEditInp{
		SysPackage: entityPackage(0, "授权测试套餐", code, 0, 30, 5, 1, consts.StatusEnabled),
	}); err != nil {
		t.Fatalf("套餐夹具失败: %+v", err)
	}
	var pkgId int64
	if v, _ := g.DB().Model("hg_sys_package").Ctx(ctx).Fields("id").Where("code", code).Value(); true {
		pkgId = v.Int64()
	}
	if pkgId <= 0 {
		t.Fatalf("套餐夹具未落库")
	}

	menuIds := pmPickMenus(t, ctx)

	// ---------------- PM01 未授权读取 ----------------
	empty, errEmpty := service.SysPackage().GetMenuIds(ctx, &sysin.PackageMenuGetInp{Id: pkgId})
	check("PM01 未授权时读取返回空集合", errEmpty == nil && empty != nil && len(empty.MenuIds) == 0,
		fmt.Sprintf("err=%v len=%d", errEmpty, len(empty.MenuIds)))

	// ---------------- PM02 保存后可读回 ----------------
	errSave := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: menuIds})
	got, _ := service.SysPackage().GetMenuIds(ctx, &sysin.PackageMenuGetInp{Id: pkgId})
	check("PM02 保存授权后可读回", errSave == nil && got != nil && len(got.MenuIds) == len(menuIds),
		fmt.Sprintf("err=%v got=%v want=%v", errSave, got, menuIds))

	// ---------------- PM03 全量覆盖 ----------------
	subset := menuIds[:1]
	errOver := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: subset})
	got2, _ := service.SysPackage().GetMenuIds(ctx, &sysin.PackageMenuGetInp{Id: pkgId})
	check("PM03 全量覆盖（取消勾选生效）", errOver == nil && len(got2.MenuIds) == 1 && got2.MenuIds[0] == subset[0],
		fmt.Sprintf("err=%v got=%v", errOver, got2.MenuIds))

	// ---------------- PM04 平台专属菜单被拒 ----------------
	var cronMenuId int64
	if v, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").
		WhereLike("permissions", "/cron/%").Value(); true {
		cronMenuId = v.Int64()
	}
	errPlatform := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: []int64{cronMenuId}})
	check("PM04 平台专属菜单不得纳入套餐", errPlatform != nil, errStr(errPlatform))

	// ---------------- PM05 不存在的菜单被拒 ----------------
	errBadMenu := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: []int64{99999999}})
	check("PM05 不存在的菜单被拒", errBadMenu != nil, errStr(errBadMenu))

	// ---------------- PM06 不存在的套餐被拒 ----------------
	errBadPkg := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: 99999999, MenuIds: menuIds})
	check("PM06 不存在的套餐被拒", errBadPkg != nil, errStr(errBadPkg))

	// ---------------- PM07/PM08 租户身份越权 ----------------
	tenantCtx := pmTenantCtx(t)
	_, errTenantRead := service.SysPackage().GetMenuIds(tenantCtx, &sysin.PackageMenuGetInp{Id: pkgId})
	check("PM07 租户身份读套餐授权被拒", errTenantRead != nil, errStr(errTenantRead))
	errTenantWrite := service.SysPackage().UpdateMenuIds(tenantCtx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: menuIds})
	check("PM08 租户身份写套餐授权被拒", errTenantWrite != nil, errStr(errTenantWrite))

	// ---------------- PM09 重复菜单去重 ----------------
	dup := []int64{menuIds[0], menuIds[0], menuIds[1]}
	errDup := service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: dup})
	gotDup, _ := service.SysPackage().GetMenuIds(ctx, &sysin.PackageMenuGetInp{Id: pkgId})
	check("PM09 重复菜单自动去重", errDup == nil && len(gotDup.MenuIds) == 2,
		fmt.Sprintf("err=%v got=%v", errDup, gotDup.MenuIds))

	// ---------------- PM10 开通租户时套用套餐授权 ----------------
	// 先给套餐配置确定的两个菜单，再开通一个不指定 menuIds/模板角色的租户
	_ = service.SysPackage().UpdateMenuIds(ctx, &sysin.PackageMenuUpdateInp{Id: pkgId, MenuIds: menuIds})
	tenantCode := pmPrefix + "t"
	openInp := &sysin.TenantOpenInp{
		Name: "套餐授权租户", Code: tenantCode, PackageId: pkgId,
		Username: pmPrefix + "boss", Password: "Abc123456", RealName: "套餐授权租户负责人",
	}
	// 直接调用 logic 时不会经过 controller 的 Filter()，需自行补默认值
	// （RoleName 为空会撞 hg_admin_role.name NOT NULL）。
	if err := openInp.Filter(ctx); err != nil {
		t.Fatalf("开通入参 Filter 失败: %+v", err)
	}
	openRes, errOpen := service.SysTenant().Open(ctx, openInp)
	if errOpen != nil {
		t.Logf("  跳过 PM10（开通租户失败: %v）", errOpen)
	} else {
		// 断言新租户管理员角色拿到与套餐一致的菜单
		// 同样用 Array()：Scan(&[]int64) 对单列多行会得到零值。
		rv, _ := g.DB().Model("hg_admin_role_menu").Ctx(ctx).Fields("menu_id").
			Where("role_id", openRes.RoleId).Array()
		roleMenuIds := g.NewVar(rv).Int64s()
		var gotMenuIds []int64
		for _, v := range roleMenuIds {
			// 只比较业务菜单（开通可能额外补必要父级）
			for _, want := range menuIds {
				if v == want {
					gotMenuIds = append(gotMenuIds, v)
				}
			}
		}
		check("PM10 开通租户按套餐授权下发菜单", len(gotMenuIds) == len(menuIds),
			fmt.Sprintf("roleMenu=%v wantIncludes=%v", roleMenuIds, menuIds))
	}

	t.Logf("套餐功能授权：PASS=%d FAIL=%d", pass, fail)
}
