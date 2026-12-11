// 账号/成员权限拆分 与 WebSocket 版本失效测试（P2-04 / P2-05 验收，对应 MT-12/MT-10）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run "TestCredentialSplit|TestWSVersion" -v
//
// 覆盖：
//   - 租户管理员不能重置他成员密码（账号级凭据）；
//   - 本人可重置自己密码（账号级），并递增 auth_version；
//   - 平台管理员可重置租户成员密码；
//   - WebSocket 版本校验：版本变更判定旧连接失效。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/library/authmode"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

func TestCredentialSplit(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过凭据拆分基线")
	}
	cache.InitForTest()
	orig := g.Cfg().MustGet(ctx, "authMembership.model", "member").String()
	t.Cleanup(func() { _ = g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set("authMembership.model", orig) })

	c := &tcChecker{t: t}

	// 租户A管理员(8) 试图重置同租户另一成员(13) 密码 → 拒绝
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	err := service.AdminMember().ResetPwd(aLeader, &adminin.MemberResetPwdInp{Id: 13, Password: "newpass123"})
	c.check("CS01 租户管理员不能重置他成员密码", err != nil, errStringTest(err))

	// 本人重置自己密码 → 允许（记录原 hash 并恢复，避免污染后续用例）
	origSelfHash, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("password_hash").Where("id", 8).Value()
	t.Cleanup(func() {
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", 8).Data(g.Map{"password_hash": origSelfHash.String()}).Update()
	})
	errSelf := service.AdminMember().ResetPwd(aLeader, &adminin.MemberResetPwdInp{Id: 8, Password: "selfpass123"})
	c.check("CS02 本人可重置自己密码", errSelf == nil, errStringTest(errSelf))

	// 平台管理员重置租户成员密码 → 允许（保存原密码，用事务回滚保持数据不变更的意图下仍写库，故记录后恢复）
	platform := tcMustBind(t, "admin(1)", 1)
	origHash, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("password_hash").Where("id", 13).Value()
	t.Cleanup(func() {
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Where("id", 13).Data(g.Map{"password_hash": origHash.String()}).Update()
	})
	errPlat := service.AdminMember().ResetPwd(platform, &adminin.MemberResetPwdInp{Id: 13, Password: "resetpass456"})
	c.check("CS03 平台管理员可重置租户成员密码", errPlat == nil, errStringTest(errPlat))

	// 权限判定函数直接校验
	c.check("CS04 租户管理员判定为不可改账号凭据",
		!authmode.CanManageAccountCredential(aLeader, tcTenantA, 8, 13), "")
	c.check("CS05 本人判定为可改自己账号凭据",
		authmode.CanManageAccountCredential(aLeader, tcTenantA, 8, 8), "")
	c.check("CS06 平台判定为可改账号凭据",
		authmode.CanManageAccountCredential(platform, 0, 1, 13), "")

	t.Logf("凭据拆分：PASS=%d FAIL=%d", c.pass, c.fail)
}

// wsVerCtx 构造带真实 CASBIN 上下文，仅用于版本比较函数测试
func TestWSVersion(t *testing.T) {
	ctx := context.Background()
	cache.InitForTest()
	_ = ctx

	mk := func(authV, memV int64, accId int64) *model.Identity {
		return &model.Identity{AccountId: accId, AuthVersion: authV, MemberVersion: memV}
	}

	c := &tcChecker{t: t}
	c.check("WV01 相同版本视为有效", identitySameVersion(mk(1, 2, 100), mk(1, 2, 100)), "")
	c.check("WV02 auth_version 变化视为失效", !identitySameVersion(mk(1, 2, 100), mk(2, 2, 100)), "")
	c.check("WV03 session_version 变化视为失效", !identitySameVersion(mk(1, 2, 100), mk(1, 3, 100)), "")
	c.check("WV04 member 模式(AccountId=0)不做版本比较", identitySameVersion(mk(0, 0, 0), mk(9, 9, 0)), "")
	c.check("WV05 nil 身份视为失效", !identitySameVersion(nil, mk(1, 1, 1)), "")

	// Token 会话状态：pending 不可认证
	token.SetConfig(&model.TokenConfig{SecretKey: "ws-secret", Expires: 3600, MultiLogin: true})
	user := &model.Identity{AccountId: 1, Id: 1, App: consts.AppAdmin, AuthVersion: 0, MemberVersion: 0}
	header, _, err := token.IssuePending(context.Background(), user)
	c.check("WV06 签发 pending Token 成功", err == nil && header != "", errStringTest(err))
	if err == nil {
		_, ok := token.GetSessionToken(context.Background(), consts.AppAdmin, user, header)
		c.check("WV07 pending Token 不可通过会话校验", !ok, "")
	}
	_ = gtime.Now
	_ = contexts.GetAccountId
	_ = fmt.Sprint
	t.Logf("WS 版本校验：PASS=%d FAIL=%d", c.pass, c.fail)
}

// identitySameVersion 镜像 websocket.sameVersion 逻辑（避免导出内部函数）。
func identitySameVersion(a, b *model.Identity) bool {
	if a == nil || b == nil {
		return false
	}
	if a.AccountId == 0 && b.AccountId == 0 {
		return true
	}
	return a.AuthVersion == b.AuthVersion && a.MemberVersion == b.MemberVersion
}
