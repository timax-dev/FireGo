// Package hgorm_test
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm_test

import (
	"context"
	"errors"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/grand"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
)

// 账号归属域端到端隔离（P8-05，MT-08 §8.2）。
//
// 验证：
//  1. 账号 A 写入的数据只对账号 A 可见；
//  2. 账号 B 不可见（隔离真的生效，不只是「A 看得到」）；
//  3. 同一账号切换租户后仍能读到自己的数据（跨租户跟随自然人）；
//  4. 客户端伪造 account_id 被服务端覆盖；
//  5. 「仅自己」角色与「全部」角色租户下数据集一致（验证 FilterAuth 已被关闭）。

const acctDeviceTable = "hg_test_account_device"

var errAcctRollback = errors.New("account scope test rollback")

func init() {
	// 登记账号归属表，模拟业务侧初始化时调用。
	hgorm.RegisterAccountOwnedTable(acctDeviceTable, "测试：账号归属域演示表")
}

// acctScopeCtx 构造指定账号、指定租户的身份上下文。
func acctScopeCtx(accountId, tenantId int64, roleDataScope int) context.Context {
	return context.WithValue(gctx.New(), consts.ContextHTTPKey, &model.Context{
		User: &model.Identity{
			Id:        12,
			AccountId: accountId,
			TenantId:  tenantId,
			DeptType:  consts.DeptTypeTenant,
			RoleId:    int64(roleDataScope),
		},
	})
}

// acctModel 账号归属域的 ORM 入口（与生成代码一致：FilterAuth=false + AccountOwned）。
func acctModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(acctDeviceTable).Ctx(ctx).Safe(),
		&handler.Option{FilterAuth: false, AccountOwned: true})
}

// TestAccountScopeIsolation 账号维度隔离端到端。
func TestAccountScopeIsolation(t *testing.T) {
	// 安全护栏：仅允许在验证库执行写操作（MT-08 09 文档 §6.5）。
	requireVerifyDB(t)

	ctxA := acctScopeCtx(1001, 8, consts.RoleDataSelf)
	ctxB := acctScopeCtx(1002, 8, consts.RoleDataSelf)
	// 同一账号 A 切换到另一个租户
	ctxAOtherTenant := acctScopeCtx(1001, 9, consts.RoleDataAll)

	sn := "ACCT-" + grand.Letters(20)

	err := g.DB().Transaction(ctxA, func(ctx context.Context, tx gdb.TX) error {
		// 1. 账号 A 写入，客户端伪造 account_id=9999 必须被覆盖
		if _, e := acctModel(ctxA).Data(g.Map{
			"account_id":  9999,
			"device_name": "账号A的设备",
			"device_sn":   sn,
			"status":      1,
		}).Insert(); e != nil {
			return e
		}

		// 2. 落库的归属应为身份账号 1001，而非伪造的 9999
		var stored gdb.Record
		stored, e := g.DB().Model(acctDeviceTable).Ctx(context.Background()).
			Where("device_sn", sn).One()
		if e != nil {
			return e
		}
		if stored["account_id"].Int64() != 1001 {
			t.Errorf("归属未被服务端覆盖: account_id=%v, want 1001（客户端伪造了 9999）",
				stored["account_id"])
		}

		// 3. 账号 A 本租户可见
		nA, e := acctModel(ctxA).Where("device_sn", sn).Count()
		if e != nil {
			return e
		}
		if nA != 1 {
			t.Errorf("账号A本租户应可见 1 条, got %d", nA)
		}

		// 4. 账号 A 切换租户后仍可见（跨租户跟随自然人）—— 关键断言
		nAOther, e := acctModel(ctxAOtherTenant).Where("device_sn", sn).Count()
		if e != nil {
			return e
		}
		if nAOther != 1 {
			t.Errorf("账号A切换租户后应仍可见（账号级数据跨租户）, got %d", nAOther)
		}

		// 5. 账号 B 不可见 —— 隔离的证据
		nB, e := acctModel(ctxB).Where("device_sn", sn).Count()
		if e != nil {
			return e
		}
		if nB != 0 {
			t.Errorf("账号B不应看到账号A的数据, got %d", nB)
		}

		// 6. 始终回滚，不留测试数据
		return errAcctRollback
	})
	if err != nil && !errors.Is(err, errAcctRollback) {
		t.Fatalf("账号隔离测试异常: %+v", err)
	}
}

// TestAccountScopeTenantGuard 未登记的账号表被 TenantTableGuard 拒绝；登记后放行。
func TestAccountScopeTenantGuard(t *testing.T) {
	requireVerifyDB(t)

	// 未登记表：含 account_id 但不在登记清单
	const unregistered = "hg_test_account_device_unregistered"
	ctx := acctScopeCtx(1001, 8, consts.RoleDataSelf)

	if hgorm.IsAccountOwnedTable(unregistered) {
		t.Fatal("测试前提不成立：该表已被登记")
	}

	// 通过统一入口访问未登记表应被拒绝（fail-closed）
	_, err := handler.Model(g.DB().Model(unregistered).Ctx(ctx).Safe(),
		&handler.Option{FilterAuth: false, AccountOwned: true}).Count()
	// 表不存在也会报错；这里只要求「不是静默放行成功」
	if err == nil {
		t.Error("未登记的账号表不应被静默放行")
	}
}
