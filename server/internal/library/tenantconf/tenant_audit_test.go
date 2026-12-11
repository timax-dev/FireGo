// 跨租户操作审计日志测试（G-08 验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantAudit -v
//
// 覆盖 hg_sys_log.view_tenant_id 的审计维度与 logic/sys/log.go 的写入/查询：
//   - 归属口径：tenant_id 仍为真实身份（平台0），view_tenant_id 单独记代管目标
//   - 判定口径：复用 contexts.IsImpersonating，租户身份/身份未知不得产生代管字段
//   - 持久化：RealWrite 落库不丢 view_tenant_id；队列载荷 JSON 往返不丢
//   - 检索：按代管目标精确回溯、仅跨租户操作、两者叠加
//   - 隔离：跨租户审计仅平台可见，租户用户看不到平台管理员的操作/IP/参数
//   - 未代管的平台操作不被误判为跨租户
//
// 说明：AnalysisLog 需要真实 ghttp 请求上下文（ghttp.RequestFromCtx），
// 服务级测试无法构造，故此处验证「归属判定 + 持久化 + 检索 + 隔离」四段机制，
// 与 G-07 对 LoginMemberInfo 的处理方式一致；HTTP 层由 smoke 脚本覆盖。
//
// 夹具用 p8audit_ 前缀的 url 标记，ID 由序列生成，用完硬删，
// 不触碰种子数据，也不与 900/910/920/930/940/950/960 系列冲突。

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
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const taPrefix = "p8audit_"

func taCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_log").Ctx(ctx).Unscoped().
		WhereLike("url", "%"+taPrefix+"%").Delete()
}

func taFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_log", "url like '%"+taPrefix+"%'") == 0
}

// taWrite 写一条操作日志夹具。view 为代管目标，tenant 为真实身份租户。
func taWrite(ctx context.Context, suffix string, memberId, tenant, view int64) (int64, error) {
	log := entity.SysLog{
		AppId:        consts.AppAdmin,
		TenantId:     tenant,
		ViewTenantId: view,
		MemberId:     memberId,
		Method:       "GET",
		Module:       "admin",
		Url:          "/" + taPrefix + suffix,
		GetData:      gjson.New(consts.NilJsonToString),
		PostData:     gjson.New(consts.NilJsonToString),
		HeaderData:   gjson.New(consts.NilJsonToString),
		Ip:           "127.0.0.1",
		ReqId:        taPrefix + suffix,
		Timestamp:    gtime.Timestamp(),
		Status:       consts.StatusEnabled,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
	}
	if err := service.SysLog().RealWrite(ctx, log); err != nil {
		return 0, err
	}
	id, err := g.DB().Model("hg_sys_log").Ctx(ctx).Unscoped().
		Fields("id").Where("req_id", taPrefix+suffix).Value()
	if err != nil {
		return 0, err
	}
	return id.Int64(), nil
}

// taRow 读原始行的归属两列。
func taRow(ctx context.Context, id int64) (tenant, view int64) {
	v, err := g.DB().Model("hg_sys_log").Ctx(ctx).Unscoped().
		Fields("tenant_id, view_tenant_id").Where("id", id).One()
	if err != nil || v.IsEmpty() {
		return -1, -1
	}
	return v["tenant_id"].Int64(), v["view_tenant_id"].Int64()
}

// taHas 判断列表结果是否含指定 url 后缀的记录。
func taHas(list []*sysin.LogListModel, suffix string) bool {
	for _, v := range list {
		if v.Url == "/"+taPrefix+suffix {
			return true
		}
	}
	return false
}

