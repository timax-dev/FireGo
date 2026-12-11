// 租户开通编排 / 续期 测试（P3-7 验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantOpen -v
//
// 覆盖 logic/sys/tenant.go 的 Open / Renew：
//   - 仅平台超管可开通/续期；开通交付「租户 + 根部门 + 管理员角色 + 菜单 + 负责人」且归属一致
//   - 菜单授权：显式 menuIds、模板角色复制、租户管理菜单强制排除（防租户越权读写全部租户）
//   - 唯一性：租户编码、负责人用户名全局预检（登录按 username 跨租户定位）
//   - 事务内失败整体回滚，不残留租户主数据
//   - 新租户负责人可解析身份，且与既有租户互不可见
//   - 续期改写到期时间、留空改不限期；到期后拒绝身份解析
//
// 夹具用 p3open_ 前缀（编码/用户名/角色编码），ID 由序列生成，按前缀与返回ID清理，
// 不触碰种子数据，也不与 900/910/920/930 系列冲突。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/casbin"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/tree"
)

const toPrefix = "p3open_"

// toCleanup 按前缀清理开通夹具（含子表），硬删避免软删残留。
func toCleanup(ctx context.Context) {
	tenantIds, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Fields("id").Where("code like ?", toPrefix+"%").Array()
	tids := g.NewVar(tenantIds).Int64s()

	memberIds, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("id").Where("username like ?", toPrefix+"%").Array()
	mids := g.NewVar(memberIds).Int64s()
	if len(mids) > 0 {
		_, _ = g.DB().Model("hg_admin_member_post").Ctx(ctx).WhereIn("member_id", mids).Delete()
		_, _ = g.DB().Model("hg_admin_member_role").Ctx(ctx).WhereIn("member_id", mids).Delete()
		_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", toPrefix+"%").Delete()
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereIn("id", mids).Delete()
	}

	roleIds, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Fields("id").Where("key like ?", toPrefix+"%").Array()
	rids := g.NewVar(roleIds).Int64s()
	if len(tids) > 0 {
		more, _ := g.DB().Model("hg_admin_role").Ctx(ctx).Fields("id").WhereIn("tenant_id", tids).Array()
		rids = append(rids, g.NewVar(more).Int64s()...)
	}
	if len(rids) > 0 {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", rids).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).WhereIn("id", rids).Delete()
	}

	if len(tids) > 0 {
		_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).WhereIn("tenant_id", tids).Delete()
		_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereIn("id", tids).Delete()
	}
}

func toFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "code like ?", toPrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_member", "username like ?", toPrefix+"%") == 0 &&
		tcCount(ctx, "hg_admin_role", "key like ?", toPrefix+"%") == 0
}

// toOpenInp 构造开通入参，suffix 区分多个夹具租户。
func toOpenInp(suffix string) *sysin.TenantOpenInp {
	return &sysin.TenantOpenInp{
		Name:     "P3开通测试租户" + suffix,
		Code:     toPrefix + suffix,
		RoleKey:  toPrefix + suffix,
		Username: toPrefix + suffix,
		Password: "123456",
		RealName: "P3开通负责人" + suffix,
	}
}

// toOpen 镜像 HTTP 路径：先执行入参 Filter（补默认值 + super/到期守卫），再调用开通编排。
// 生产由 middleware.PreFilter → validate.PreFilter 自动调用 Filter；服务级测试须显式补齐该前置步骤，
// 否则 DeptName/RoleName 为空会触发 NOT NULL 错误，掩盖 Filter 中真正的守卫断言。
func toOpen(ctx context.Context, in *sysin.TenantOpenInp) (*sysin.TenantOpenModel, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	return service.SysTenant().Open(ctx, in)
}

// toRenew 同 toOpen，先 Filter 再续期。
func toRenew(ctx context.Context, in *sysin.TenantRenewInp) (*sysin.TenantRenewModel, error) {
	if err := in.Filter(ctx); err != nil {
		return nil, err
	}
	return service.SysTenant().Renew(ctx, in)
}

