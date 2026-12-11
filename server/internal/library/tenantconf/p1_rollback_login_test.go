// P1 回滚登录演练测试（P1-06 验收，对应 Gate 1「P1 回滚登录」）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestP1RollbackLogin -v
//
// 目标：证明完成 P1 结构（账号表 + 双写）后，authMembership.model=member 时旧 member
// 登录凭据链仍可用，即 P1 可安全回滚。
//
// 说明：完整 AccountLogin 依赖进程级缓存（登录失败计数）与 HTTP 请求上下文，
// 单测环境不初始化这些设施。故此处按等价路径校验：
//   1) member 模型与回滚守卫放行；
//   2) 旧登录定位：按 username 查成员（含 deleted_at 过滤）成功；
//   3) 旧登录校验：salt+md5 口令校验通过（与 simple.CheckPassword 同口径）；
//   4) 登录后 BindUserContext 解析到正确租户；
//   5) 账号表与成员一致（P1 结构就位）。
// 顶部 HTTP 冒烟（真实 AccountLogin）由 P7 smoke 与运维演练覆盖。

package tenantconf_test

import (
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/authmode"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
)

func TestP1RollbackLogin(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过 P1 回滚登录演练")
	}

	c := &tcChecker{t: t}

	// 1) 当前模型为受支持模型；P3 邀请表存在时 member 回滚被拒（不可逆边界）
	c.check("RB02 当前模型为受支持的模型",
		authmode.Model(ctx) == authmode.ModelMember || authmode.Model(ctx) == authmode.ModelAccount, authmode.Model(ctx))
	hasInvite, _ := authmode.HasInvitationTable(ctx)
	if hasInvite {
		c.check("RB01 P3 后 member 回滚被拒（不可逆）", authmode.AssertCanUseMode(ctx, authmode.ModelMember) != nil, "invite table exists")
	} else {
		c.check("RB01 回滚守卫放行 member（P1/P2 可回滚）", authmode.AssertCanUseMode(ctx, authmode.ModelMember) == nil, "")
	}

	// 2) 旧登录定位：按 username 查成员（种子 ameng，默认口令 admin@123）
	var mb *entity.AdminMember
	if err := g.DB().Model("hg_admin_member").Ctx(ctx).Where("username", "ameng").Scan(&mb); err != nil || mb == nil {
		t.Fatalf("旧登录定位成员失败: %+v", err)
	}
	c.check("RB03 旧登录按用户名定位成员成功", mb.Id == 8, fmt.Sprintf("id=%d", mb.Id))

	// 3) 旧登录口令校验：compare md5(password+salt)，与 simple.CheckPassword 同口径
	expect := gmd5.MustEncryptString("admin@123" + mb.Salt)
	c.check("RB04 旧登录口令(salt+md5)校验通过", expect == mb.PasswordHash,
		fmt.Sprintf("hash-ok=%v", expect == mb.PasswordHash))
	c.check("RB05 错误口令被拒", gmd5.MustEncryptString("wrong"+mb.Salt) != mb.PasswordHash, "")

	// 4) 登录后身份解析到租户A
	loginCtx := tcCtx()
	if e := service.AdminSite().BindUserContext(loginCtx, &model.Identity{Id: mb.Id, App: consts.AppAdmin, LoginAt: gtime.Now()}); e != nil {
		t.Fatalf("绑定登录身份失败: %+v", e)
	}
	c.check("RB06 登录后解析到租户A", tcTenantOf(loginCtx) == tcTenantA,
		fmt.Sprintf("tenant=%d want=%d", tcTenantOf(loginCtx), tcTenantA))

	// 5) 账号表结构就位且与成员一致
	accId, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("account_id").Where("id", mb.Id).Value()
	c.check("RB07 成员已关联账号（P1 结构就位）", accId.Int64() > 0, fmt.Sprintf("account_id=%d", accId.Int64()))

	t.Logf("P1 回滚登录：PASS=%d FAIL=%d", c.pass, c.fail)
}
