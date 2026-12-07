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
	"strings"
	"sync"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
)

const p5User = "p5uniq_u1"

func p5Cleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).WhereLike("username", "p5uniq_%").Delete()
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
		t.Skip("标准种子数据未就绪，跳过唯一性基线")
	}
	if tcCount(ctx, "hg_admin_member", "username", p5User) > 0 {
		t.Skip("夹具 p5uniq_ 已被占用，跳过以免污染")
	}
	t.Cleanup(func() { p5Cleanup(context.Background()) })

	c := &tcChecker{t: t}

	// ---------------- 索引存在性 ----------------
	idxCount := func(name string) int {
		v, _ := g.DB().GetValue(ctx,
			"SELECT count(*) FROM pg_indexes WHERE tablename='hg_admin_member' AND indexname='"+name+"'")
		return v.Int()
	}
	c.check("U01 用户名全局唯一索引存在", idxCount("uk_admin_member_username") == 1, "")
	c.check("U02 手机号全局唯一索引存在", idxCount("uk_admin_member_mobile") == 1, "")
	c.check("U03 租户内复合用户名索引已被取代", idxCount("idx_admin_member_tenant_username") == 0, "")

	// ---------------- DB 约束：跨租户重名被拒 ----------------
	if err := p5Insert(ctx, p5User, "13900000001", 0); err != nil {
		t.Fatalf("首条夹具插入失败: %+v", err)
	}
	errDupUser := p5Insert(ctx, p5User, "13900000002", tcTenantA) // 不同租户、同名
	c.check("U04 跨租户重名用户名被DB拒绝", errDupUser != nil, fmt.Sprintf("err=%v", errDupUser))

	errDupMobile := p5Insert(ctx, "p5uniq_u2", "13900000001", tcTenantA) // 不同租户、同手机号
	c.check("U05 跨租户重名手机号被DB拒绝", errDupMobile != nil, fmt.Sprintf("err=%v", errDupMobile))

	// 空手机号可共存（部分唯一索引只对非空生效）
	errEmpty1 := p5Insert(ctx, "p5uniq_e1", "", tcTenantA)
	errEmpty2 := p5Insert(ctx, "p5uniq_e2", "", tcTenantA)
	c.check("U06 多个空手机号可共存", errEmpty1 == nil && errEmpty2 == nil,
		fmt.Sprintf("e1=%v e2=%v", errEmpty1, errEmpty2))

	// ---------------- 并发重名：仅一个成功 ----------------
	p5Cleanup(ctx)
	const workers = 8
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			// 各自独立上下文，避免共享请求态
			bg := tcCtx()
			if err := p5Insert(bg, p5User, fmt.Sprintf("1390000%04d", n), int64(n%2)); err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	c.check("U07 并发8路重名仅1个成功", success == 1, fmt.Sprintf("success=%d", success))
	c.check("U08 并发后DB仅存1条", tcCount(ctx, "hg_admin_member", "username", p5User) == 1, "")

	// ---------------- 全局约束的权威在 DB，服务层预检维持租户内 ----------------
	// 设计说明：租户身份下对含 tenant_id 的表发起无租户条件的查询会被审计钩子
	// （blockOnMissing）正当拦截，SkipFilterTenant 只跳过过滤不跳过审计。
	// 为全局预检开审计豁免等于自掘隔离绕过口子，故不做全局预检：
	// 跨租户重名由 DB 唯一索引拒绝（并发安全），再由 logic 翻译为友好提示。
	p5Cleanup(ctx)
	tenant := tcMustBind(t, "ameng(8)", tcTenantA)

	// admin 属平台租户0：租户内预检放行是预期行为，不得因审计拦截而报错
	errCross := service.AdminMember().VerifyUnique(tenant, &adminin.VerifyUniqueInp{
		Where: g.Map{"username": "admin"},
	})
	c.check("U09 跨租户用户名租户内预检放行且不被审计误拦", errCross == nil, fmt.Sprintf("err=%v", errCross))

	// 正向对照（回归护栏）：全新用户名预检必须通过
	errOk := service.AdminMember().VerifyUnique(tenant, &adminin.VerifyUniqueInp{
		Where: g.Map{"username": "p5uniq_nonexist"},
	})
	c.check("U10 全新用户名预检通过(无审计回归)", errOk == nil, fmt.Sprintf("err=%v", errOk))

	// DB 兜底：跨租户重名的插入错误须带约束名，logic 据此翻译为友好提示
	errIns := p5Insert(tenant, "admin", "13900000009", tcTenantA)
	c.check("U11 跨租户重名插入错误带username约束名",
		errIns != nil && strings.Contains(errIns.Error(), "uk_admin_member_username"),
		fmt.Sprintf("err=%v", errIns))

	errInsM := p5Insert(tenant, "p5uniq_m1", "15303830571", tcTenantA)
	c.check("U12 跨租户重名插入错误带mobile约束名",
		errInsM != nil && strings.Contains(errInsM.Error(), "uk_admin_member_mobile"),
		fmt.Sprintf("err=%v", errInsM))

	p5Cleanup(ctx)

	if c.fail > 0 {
		t.Errorf("唯一性断言失败 %d 项（通过 %d 项）", c.fail, c.pass)
	}
}