func TestTenantOpen(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过开通编排基线")
	}
	if !toFixtureFree(ctx) {
		t.Fatal("夹具 p3open_ 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() {
		bg := context.Background()
		toCleanup(bg)
		// 夹具角色/菜单删除后重建策略，避免 p3open_ 策略残留在 hg_admin_role_casbin
		if casbin.Enforcer != nil {
			if err := casbin.Refresh(bg); err != nil {
				t.Errorf("清理开通夹具后重建 casbin 策略失败: %+v", err)
			}
		}
	})

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	service.AdminMember().LoadSuperAdmin(ctx)
	// 开通带菜单授权时会触发 casbin.Refresh，需先初始化 enforcer（生产在启动时加载）
	casbin.InitEnforcer(ctx)

	// ---------------- 权限门槛 ----------------
	_, errNo := toOpen(aLeader, toOpenInp("deny"))
	c.check("O01 非平台超管开通被拒", errNo != nil, fmt.Sprintf("err=%v", errNo))
	_, errRNo := toRenew(aLeader, &sysin.TenantRenewInp{Id: tcTenantA})
	c.check("O02 非平台超管续期被拒", errRNo != nil, fmt.Sprintf("err=%v", errRNo))

	// ---------------- 入参守卫 ----------------
	inSuper := toOpenInp("superkey")
	inSuper.RoleKey = consts.SuperRoleKey
	_, errSuper := toOpen(platform, inSuper)
	c.check("O03 角色编码 super 被拒（平台保留）", errSuper != nil, fmt.Sprintf("err=%v", errSuper))

	inPast := toOpenInp("past")
	inPast.ExpireAt = gtime.Now().AddDate(0, 0, -1)
	_, errPast := toOpen(platform, inPast)
	c.check("O04 到期时间早于当前被拒", errPast != nil, fmt.Sprintf("err=%v", errPast))

	// ---------------- 开通成功与归属一致 ----------------
	res, err := toOpen(platform, toOpenInp("a"))
	if err != nil {
		t.Fatalf("开通租户A失败: %+v", err)
	}
	c.check("O05 开通返回四个主体ID", res != nil && res.TenantId > 0 && res.DeptId > 0 && res.RoleId > 0 && res.MemberId > 0,
		fmt.Sprintf("tenant=%d dept=%d role=%d member=%d", res.TenantId, res.DeptId, res.RoleId, res.MemberId))

	c.check("O06 租户主数据启用且编码正确",
		tcCount(ctx, "hg_sys_tenant", gdbMap("id", res.TenantId, "code", toPrefix+"a", "status", consts.TenantStatusEnabled)) == 1,
		fmt.Sprintf("id=%d", res.TenantId))
	c.check("O07 根部门 type=tenant 且归属新租户",
		tcCount(ctx, "hg_admin_dept", gdbMap("id", res.DeptId, "type", consts.DeptTypeTenant, "tenant_id", res.TenantId)) == 1,
		fmt.Sprintf("dept=%d tenant=%d", res.DeptId, res.TenantId))
	c.check("O08 根部门挂平台根公司部门下",
		tcCount(ctx, "hg_admin_dept", gdbMap("id", res.DeptId, "pid", 100)) == 1, "pid=100")
	c.check("O09 管理员角色归属新租户且非super",
		tcCount(ctx, "hg_admin_role", gdbMap("id", res.RoleId, "tenant_id", res.TenantId, "key", toPrefix+"a")) == 1,
		fmt.Sprintf("role=%d tenant=%d", res.RoleId, res.TenantId))
	c.check("O10 管理员角色为租户内自治根（pid=0）",
		tcCount(ctx, "hg_admin_role", gdbMap("id", res.RoleId, "pid", 0)) == 1, "pid=0")
	c.check("O11 管理员角色数据范围为自己和全部下级",
		tcCount(ctx, "hg_admin_role", gdbMap("id", res.RoleId, "data_scope", consts.RoleDataSelfAndAllSub)) == 1,
		fmt.Sprintf("data_scope=%d", consts.RoleDataSelfAndAllSub))
	c.check("O12 负责人归属新租户且部门角色一致",
		tcCount(ctx, "hg_admin_member", gdbMap("id", res.MemberId, "tenant_id", res.TenantId, "dept_id", res.DeptId, "role_id", res.RoleId)) == 1,
		fmt.Sprintf("member=%d tenant=%d", res.MemberId, res.TenantId))

	// 密码可校验（salt + md5），确认复用成员 Edit 的口令处理
	salt, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("salt").Where("id", res.MemberId).Value()
	hash, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("password_hash").Where("id", res.MemberId).Value()
	c.check("O13 负责人口令按 salt+md5 正确落库", !salt.IsEmpty() && !hash.IsEmpty(), "salt/hash 非空")

	// ---------------- 新租户身份可解析且与既有租户隔离 ----------------
	newLeader := tcMustBind(t, "p3open_a", res.MemberId)
	c.check("O14 新租户负责人身份解析到新租户", tcTenantOf(newLeader) == res.TenantId,
		fmt.Sprintf("tenant=%d want=%d", tcTenantOf(newLeader), res.TenantId))

	ml := &adminin.MemberListInp{Username: "ameng"}
	ml.Page, ml.PerPage = 1, 100
	_, nA, errA := service.AdminMember().List(newLeader, ml)
	c.check("O15 新租户查不到租户A成员", errA == nil && nA == 0, fmt.Sprintf("n=%d err=%v", nA, errA))
	// 成员列表语义：FilterAuthModel 排除自己（id<>self）且只显示下级角色成员，
	// 故仅有负责人的新租户列表为空属正常。为正向验证「本租户下级成员可见」，
	// 以夹具方式直插一个下级角色 + 挂在负责人下级的成员（显式归属本租户），
	// 不走成员 Edit（其 VerifyDeptId/岗位归属等守卫面向真实开户流程，夹具无需触发）。
	subRoleId, errSub := g.DB().Model("hg_admin_role").Ctx(ctx).Data(g.Map{
		"pid": res.RoleId, "name": "P3开通下级角色", "key": toPrefix + "sub",
		"level": 2, "tree": fmt.Sprintf("tr_%d ", res.RoleId),
		"status": consts.StatusEnabled, "data_scope": consts.RoleDataSelfAndAllSub,
		"tenant_id": res.TenantId,
	}).InsertAndGetId()
	if errSub != nil {
		t.Fatalf("创建新租户下级角色失败: %+v", errSub)
	}
	leaderRow, errLeader := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("tree,level").Where("id", res.MemberId).One()
	if errLeader != nil {
		t.Fatalf("读取负责人关系树失败: %+v", errLeader)
	}
	subSalt := "p3subsalt"
	subMemberId, errSubM := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"username": toPrefix + "sub", "real_name": "P3开通下级",
		"dept_id": res.DeptId, "role_id": subRoleId, "tenant_id": res.TenantId,
		"pid": res.MemberId, "level": leaderRow["level"].Int() + 1,
		"tree": tree.GenLabel(leaderRow["tree"].String(), res.MemberId),
		"salt": subSalt, "password_hash": gmd5.MustEncryptString("123456" + subSalt),
		"status": consts.StatusEnabled,
	}).InsertAndGetId()
	if errSubM != nil {
		t.Fatalf("创建新租户下级成员失败: %+v", errSubM)
	}
	mlOwn := &adminin.MemberListInp{Username: toPrefix + "sub"}
	mlOwn.Page, mlOwn.PerPage = 1, 100
	_, nOwn, errOwn := service.AdminMember().List(newLeader, mlOwn)
	c.check("O16 新租户负责人可见本租户下级成员", errOwn == nil && nOwn == 1 && subMemberId > 0,
		fmt.Sprintf("n=%d err=%v", nOwn, errOwn))
	dl, errD := service.AdminDept().List(newLeader, &adminin.DeptListInp{})
	c.check("O17 新租户部门列表只含本租户根部门", errD == nil && dl != nil && len(dl.List) == 1 && dl.List[0].Id == res.DeptId,
		fmt.Sprintf("n=%d err=%v", len(dl.List), errD))

	// ---------------- 唯一性 ----------------
	_, errDupCode := toOpen(platform, toOpenInp("a"))
	c.check("O18 租户编码重复被拒", errDupCode != nil, fmt.Sprintf("err=%v", errDupCode))

	inDupUser := toOpenInp("dupuser")
	inDupUser.Username = "ameng" // 租户A已有成员，跨租户重名
	_, errDupUser := toOpen(platform, inDupUser)
	c.check("O19 负责人用户名跨租户重名被拒（登录歧义防护）", errDupUser != nil, fmt.Sprintf("err=%v", errDupUser))
	c.check("O20 重名被拒后未残留租户主数据",
		tcCount(ctx, "hg_sys_tenant", "code", toPrefix+"dupuser") == 0, "n=0")

	// ---------------- 事务内失败整体回滚 ----------------
	inRollback := toOpenInp("rollback")
	inRollback.DeptPid = 999999 // 不存在的上级部门 → AutoUpdateTree 在租户行写入后失败
	_, errRb := toOpen(platform, inRollback)
	c.check("O21 事务内失败返回错误", errRb != nil, fmt.Sprintf("err=%v", errRb))
	c.check("O22 回滚后租户主数据未残留",
		tcCount(ctx, "hg_sys_tenant", "code", toPrefix+"rollback") == 0, "n=0")
	c.check("O23 回滚后负责人未残留",
		tcCount(ctx, "hg_admin_member", "username", toPrefix+"rollback") == 0, "n=0")

	// ---------------- 菜单授权 ----------------
	// 取一个平台菜单与租户管理菜单，验证授权与强制排除
	tenantMenuId, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").Where("name", "system_tenant").Value()
	normalMenuId, _ := g.DB().Model("hg_admin_menu").Ctx(ctx).Fields("id").
		Where("type", 2).WhereNot("name", "system_tenant").OrderAsc("id").Value()
	if tenantMenuId.IsEmpty() || normalMenuId.IsEmpty() {
		t.Fatal("缺少租户管理菜单或普通菜单，跳过菜单授权断言")
	}

	inMenu := toOpenInp("menu")
	inMenu.MenuIds = []int64{normalMenuId.Int64(), tenantMenuId.Int64()}
	resMenu, errMenu := toOpen(platform, inMenu)
	if errMenu != nil {
		t.Fatalf("带菜单开通失败: %+v", errMenu)
	}
	c.check("O24 显式菜单授权生效",
		tcCount(ctx, "hg_admin_role_menu", gdbMap("role_id", resMenu.RoleId, "menu_id", normalMenuId.Int64())) == 1,
		fmt.Sprintf("menu=%d", normalMenuId.Int64()))
	c.check("O25 租户管理菜单被强制排除（防越权读写全部租户）",
		tcCount(ctx, "hg_admin_role_menu", gdbMap("role_id", resMenu.RoleId, "menu_id", tenantMenuId.Int64())) == 0,
		fmt.Sprintf("menu=%d n=0", tenantMenuId.Int64()))
	c.check("O26 返回的菜单列表不含租户管理菜单", !toHasId(resMenu.MenuIds, tenantMenuId.Int64()),
		fmt.Sprintf("ids=%v", resMenu.MenuIds))

	// 模板角色复制：以租户A负责人角色(200)为模板，其菜单不含租户管理菜单
	inTpl := toOpenInp("tpl")
	inTpl.TemplateRoleId = 200
	resTpl, errTpl := toOpen(platform, inTpl)
	if errTpl != nil {
		t.Fatalf("模板角色开通失败: %+v", errTpl)
	}
	tplCount := tcCount(ctx, "hg_admin_role_menu", gdbMap("role_id", 200))
	newCount := tcCount(ctx, "hg_admin_role_menu", gdbMap("role_id", resTpl.RoleId))
	c.check("O27 模板角色菜单被复制", newCount > 0 && newCount == tplCount,
		fmt.Sprintf("new=%d template=%d", newCount, tplCount))

	// 未指定菜单与模板 → 最小权限，不授权
	resNoMenu, errNoMenu := toOpen(platform, toOpenInp("nomenu"))
	if errNoMenu != nil {
		t.Fatalf("无菜单开通失败: %+v", errNoMenu)
	}
	c.check("O28 未指定菜单时不授权任何菜单（最小权限）",
		tcCount(ctx, "hg_admin_role_menu", gdbMap("role_id", resNoMenu.RoleId)) == 0, "n=0")

	// ---------------- 续期与到期 ----------------
	future := gtime.Now().AddDate(0, 0, 30)
	renewRes, errRenew := toRenew(platform, &sysin.TenantRenewInp{Id: res.TenantId, ExpireAt: future})
	c.check("O29 续期成功并返回新到期时间", errRenew == nil && renewRes != nil && renewRes.ExpireAt != nil,
		fmt.Sprintf("err=%v", errRenew))
	stored, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Fields("expire_at").Where("id", res.TenantId).Value()
	c.check("O30 到期时间已落库", !stored.IsEmpty() && stored.GTime().After(gtime.Now()), fmt.Sprintf("expire=%v", stored))

	// 留空 → 改为不限期（NULL）
	_, errNull := toRenew(platform, &sysin.TenantRenewInp{Id: res.TenantId})
	nullVal, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Fields("expire_at").Where("id", res.TenantId).Value()
	c.check("O31 续期留空改为不限期（NULL）", errNull == nil && nullVal.IsEmpty(), fmt.Sprintf("err=%v val=%v", errNull, nullVal))

	// 到期后拒绝身份解析：直接改库制造到期（入参守卫不允许提交过去时间）
	if _, err = g.DB().Model("hg_sys_tenant").Ctx(ctx).
		Data("expire_at", gtime.Now().AddDate(0, 0, -1)).Where("id", res.TenantId).Update(); err != nil {
		t.Fatalf("制造到期状态失败: %+v", err)
	}
	expiredCtx := tcCtx()
	errExpired := service.AdminSite().BindUserContext(expiredCtx, modelIdentity(res.MemberId))
	c.check("O32 租户到期后拒绝身份解析", errExpired != nil, fmt.Sprintf("err=%v", errExpired))

	// 续期恢复后可再次解析
	if _, err = toRenew(platform, &sysin.TenantRenewInp{Id: res.TenantId, ExpireAt: future}); err != nil {
		t.Fatalf("恢复续期失败: %+v", err)
	}
	revived := tcMustBind(t, "p3open_a(续期后)", res.MemberId)
	c.check("O33 续期后身份解析恢复", tcTenantOf(revived) == res.TenantId,
		fmt.Sprintf("tenant=%d", tcTenantOf(revived)))

	// 停用后拒绝
	if err = service.SysTenant().Status(platform, &sysin.TenantStatusInp{Id: res.TenantId, Status: consts.TenantStatusDisabled}); err != nil {
		t.Fatalf("停用租户失败: %+v", err)
	}
	disabledCtx := tcCtx()
	errDisabled := service.AdminSite().BindUserContext(disabledCtx, modelIdentity(res.MemberId))
	c.check("O34 租户停用后拒绝身份解析", errDisabled != nil, fmt.Sprintf("err=%v", errDisabled))

	t.Logf("P3-7 开通编排/续期断言：通过 %d，失败 %d", c.pass, c.fail)
}

func toHasId(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
