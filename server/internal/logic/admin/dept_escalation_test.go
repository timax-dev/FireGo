// 部门类型提权防护测试（写入侧）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestDeptTypeEscalationGuard -v
//
// 背景：身份类型（DeptType）由 hg_admin_dept.type 决定，而部门是租户可编辑的数据。
// 若租户管理员能把自己的部门改成 company，其成员在下一次请求就会被解析成平台身份
// （tenant_id=0），从而绕过 assertPlatform 等平台级守卫 —— 属于垂直提权。
//
// 防线有两层：
//  1. 写入侧（本测试）：AdminDept().Edit 拒绝非平台身份写入 company 类型；
//  2. 解析侧（tenant_resolve_test.go TU16b/c/d）：即使数据被直接改库，resolveTenant
//     的三重自洽校验也会拒绝解析。
//
// 夹具使用名称前缀 zzdeptesc_，用完硬删。

package admin

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

const deptEscPrefix = "zzdeptesc_"

func deptEscCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Unscoped().
		WhereLike("name", deptEscPrefix+"%").Delete()
}

// deptEscCtx 绑定指定成员身份。
func deptEscCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

func TestDeptTypeEscalationGuard(t *testing.T) {
	bg := context.Background()
	deptEscCleanup(bg)
	t.Cleanup(func() { deptEscCleanup(context.Background()) })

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

	tenantCtx := deptEscCtx(t, 8)   // 租户 A 负责人（dept type=tenant）
	platformCtx := deptEscCtx(t, 1) // 平台超管（dept type=company）

	// ---------------- 新增：租户不得创建 company 部门 ----------------
	errNew := service.AdminDept().Edit(tenantCtx, &adminin.DeptEditInp{
		AdminDept: entityDept(0, 100, deptEscPrefix+"租户提权部门", "zzdeptesc_a", consts.DeptTypeCompany),
	})
	check("DE01 租户新增 company 部门被拒", errNew != nil, errDeptStr(errNew))

	// ---------------- 新增：租户可创建 tenant 部门（正向对照） ----------------
	errNewTenant := service.AdminDept().Edit(tenantCtx, &adminin.DeptEditInp{
		AdminDept: entityDept(0, 102, deptEscPrefix+"租户正常部门", "zzdeptesc_b", consts.DeptTypeTenant),
	})
	check("DE02 租户新增 tenant 部门成功", errNewTenant == nil, errDeptStr(errNewTenant))

	// ---------------- 修改：租户不得把自有部门改成 company ----------------
	tenantDeptId, _ := g.DB().Model("hg_admin_dept").Ctx(bg).Fields("id").
		WhereLike("name", deptEscPrefix+"租户正常部门").Value()
	if tenantDeptId.Int64() <= 0 {
		t.Fatalf("夹具缺失：未创建出战 tenant 部门")
	}
	errUpgrade := service.AdminDept().Edit(tenantCtx, &adminin.DeptEditInp{
		AdminDept: entityDept(tenantDeptId.Int64(), 102, deptEscPrefix+"租户正常部门", "zzdeptesc_b", consts.DeptTypeCompany),
	})
	check("DE03 租户把自有部门改为 company 被拒", errUpgrade != nil, errDeptStr(errUpgrade))

	// 数据未被改动（写入被拦在落库之前）
	curType, _ := g.DB().Model("hg_admin_dept").Ctx(bg).Fields("type").WherePri(tenantDeptId.Int64()).Value()
	check("DE04 部门类型仍为 tenant（未被提权）", curType.String() == consts.DeptTypeTenant, fmt.Sprintf("type=%v", curType))

	// ---------------- 平台身份可正常创建 company 部门 ----------------
	errPlat := service.AdminDept().Edit(platformCtx, &adminin.DeptEditInp{
		AdminDept: entityDept(0, 100, deptEscPrefix+"平台部门", "zzdeptesc_c", consts.DeptTypeCompany),
	})
	check("DE05 平台身份新增 company 部门成功", errPlat == nil, errDeptStr(errPlat))

	t.Logf("部门类型提权防护：PASS=%d FAIL=%d", pass, fail)
}

func errDeptStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// entityDept 构造部门实体（测试用）。
func entityDept(id, pid int64, name, code, deptType string) entity.AdminDept {
	return entity.AdminDept{
		Id: id, Pid: pid, Name: name, Code: code, Type: deptType, Status: consts.StatusEnabled,
	}
}
