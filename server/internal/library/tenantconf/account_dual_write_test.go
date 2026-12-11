// 账号与成员事务双写测试（P1-03 验收，对应测试矩阵 MT-11）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestAccountDualWrite -v
//
// 覆盖：
//   - 新增成员后，同事务生成对应账号（account.id = member.id，account_id 回填）；
//   - 修改密码：账号 password_hash 同步且 auth_version 递增；
//   - 修改资料（不改凭据）：账号资料同步但 auth_version 不变；
//   - 停用成员：账号状态同步、auth_version 递增、session_version 递增；
//   - 账号与成员冗余列一致（无漂移）。
//
// 夹具复用 920 租户（p3mem_ 前缀之外的独立前缀 p12dw_），用完硬删。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const dwPrefix = "p12dw_"

func dwCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", dwPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", dwPrefix+"%").Delete()
}

func dwAccountOf(ctx context.Context, memberId int64) (id, authVersion int64, username, mobile string, status int, ok bool) {
	r, err := g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().
		Fields("id,auth_version,username,mobile,status").Where("id", memberId).One()
	if err != nil || r.IsEmpty() {
		return
	}
	return r["id"].Int64(), r["auth_version"].Int64(), r["username"].String(), r["mobile"].String(), r["status"].Int(), true
}

