// 用户名/手机号全局唯一测试（G-05 验收，决策 D1，对应 DoD-3「并发重名被数据库拒绝」）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestMemberUnique -v
//
// 登录按 username/mobile 跨租户解析，租户内唯一会造成登录歧义，故收口为全局唯一。
// 本测试证明：DB 全局唯一索引拒绝跨租户重名、空手机号可共存、并发重名仅一个成功、
// 服务层预检与 DB 同口径全局。夹具 p5uniq_ 用完即删。

package tenantconf_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

const p5User = "p5uniq_u1"

func p5Cleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", "p5uniq_%").Delete()
}

// p5Insert 直插一条成员（仅提供必填列 salt/pid），返回是否成功。
func p5Insert(ctx context.Context, username, mobile string, tenantId int64) error {
	_, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"username":  username,
		"mobile":    mobile,
		"salt":      "p5salt",
		"pid":       0,
		"tenant_id": tenantId,
		"dept_id":   100,
		"role_id":   200,
		"status":    1,
	}).Insert()
	return err
}

func TestMemberUnique(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过唯一性基线")
	}
	// 清理上次运行残留（账号级）
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", p5User+"%").Delete()
	t.Cleanup(func() { p5Cleanup(context.Background()) })

	c := &tcChecker{t: t}

	// ---------------- P3：账号为唯一权威，成员表不再全局唯一 ----------------
	idxCount := func(name string) int {
		v, _ := g.DB().GetValue(ctx,
			"SELECT count(*) FROM pg_indexes WHERE tablename='hg_admin_member' AND indexname='"+name+"'")
		return v.Int()
	}
	c.check("U01 成员级用户名唯一索引已移除(P3)", idxCount("uk_admin_member_username") == 0, "")
	c.check("U02 成员级手机号唯一索引已移除(P3)", idxCount("uk_admin_member_mobile") == 0, "")
	c.check("U03 账号级用户名唯一索引存在", pidIndexCount(ctx, "uk_admin_account_username") == 1, "")
	c.check("U03b 账号级手机号唯一索引存在", pidIndexCount(ctx, "uk_admin_account_mobile") == 1, "")

	// ---------------- 账号级唯一：跨账号重名被 DB 拒绝 ----------------
	// 建两个账号，第二个用相同 username 应被拒
	// 使用显式高位 id，避免与其它用例显式 id 账号或序列冲突
	nextId := int64(900100)
	insertAcc := func(username, mobile string) error {
		nextId++
		_, err := g.DB().Model("hg_admin_account").Ctx(ctx).Data(g.Map{
			"id": nextId, "username": username, "mobile": mobile, "salt": "s", "password_hash": "h", "status": 1,
		}).Insert()
		return err
	}
	if err := insertAcc(p5User, "13900000001"); err != nil {
		t.Fatalf("账号夹具插入失败: %+v", err)
	}
	errDupUser := insertAcc(p5User, "13900000002")
	c.check("U04 账号级跨账号重名用户名被DB拒绝", errDupUser != nil, fmt.Sprintf("err=%v", errDupUser))
	errDupMobile := insertAcc(p5User+"_x", "13900000001")
	c.check("U05 账号级重复手机号被DB拒绝", errDupMobile != nil, fmt.Sprintf("err=%v", errDupMobile))

	// 空手机号可共存（部分唯一只对非空生效）
	if err := insertAcc(p5User+"_e1", ""); err != nil {
		t.Fatalf("空手机号账号插入失败: %+v", err)
	}
	errEmpty2 := insertAcc(p5User+"_e2", "")
	c.check("U06 多个空手机号账号可共存", errEmpty2 == nil, fmt.Sprintf("e2=%v", errEmpty2))

	// ---------------- 并发重名：仅一个成功（账号级） ----------------
	cleanupAcc := func() {
		_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", p5User+"%").Delete()
	}
	cleanupAcc()
	const workers = 8
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if err := insertAcc(p5User, fmt.Sprintf("1390000%04d", n)); err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	c.check("U07 并发8路重名仅1个成功（账号级）", success == 1, fmt.Sprintf("success=%d", success))
	accCnt, _ := g.DB().Model("hg_admin_account").Ctx(ctx).Where("username", p5User).Count()
	c.check("U08 并发后账号仅存1条", accCnt == 1, fmt.Sprintf("n=%d", accCnt))

	// ---------------- 服务层预检口径：账号级唯一 ----------------
	tenant := tcMustBind(t, "ameng(8)", tcTenantA)
	errCross := service.AdminMember().VerifyUnique(tenant, &adminin.VerifyUniqueInp{
		Where: g.Map{"username": "admin"},
	})
	c.check("U09 已存在账号用户名预检被拒（账号级唯一）", errCross != nil, fmt.Sprintf("err=%v", errCross))

	errOk := service.AdminMember().VerifyUnique(tenant, &adminin.VerifyUniqueInp{
		Where: g.Map{"username": p5User + "_nonexist"},
	})
	c.check("U10 全新用户名预检通过", errOk == nil, fmt.Sprintf("err=%v", errOk))

	cleanupAcc()
	if c.fail > 0 {
		t.Errorf("唯一性断言失败 %d 项（通过 %d 项）", c.fail, c.pass)
	}
}

// pidIndexCount 统计指定表上的索引数（账号表唯一索引存在性）。
func pidIndexCount(ctx context.Context, name string) int {
	v, _ := g.DB().GetValue(ctx,
		"SELECT count(*) FROM pg_indexes WHERE indexname='"+name+"'")
	return v.Int()
}
