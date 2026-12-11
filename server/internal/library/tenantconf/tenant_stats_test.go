// 租户维度统计测试（G-09 验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantStats -v
//
// 覆盖 logic/sys/tenant.go Stats 的口径与守卫：
//   - 聚合正确性：成员数（现存行，成员表无软删列）/充值订单数/附件件数与存储字节，与独立裸 SQL 交叉核对
//   - 平台自身行（tenantId=0）单列；汇总仅租户行（tenantId>0）
//   - 单租户过滤、不存在租户返回空、负数入参被 Filter 拒绝
//   - 守卫：租户身份/身份未知 fail-closed 拒绝；平台非超管可用（与 List 同级）
//   - 软删租户不出现且其数据不计入汇总（G-12 口径）
//   - 代管态（ViewTenantId>0）下与 /tenant/list 同口径仍看全量
//
// 夹具：租户 970/971 + p9stats_ 前缀成员/订单/附件，用完硬删（Unscoped），
// 不触碰种子数据，不与 900/910/920/930/940/950/960 系列冲突。

package tenantconf_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	tsPrefix  = "p9stats_"
	tsTenantA = int64(970)
	tsTenantB = int64(971)
)

func tsCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", tsPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_order").Ctx(ctx).Unscoped().WhereLike("order_sn", tsPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_attachment").Ctx(ctx).Unscoped().WhereLike("name", tsPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", []int64{tsTenantA, tsTenantB}).Delete()
}

func tsFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id in (?)", []int64{tsTenantA, tsTenantB}) == 0 &&
		tcCount(ctx, "hg_admin_member", "username like ?", tsPrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_order", "order_sn like ?", tsPrefix+"%") == 0 &&
		tcCount(ctx, "hg_sys_attachment", "name like ?", tsPrefix+"%") == 0
}

func tsInsertTenant(ctx context.Context, id int64, code string) {
	_, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": id, "name": tsPrefix + code, "code": tsPrefix + code,
		"status": consts.TenantStatusEnabled, "created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Insert()
	if err != nil {
		panic(err)
	}
}

func tsInsertMember(ctx context.Context, username string, tenantId int64) {
	_, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"username": username, "salt": "p9salt", "pid": 0, "tenant_id": tenantId,
		"dept_id": 100, "role_id": 200, "status": 1, "created_at": gtime.Now(),
	}).Insert()
	if err != nil {
		panic(err)
	}
}

func tsInsertOrder(ctx context.Context, sn string, tenantId int64) {
	_, err := g.DB().Model("hg_admin_order").Ctx(ctx).Data(g.Map{
		"order_sn": sn, "order_type": tsPrefix + "t", "money": 1, "member_id": 1,
		"tenant_id": tenantId, "status": 1, "created_at": gtime.Now(),
	}).Insert()
	if err != nil {
		panic(err)
	}
}

func tsInsertAttachment(ctx context.Context, name string, tenantId, size int64) {
	_, err := g.DB().Model("hg_sys_attachment").Ctx(ctx).Data(g.Map{
		"app_id": consts.AppAdmin, "name": name, "size": size, "tenant_id": tenantId,
		"drive": "local", "kind": "image", "mime_type": "image/png", "status": 1,
		"created_at": gtime.Now(),
	}).Insert()
	if err != nil {
		panic(err)
	}
}

// tsRawCount 独立裸 SQL 计数，作为聚合结果的交叉核对基准。
func tsRawCount(ctx context.Context, sql string) int64 {
	v, err := g.DB().GetValue(ctx, sql)
	if err != nil {
		return -1
	}
	return v.Int64()
}

// tsRowOf 从统计结果中取指定租户行。
func tsRowOf(list []*sysin.TenantStatsModel, id int64) *sysin.TenantStatsModel {
	for _, r := range list {
		if r.TenantId == id {
			return r
		}
	}
	return nil
}

