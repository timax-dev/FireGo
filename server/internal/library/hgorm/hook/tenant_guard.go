// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"database/sql"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
)

// TenantTableGuard 共享表白名单守卫（P0-02）。
//
// 规则：非平台身份发起、且目标表不含 tenant_id 时，只允许访问显式登记在册的共享表；
// 未登记表达一律 fail-closed 并告警。这样新增业务表若漏加 tenant_id，
// 不会静默变成跨租户可读（旧行为为「无 tenant_id 即自动共享」）。
//
// 说明：
//   - 平台 identity 不受此守卫约束（平台级运维工具会访问基础设施表）；
//   - 无身份系统调用由 SystemScope 控制，且 meta 表本无租户维度，此处放行；
//   - 元数据不可用时交由 FilterTenant 的 fail-closed 处理，此处不重复阻断，
//     以免把「表不存在」误报为「白名单缺失」。
//
// TenantHooks 是唯一允许挂载到 handler.Model 的组合钩子（P0-06）。
var TenantTableGuard = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, in.Sql); err != nil {
			return nil, err
		}
		return in.Next(ctx)
	},
	Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, ""); err != nil {
			return nil, err
		}
		return in.Next(ctx)
	},
	Update: func(ctx context.Context, in *gdb.HookUpdateInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, ""); err != nil {
			return nil, err
		}
		return in.Next(ctx)
	},
	Delete: func(ctx context.Context, in *gdb.HookDeleteInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, in.Condition); err != nil {
			return nil, err
		}
		return in.Next(ctx)
	},
}

// TenantHooks 统一租户钩子组合器（P0-06）。
//
// 这是允许挂载到 handler.Model 的唯一租户钩子；业务方禁止在返回值上
// 再追加 .Hook(...)，因为 gf 的 Hook 是覆盖语义，会静默顶掉守卫。
//
// 组合方式是「顺序调用」而非多次 .Hook：每个被调用钩子都在末尾执行
// in.Next(ctx) 继续底层操作，故顺序串联等价于叠加，且不重复执行。
var TenantHooks = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, in.Sql); err != nil {
			return nil, err
		}
		return AuditTenantSelect.Select(ctx, in)
	},
	Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, ""); err != nil {
			return nil, err
		}
		// 账号归属表分流（P8）：由账号填充接管 account_id，不走租户归属逻辑
		// （账号表无 tenant_id，SaveTenant 会因缺少租户ID拒绝写入）。
		if isAccountOwnedModel(in.Model, in.Table) {
			return insertWithAccountOwnership(ctx, in)
		}
		return SaveTenant.Insert(ctx, in)
	},
	Update: func(ctx context.Context, in *gdb.HookUpdateInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, ""); err != nil {
			return nil, err
		}
		if isAccountOwnedModel(in.Model, in.Table) {
			return updateWithAccountOwnership(ctx, in)
		}
		return SaveTenant.Update(ctx, in)
	},
	Delete: func(ctx context.Context, in *gdb.HookDeleteInput) (result sql.Result, err error) {
		if err = assertSharedTableAllowed(ctx, in.Model, in.Table, in.Condition); err != nil {
			return nil, err
		}
		return in.Next(ctx)
	},
}

// assertSharedTableAllowed 校验非平台身份对「无 tenant_id 表」的访问是否在白名单内。
func assertSharedTableAllowed(ctx context.Context, model *gdb.Model, table, sqlStr string) error {
	identity := contexts.GetUser(ctx)
	if identity == nil {
		// 无身份系统调用：由 SystemScope 控制
		return nil
	}
	if contexts.IsCompanyDept(ctx) {
		// 平台身份：维护基础设施与平台主数据的合法主体
		return nil
	}
	if !hgorm.GetTenantConfig(ctx).Enable {
		return nil
	}

	fields, err := hgorm.TableFieldsSafe(model)
	if err != nil {
		// 表元数据不可用：FilterTenant 已 fail-closed
		return nil
	}
	if gstr.InArray(fields, consts.TenantId) {
		// 含租户归属列的业务表由 FilterTenant 负责隔离
		return nil
	}

	// 账号归属表（P8）：含 account_id 且已登记，由 FilterAccount 按账号隔离。
	// 不放进共享表白名单——共享表是「放行全量」，账号表仍需行级过滤。
	if gstr.InArray(fields, consts.AccountId) && hgorm.IsAccountOwnedTable(table) {
		return nil
	}

	if hgorm.IsSharedTable(table) {
		return nil
	}

	hgorm.AuditUnregisteredTable(ctx, table, sqlStr)
	return gerror.Newf("多租户隔离：表[%v]未登记为共享表且缺少 tenant_id，已拒绝跨租户访问", table)
}
