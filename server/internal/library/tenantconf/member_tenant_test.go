// 成员 / 资产流水 / 公告 租户归属与隔离测试（P3 直连收编验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantMember -v
//
// 覆盖本轮收编的 member.go / credits_log.go / notice.go 与 hook.MemberInfo/MemberSummary：
//   - 新增成员归属以目标部门为准（租户建号 / 平台代租户建号 / 平台建平台号）
//   - 成员列表跨租户隔离；邀请码与超管缓存保持跨租户直连（不被裁剪）
//   - 资产流水归属以目标成员租户为准（平台代租户增减余额不再落平台）
//   - 公告归属与可见范围（本租户 + 平台），跨租户公告不可见 / 不可标记已读
//
// 夹具使用 920 系列与 p3mem_/p3notice_/p3mem_credit 前缀，与 hgorm 基线(900)、
// 配置字典基线(910/p3tc_type)、日志基线(p3log) 错开；用完即删，不触碰种子数据。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

const (
	tmTenantB      = int64(920) // 夹具租户B（第二租户，用于跨租户可见性对照）
	tmMemberPrefix = "p3mem_"
	tmNoticePrefix = "p3notice_"
	tmCreditPrefix = "p3mem_credit"
)

func tmFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id", tmTenantB) == 0 &&
		tcCount(ctx, "hg_admin_dept", "id", tmTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "id", tmTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "username like ?", tmMemberPrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_notice", "title like ?", tmNoticePrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_credits_log", "remark like ?", tmCreditPrefix+"%") == 0
}

// tmSetupB 创建第二租户夹具（租户/部门/负责人），口径与 tcSetup 一致但不建字典。
func tmSetupB(ctx context.Context) error {
	salt := "p3salt"
	pwd := gmd5.MustEncryptString("123456" + salt)

	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": tmTenantB, "name": "P3成员测试租户B", "code": "p3mem_tenant_b", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": tmTenantB, "pid": 100, "type": consts.DeptTypeTenant, "name": "P3成员测试租户B",
		"level": 2, "tree": "tr_100", "tenant_id": tmTenantB, "status": 1,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": tmTenantB, "username": tmMemberPrefix + "b", "real_name": "P3租户B负责人", "dept_id": tmTenantB,
		"role_id": 200, "tenant_id": tmTenantB, "pid": 1, "level": 2, "tree": "tr_1",
		"salt": salt, "password_hash": pwd, "status": 1,
	}).Save(); err != nil {
		return err
	}
	return nil
}

func tmCleanup(ctx context.Context) {
	// 公告已读记录（仅夹具公告）
	noticeIds, _ := g.DB().Model("hg_admin_notice").Ctx(ctx).Fields("id").Where("title like ?", tmNoticePrefix+"%").Array()
	if ids := g.NewVar(noticeIds).Int64s(); len(ids) > 0 {
		_, _ = g.DB().Model("hg_admin_notice_read").Ctx(ctx).WhereIn("notice_id", ids).Delete()
	}
	// 公告含 deleted_at 软删字段，夹具须 Unscoped 硬删，避免多次运行残留软删行
	_, _ = g.DB().Model("hg_admin_notice").Ctx(ctx).Unscoped().Where("title like ?", tmNoticePrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_credits_log").Ctx(ctx).Where("remark like ?", tmCreditPrefix+"%").Delete()

	// 成员岗位与成员（仅夹具用户名前缀）
	memberIds, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("id").Where("username like ?", tmMemberPrefix+"%").Array()
	if ids := g.NewVar(memberIds).Int64s(); len(ids) > 0 {
		_, _ = g.DB().Model("hg_admin_member_post").Ctx(ctx).WhereIn("member_id", ids).Delete()
	}
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", tmMemberPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("username like ?", tmMemberPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", tmTenantB).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", tmTenantB).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", tmTenantB).Delete()
}

