// 框架基础功能多租户隔离回归（第二轮实测发现）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestTenantFrameworkIsolation -v
//
// 本文件锁定真实 HTTP 端到端测试中发现、且已修复的 5 个缺陷：
//   T01 租户管理员无法给本租户建成员（角色校验只认下级角色，自治根角色不算）
//   T02 租户管理员无法选自己所在部门（部门校验只认 tree 下级，不含自身）
//   T03 租户管理员成员列表恒为空（按角色过滤时不含本租户全部成员）
//   T04 跨租户「停用成员」返回成功并真实禁用对方账号（未校验影响行数 + 裸 ID 双写）
//   T05 跨租户「改/删公告」返回成功（0 行仍视为成功，误导调用方）
//
// 说明：T04/T05 属写操作越权/假成功，必须保证「命中 0 行即报错」。
// 夹具租户用 code 前缀 zzfw_，用完硬删。

package admin

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	_ "hotgo/internal/logic/sys"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// fwPlatCtx 绑定平台超管身份（开通租户需超管）。
func fwPlatCtx() context.Context {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	_ = service.AdminSite().BindUserContext(ctx, &model.Identity{Id: 1, App: consts.AppAdmin, LoginAt: gtime.Now()})
	return ctx
}

func fwCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

// fwOpen 开通两个租户并返回其身份上下文与角色/部门 ID。
func fwOpen(t *testing.T, suffix string) (ctxA, ctxB context.Context, roleA, deptA, roleB, deptB int64) {
	t.Helper()
	plat := fwPlatCtx()
	service.AdminMember().LoadSuperAdmin(plat)

	open := func(name, code, user string) *sysin.TenantOpenModel {
		inp := &sysin.TenantOpenInp{
			Name: name, Code: code,
			Username: user, Password: "Test@123456", RealName: name,
		}
		if err := inp.Filter(plat); err != nil {
			t.Fatalf("Filter 失败: %+v", err)
		}
		res, err := service.SysTenant().Open(plat, inp)
		if err != nil {
			t.Fatalf("开通租户 %s 失败: %+v", code, err)
		}
		return res
	}
	a := open("框架隔离A", "zzfw_a"+suffix, "zzfw_a"+suffix)
	b := open("框架隔离B", "zzfw_b"+suffix, "zzfw_b"+suffix)

	// 用成员 ID 绑定身份（Value 不接受指针，用 Value() 取标量）
	vA, _ := g.DB().Model("hg_admin_member").Ctx(plat).Fields("id").
		Where("username", "zzfw_a"+suffix).Value()
	vB, _ := g.DB().Model("hg_admin_member").Ctx(plat).Fields("id").
		Where("username", "zzfw_b"+suffix).Value()
	memA, memB := vA.Int64(), vB.Int64()
	if memA == 0 || memB == 0 {
		t.Fatalf("未取到成员 ID: A=%d B=%d", memA, memB)
	}
	return fwCtx(t, memA), fwCtx(t, memB), a.RoleId, a.DeptId, b.RoleId, b.DeptId
}

