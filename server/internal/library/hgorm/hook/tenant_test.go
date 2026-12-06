// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook_test

import (
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"

	"context"
	"errors"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/grand"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
)

// errTestRollback 测试专用哨兵错误，用于强制回滚事务，避免污染业务数据。
//
// 注意：不能依赖 SetDryRun 防止写入。gf 的 DryRun 只拦截 exec 执行路径，
// 而 PostgreSQL 的 INSERT 带 RETURNING 走 query 路径，DryRun 对其无效
// （MySQL 无 RETURNING，走 exec 路径才会被拦截）。故统一用事务回滚兜底。
var errTestRollback = errors.New("hook test rollback")

func init() {
	g.DB().SetDryRun(true)
	g.DB().SetDebug(true)
}

// TestSaveTenant_User 以用户身份增改购买订单数据，校验归属字段由上下文自动维护
func TestSaveTenant_User(t *testing.T) {
	// 设置上下文用户身份为用户
	ctx := context.WithValue(gctx.New(), consts.ContextHTTPKey, &model.Context{
		// 为了测试只设置了hook中需要用到的数据
		User: &model.Identity{
			Id:       12,
			DeptType: consts.DeptTypeUser,
			// P2 起租户ID 由 BindUserContext 从数据库解析后写入身份，
			// SaveTenant 以此为唯一权威来源，缺失即拒绝写入。
			TenantId: 8,
		},
	})

	cols := dao.AddonHgexampleTenantOrder.Columns()
	orderSn := grand.Letters(32)

	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 以用户身份插入购买订单数据，不提交任何归属字段，由 hook 自动维护
		data := g.Map{
			cols.ProductName: "无线运动耳机",
			cols.OrderSn:     orderSn,
			cols.Money:       99,
			cols.Status:      consts.PayStatusWait,
		}

		if _, err := dao.AddonHgexampleTenantOrder.Ctx(ctx).Data(data).Hook(hook.SaveTenant).OmitEmptyData().Insert(); err != nil {
			return err
		}

		var got *entity.AddonHgexampleTenantOrder
		if err := dao.AddonHgexampleTenantOrder.Ctx(ctx).Where(cols.OrderSn, orderSn).Scan(&got); err != nil {
			return err
		}
		if got == nil {
			t.Error("插入后未读取到订单数据")
			return errTestRollback
		}
		if got.TenantId != 8 || got.MerchantId != 11 || got.UserId != 12 {
			t.Errorf("归属字段自动维护错误: tenantId=%d merchantId=%d userId=%d, 期望 8/11/12",
				got.TenantId, got.MerchantId, got.UserId)
		}

		// 以用户身份修改订单数据
		update := g.Map{cols.Status: consts.PayStatusOk}
		if _, err := dao.AddonHgexampleTenantOrder.Ctx(ctx).Where(cols.OrderSn, orderSn).Data(update).Hook(hook.SaveTenant).Update(); err != nil {
			return err
		}

		// 无论断言是否通过都回滚，测试不落库
		return errTestRollback
	})

	if err != nil && !errors.Is(err, errTestRollback) {
		t.Fatalf("SaveTenant 用户身份增改失败: %+v", err)
	}
}

// TestSaveTenant_MissingTenant 非平台身份缺少租户ID 时拒绝写入
func TestSaveTenant_MissingTenant(t *testing.T) {
	ctx := context.WithValue(gctx.New(), consts.ContextHTTPKey, &model.Context{
		User: &model.Identity{
			Id:       12,
			DeptType: consts.DeptTypeUser,
			TenantId: 0, // 异常身份：未关联租户
		},
	})

	cols := dao.AddonHgexampleTenantOrder.Columns()
	var gotErr error
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, gotErr = dao.AddonHgexampleTenantOrder.Ctx(ctx).Data(g.Map{
			cols.ProductName: "缺租户拒绝写入",
			cols.OrderSn:     grand.Letters(32),
			cols.Money:       1,
			cols.Status:      consts.PayStatusWait,
		}).Hook(hook.SaveTenant).OmitEmptyData().Insert()
		// 无论是否被拒绝都回滚，避免异常情况下落库
		return errTestRollback
	})
	if err != nil && !errors.Is(err, errTestRollback) {
		t.Fatalf("事务执行异常: %+v", err)
	}
	if gotErr == nil {
		t.Fatal("缺少租户ID 时不应允许写入")
	}
}
