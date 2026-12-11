// 租户列表筛选测试（补齐前端方案 §5.1「搜索：名称/编码/状态/到期区间」的后端能力验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantListFilter -v
//
// 覆盖 logic/sys/tenant.go 的 List：
//   - name / code 模糊筛选、status 精确筛选（既有能力回归）
//   - createdAt 区间（既有能力回归）
//   - expireAt 区间（本轮新增）：命中指定区间、排除不限期(NULL)、可筛出已到期租户
//   - 区间入参长度非 2 时不得追加条件（防止半开区间误筛）
//   - Export 复用 List，筛选口径天然一致（此处只验 List，不落导出文件）
//
// 说明：hg_sys_tenant 无 tenant_id 列，s.Model 默认 SkipFilterTenant，
// 故本测试用平台身份读取；租户主数据本身的隔离由 /tenant/* 的平台超管鉴权保证。
//
// 夹具用 950 系列 + p3list_ 前缀，与 900/910/920/930/940/p3open_/p4bt/p4sl 错开；
// 用完即删，不触碰种子数据（种子租户 8 为不限期，正好参与「NULL 不被区间命中」对照）。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	tlFuture = int64(950) // 未来到期
	tlNull   = int64(951) // 不限期 + 停用
	tlPast   = int64(952) // 已到期
)

// 固定时间点，避免用相对时间导致断言随运行日期漂移。
const (
	tlFutureAt = "2030-06-15 12:00:00"
	tlPastAt   = "2020-01-15 12:00:00"
)

func tlCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().
		WhereIn("id", []int64{tlFuture, tlNull, tlPast}).Delete()
}

func tlFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id", tlFuture) == 0 &&
		tcCount(ctx, "hg_sys_tenant", "id", tlNull) == 0 &&
		tcCount(ctx, "hg_sys_tenant", "id", tlPast) == 0
}

func tlSetup(ctx context.Context) error {
	rows := []g.Map{
		{
			"id": tlFuture, "name": "P3列表测试甲", "code": "p3list_a",
			"status": consts.TenantStatusEnabled, "expire_at": tlFutureAt,
		},
		{
			"id": tlNull, "name": "P3列表测试乙", "code": "p3list_b",
			"status": consts.TenantStatusDisabled, "expire_at": nil,
		},
		{
			"id": tlPast, "name": "P3列表测试丙", "code": "p3list_c",
			"status": consts.TenantStatusEnabled, "expire_at": tlPastAt,
		},
	}
	for _, r := range rows {
		if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(r).Save(); err != nil {
			return err
		}
	}
	return nil
}

// tlRange 构造区间入参，与前端 datetimerange 提交的两元素数组同形。
func tlRange(from, to string) []*gtime.Time {
	return []*gtime.Time{gtime.NewFromStr(from), gtime.NewFromStr(to)}
}

// tlIds 提取结果中的租户ID集合，便于断言命中范围。
func tlIds(list []*sysin.TenantListModel) map[int64]bool {
	out := make(map[int64]bool, len(list))
	for _, v := range list {
		out[v.Id] = true
	}
	return out
}

// tlOnlyFixture 只保留夹具三行，排除种子租户干扰（种子不限期，另行单独对照）。
func tlOnlyFixture(ids map[int64]bool) map[int64]bool {
	out := make(map[int64]bool)
	for _, id := range []int64{tlFuture, tlNull, tlPast} {
		if ids[id] {
			out[id] = true
		}
	}
	return out
}

func TestTenantListFilter(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过租户列表筛选基线")
	}
	if !tlFixtureFree(ctx) {
		t.Fatal("夹具 950/951/952 已被占用，跳过以免污染现有数据")
	}
	if err := tlSetup(ctx); err != nil {
		t.Fatalf("搭建租户列表夹具失败: %+v", err)
	}
	t.Cleanup(func() { tlCleanup(context.Background()) })

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)

	// 大页容量，确保夹具与种子同页可见，避免分页影响命中断言。
	base := func() *sysin.TenantListInp {
		in := &sysin.TenantListInp{}
		in.Page = 1
		in.PerPage = 500
		return in
	}

	// ---------------- 既有筛选能力回归 ----------------
	in := base()
	list, _, err := service.SysTenant().List(platform, in)
	ids := tlIds(list)
	c.check("L01 无筛选时三个夹具租户均可见",
		err == nil && ids[tlFuture] && ids[tlNull] && ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	in = base()
	in.Name = "列表测试甲"
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L02 name 模糊筛选只命中甲",
		err == nil && ids[tlFuture] && !ids[tlNull] && !ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	in = base()
	in.Code = "p3list_c"
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L03 code 模糊筛选只命中丙",
		err == nil && ids[tlPast] && !ids[tlFuture] && !ids[tlNull],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	in = base()
	in.Status = consts.TenantStatusDisabled
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L04 status=停用 只命中乙",
		err == nil && ids[tlNull] && !ids[tlFuture] && !ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	// ---------------- 新增：到期区间筛选 ----------------
	in = base()
	in.ExpireAt = tlRange("2030-01-01 00:00:00", "2030-12-31 23:59:59")
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L05 到期区间[2030全年] 只命中未来到期的甲",
		err == nil && ids[tlFuture] && !ids[tlNull] && !ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	in = base()
	in.ExpireAt = tlRange("2019-01-01 00:00:00", "2021-01-01 00:00:00")
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L06 到期区间[过去] 筛出已到期的丙",
		err == nil && ids[tlPast] && !ids[tlFuture] && !ids[tlNull],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	// 不限期租户（含种子租户8）expire_at IS NULL，任何区间都不应命中。
	in = base()
	in.ExpireAt = tlRange("1970-01-01 00:00:00", "2999-12-31 23:59:59")
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L07 超宽到期区间仍排除不限期租户(夹具乙与种子8)",
		err == nil && !ids[tlNull] && !ids[tcTenantA] && ids[tlFuture] && ids[tlPast],
		fmt.Sprintf("err=%v 乙=%v 种子8=%v", err, ids[tlNull], ids[tcTenantA]))

	// 半开区间（长度1）不得追加条件，否则会误筛。
	in = base()
	in.ExpireAt = []*gtime.Time{gtime.NewFromStr(tlFutureAt)}
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L08 到期入参长度非2时不追加条件(乙仍可见)",
		err == nil && ids[tlNull] && ids[tlFuture] && ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	// 到期区间与状态联合筛选：两个条件应同时生效（AND）。
	in = base()
	in.Status = consts.TenantStatusEnabled
	in.ExpireAt = tlRange("2030-01-01 00:00:00", "2030-12-31 23:59:59")
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L09 到期区间与status联合筛选(AND)只命中甲",
		err == nil && ids[tlFuture] && !ids[tlNull] && !ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	// createdAt 区间既有能力回归：夹具刚创建，应落在今天之内。
	in = base()
	in.CreatedAt = tlRange(
		gtime.Now().Format("Y-m-d")+" 00:00:00",
		gtime.Now().Format("Y-m-d")+" 23:59:59",
	)
	list, _, err = service.SysTenant().List(platform, in)
	ids = tlIds(list)
	c.check("L10 createdAt区间[今天] 命中新建夹具",
		err == nil && ids[tlFuture] && ids[tlNull] && ids[tlPast],
		fmt.Sprintf("err=%v 命中夹具=%v", err, tlOnlyFixture(ids)))

	t.Logf("  租户列表筛选断言：通过 %d，失败 %d", c.pass, c.fail)
}