func TestTenantAudit(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过跨租户审计基线")
	}
	if !taFixtureFree(ctx) {
		t.Fatal("夹具 p8audit_ 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { taCleanup(context.Background()) })

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)

	// ---------------- 归属判定口径（复用 IsImpersonating）----------------
	c.check("A01 平台未代管时不产生代管目标",
		!contexts.IsImpersonating(platform) && contexts.GetViewTenantId(platform) == 0,
		"view=0")

	impersonating := tcMustBind(t, "admin(1)代管8", 1)
	ok := contexts.SetViewTenant(impersonating, tcTenantA)
	c.check("A02 平台设置代管目标成功", ok, "SetViewTenant=true")
	c.check("A03 代管态被正确识别",
		contexts.IsImpersonating(impersonating) && contexts.GetViewTenantId(impersonating) == tcTenantA,
		fmt.Sprintf("view=%d", contexts.GetViewTenantId(impersonating)))
	c.check("A04 代管不改写真实身份租户",
		contexts.GetTenantId(impersonating) == consts.PlatformTenantId, "真实身份仍为0")

	// 租户身份即便被塞入视图值，也不得被认作代管（防伪造）
	forged := tcMustBind(t, "ameng(8)伪造", tcTenantA)
	contexts.SetViewTenant(forged, tcTenantA)
	c.check("A05 租户身份伪造视图不被认作代管", !contexts.IsImpersonating(forged),
		"IsImpersonating=false")

	unknown := tcCtx()
	c.check("A06 身份未知不被认作代管", !contexts.IsImpersonating(unknown), "fail-closed")

	// ---------------- 持久化 ----------------
	// 平台代管租户8的操作：真实0 + 代管8
	idCross, err := taWrite(impersonating, "cross", 1, consts.PlatformTenantId, tcTenantA)
	c.check("A07 跨租户操作日志写入成功", err == nil && idCross > 0, fmt.Sprintf("err=%v", err))
	tn, vw := taRow(ctx, idCross)
	c.check("A08 tenant_id 保持真实身份0", tn == consts.PlatformTenantId, fmt.Sprintf("tenant=%d", tn))
	c.check("A09 view_tenant_id 记录代管目标", vw == tcTenantA, fmt.Sprintf("view=%d", vw))

	// 平台未代管的普通操作
	idPlain, err := taWrite(platform, "plain", 1, consts.PlatformTenantId, 0)
	c.check("A10 平台普通操作写入成功", err == nil && idPlain > 0, fmt.Sprintf("err=%v", err))
	_, vwPlain := taRow(ctx, idPlain)
	c.check("A11 未代管操作 view_tenant_id 为0", vwPlain == 0, "不误判为跨租户")

	// 租户自己的操作
	idTenant, err := taWrite(aLeader, "tenant", 8, tcTenantA, 0)
	c.check("A12 租户操作写入成功", err == nil && idTenant > 0, fmt.Sprintf("err=%v", err))
	tnT, vwT := taRow(ctx, idTenant)
	c.check("A13 租户操作归属本租户且无代管字段",
		tnT == tcTenantA && vwT == 0, fmt.Sprintf("tenant=%d view=%d", tnT, vwT))

	// ---------------- 队列载荷 JSON 往返 ----------------
	src := entity.SysLog{TenantId: 0, ViewTenantId: tcTenantA, Url: "/" + taPrefix + "json"}
	buf, err := gjson.Encode(src)
	c.check("A14 日志实体可序列化", err == nil, fmt.Sprintf("err=%v", err))
	var back entity.SysLog
	err = gjson.DecodeTo(buf, &back)
	c.check("A15 JSON 往返不丢代管目标",
		err == nil && back.ViewTenantId == tcTenantA, fmt.Sprintf("view=%d", back.ViewTenantId))
	c.check("A16 JSON 往返不丢真实归属", back.TenantId == 0, "tenant=0")

	// ---------------- 检索 ----------------
	base := &sysin.LogListInp{Url: taPrefix}
	base.PerPage = 50
	all, _, err := service.SysLog().List(platform, base)
	c.check("A17 平台可列出全部夹具日志", err == nil && len(all) >= 3,
		fmt.Sprintf("n=%d err=%v", len(all), err))

	byView := &sysin.LogListInp{Url: taPrefix, ViewTenantId: tcTenantA}
	byView.PerPage = 50
	listView, _, err := service.SysLog().List(platform, byView)
	c.check("A18 按代管目标回溯命中跨租户操作",
		err == nil && taHas(listView, "cross"), fmt.Sprintf("err=%v", err))
	c.check("A19 按代管目标回溯不含平台普通操作", !taHas(listView, "plain"), "已排除")
	c.check("A20 按代管目标回溯不含租户自身操作", !taHas(listView, "tenant"), "已排除")

	crossOnly := &sysin.LogListInp{Url: taPrefix, CrossTenantOnly: true}
	crossOnly.PerPage = 50
	listCross, _, err := service.SysLog().List(platform, crossOnly)
	c.check("A21 仅跨租户筛选命中代管操作",
		err == nil && taHas(listCross, "cross"), fmt.Sprintf("err=%v", err))
	c.check("A22 仅跨租户筛选排除未代管与租户操作",
		!taHas(listCross, "plain") && !taHas(listCross, "tenant"), "均为非代管")

	both := &sysin.LogListInp{Url: taPrefix, CrossTenantOnly: true, ViewTenantId: tcTenantA}
	both.PerPage = 50
	listBoth, _, err := service.SysLog().List(platform, both)
	c.check("A23 两个条件可叠加",
		err == nil && taHas(listBoth, "cross") && len(listBoth) <= len(listCross),
		fmt.Sprintf("n=%d", len(listBoth)))

	// ---------------- 隔离：审计仅平台可见 ----------------
	tenantView := &sysin.LogListInp{Url: taPrefix}
	tenantView.PerPage = 50
	listT, _, err := service.SysLog().List(aLeader, tenantView)
	c.check("A24 租户查询成功", err == nil, fmt.Sprintf("err=%v", err))
	c.check("A25 租户看不到平台跨租户审计行", !taHas(listT, "cross"), "隔离生效")
	c.check("A26 租户看不到平台普通操作行", !taHas(listT, "plain"), "隔离生效")
	c.check("A27 租户仍可见自身操作日志", taHas(listT, "tenant"), "正向对照")

	// 租户即便显式传入代管筛选，也取不到平台行（条件对租户是空操作）
	tForged := &sysin.LogListInp{Url: taPrefix, CrossTenantOnly: true, ViewTenantId: tcTenantA}
	tForged.PerPage = 50
	listTF, _, err := service.SysLog().List(aLeader, tForged)
	c.check("A28 租户伪造代管筛选取不到任何平台行",
		err == nil && !taHas(listTF, "cross") && !taHas(listTF, "plain"),
		fmt.Sprintf("n=%d", len(listTF)))

	t.Logf("G-08 跨租户审计断言：通过 %d，失败 %d", c.pass, c.fail)
}
