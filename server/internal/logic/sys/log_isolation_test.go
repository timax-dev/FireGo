// 日志模块多租户隔离回归（访问/登录/服务/短信/邮件五类日志）
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestLogTenantIsolation -v
//
// 背景（实测发现）：
//   - 租户侧隔离本身是成立的：A 看不到 B 的日志行，跨租户按 id 删除命中 0 行并报错。
//   - 但平台运维口径不一致：访问日志/服务日志允许平台超管跨租户排查，
//     登录日志/短信日志/邮件日志却仍是「平台超管只看 tenant_id=0」，
//     同一个运维人员在日志页之间来回复制 traceId 时无法拼接完整链路。
//
// 本测试同时锁定两件事，避免「统一口径」被误做成「租户也能跨租户」：
//   L01-L05 租户身份：五类日志均只见本租户行；
//   L06-L09 租户身份：跨租户详情不可见、跨租户删除命中 0 行即报错、数据未被改动；
//   L10-L14 平台超管：五类日志均可跨租户读取（与访问/服务日志历史行为一致）；
//   L15 平台普通成员（非 super）：仍收敛到 tenant_id=0，不得借跨租户选项读全量。
//
// 夹具用 zzlogiso_ 前缀，裸直连写入（模拟已固化归属的历史数据），用完硬删。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const logIsoPrefix = "zzlogiso_"

func logIsoCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

func logIsoCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_log").Ctx(ctx).WhereLike("req_id", logIsoPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_login_log").Ctx(ctx).WhereLike("req_id", logIsoPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_serve_log").Ctx(ctx).WhereLike("trace_id", logIsoPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_sms_log").Ctx(ctx).WhereLike("event", logIsoPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_ems_log").Ctx(ctx).WhereLike("event", logIsoPrefix+"%").Delete()
}

