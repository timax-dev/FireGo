// Package handler
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package handler

import (
	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

// FilterAccount 按全局账号维度隔离数据（P8，MT-08 §5 R2）。
//
// 与 FilterTenant 的关系：
//   - FilterTenant 以 tenant_id 为边界，随成员关系（租户）切换；
//   - FilterAccount 以 account_id 为边界，跨租户跟随自然人，**不随租户切换变化**。
//
// 二者语义不同，必须按表归属域择一，不能同时生效（同时生效会互相叠加，
// 导致账号级数据被租户边界裁剪）。
//
// 实现为 ModelHandler 而非 Hook：gf 的 Model.Hook 是覆盖语义（gdb_model_hook.go:301），
// 而 Model.Handler 是累积语义（gdb_model.go:406），因此本函数可与其它 handler 共存，
// 不会顶掉 FilterAuth/FilterTenant 等既有处理器。
//
// 规则：
//   - 回滚开关 multiTenant.enable 关闭：不做行级过滤；
//   - 有身份：按 identity.AccountId 过滤，缺失即 fail-closed（拒绝）；
//   - 无身份系统调用：按 SystemScope 收敛，未声明作用域 fail-closed；
//   - 表不含 account_id：不属于账号维度，不做过滤（由调用方保证归属域正确）。
func FilterAccount(m *gdb.Model) *gdb.Model {
	var ctx = m.GetCtx()

	if !hgorm.GetTenantConfig(ctx).Enable {
		return m
	}

	fields, err := hgorm.TableFieldsSafe(m)
	if err != nil {
		// 元数据不可用：无法判定是否账号表，fail-closed
		g.Log().Errorf(ctx, "FilterAccount 获取表字段元数据失败，已拒绝本次查询: %+v", err)
		return m.Where("1=0")
	}
	if !gstr.InArray(fields, consts.AccountId) {
		// 非账号维度表，不介入
		return m
	}

	identity := contexts.GetUser(ctx)
	if identity == nil {
		// 无身份系统调用：要求显式 SystemScope
		return filterAccountBySystemScope(m)
	}

	accountId := identity.AccountId
	if accountId <= 0 {
		// 有身份但缺少账号ID：不允许退化为「看全部」
		g.Log().Errorf(ctx, "FilterAccount 已登录身份缺少账号ID，已拒绝本次查询: memberId=%v", identity.Id)
		return m.Where("1=0")
	}
	return m.Where(consts.AccountId, accountId)
}

// filterAccountBySystemScope 处理无身份上下文的账号维度查询。
//
// 与 FilterTenant 的系统作用域口径一致：未声明作用域即 fail-closed，
// 唯一例外是 ScopeModeAccount（显式账号维度批处理）。
func filterAccountBySystemScope(m *gdb.Model) *gdb.Model {
	var ctx = m.GetCtx()
	scope := contexts.GetSystemScope(ctx)
	if scope == nil {
		g.Log().Warningf(ctx, "FilterAccount 无身份上下文缺少 SystemScope，已拒绝本次查询")
		return m.Where("1=0")
	}
	switch scope.Mode {
	case contexts.ScopeModeAccount:
		if scope.AccountId <= 0 {
			return m.Where("1=0")
		}
		return m.Where(consts.AccountId, scope.AccountId)
	case contexts.ScopeModeAll:
		contexts.AuditAllScope(ctx, scope, "select")
		return m
	default:
		// platform/tenant/specified 与账号维度无关，保守拒绝
		g.Log().Warningf(ctx, "FilterAccount 系统作用域与账号维度不匹配，已拒绝本次查询: mode=%v", scope.Mode)
		return m.Where("1=0")
	}
}

// AccountModel 账号归属域的 ORM 入口（供生成代码与业务复用）。
//
// 固定以 FilterAuth=false 挂载：账号级数据跨租户，若按当前成员关系的角色
// DataScope 过滤，同一账号在不同租户会看到不同数据集（MT-08 §5.1）。
// 隔离仅由 FilterAccount 负责。
func AccountModel(m *gdb.Model) *gdb.Model {
	return Model(m, &Option{FilterAuth: false, AccountOwned: true})
}
