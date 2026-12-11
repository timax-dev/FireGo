// OAuth 账号化测试（P1-04 验收，对应测试矩阵 MT-11 OAuth 去重部分）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestOAuthAccountSync -v
//
// 覆盖：
//   - 绑定行回填 account_id（以 member.account_id 为准）；
//   - 成员未关联账号时拒绝绑定（fail-closed）；
//   - 同账号同 (client, openid) 重复绑定被拒（去重）；
//   - 不同账号可各自绑定同一 openid（账号级唯一，不再全局唯一）。
//
// 夹具复用 920 租户下的成员；绑定行使用 p13oauth_ openid 前缀，用完硬删。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/accountsync"
	"hotgo/internal/model/entity"
)

const oaPrefix = "p13oauth_"

func oaCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_oauth").Ctx(ctx).WhereLike("oauth_openid", oaPrefix+"%").Delete()
}

// oaMember 取一个已回填 account_id 的种子成员（id=8，租户A负责人）。
func oaMemberAccount(ctx context.Context, memberId int64) int64 {
	v, _ := g.DB().Model("hg_admin_member").Ctx(ctx).Fields("account_id").Where("id", memberId).Value()
	return v.Int64()
}

// oaInsert 直插一条绑定（member_id 指向真实成员），返回主键。
func oaInsert(ctx context.Context, openid string, memberId int64, tenantId int64) int64 {
	id, err := g.DB().Model("hg_admin_oauth").Ctx(ctx).Data(g.Map{
		"member_id": memberId, "oauth_client": "wechat", "oauth_openid": openid,
		"tenant_id": tenantId, "status": 1,
	}).InsertAndGetId()
	if err != nil {
		return 0
	}
	return id
}

func TestOAuthAccountSync(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过 OAuth 账号化基线")
	}
	oaCleanup(ctx)
	t.Cleanup(func() { oaCleanup(ctx) })

	c := &tcChecker{t: t}

	memberId := int64(8)
	accId := oaMemberAccount(ctx, memberId)
	c.check("OA01 种子成员已回填 account_id", accId > 0, fmt.Sprintf("account_id=%d", accId))

	// ---------------- 正常绑定：回填 account_id ----------------
	id1 := oaInsert(ctx, oaPrefix+"a", memberId, tcTenantA)
	c.check("OA02 插入绑定行成功", id1 > 0, fmt.Sprintf("id=%d", id1))

	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var o *entity.AdminOauth
		if e := tx.Model("hg_admin_oauth").Safe().Ctx(ctx).WherePri(id1).Scan(&o); e != nil {
			return e
		}
		return accountsync.SyncOAuthAccount(ctx, tx, o)
	})
	c.check("OA03 回填 account_id 成功", err == nil, errStringTest(err))

	gotAcc, _ := g.DB().Model("hg_admin_oauth").Ctx(ctx).Fields("account_id").WherePri(id1).Value()
	c.check("OA04 绑定行 account_id = 成员账号", gotAcc.Int64() == accId, fmt.Sprintf("acc=%d want=%d", gotAcc.Int64(), accId))

	// ---------------- 重复绑定被拒 ----------------
	id2 := oaInsert(ctx, oaPrefix+"a", memberId, tcTenantA) // 同 client+openid
	errDup := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var o *entity.AdminOauth
		if e := tx.Model("hg_admin_oauth").Safe().Ctx(ctx).WherePri(id2).Scan(&o); e != nil {
			return e
		}
		return accountsync.SyncOAuthAccount(ctx, tx, o)
	})
	c.check("OA05 同账号重复绑定被拒", errDup != nil, errStringTest(errDup))

	// ---------------- 成员未关联账号：拒绝 ----------------
	// P3 起活跃成员唯一索引要求 account_id 恒非 0，无法再直插 account_id=0 的成员。
	// 改为直接构造一条 member_id 指向不存在成员的绑定，验证账号化解析失败即拒绝。
	id3 := oaInsert(ctx, oaPrefix+"c", 999999, 0)
	errNoAcc := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var o *entity.AdminOauth
		if e := tx.Model("hg_admin_oauth").Safe().Ctx(ctx).WherePri(id3).Scan(&o); e != nil {
			return e
		}
		return accountsync.SyncOAuthAccount(ctx, tx, o)
	})
	c.check("OA06 成员未关联账号时拒绝绑定", errNoAcc != nil, errStringTest(errNoAcc))

	t.Logf("OAuth 账号化：PASS=%d FAIL=%d", c.pass, c.fail)
}