// logIsoSeed 写入五类日志各两条（归属 tenantA / tenantB），返回各自 id。
func logIsoSeed(t *testing.T, ctx context.Context, tenantA, tenantB int64) map[string][2]int64 {
	t.Helper()
	ids := map[string][2]int64{}
	insert := func(table string, dataA, dataB g.Map) [2]int64 {
		idA, err := g.DB().Model(table).Ctx(ctx).Data(dataA).InsertAndGetId()
		if err != nil {
			t.Fatalf("写入 %s 夹具A 失败: %+v", table, err)
		}
		idB, err := g.DB().Model(table).Ctx(ctx).Data(dataB).InsertAndGetId()
		if err != nil {
			t.Fatalf("写入 %s 夹具B 失败: %+v", table, err)
		}
		return [2]int64{idA, idB}
	}

	ids["log"] = insert("hg_sys_log",
		g.Map{"app_id": consts.AppAdmin, "tenant_id": tenantA, "member_id": 8, "module": consts.AppAdmin,
			"method": "GET", "url": "/zzlogiso/a", "req_id": logIsoPrefix + "acc_a", "status": 1,
			"created_at": gtime.Now(), "updated_at": gtime.Now()},
		g.Map{"app_id": consts.AppAdmin, "tenant_id": tenantB, "member_id": 8, "module": consts.AppAdmin,
			"method": "GET", "url": "/zzlogiso/b", "req_id": logIsoPrefix + "acc_b", "status": 1,
			"created_at": gtime.Now(), "updated_at": gtime.Now()},
	)
	ids["loginLog"] = insert("hg_sys_login_log",
		g.Map{"tenant_id": tenantA, "member_id": 8, "username": logIsoPrefix + "a", "req_id": logIsoPrefix + "lgn_a",
			"login_at": gtime.Now(), "status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
		g.Map{"tenant_id": tenantB, "member_id": 8, "username": logIsoPrefix + "b", "req_id": logIsoPrefix + "lgn_b",
			"login_at": gtime.Now(), "status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
	)
	ids["serveLog"] = insert("hg_sys_serve_log",
		g.Map{"tenant_id": tenantA, "trace_id": logIsoPrefix + "srv_a", "level_format": "ERRO",
			"content": "zzlogiso serve A", "line": "x.go:1", "status": 1,
			"trigger_ns": gtime.Now().UnixNano(), "created_at": gtime.Now(), "updated_at": gtime.Now()},
		g.Map{"tenant_id": tenantB, "trace_id": logIsoPrefix + "srv_b", "level_format": "ERRO",
			"content": "zzlogiso serve B", "line": "x.go:1", "status": 1,
			"trigger_ns": gtime.Now().UnixNano(), "created_at": gtime.Now(), "updated_at": gtime.Now()},
	)
	ids["smsLog"] = insert("hg_sys_sms_log",
		g.Map{"tenant_id": tenantA, "event": logIsoPrefix + "sms_a", "mobile": "13800000001", "times": 1,
			"status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
		g.Map{"tenant_id": tenantB, "event": logIsoPrefix + "sms_b", "mobile": "13800000002", "times": 1,
			"status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
	)
	ids["emsLog"] = insert("hg_sys_ems_log",
		g.Map{"tenant_id": tenantA, "event": logIsoPrefix + "ems_a", "email": "a@zzlogiso.test", "times": 1,
			"status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
		g.Map{"tenant_id": tenantB, "event": logIsoPrefix + "ems_b", "email": "b@zzlogiso.test", "times": 1,
			"status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
	)
	return ids
}

func TestLogTenantIsolation(t *testing.T) {
	root := context.Background()
	logIsoCleanup(root)
	t.Cleanup(func() { logIsoCleanup(context.Background()) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-56s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-56s %s", name, detail)
		}
	}

	// 两个不同的归属桶。种子租户只有 8，另造一个不存在的租户 ID 作为「他租户」，
	// 即可在不依赖第二个真实租户的前提下验证行级隔离（过滤条件是等值匹配）。
	const tenantA, tenantB int64 = 8, 987654
	ids := logIsoSeed(t, root, tenantA, tenantB)

	tenantCtx := logIsoCtx(t, 8) // ameng，租户 8
	platCtx := logIsoCtx(t, 1)   // admin，平台超管

	// ---------------- L01-L05 租户身份：五类日志互不可见 ----------------
	listCases := []struct {
		name string
		fn   func() ([]int64, error)
	}{
		{"访问日志", func() ([]int64, error) {
			list, _, err := service.SysLog().List(tenantCtx, &sysin.LogListInp{ReqId: logIsoPrefix + "acc_a"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"登录日志", func() ([]int64, error) {
			list, _, err := service.SysLoginLog().List(tenantCtx, &sysin.LoginLogListInp{Username: logIsoPrefix + "a"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"服务日志", func() ([]int64, error) {
			list, _, err := service.SysServeLog().List(tenantCtx, &sysin.ServeLogListInp{TraceId: logIsoPrefix + "srv_a"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"短信日志", func() ([]int64, error) {
			list, _, err := service.SysSmsLog().List(tenantCtx, &sysin.SmsLogListInp{Event: logIsoPrefix + "sms_a"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"邮件日志", func() ([]int64, error) {
			list, _, err := service.SysEmsLog().List(tenantCtx, &sysin.EmsLogListInp{})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
	}
	for i, c := range listCases {
		got, err := c.fn()
		leaked := false
		for _, tid := range got {
			if tid == tenantB {
				leaked = true
			}
		}
		check(fmt.Sprintf("L0%d 租户列表不泄漏他租户(%s)", i+1, c.name), err == nil && !leaked,
			fmt.Sprintf("tenants=%v err=%v", got, err))
	}

	// 跨租户按 id 读详情 / 删除：必须失败，且不得真的删掉
	_, errView := service.SysLog().View(tenantCtx, &sysin.LogViewInp{Id: gconv.String(ids["log"][1])})
	viewB, _ := service.SysLog().View(tenantCtx, &sysin.LogViewInp{Id: gconv.String(ids["log"][1])})
	check("L06 跨租户访问日志详情不可见", errView != nil || viewB == nil,
		fmt.Sprintf("err=%v view=%v", errView, viewB != nil))

	errDel := service.SysLog().Delete(tenantCtx, &sysin.LogDeleteInp{Id: ids["log"][1]})
	errDelSms := service.SysSmsLog().Delete(tenantCtx, &sysin.SmsLogDeleteInp{Id: ids["smsLog"][1]})
	check("L07 跨租户删除日志被拒(0 行即报错)", errDel != nil && errDelSms != nil,
		fmt.Sprintf("access=%v sms=%v", errDel, errDelSms))

	// 其他三类删除也要覆盖（此前只有访问/短信日志在实测中验过）
	errDelServe := service.SysServeLog().Delete(tenantCtx, &sysin.ServeLogDeleteInp{Id: ids["serveLog"][1]})
	errDelLogin := service.SysLoginLog().Delete(tenantCtx, &sysin.LoginLogDeleteInp{Id: ids["loginLog"][1]})
	errDelEms := service.SysEmsLog().Delete(tenantCtx, &sysin.EmsLogDeleteInp{Id: ids["emsLog"][1]})
	check("L08 跨租户删除服务/登录/邮件日志均被拒", errDelServe != nil && errDelLogin != nil && errDelEms != nil,
		fmt.Sprintf("serve=%v login=%v ems=%v", errDelServe, errDelLogin, errDelEms))

	alive := func(table string, id int64) int {
		n, _ := g.DB().Model(table).Ctx(root).WherePri(id).Count()
		return n
	}
	aliveOK := alive("hg_sys_log", ids["log"][1]) == 1 &&
		alive("hg_sys_login_log", ids["loginLog"][1]) == 1 &&
		alive("hg_sys_serve_log", ids["serveLog"][1]) == 1 &&
		alive("hg_sys_sms_log", ids["smsLog"][1]) == 1 &&
		alive("hg_sys_ems_log", ids["emsLog"][1]) == 1
	check("L09 他租户五类日志均未被删除", aliveOK, "逐表 count 校验")

	// ---------------- L10-L14 平台超管：五类日志均可跨租户运维 ----------------
	// 断言「至少能看到 tenantB 的行」，即跨租户能力存在且口径一致。
	hasTenantB := func(tenants []int64) bool {
		for _, tid := range tenants {
			if tid == tenantB {
				return true
			}
		}
		return false
	}
	platCases := []struct {
		name string
		fn   func() ([]int64, error)
	}{
		{"访问日志", func() ([]int64, error) {
			list, _, err := service.SysLog().List(platCtx, &sysin.LogListInp{ReqId: logIsoPrefix + "acc_b"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"登录日志", func() ([]int64, error) {
			list, _, err := service.SysLoginLog().List(platCtx, &sysin.LoginLogListInp{Username: logIsoPrefix + "b"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"服务日志", func() ([]int64, error) {
			list, _, err := service.SysServeLog().List(platCtx, &sysin.ServeLogListInp{TraceId: logIsoPrefix + "srv_b"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"短信日志", func() ([]int64, error) {
			list, _, err := service.SysSmsLog().List(platCtx, &sysin.SmsLogListInp{Event: logIsoPrefix + "sms_b"})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
		{"邮件日志", func() ([]int64, error) {
			list, _, err := service.SysEmsLog().List(platCtx, &sysin.EmsLogListInp{})
			out := make([]int64, 0, len(list))
			for _, r := range list {
				out = append(out, r.TenantId)
			}
			return out, err
		}},
	}
	for i, c := range platCases {
		got, err := c.fn()
		// 邮件日志列表无租户筛选条件，只能断言「包含他租户行」
		check(fmt.Sprintf("L%d 平台超管可跨租户读%s", i+10, c.name), err == nil && hasTenantB(got),
			fmt.Sprintf("tenants=%v err=%v", got, err))
	}

	// ---------------- L15 平台普通成员：跨租户选项不生效 ----------------
	// 跨租户只对 super 放开；平台普通成员即使走了 PlatformOpsOption 也必须收敛到
	// tenant_id=0，否则「统一日志口径」会变成给所有平台账号开全量读。
	// 种子里的 finance(9) 是平台角色（tenant_id=0）且非 super。
	financeCtx := logIsoCtx(t, 9)
	finList, _, finErr := service.SysLoginLog().List(financeCtx, &sysin.LoginLogListInp{Username: logIsoPrefix + "b"})
	finLeak := false
	for _, r := range finList {
		if r.TenantId == tenantB {
			finLeak = true
		}
	}
	check("L15 平台非超管不得借跨租户选项读全量", finErr == nil && !finLeak,
		fmt.Sprintf("n=%d leak=%v err=%v", len(finList), finLeak, finErr))

	_ = tenantA
	t.Logf("日志隔离：PASS=%d FAIL=%d", pass, fail)
}