func TestTenantStats(t *testing.T) {
	c := &tcChecker{t: t}
	bg := context.Background()
	tsCleanup(bg)
	if !tsFixtureFree(bg) {
		t.Fatal("夹具 ID/前缀被占用，跳过（避免污染现有数据）")
	}
	defer tsCleanup(bg)

	platform := tcMustBind(t, "平台超管", 1)
	tenantUser := tcMustBind(t, "租户负责人", 8)
	platformNonSuper := tcMustBind(t, "平台非超管", 3)

	// 夹具：租户A 3成员/2订单/2附件(1000+2500)；租户B 全空；平台 +1成员/+1订单/+1附件(777)
	// 注：成员表无软删列，ST16 用硬删验证「已删成员不计入」。
	tsInsertTenant(bg, tsTenantA, "a")
	tsInsertTenant(bg, tsTenantB, "b")
	tsInsertMember(bg, tsPrefix+"pm1", 0)
	tsInsertMember(bg, tsPrefix+"am1", tsTenantA)
	tsInsertMember(bg, tsPrefix+"am2", tsTenantA)
	tsInsertMember(bg, tsPrefix+"am3", tsTenantA)
	tsInsertOrder(bg, tsPrefix+"po1", 0)
	tsInsertOrder(bg, tsPrefix+"ao1", tsTenantA)
	tsInsertOrder(bg, tsPrefix+"ao2", tsTenantA)
	tsInsertAttachment(bg, tsPrefix+"p1.png", 0, 777)
	tsInsertAttachment(bg, tsPrefix+"a1.png", tsTenantA, 1000)
	tsInsertAttachment(bg, tsPrefix+"a2.png", tsTenantA, 2500)

	// ---------- 全量统计与聚合正确性 ----------
	list, summary, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{})
	c.check("ST01 平台全量统计成功", err == nil && list != nil && summary != nil, fmtErr(err))
	if err != nil {
		t.Fatalf("统计失败，后续断言无法进行: %+v", err)
	}

	prow := tsRowOf(list, 0)
	c.check("ST02 含平台自身行(tenantId=0)", prow != nil && prow.TenantName == "平台", "")
	arow := tsRowOf(list, tsTenantA)
	brow := tsRowOf(list, tsTenantB)
	c.check("ST03 夹具租户A/B与种子租户8均在列", arow != nil && brow != nil && tsRowOf(list, 8) != nil, "")

	if arow != nil {
		c.check("ST04 租户A成员数=3", arow.MemberCount == 3, itoa64(arow.MemberCount))
		c.check("ST05 租户A订单数=2", arow.OrderCount == 2, itoa64(arow.OrderCount))
		c.check("ST06 租户A附件件数=2", arow.AttachmentCount == 2, itoa64(arow.AttachmentCount))
		c.check("ST07 租户A存储字节=3500", arow.StorageSize == 3500, itoa64(arow.StorageSize))
	}
	if brow != nil {
		c.check("ST08 无数据租户B各项为0", brow.MemberCount == 0 && brow.OrderCount == 0 &&
			brow.AttachmentCount == 0 && brow.StorageSize == 0, "")
	}

	// 平台行与独立裸 SQL 交叉核对（含种子数据，验证 GROUP BY 全量口径）
	rawPlatformMembers := tsRawCount(bg, "SELECT COUNT(*) FROM hg_admin_member WHERE tenant_id=0")
	if prow != nil {
		c.check("ST09 平台行成员数与裸SQL一致", prow.MemberCount == rawPlatformMembers, itoa64(prow.MemberCount))
	}
	rawPlatformStorage := tsRawCount(bg, "SELECT COALESCE(SUM(size),0) FROM hg_sys_attachment WHERE tenant_id=0")
	if prow != nil {
		c.check("ST10 平台行存储与裸SQL一致", prow.StorageSize == rawPlatformStorage, itoa64(prow.StorageSize))
	}

	// 汇总口径：仅租户行，与裸 SQL 交叉核对
	rawTenantCount := tsRawCount(bg, "SELECT COUNT(*) FROM hg_sys_tenant WHERE deleted_at IS NULL")
	rawTenantMembers := tsRawCount(bg, "SELECT COUNT(*) FROM hg_admin_member WHERE tenant_id>0")
	rawTenantOrders := tsRawCount(bg, "SELECT COUNT(*) FROM hg_admin_order WHERE tenant_id>0")
	rawTenantStorage := tsRawCount(bg, "SELECT COALESCE(SUM(size),0) FROM hg_sys_attachment WHERE tenant_id>0")
	rawEnabled := tsRawCount(bg, "SELECT COUNT(*) FROM hg_sys_tenant WHERE deleted_at IS NULL AND status=1")
	c.check("ST11 汇总租户数与裸SQL一致(不含平台)", int64(summary.TenantCount) == rawTenantCount, itoa64(int64(summary.TenantCount)))
	c.check("ST12 汇总成员数与裸SQL一致(不含平台)", summary.MemberCount == rawTenantMembers, itoa64(summary.MemberCount))
	c.check("ST13 汇总订单数与裸SQL一致(不含平台)", summary.OrderCount == rawTenantOrders, itoa64(summary.OrderCount))
	c.check("ST14 汇总存储与裸SQL一致(不含平台)", summary.StorageSize == rawTenantStorage, itoa64(summary.StorageSize))
	c.check("ST15 汇总启用租户数与裸SQL一致", int64(summary.EnabledCount) == rawEnabled, itoa64(int64(summary.EnabledCount)))

	// ---------- 已删成员不计入（成员表无软删列，删除即物理删除） ----------
	_, _ = g.DB().Model("hg_admin_member").Ctx(bg).
		Where("username", tsPrefix+"am3").Delete()
	list2, _, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{})
	a2 := tsRowOf(list2, tsTenantA)
	c.check("ST16 已删成员不计入成员数", err == nil && a2 != nil && a2.MemberCount == 2, fmtErr(err))

	// ---------- 单租户过滤 ----------
	one, sumOne, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{TenantId: tsTenantA})
	c.check("ST17 单租户过滤只返回该行(无平台行)", err == nil && len(one) == 1 &&
		one[0].TenantId == tsTenantA && sumOne.TenantCount == 1, fmtErr(err))
	c.check("ST18 单租户汇总只含该租户", sumOne.MemberCount == 2 && sumOne.StorageSize == 3500, itoa64(sumOne.MemberCount))

	empty, sumEmpty, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{TenantId: 999999})
	c.check("ST19 不存在租户返回空列表与零汇总", err == nil && len(empty) == 0 &&
		sumEmpty.TenantCount == 0 && sumEmpty.MemberCount == 0, fmtErr(err))

	negInp := &sysin.TenantStatsInp{TenantId: -1}
	c.check("ST20 负数租户ID被Filter拒绝", negInp.Filter(bg) != nil, "")

	// ---------- 守卫 ----------
	_, _, errT := service.SysTenant().Stats(tenantUser, &sysin.TenantStatsInp{})
	c.check("ST21 租户身份调用被拒(fail-closed)", errT != nil, fmtErr(errT))

	noIdentity := tcCtx()
	_, _, errN := service.SysTenant().Stats(noIdentity, &sysin.TenantStatsInp{})
	c.check("ST22 身份未知调用被拒(fail-closed)", errN != nil, fmtErr(errN))

	_, _, errNS := service.SysTenant().Stats(platformNonSuper, &sysin.TenantStatsInp{})
	c.check("ST23 平台非超管可用(与List同级守卫)", errNS == nil, fmtErr(errNS))

	// ---------- 软删租户（G-12 口径） ----------
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(bg).Where("id", tsTenantB).
		Data(g.Map{"deleted_at": gtime.Now(), "status": consts.TenantStatusDisabled}).Update()
	list3, sum3, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{})
	c.check("ST24 软删租户不出现在统计列表", err == nil && tsRowOf(list3, tsTenantB) == nil, fmtErr(err))
	c.check("ST25 软删租户后汇总租户数减1", int64(sum3.TenantCount) == rawTenantCount-1, itoa64(int64(sum3.TenantCount)))
	oneB, sumB, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{TenantId: tsTenantB})
	c.check("ST26 单查软删租户返回空", err == nil && len(oneB) == 0 && sumB.TenantCount == 0, fmtErr(err))

	// ---------- 代管态口径 ----------
	impersonated := tcMustBind(t, "代管平台超管", 1)
	if !contexts.SetViewTenant(impersonated, 8) {
		t.Fatal("设置代管视图失败")
	}
	listV, sumV, err := service.SysTenant().Stats(impersonated, &sysin.TenantStatsInp{})
	c.check("ST27 代管态统计仍看全量(与tenant/list同口径)", err == nil &&
		tsRowOf(listV, 0) != nil && tsRowOf(listV, tsTenantA) != nil &&
		int64(sumV.TenantCount) == rawTenantCount-1, fmtErr(err))

	// ---------- 清理后回到基线 ----------
	tsCleanup(bg)
	listF, sumF, err := service.SysTenant().Stats(platform, &sysin.TenantStatsInp{})
	c.check("ST28 清理后仅剩平台行与种子租户", err == nil && tsRowOf(listF, tsTenantA) == nil &&
		tsRowOf(listF, tsTenantB) == nil && tsRowOf(listF, 8) != nil &&
		int64(sumF.TenantCount) == rawTenantCount-2, fmtErr(err))

	t.Logf("通过 %d 项，失败 %d 项", c.pass, c.fail)
	if c.fail > 0 {
		t.Fatalf("存在失败断言")
	}
}

func fmtErr(err error) string {
	if err == nil {
		return "err=<nil>"
	}
	return err.Error()
}

func itoa64(n int64) string {
	return g.NewVar(n).String()
}