func TestAccountDualWrite(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，无法执行账号双写基线")
	}
	dwCleanup(ctx)
	t.Cleanup(func() { dwCleanup(ctx) })

	c := &tcChecker{t: t}
	// 超管缓存为进程级全局数据，先初始化（真实环境在启动时加载）
	service.AdminMember().LoadSuperAdmin(ctx)
	// 平台建平台号（租户 0，部门 100，角色 2）
	platform := tcMustBind(t, "admin(1)", 1)

	// ---------------- 新增：双写生成账号 ----------------
	uname := dwPrefix + "u1"
	in := &adminin.MemberEditInp{
		Username: uname, RealName: "双写用户", DeptId: 100, RoleId: 2,
		Password: "123456", Mobile: "13912340001", Status: consts.StatusEnabled,
	}
	if err := service.AdminMember().Edit(platform, in); err != nil {
		t.Fatalf("新增成员失败: %+v", err)
	}
	mid, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("id").Where("username", uname).Value()
	memberId := mid.Int64()
	c.check("DW01 新增成员成功", memberId > 0, fmt.Sprintf("id=%d", memberId))

	accId, av0, uname0, mobile0, st0, ok := dwAccountOf(ctx, memberId)
	c.check("DW02 新增成员同事务生成账号", ok, "")
	c.check("DW03 account.id = member.id", accId == memberId, fmt.Sprintf("account=%d member=%d", accId, memberId))
	c.check("DW04 账号用户名/手机号/状态同步", uname0 == uname && mobile0 == "13912340001" && st0 == consts.StatusEnabled,
		fmt.Sprintf("u=%s m=%s st=%d", uname0, mobile0, st0))
	c.check("DW05 新账号 auth_version=0", av0 == 0, fmt.Sprintf("av=%d", av0))

	memberAccId, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("account_id").Where("id", memberId).Value()
	c.check("DW06 成员 account_id 已回填", memberAccId.Int64() == accId, fmt.Sprintf("account_id=%d", memberAccId.Int64()))

	// ---------------- 修改密码：auth_version 递增 ----------------
	upd := &adminin.MemberEditInp{
		Id: memberId, Username: uname, RealName: "双写用户", DeptId: 100, RoleId: 2,
		Password: "654321", Mobile: "13912340001", Status: consts.StatusEnabled,
	}
	// 编辑走 FilterAuthModel，用平台身份可编辑平台成员
	if err := service.AdminMember().Edit(platform, upd); err != nil {
		t.Fatalf("修改密码失败: %+v", err)
	}
	_, av1, _, _, _, _ := dwAccountOf(ctx, memberId)
	c.check("DW07 改密码后 auth_version 递增", av1 == av0+1, fmt.Sprintf("av=%d want=%d", av1, av0+1))

	memHash, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("password_hash").Where("id", memberId).Value()
	accHash, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().Fields("password_hash").Where("id", accId).Value()
	c.check("DW08 账号与成员密码一致", memHash.String() == accHash.String() && memHash.String() != "",
		fmt.Sprintf("mem=%s acc=%s", memHash.String(), accHash.String()))

	// ---------------- 只改资料：auth_version 不变 ----------------
	upd2 := &adminin.MemberEditInp{
		Id: memberId, Username: uname, RealName: "双写用户改名", DeptId: 100, RoleId: 2,
		Password: "", Mobile: "13912340001", Status: consts.StatusEnabled,
	}
	if err := service.AdminMember().Edit(platform, upd2); err != nil {
		t.Fatalf("改资料失败: %+v", err)
	}
	_, av2, _, _, _, _ := dwAccountOf(ctx, memberId)
	c.check("DW09 仅改资料 auth_version 不变", av2 == av1, fmt.Sprintf("av=%d want=%d", av2, av1))
	accName, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().Fields("real_name").Where("id", accId).Value()
	c.check("DW10 账号资料同步", accName.String() == "双写用户改名", accName.String())

	// ---------------- 停用成员：status 同步 + 版本递增 ----------------
	svBefore, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("session_version").Where("id", memberId).Value()
	if err := service.AdminMember().Status(platform, &adminin.MemberStatusInp{AdminMember: entity.AdminMember{Id: memberId, Status: consts.StatusDisable}}); err != nil {
		t.Fatalf("停用成员失败: %+v", err)
	}
	_, av3, _, _, st3, _ := dwAccountOf(ctx, memberId)
	c.check("DW11 停用成员账号状态同步", st3 == consts.StatusDisable, fmt.Sprintf("st=%d", st3))
	c.check("DW12 停用成员 auth_version 递增", av3 == av2+1, fmt.Sprintf("av=%d want=%d", av3, av2+1))
	svAfter, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("session_version").Where("id", memberId).Value()
	c.check("DW13 停用成员 session_version 递增", svAfter.Int64() == svBefore.Int64()+1,
		fmt.Sprintf("sv=%d want=%d", svAfter.Int64(), svBefore.Int64()+1))

	// ---------------- 个人中心 UpdatePwd：账号权威凭据必须同步 ----------------
	if updateErr := service.AdminMember().UpdatePwd(platform, &adminin.MemberUpdatePwdInp{
		Id: memberId, OldPassword: "654321", NewPassword: "qa1updatepwd",
	}); updateErr != nil {
		t.Fatalf("个人中心修改密码失败: %+v", updateErr)
	}
	memberHashAfterUpdate, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("password_hash").Where("id", memberId).Value()
	accountHashAfterUpdate, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().Fields("password_hash").Where("id", accId).Value()
	c.check("DW15 个人中心改密同步全局账号", memberHashAfterUpdate.String() == accountHashAfterUpdate.String(), "account 登录不得继续使用旧密码")
	_, av4, _, _, _, _ := dwAccountOf(ctx, memberId)
	c.check("DW16 个人中心改密递增 auth_version", av4 == av3+1, fmt.Sprintf("av=%d want=%d", av4, av3+1))

	// ---------------- 冗余列整体一致 ----------------
	drift, _ := g.DB().Model("hg_admin_account a").Ctx(ctx).Unscoped().
		LeftJoin("hg_admin_member m", "m.id=a.id").
		Where("a.username like ?", dwPrefix+"%").
		Where("a.real_name <> m.real_name OR a.status <> m.status OR a.password_hash <> m.password_hash").
		Count()
	c.check("DW14 账号与成员冗余列无漂移", drift == 0, fmt.Sprintf("drift=%d", drift))

	// 平台普通管理员不是超管，不能借平台身份执行超管级编排。
	ordinary := tcMustBind(t, "test(3)", 3)
	_, openErr := service.SysTenant().Open(ordinary, &sysin.TenantOpenInp{
		Name: "DW 禁止开通", Code: dwPrefix + "forbidden",
		Username: dwPrefix + "forbidden", Password: "Test@123456",
	})
	c.check("DW17 普通平台管理员不得开通租户", openErr != nil, fmt.Sprint(openErr))
	forbiddenCount, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Where("code", dwPrefix+"forbidden").Count()
	c.check("DW18 普通平台管理员开通未产生租户", forbiddenCount == 0, fmt.Sprintf("count=%d", forbiddenCount))

	t.Logf("账号双写：PASS=%d FAIL=%d", c.pass, c.fail)
	_ = gtime.Now()
}
