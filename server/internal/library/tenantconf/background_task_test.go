// 后台任务租户上下文测试（实施清单 P4「队列/定时任务/WebSocket 租户上下文」验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestBackgroundTaskTenant -v
//
// P0-01 起语义变更（勿误改为「给后台任务注入单一租户上下文」）：
//   - 队列生产端 queue.Push/DelayPush 无 ctx 参数（用包级 ctx），无法在 Push 处读取调用方身份，
//     因此归属一律由调用方固化进消息体；当前全部 3 个 Push 调用点均为日志且已携带 tenant_id。
//   - 队列消费者仅 3 个日志消费者，反序列化载荷后走 RealWrite 裸直连落库，
//     归属取自载荷而非 ctx，故无需注入租户上下文（注入也不会生效）。
//   - 定时任务是平台级无身份调用，必须**显式声明**全租户 SystemScope
//     （cron.GenCronCtx 已内置 contexts.NewAllScope("cron:<name>")）。
//     无身份且未声明作用域的查询在 FilterTenant 中一律 fail-closed，
//     旧「无身份即全量」语义已关闭。
//   - WebSocketAuth 已调用与 AdminAuth 相同的 DeliverUserContext（含 DB 解析租户与停用/到期校验），
//     租户上下文在握手阶段即已恢复，无需另做。
//
// 本测试锁定：无身份缺作用域时 fail-closed、显式全租户作用域下真实 CloseOrder 的
// 跨租户批处理正确性，以及租户身份介入时隔离仍然生效（对照）。
// 夹具 order_sn 统一 p4bt 前缀，用完即删；若库中存在会被批处理误伤的非夹具订单则整体跳过。

package tenantconf_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/crons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/cron"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
)

const btPrefix = "p4bt"

// btMemberId 夹具订单归属成员取 ameng(8)。
// 租户身份执行时 FilterAuth 会叠加数据权限 member_id IN (本人及下级)，
// 若夹具 member_id=0 会被数据权限先行排除，导致对照无法体现租户维度。
// 统一取 8 可让三条订单都落在数据权限内，BT08 的差异便纯由 tenant_id 隔离决定。
const btMemberId = int64(8)

func btCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_order").Ctx(ctx).WhereLike("order_sn", btPrefix+"%").Delete()
}

// btInsert 以裸直连写入夹具订单（不经钩子，tenant_id 按给定值落库）。
func btInsert(ctx context.Context, suffix string, tenantId int64, status int, createdAt *gtime.Time) error {
	_, err := g.DB().Model("hg_admin_order").Ctx(ctx).Data(g.Map{
		"order_sn": btPrefix + suffix, "order_type": btPrefix, "money": 1,
		"member_id": btMemberId, "status": status, "tenant_id": tenantId,
		"created_at": createdAt, "updated_at": gtime.Now(),
	}).Insert()
	return err
}

func btStatus(ctx context.Context, suffix string) int {
	v, err := g.DB().Model("hg_admin_order").Ctx(ctx).Where("order_sn", btPrefix+suffix).Value("status")
	if err != nil {
		return -1
	}
	return v.Int()
}

// btReset 把三条过期未付夹具重置为待付款，供租户身份对照阶段复用。
func btReset(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_order").Ctx(ctx).
		WhereIn("order_sn", []string{btPrefix + "a", btPrefix + "b", btPrefix + "p"}).
		Data(g.Map{"status": consts.OrderStatusNotPay}).Update()
}

// btSafeToRun 库中若存在会被 CloseOrder 命中的非夹具订单，则跳过以免改动用户数据。
func btSafeToRun(ctx context.Context) bool {
	return tcCount(ctx, "hg_admin_order",
		"order_sn not like ? AND status = ? AND created_at <= ?",
		btPrefix+"%", consts.OrderStatusNotPay, gtime.Now().AddDate(0, 0, -1)) == 0
}

func btSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

func btParser() *cron.Parser {
	return &cron.Parser{Args: []string{}, Logger: glog.New()}
}

