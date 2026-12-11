// 服务日志租户归属测试（实施清单 P4「日志 Handler 附加 tenant_id」验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestServeLogTenant -v
//
// 覆盖 serve_log 收编 + 归属固化（与 P3-6 访问/登录日志同口径）：
//   - 归属由 LoggingServeLogHandler 以 contexts.GetTenantId(ctx) 固化进载荷，
//     经无身份队列消费者 RealWrite 落库后不被改写成平台
//   - 读取侧 List/View 按租户隔离；List 含 LeftJoin sys_log（两表均含 tenant_id），
//     验证 FilterTenantWithField 限定主表租户列后不触发「列引用歧义」
//   - 平台身份跨租户可见（运维需要）
//
// 夹具 trace_id 统一 p4sl 前缀，用完即删，不触碰种子数据。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const slPrefix = "p4sl"

func slCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_serve_log").Ctx(ctx).WhereLike("trace_id", slPrefix+"%").Delete()
}

func slFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_serve_log", "trace_id like ?", slPrefix+"%") == 0
}

// slConsumerCtx 无请求身份的消费者上下文（模拟队列落库）。
func slConsumerCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

// slWrite 以指定租户归属写一条服务日志（模拟 handler 固化载荷后经无身份消费者落库），返回自增ID。
func slWrite(ctx context.Context, tenantId int64, traceSuffix string) (int64, error) {
	payload := entity.SysServeLog{
		TraceId: slPrefix + traceSuffix, TenantId: tenantId,
		LevelFormat: "ERRO", Content: "P4服务日志归属测试" + traceSuffix,
		Line: "serve_log_tenant_test.go:1", Stack: gjson.New("{}"),
		TriggerNs: gtime.Now().UnixNano(), Status: consts.StatusEnabled,
	}
	if err := service.SysServeLog().RealWrite(slConsumerCtx(), payload); err != nil {
		return 0, err
	}
	v, err := g.DB().Model("hg_sys_serve_log").Ctx(ctx).Where("trace_id", slPrefix+traceSuffix).Value("id")
	if err != nil {
		return 0, err
	}
	return v.Int64(), nil
}

func TestServeLogTenant(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过服务日志归属基线")
	}
	if !slFixtureFree(ctx) {
		t.Fatal("夹具 p4sl 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { slCleanup(context.Background()) })

	c := &tcChecker{t: t}
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	platform := tcMustBind(t, "admin(1)", 1)

	// ---------------- 归属固化：无身份消费者落库不改写 ----------------
	// handler 固化用的正是 contexts.GetTenantId(ctx)，此处以同一口径构造载荷。
	idA, errA := slWrite(ctx, contexts.GetTenantId(aLeader), "a")
	var gotA entity.SysServeLog
	_ = g.DB().Model("hg_sys_serve_log").Ctx(ctx).Where("id", idA).Scan(&gotA)
	c.check("SL01 租户日志经无身份落库归属不被改写成平台",
		errA == nil && gotA.TenantId == tcTenantA,
		fmt.Sprintf("tenantId=%d want=%d err=%v", gotA.TenantId, tcTenantA, errA))

	idP, errP := slWrite(ctx, 0, "p")
	var gotP entity.SysServeLog
	_ = g.DB().Model("hg_sys_serve_log").Ctx(ctx).Where("id", idP).Scan(&gotP)
	c.check("SL02 平台日志归属为 0", errP == nil && gotP.TenantId == 0,
		fmt.Sprintf("tenantId=%d err=%v", gotP.TenantId, errP))

	idB, errB := slWrite(ctx, 999, "b")
	c.check("SL03 他租户日志写入成功（隔离对照）", errB == nil && idB > 0,
		fmt.Sprintf("id=%d err=%v", idB, errB))

	// ---------------- 读取隔离：直接走 List（含 LeftJoin sys_log，验证 join 不歧义） ----------------
	listCount := func(cc context.Context, traceSuffix string) (int, error) {
		_, total, err := service.SysServeLog().List(cc, &sysin.ServeLogListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 100}, TraceId: slPrefix + traceSuffix,
		})
		return total, err
	}

	nA, eA := listCount(aLeader, "a")
	c.check("SL04 租户List查到自己的服务日志且join不歧义", eA == nil && nA == 1,
		fmt.Sprintf("n=%d want=1 err=%v", nA, eA))

	nAP, eAP := listCount(aLeader, "p")
	c.check("SL05 租户List查不到平台服务日志", eAP == nil && nAP == 0,
		fmt.Sprintf("n=%d want=0 err=%v", nAP, eAP))

	nAB, eAB := listCount(aLeader, "b")
	c.check("SL06 租户List查不到他租户服务日志", eAB == nil && nAB == 0,
		fmt.Sprintf("n=%d want=0 err=%v", nAB, eAB))

	nP, eP := listCount(platform, "a")
	c.check("SL07 平台List可查到租户服务日志（运维需要）", eP == nil && nP == 1,
		fmt.Sprintf("n=%d want=1 err=%v", nP, eP))

	// ---------------- View 隔离 ----------------
	vA, evA := service.SysServeLog().View(aLeader, &sysin.ServeLogViewInp{Id: idA})
	c.check("SL08 租户View读到本租户服务日志", evA == nil && vA != nil && vA.Id == idA,
		fmt.Sprintf("err=%v", evA))

	vB, evB := service.SysServeLog().View(aLeader, &sysin.ServeLogViewInp{Id: idB})
	c.check("SL09 租户View读不到他租户服务日志", evB == nil && vB == nil,
		fmt.Sprintf("res=%v err=%v", vB, evB))

	t.Logf("P4 服务日志归属断言：通过 %d，失败 %d", c.pass, c.fail)
}