func TestTenantFrameworkIsolation(t *testing.T) {
	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-52s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-52s %s", name, detail)
	}

	// 测试前清理：失败重跑时残留的夹具会把「编码唯一」预检卡死。
	cleanup := func(bg context.Context) {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(bg).
			Where("role_id IN (SELECT id FROM hg_admin_role WHERE tenant_id IN (SELECT id FROM hg_sys_tenant WHERE code LIKE 'zzfw%'))").Delete()
		_, _ = g.DB().Model("hg_admin_member").Ctx(bg).Unscoped().WhereLike("username", "zzfw_%").Delete()
		_, _ = g.DB().Model("hg_admin_account").Ctx(bg).Unscoped().WhereLike("username", "zzfw_%").Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(bg).Unscoped().
			Where("tenant_id IN (SELECT id FROM hg_sys_tenant WHERE code LIKE 'zzfw%')").Delete()
		_, _ = g.DB().Model("hg_admin_dept").Ctx(bg).Unscoped().
			Where("tenant_id IN (SELECT id FROM hg_sys_tenant WHERE code LIKE 'zzfw%')").Delete()
		_, _ = g.DB().Model("hg_sys_tenant").Ctx(bg).Unscoped().WhereLike("code", "zzfw%").Delete()
		_, _ = g.DB().Model("hg_admin_notice").Ctx(bg).Unscoped().WhereLike("title", "zzfw%").Delete()
	}
	cleanup(context.Background())

	ctxA, ctxB, roleA, deptA, roleB, deptB := fwOpen(t, "x")
	t.Cleanup(func() { cleanup(context.Background()) })

	// ---------------- T01 租户可用自己的角色建成员 ----------------
	errAdd := service.AdminMember().Edit(ctxA, &adminin.MemberEditInp{
		Username: "zzfw_a_m1", Password: "Test@123456", RealName: "A成员",
		DeptId: deptA, RoleId: roleA, Status: consts.StatusEnabled,
	})
	check("T01 租户管理员可用本租户角色建成员", errAdd == nil, fwErrStr(errAdd))

	// ---------------- T02 租户可选自己所在部门 ----------------
	// 若 T01 通过即说明部门校验也放行了（Edit 内部同时校验角色与部门），
	// 这里再用一个显式分支确认错误信息不是「部门ID是无效的」。
	if errAdd != nil {
		check("T02 部门校验未误判为自己不可选", !containsStr(errAdd.Error(), "部门ID是无效的"), errAdd.Error())
	} else {
		check("T02 部门校验未误判为自己不可选", true, "T01 已通过")
	}

	// ---------------- T03 租户成员列表能看到自己建的成员 ----------------
	list, total, errList := service.AdminMember().List(ctxA, &adminin.MemberListInp{})
	check("T03 租户成员列表可见本租户成员", errList == nil && total > 0 && len(list) > 0,
		fmt.Sprintf("err=%v total=%d n=%d", errList, total, len(list)))

	var memberAId int64
	if len(list) > 0 {
		memberAId = list[0].Id
	}

	// ---------------- T04 跨租户停用成员必须被拒 ----------------
	if memberAId > 0 {
		errStatus := service.AdminMember().Status(ctxB, &adminin.MemberStatusInp{AdminMember: entity.AdminMember{Id: memberAId, Status: consts.StatusDisable}})
		check("T04 跨租户停用成员被拒", errStatus != nil, fwErrStr(errStatus))

		// 且 A 的成员状态未被篡改
		sv, _ := g.DB().Model("hg_admin_member").Ctx(context.Background()).Fields("status").
			WherePri(memberAId).Value()
		st := sv.Int()
		check("T04b 跨租户操作未篡改目标状态", st == consts.StatusEnabled, fmt.Sprintf("status=%d", st))
	}

	// ---------------- T05 跨租户改/删公告必须被拒 ----------------
	errNotice := service.AdminNotice().Edit(ctxA, &adminin.NoticeEditInp{
		AdminNotice: entity.AdminNotice{
			Title: "zzfw公告A", Content: "A的公告", Type: consts.NoticeTypeNotice,
			Status: consts.StatusEnabled, Sort: 1,
		},
	})
	check("T05 租户可建公告", errNotice == nil, fwErrStr(errNotice))

	nv, _ := g.DB().Model("hg_admin_notice").Ctx(context.Background()).Fields("id").
		Where("title", "zzfw公告A").Value()
	noticeId := nv.Int64()
	if noticeId > 0 {
		errUpd := service.AdminNotice().Edit(ctxB, &adminin.NoticeEditInp{
			AdminNotice: entity.AdminNotice{
				Id: noticeId, Title: "zzfw被B改", Content: "x", Type: consts.NoticeTypeNotice,
				Status: consts.StatusEnabled, Sort: 1,
			},
		})
		check("T05a 跨租户改公告被拒", errUpd != nil, fwErrStr(errUpd))

		errDel := service.AdminNotice().Delete(ctxB, &adminin.NoticeDeleteInp{Id: noticeId})
		check("T05b 跨租户删公告被拒", errDel != nil, fwErrStr(errDel))

		// 公告仍在
		cnt, _ := g.DB().Model("hg_admin_notice").Ctx(context.Background()).
			WherePri(noticeId).WhereNull("deleted_at").Count()
		check("T05c 公告未被跨租户删除", cnt == 1, fmt.Sprintf("cnt=%d", cnt))
	}

	_ = roleB
	_ = deptB
	t.Logf("框架隔离：PASS=%d FAIL=%d", pass, fail)
}

func fwErrStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