func TestTenantMember(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪（需 admin=1 / 租户A负责人=8 / 部门100 / 角色200 / 平台 basicName），跳过成员归属基线")
	}
	if !tmFixtureFree(ctx) {
		t.Fatal("夹具 920 或 p3mem_/p3notice_/p3mem_credit 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { tmCleanup(context.Background()) })
	if err := tmSetupB(ctx); err != nil {
		t.Fatalf("租户B夹具创建失败: %+v", err)
	}

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	bLeader := tcMustBind(t, "p3mem_b(920)", tmTenantB)

	// 超管缓存为进程级全局数据，先初始化（真实环境在启动时加载）
	service.AdminMember().LoadSuperAdmin(ctx)

	// ---------------- 新增成员归属以目标部门为准 ----------------
	mkMember := func(cc context.Context, username string, deptId, roleId int64) int64 {
		in := &adminin.MemberEditInp{
			Username: username, RealName: username, DeptId: deptId, RoleId: roleId,
			Password: "123456", Status: consts.StatusEnabled,
		}
		if err := service.AdminMember().Edit(cc, in); err != nil {
			t.Fatalf("新增成员 %s 失败: %+v", username, err)
		}
		id, err := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("id").Where("username", username).Value()
		if err != nil {
			t.Fatalf("读取成员 %s ID失败: %+v", username, err)
		}
		return id.Int64()
	}

	mA1 := mkMember(aLeader, tmMemberPrefix+"a1", 111, 210)  // 租户负责人建本租户号
	mA2 := mkMember(platform, tmMemberPrefix+"a2", 111, 210) // 平台代租户建号
	mP1 := mkMember(platform, tmMemberPrefix+"p1", 100, 2)   // 平台建平台号

	c.check("M01 租户身份建号归属本租户", tcCount(ctx, "hg_admin_member", gdbMap("id", mA1, "tenant_id", tcTenantA)) == 1,
		fmt.Sprintf("id=%d tenant_id=%d", mA1, tcTenantA))
	c.check("M02 平台代租户建号归属目标租户（非平台0）", tcCount(ctx, "hg_admin_member", gdbMap("id", mA2, "tenant_id", tcTenantA)) == 1,
		fmt.Sprintf("id=%d tenant_id=%d", mA2, tcTenantA))
	c.check("M03 平台建平台号归属0", tcCount(ctx, "hg_admin_member", gdbMap("id", mP1, "tenant_id", 0)) == 1,
		fmt.Sprintf("id=%d tenant_id=0", mP1))

	// ---------------- 成员列表跨租户隔离 ----------------
	memberTotal := func(cc context.Context, username string) int {
		in := &adminin.MemberListInp{Username: username}
		in.Page, in.PerPage = 1, 100
		_, total, err := service.AdminMember().List(cc, in)
		if err != nil {
			return -1
		}
		return total
	}
	c.check("M04 租户可见本租户新建成员", memberTotal(aLeader, tmMemberPrefix+"a1") == 1,
		fmt.Sprintf("n=%d want=1", memberTotal(aLeader, tmMemberPrefix+"a1")))
	c.check("M05 租户查不到平台成员", memberTotal(aLeader, tmMemberPrefix+"p1") == 0,
		fmt.Sprintf("n=%d want=0", memberTotal(aLeader, tmMemberPrefix+"p1")))
	c.check("M06 租户查不到平台超管", memberTotal(aLeader, "admin") == 0,
		fmt.Sprintf("n=%d want=0", memberTotal(aLeader, "admin")))
	c.check("M07 平台可查到租户成员（运维需要）", memberTotal(platform, tmMemberPrefix+"a1") == 1,
		fmt.Sprintf("n=%d want=1", memberTotal(platform, tmMemberPrefix+"a1")))
	c.check("M08 平台可查到平台成员", memberTotal(platform, tmMemberPrefix+"p1") == 1,
		fmt.Sprintf("n=%d want=1", memberTotal(platform, tmMemberPrefix+"p1")))

	// ---------------- 邀请码 / 超管缓存保持跨租户直连 ----------------
	inviteCode, err := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("invite_code").Where("id", mA1).Value()
	if err != nil {
		t.Fatalf("读取邀请码失败: %+v", err)
	}
	byCodeP, errP := service.AdminMember().GetIdByCode(platform, &adminin.GetIdByCodeInp{Code: inviteCode.String()})
	c.check("M09 平台凭邀请码可定位租户成员", errP == nil && byCodeP != nil && byCodeP.Id == mA1,
		fmt.Sprintf("err=%v", errP))
	byCodeN, errN := service.AdminMember().GetIdByCode(tcCtx(), &adminin.GetIdByCodeInp{Code: inviteCode.String()})
	c.check("M10 无身份（注册前）凭邀请码可解析", errN == nil && byCodeN != nil && byCodeN.Id == mA1,
		fmt.Sprintf("err=%v", errN))

	c.check("M11 超管缓存基线含平台超管", service.AdminMember().VerifySuperId(platform, 1), "VerifySuperId(1)=true")
	service.AdminMember().LoadSuperAdmin(aLeader) // 租户上下文刷新，不得裁剪全局缓存
	c.check("M12 租户上下文刷新后超管缓存未被裁剪", service.AdminMember().VerifySuperId(aLeader, 1), "VerifySuperId(1)=true")
	c.check("M13 租户负责人非超管", !service.AdminMember().VerifySuperId(aLeader, 8), "VerifySuperId(8)=false")

	// ---------------- 资产流水归属以目标成员租户为准 ----------------
	saveBal := func(cc context.Context, memberId int64, num float64, remark string) {
		if _, err := service.AdminCreditsLog().SaveBalance(cc, &adminin.CreditsLogSaveBalanceInp{
			MemberId: memberId, Num: num, Remark: remark, AppId: consts.AppAdmin, Ip: "127.0.0.1",
		}); err != nil {
			t.Fatalf("SaveBalance(%d,%v) 失败: %+v", memberId, num, err)
		}
	}
	saveBal(platform, mA1, 10, tmCreditPrefix+"_a") // 平台代租户加余额
	saveBal(aLeader, mA1, 5, tmCreditPrefix+"_a2")  // 租户本租户加余额
	saveBal(platform, mP1, 3, tmCreditPrefix+"_p")  // 平台加余额

	c.check("M14 平台代租户余额流水归属租户", tcCount(ctx, "hg_admin_credits_log", gdbMap("member_id", mA1, "tenant_id", tcTenantA, "remark", tmCreditPrefix+"_a")) == 1,
		fmt.Sprintf("member=%d tenant=%d", mA1, tcTenantA))
	c.check("M15 租户本租户余额流水归属租户", tcCount(ctx, "hg_admin_credits_log", gdbMap("member_id", mA1, "tenant_id", tcTenantA, "remark", tmCreditPrefix+"_a2")) == 1,
		fmt.Sprintf("member=%d tenant=%d", mA1, tcTenantA))
	c.check("M16 平台成员余额流水归属0", tcCount(ctx, "hg_admin_credits_log", gdbMap("member_id", mP1, "tenant_id", 0, "remark", tmCreditPrefix+"_p")) == 1,
		fmt.Sprintf("member=%d tenant=0", mP1))

	creditTotal := func(cc context.Context, memberId int64) int {
		in := &adminin.CreditsLogListInp{MemberId: memberId}
		in.Page, in.PerPage = 1, 100
		_, total, err := service.AdminCreditsLog().List(cc, in)
		if err != nil {
			return -1
		}
		return total
	}
	c.check("M17 租户可见本租户成员资产流水", creditTotal(aLeader, mA1) == 2,
		fmt.Sprintf("n=%d want=2", creditTotal(aLeader, mA1)))
	c.check("M18 租户查不到平台成员资产流水", creditTotal(aLeader, mP1) == 0,
		fmt.Sprintf("n=%d want=0", creditTotal(aLeader, mP1)))
	c.check("M19 平台可查到租户成员资产流水", creditTotal(platform, mA1) == 2,
		fmt.Sprintf("n=%d want=2", creditTotal(platform, mA1)))

	// ---------------- 公告归属与可见范围 ----------------
	mkNotice := func(cc context.Context, title string) int64 {
		in := &adminin.NoticeEditInp{}
		in.Title = title
		in.Content = "P3成员测试公告内容"
		in.Type = consts.NoticeTypeNotify
		in.Status = consts.StatusEnabled
		if err := service.AdminNotice().Edit(cc, in); err != nil {
			t.Fatalf("新增公告 %s 失败: %+v", title, err)
		}
		return in.Id
	}
	nP := mkNotice(platform, tmNoticePrefix+"plat") // 平台公告
	nA := mkNotice(aLeader, tmNoticePrefix+"a")     // 租户A公告

	c.check("M20 平台公告归属0", tcCount(ctx, "hg_admin_notice", gdbMap("id", nP, "tenant_id", 0)) == 1,
		fmt.Sprintf("id=%d tenant=0", nP))
	c.check("M21 租户公告归属本租户（SaveTenant自动填充）", tcCount(ctx, "hg_admin_notice", gdbMap("id", nA, "tenant_id", tcTenantA)) == 1,
		fmt.Sprintf("id=%d tenant=%d", nA, tcTenantA))

	unread := func(cc context.Context, ids []int64) int {
		res, err := service.AdminNotice().UnreadCount(cc, &adminin.NoticeUnreadCountInp{MessageIds: ids})
		if err != nil {
			return -1
		}
		return res.NotifyCount
	}
	ids := []int64{nP, nA}
	c.check("M22 租户未读数同时统计平台+本租户公告", unread(aLeader, ids) == 2,
		fmt.Sprintf("n=%d want=2", unread(aLeader, ids)))
	c.check("M23 另一租户仅见平台公告（跨租户公告不可见）", unread(bLeader, ids) == 1,
		fmt.Sprintf("n=%d want=1", unread(bLeader, ids)))
	c.check("M24 平台未读数跨租户可见", unread(platform, ids) == 2,
		fmt.Sprintf("n=%d want=2", unread(platform, ids)))

	// ---------------- 已读记录归属阅读者租户 / 跨租户不可标记 ----------------
	errUp := service.AdminNotice().UpRead(aLeader, &adminin.NoticeUpReadInp{Id: nP})
	c.check("M25 租户可标记平台公告已读", errUp == nil, fmt.Sprintf("err=%v", errUp))
	c.check("M26 已读记录归属阅读者租户（非平台0）",
		tcCount(ctx, "hg_admin_notice_read", gdbMap("notice_id", nP, "member_id", 8, "tenant_id", tcTenantA)) == 1,
		fmt.Sprintf("notice=%d member=8 tenant=%d", nP, tcTenantA))
	c.check("M27 标记已读后未读数递减", unread(aLeader, ids) == 1,
		fmt.Sprintf("n=%d want=1", unread(aLeader, ids)))

	errUpB := service.AdminNotice().UpRead(bLeader, &adminin.NoticeUpReadInp{Id: nA})
	c.check("M28 跨租户公告不可标记已读（fail-closed）", errUpB != nil, fmt.Sprintf("err=%v", errUpB))
	c.check("M29 跨租户标记未产生已读记录",
		tcCount(ctx, "hg_admin_notice_read", gdbMap("notice_id", nA, "member_id", tmTenantB)) == 0,
		fmt.Sprintf("notice=%d member=%d n=0", nA, tmTenantB))

	t.Logf("P3 成员/资产/公告归属断言：通过 %d，失败 %d", c.pass, c.fail)
}