func TestBackgroundTaskTenant(t *testing.T) {
	ctx := tcCtx() // 无请求身份，等同定时任务/队列消费者的启动上下文
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过后台任务租户基线")
	}
	if tcCount(ctx, "hg_admin_order", "order_sn like ?", btPrefix+"%") != 0 {
		t.Fatal("夹具 p4bt 已被占用，跳过以免污染现有数据")
	}
	if !btSafeToRun(ctx) {
		t.Fatal("库中存在会被批处理命中的非夹具订单，跳过以免改动用户数据")
	}

	origin := hgorm.GetTenantConfig(ctx)
	t.Cleanup(func() {
		bg := context.Background()
		btCleanup(bg)
		btSetCfg(t, "multiTenant.enable", origin.Enable)
		btSetCfg(t, "multiTenant.auditSelect", origin.AuditSelect)
		btSetCfg(t, "multiTenant.blockOnMissing", origin.BlockOnMissing)
	})

	c := &tcChecker{t: t}
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	old := gtime.Now().AddDate(0, 0, -2)

	// 夹具：三个租户各一条过期未付；另加新鲜订单与已付款订单作为「不应被命中」对照
	for _, f := range []struct {
		suffix string
		tenant int64
		status int
		at     *gtime.Time
	}{
		{"a", tcTenantA, consts.OrderStatusNotPay, old},
		{"b", 999, consts.OrderStatusNotPay, old},
		{"p", 0, consts.OrderStatusNotPay, old},
		{"fresh", tcTenantA, consts.OrderStatusNotPay, gtime.Now()},
		{"paid", tcTenantA, consts.OrderStatusPay, old},
	} {
		if err := btInsert(ctx, f.suffix, f.tenant, f.status, f.at); err != nil {
			t.Fatalf("写入夹具 %s 失败: %+v", f.suffix, err)
		}
	}

	// ---------------- 无身份查询：缺省 fail-closed ----------------
	btSetCfg(t, "multiTenant.enable", true)
	btSetCfg(t, "multiTenant.blockOnMissing", false)

	n, err := service.AdminOrder().Model(ctx).WhereLike("order_sn", btPrefix+"%").Count()
	c.check("BT01 无身份缺 SystemScope 时 fail-closed(P0-01)", err == nil && n == 0,
		fmt.Sprintf("n=%d want=0 err=%v", n, err))

	// 显式全租户作用域（等价 cron.GenCronCtx）：平台批处理可跨租户
	allCtx := contexts.WithSystemScope(ctx, contexts.NewAllScope("cron:test"))
	nAll, errAll := service.AdminOrder().Model(allCtx).WhereLike("order_sn", btPrefix+"%").Count()
	c.check("BT02 显式 all 作用域跨租户可见全部夹具(P0-01)", errAll == nil && nAll == 5,
		fmt.Sprintf("n=%d want=5 err=%v", nAll, errAll))

	// 阻断态下显式作用域仍须放行：批处理不得被 fail-closed 误伤
	btSetCfg(t, "multiTenant.blockOnMissing", true)
	nBlock, errBlock := service.AdminOrder().Model(allCtx).WhereLike("order_sn", btPrefix+"%").Count()
	c.check("BT02b 阻断态下显式作用域仍放行", errBlock == nil && nBlock == 5,
		fmt.Sprintf("n=%d want=5 err=%v", nBlock, errBlock))
	btSetCfg(t, "multiTenant.blockOnMissing", false)

	// ---------------- 真实 CloseOrder：平台级批处理跨租户生效 ----------------
	if err = crons.CloseOrder.Execute(allCtx, btParser()); err != nil {
		t.Fatalf("CloseOrder 无身份执行失败: %+v", err)
	}
	c.check("BT03 无身份批处理关闭本租户过期订单", btStatus(ctx, "a") == consts.OrderStatusClose,
		fmt.Sprintf("status=%d want=%d", btStatus(ctx, "a"), consts.OrderStatusClose))
	c.check("BT04 无身份批处理关闭他租户过期订单", btStatus(ctx, "b") == consts.OrderStatusClose,
		fmt.Sprintf("status=%d want=%d", btStatus(ctx, "b"), consts.OrderStatusClose))
	c.check("BT05 无身份批处理关闭平台过期订单", btStatus(ctx, "p") == consts.OrderStatusClose,
		fmt.Sprintf("status=%d want=%d", btStatus(ctx, "p"), consts.OrderStatusClose))
	c.check("BT06 未过期订单不被关闭（时间条件仍生效）", btStatus(ctx, "fresh") == consts.OrderStatusNotPay,
		fmt.Sprintf("status=%d want=%d", btStatus(ctx, "fresh"), consts.OrderStatusNotPay))
	c.check("BT07 已付款订单不被关闭（状态条件仍生效）", btStatus(ctx, "paid") == consts.OrderStatusPay,
		fmt.Sprintf("status=%d want=%d", btStatus(ctx, "paid"), consts.OrderStatusPay))

	// ---------------- 对照：租户身份介入时隔离仍生效 ----------------
	btReset(ctx)
	if err = crons.CloseOrder.Execute(aLeader, btParser()); err != nil {
		t.Fatalf("CloseOrder 租户身份执行失败: %+v", err)
	}
	c.check("BT08 租户身份执行同一任务只影响本租户",
		btStatus(ctx, "a") == consts.OrderStatusClose &&
			btStatus(ctx, "b") == consts.OrderStatusNotPay &&
			btStatus(ctx, "p") == consts.OrderStatusNotPay,
		fmt.Sprintf("a=%d b=%d p=%d want=%d/%d/%d",
			btStatus(ctx, "a"), btStatus(ctx, "b"), btStatus(ctx, "p"),
			consts.OrderStatusClose, consts.OrderStatusNotPay, consts.OrderStatusNotPay))

	// ---------------- 队列载荷契约：三类日志消息体往返保留 tenant_id ----------------
	// Push 无 ctx，归属只能靠消息体传递；此处锁定序列化往返不丢租户。
	roundTrip := func(name string, tenantId int64, payload any, out any) bool {
		b, err := json.Marshal(payload)
		if err != nil {
			return false
		}
		if err = json.Unmarshal(b, out); err != nil {
			return false
		}
		return true
	}
	var sl entity.SysServeLog
	okSL := roundTrip("serve_log", tcTenantA, entity.SysServeLog{TenantId: tcTenantA}, &sl)
	var ll entity.SysLoginLog
	okLL := roundTrip("login_log", tcTenantA, entity.SysLoginLog{TenantId: tcTenantA}, &ll)
	var al entity.SysLog
	okAL := roundTrip("sys_log", tcTenantA, entity.SysLog{TenantId: tcTenantA}, &al)
	c.check("BT09 三类日志队列载荷往返保留 tenant_id",
		okSL && sl.TenantId == tcTenantA && okLL && ll.TenantId == tcTenantA && okAL && al.TenantId == tcTenantA,
		fmt.Sprintf("serve=%d login=%d sys=%d want=%d", sl.TenantId, ll.TenantId, al.TenantId, tcTenantA))

	t.Logf("P4 后台任务租户上下文断言：通过 %d，失败 %d", c.pass, c.fail)
}
