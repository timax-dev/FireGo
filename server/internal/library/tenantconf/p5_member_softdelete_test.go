// 成员列表 Join 账号 与 软删/恢复测试（P5-01/P5-02 验收，对应 MT-18）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestMemberAccountSoftDelete -v
//
// 覆盖：
//   - 成员列表返回账号维度字段（accountUsername/accountMobile 等）；
//   - 删除成员为软删（deleted_at 置位，行仍存在），并递增 session_version；
//   - 恢复成员清除 deleted_at，并再次递增 session_version；
//   - 删除后旧 Token（旧 session_version）认证失败。

package tenantconf_test

import (
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/gogf/gf/v2/os/gcfg"
	"hotgo/internal/consts"

	"hotgo/internal/library/cache"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

func TestMemberAccountSoftDelete(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子未就绪，跳过")
	}
	cache.InitForTest()
	orig := g.Cfg().MustGet(ctx, "authMembership.model", "account").String()
	t.Cleanup(func() { _ = g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set("authMembership.model", orig) })
	_ = g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set("authMembership.model", "account")
	service.AdminMember().LoadSuperAdmin(ctx)

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)

	// 用种子成员 13（tenantA）做软删/恢复演练；记录原状态
	memberId := int64(13)
	origSV, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("session_version").Where("id", memberId).Value()
	origDeleted, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("deleted_at").Where("id", memberId).Value()
	t.Cleanup(func() {
		_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", memberId).
			Data(g.Map{"deleted_at": origDeleted, "session_version": origSV.Int64()}).Update()
	})

	// ---------------- 成员列表 Join 账号 ----------------
	list, _, errList := service.AdminMember().List(platform, &adminin.MemberListInp{})
	c.check("MS01 成员列表查询成功", errList == nil, errStringTest(errList))
	found := false
	for _, m := range list {
		if m.Id == 8 { // ameng
			found = true
			c.check("MS02 列表行带账号用户名", m.AccountUsername == "ameng", fmt.Sprintf("accU=%s", m.AccountUsername))
			break
		}
	}
	c.check("MS03 找到种子成员行", found, "")

	// ---------------- 软删除 ----------------
	if err := service.AdminMember().Delete(platform, &adminin.MemberDeleteInp{Id: memberId}); err != nil {
		t.Fatalf("删除成员失败: %+v", err)
	}
	// 行仍存在（软删）
	rowCnt, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", memberId).Count()
	delAt, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("deleted_at").Where("id", memberId).Value()
	c.check("MS04 软删除后行仍存在", rowCnt == 1, fmt.Sprintf("cnt=%d", rowCnt))
	c.check("MS05 deleted_at 已置位", !delAt.IsNil() && !delAt.IsEmpty(), fmt.Sprintf("delAt=%v", delAt))
	svAfterDel, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("session_version").Where("id", memberId).Value()
	c.check("MS06 软删递增 session_version", svAfterDel.Int64() == origSV.Int64()+1, fmt.Sprintf("sv=%d", svAfterDel.Int64()))

	// ---------------- 恢复 ----------------
	if err := service.AdminMember().Restore(platform, &adminin.MemberRestoreInp{Id: memberId}); err != nil {
		t.Fatalf("恢复成员失败: %+v", err)
	}
	delAt2, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("deleted_at").Where("id", memberId).Value()
	svAfterRes, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("session_version").Where("id", memberId).Value()
	c.check("MS07 恢复后 deleted_at 清空", delAt2.IsNil() || delAt2.IsEmpty(), fmt.Sprintf("delAt2=%q nil=%v empty=%v", delAt2.String(), delAt2.IsNil(), delAt2.IsEmpty()))
	c.check("MS08 恢复再递增 session_version", svAfterRes.Int64() == svAfterDel.Int64()+1, fmt.Sprintf("sv=%d", svAfterRes.Int64()))

	// ---------------- 旧 Token 不复活（版本校验）----------------
	token.SetConfig(&model.TokenConfig{SecretKey: "ms-secret", Expires: 3600, MultiLogin: true})
	// 用旧 session_version + 真实账号维度绑定应失败（版本校验生效）
	accId, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Fields("account_id").Where("id", memberId).Value()
	errStale := service.AdminSite().BindUserContext(tcCtx(), &model.Identity{
		AccountId: accId.Int64(), Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now(),
		AuthVersion: 0, MemberVersion: origSV.Int64(), // 旧版本
	})
	c.check("MS09 恢复后旧版本 Token 被拒", errStale != nil, errStringTest(errStale))

	t.Logf("成员账号/软删：PASS=%d FAIL=%d", c.pass, c.fail)
}
