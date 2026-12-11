// 日志租户归属测试（实施清单 P3-6 验收，对应测试矩阵 T21 系列）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantLog -v
//
// 重点验证队列场景：日志经队列由消费者落库时没有请求身份，
// 归属必须已固化在载荷里，否则租户日志会全部落成平台、租户查不到自己的记录。
// 夹具日志 req_id 统一 p3log 前缀，用完即删。

package tenantconf_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
)

const logReqPrefix = "p3log"

// logCtx 构造带真实 HTTP 请求的身份上下文，供 AnalysisLog 解析
func logCtx(t *testing.T, tenantId int64, deptType string, memberId, deptId int64) context.Context {
	httpReq, err := http.NewRequest("GET", "/p3log/probe?x=1", nil)
	if err != nil {
		t.Fatalf("构造请求失败: %+v", err)
	}
	httpReq.RemoteAddr = "127.0.0.1:12345"
	gr := &ghttp.Request{Request: httpReq, EnterTime: gtime.Now()}

	mc := &model.Context{Data: g.Map{}, Module: consts.AppAdmin}
	mc.User = &model.Identity{
		Id: memberId, TenantId: tenantId, DeptType: deptType, DeptId: deptId,
		App: consts.AppAdmin, LoginAt: gtime.Now(),
	}
	return context.WithValue(gr.Context(), consts.ContextHTTPKey, mc)
}

func logCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_log").Ctx(ctx).WhereLike("req_id", logReqPrefix+"%").Delete()
}

func TestTenantLog(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过日志归属基线")
	}
	if tcCount(ctx, "hg_sys_log", "req_id", logReqPrefix+"a") != 0 {
		t.Fatal("日志夹具已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { logCleanup(tcCtx()) })

	c := &tcChecker{t: t}

	// ---------------- 解析阶段固化归属 ----------------
	aCtx := logCtx(t, tcTenantA, consts.DeptTypeTenant, 8, 102)
	dataA := service.SysLog().AnalysisLog(aCtx)
	c.check("T21a 租户请求日志解析出本租户归属", dataA.TenantId == tcTenantA,
		fmt.Sprintf("tenantId=%d want=%d", dataA.TenantId, tcTenantA))

	pCtx := logCtx(t, 0, consts.DeptTypeCompany, 1, 100)
	dataP := service.SysLog().AnalysisLog(pCtx)
	c.check("T21b 平台请求日志归属为 0", dataP.TenantId == 0, fmt.Sprintf("tenantId=%d", dataP.TenantId))

	mCtx := logCtx(t, tcTenantA, consts.DeptTypeMerchant, 11, 111)
	dataM := service.SysLog().AnalysisLog(mCtx)
	c.check("T21c 商户请求日志带商户归属", dataM.TenantId == tcTenantA && dataM.MerchantId == 111,
		fmt.Sprintf("tenantId=%d merchantId=%d", dataM.TenantId, dataM.MerchantId))

	// ---------------- 队列场景：无身份上下文落库不改写归属 ----------------
	// 消费者上下文没有请求身份，模拟 queue 消费
	consumerCtx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	payload := entity.SysLog{
		AppId: consts.AppAdmin, TenantId: tcTenantA, MemberId: 8,
		Module: consts.AppAdmin, Method: "GET", Url: "/p3log/probe",
		ReqId: logReqPrefix + "a", Status: consts.StatusEnabled,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}
	err := service.SysLog().RealWrite(consumerCtx, payload)
	c.check("T21d 队列消费者可写入日志", err == nil, fmt.Sprintf("err=%v", err))

	var got entity.SysLog
	err = g.DB().Model("hg_sys_log").Ctx(ctx).Where("req_id", logReqPrefix+"a").Scan(&got)
	c.check("T21e 无身份落库后归属仍为载荷中的租户（未被改写成平台）",
		err == nil && got.TenantId == tcTenantA, fmt.Sprintf("tenantId=%d err=%v", got.TenantId, err))

	// 平台侧再写一条，用于验证列表隔离
	payloadP := payload
	payloadP.TenantId = 0
	payloadP.MemberId = 1
	payloadP.ReqId = logReqPrefix + "p"
	err = service.SysLog().RealWrite(consumerCtx, payloadP)
	c.check("T21f 平台日志写入成功", err == nil, fmt.Sprintf("err=%v", err))

	// ---------------- 读取按租户隔离 ----------------
	// 不走 SysLog().List：它依赖 global.LoadHTTPRoutes 的路由表，需真实 HTTP 服务在跑。
	// 这里直接校验 List 底层使用的统一入口，隔离机制完全一致。
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	platform := tcMustBind(t, "admin(1)", 1)

	logCount := func(cc context.Context, reqId string) int {
		n, e := handler.Model(g.DB().Model("hg_sys_log").Ctx(cc)).Where("req_id", reqId).Count()
		if e != nil {
			return -1
		}
		return n
	}

	nA := logCount(aLeader, logReqPrefix+"a")
	c.check("T21g 租户可查到自己的日志", nA == 1, fmt.Sprintf("n=%d want=1", nA))

	nAP := logCount(aLeader, logReqPrefix+"p")
	c.check("T21h 租户查不到平台日志", nAP == 0, fmt.Sprintf("n=%d want=0", nAP))

	// P0-03：平台默认只读 tenant_id=0；运维需显式跨租户（tcOpsCount）。
	nPDefault := logCount(platform, logReqPrefix+"a")
	c.check("T21i 平台默认范围查不到租户日志(P0-03)", nPDefault == 0, fmt.Sprintf("n=%d want=0", nPDefault))

	nP := tcOpsCount(platform, "hg_sys_log", "req_id", logReqPrefix+"a")
	c.check("T21j 平台超管运维视图可查到租户日志", nP == 1, fmt.Sprintf("n=%d want=1", nP))

	t.Logf("P3-6 日志归属断言：通过 %d，失败 %d", c.pass, c.fail)
}
