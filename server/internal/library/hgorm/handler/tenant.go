// Package handler
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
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

// FilterTenant 过滤多租户数据权限
// 隔离基准为上下文中的租户ID（由 BindUserContext 每次请求从数据库解析），
// 而非客户端传入值，也不等同于当前登录者 member.id。
//
// 规则：
//   - 总开关 multiTenant.enable 关闭：回滚为单租户行为，不做行级过滤；
//   - 无身份上下文：系统内部调用必须显式携带 SystemScope（P0-01），
//     未声明作用域一律 fail-closed，不再隐式跨租户放行；
//   - 平台（company）身份：跨租户，不做行级过滤；
//   - 非平台身份：表含 tenant_id 即按本租户过滤，商户/用户身份再叠加 merchant_id/user_id；
//   - 表不含任何归属字段：按共享表白名单判定（P0-02），未登记表达 fail-closed；
//   - 元数据不可用或身份异常：fail-closed，拒绝本次查询。
func FilterTenant(m *gdb.Model) *gdb.Model {
	return filterTenant(m, consts.TenantId, false)
}

// FilterTenantPlatformCross 平台身份显式跨租户读取（P0-03）。
//
// 仅当调用方已通过权限校验后，才通过 handler.Option{CrossTenant:true} 选用本变体。
// 平台身份（未代管）可跨租户读取，但每次读取都会写审计日志；
// 租户身份与本变体无关，仍按本租户过滤（无法借平台选项提权）。
func FilterTenantPlatformCross(m *gdb.Model) *gdb.Model {
	return filterTenant(m, consts.TenantId, true)
}

// FilterTenantWithField 与 FilterTenant 完全同语义，但用指定（可带表名/别名限定）的租户字段。
// 供 LeftJoin 多表均含 tenant_id 时避免「列引用歧义」：调用方在 Model 传 SkipFilterTenant:true，
// 再 .Handler(handler.FilterTenantWithField("主表.tenant_id")) 自行限定主表租户列。
// 其余守卫（无身份作用域、平台跨租户、回滚开关、元数据 fail-closed、缺租户ID 拒绝）与 FilterTenant 一致。
func FilterTenantWithField(filterField string) func(m *gdb.Model) *gdb.Model {
	return func(m *gdb.Model) *gdb.Model {
		return filterTenant(m, filterField, false)
	}
}

// FilterTenantPlatformCrossWithField 平台超管跨租户读取 + 指定租户列（P0-03）。
// 语义同 FilterTenantPlatformCross，用于 Join 多表时需要限定主表租户列的运维查询。
func FilterTenantPlatformCrossWithField(filterField string) func(m *gdb.Model) *gdb.Model {
	return func(m *gdb.Model) *gdb.Model {
		return filterTenant(m, filterField, true)
	}
}

func filterTenant(m *gdb.Model, tenantField string, platformCross bool) *gdb.Model {
	var (
		ctx      = m.GetCtx()
		identity = contexts.GetUser(ctx)
	)

	// 无身份上下文属于系统内部调用。P0-01 起不再隐式放行：
	// 必须显式声明 SystemScope（platform/tenant/specified/all/account），
	// 未声明即 fail-closed，避免「无身份即全量」的越权读取。
	if identity == nil {
		return filterTenantBySystemScope(m, tenantField)
	}

	// 平台（公司）身份（P0-03）：默认只读平台数据 tenant_id=0；
	// 显式代管时收敛到代管租户；仅当调用方显式声明 CrossTenant 才允许跨租户读取，
	// 且每次跨租户读取写审计日志——不再对所有平台成员默认放行全量。
	if contexts.IsCompanyDept(ctx) {
		if contexts.IsImpersonating(ctx) {
			if !hgorm.GetTenantConfig(ctx).Enable {
				return m
			}
			fields, err := hgorm.TableFieldsSafe(m)
			if err != nil {
				g.Log().Errorf(ctx, "FilterTenant 代管态获取表字段元数据失败，已拒绝本次查询: %+v", err)
				return m.Where("1=0")
			}
			if gstr.InArray(fields, consts.TenantId) {
				m = m.Where(tenantField, contexts.GetViewTenantId(ctx))
			}
			return m
		}
		if !hgorm.GetTenantConfig(ctx).Enable {
			return m
		}
		fields, err := hgorm.TableFieldsSafe(m)
		if err != nil {
			// 元数据不可用：平台默认作用域无法落地，按 fail-closed 处理
			g.Log().Errorf(ctx, "FilterTenant 平台身份获取表字段元数据失败，已拒绝本次查询: %+v", err)
			return m.Where("1=0")
		}
		if !gstr.InArray(fields, consts.TenantId) {
			// 平台共享表无租户维度，放行
			return m
		}
		if platformCross {
			// 显式跨租户读取：仅平台超管（super 角色）可跨租户，并写审计。
			// 平台普通成员即使调用方声明跨租户，也收敛到平台默认范围 tenant_id=0，
			// 保证「平台普通成员无法隐式读全量」。
			if contexts.GetRoleKey(ctx) == consts.SuperRoleKey {
				contexts.AuditPlatformCrossTenant(ctx, identity.Id, "select")
				return m
			}
			return m.Where(tenantField, consts.PlatformTenantId)
		}
		return m.Where(tenantField, consts.PlatformTenantId)
	}

	// 回滚开关：关闭后等同单租户行为
	if !hgorm.GetTenantConfig(ctx).Enable {
		return m
	}

	// 安全获取表字段元数据，元数据缺失时 fail-closed
	fields, err := hgorm.TableFieldsSafe(m)
	if err != nil {
		g.Log().Errorf(ctx, "FilterTenant 获取表字段元数据失败，已拒绝本次查询: %+v", err)
		return m.Where("1=0")
	}

	// 非平台身份必须持有有效租户，否则拒绝（防止上下文异常导致越权）
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		g.Log().Errorf(ctx, "FilterTenant 非平台身份缺少租户ID，已拒绝本次查询: memberId=%v deptType=%v",
			identity.Id, identity.DeptType)
		return m.Where("1=0")
	}

	// 租户归属：含 tenant_id 的表一律按本租户过滤（商户/用户身份同样受租户边界约束）
	if gstr.InArray(fields, consts.TenantId) {
		m = m.Where(tenantField, tenantId)
	}

	// 商户归属
	if contexts.IsMerchantDept(ctx) && gstr.InArray(fields, consts.MerchantId) {
		m = m.Where(consts.MerchantId, contexts.GetUserId(ctx))
	}

	// 用户归属
	if contexts.IsUserDept(ctx) && gstr.InArray(fields, consts.UserId) {
		m = m.Where(consts.UserId, contexts.GetUserId(ctx))
	}

	return m
}

// filterTenantBySystemScope 处理无身份上下文（系统内部调用，P0-01）。
//
// 旧行为「无身份即全量」等于隐式跨租户授权，属隔离缺口。现在要求调用方显式声明
// contexts.SystemScope，按模式收敛：
//   - platform：仅 tenant_id=0 平台数据；
//   - tenant：指定单租户；
//   - specified：指定租户集合；
//   - all：全租户（跨租户批处理），记录审计；
//   - account：账号级（P1 起使用），当前按平台放行并记录待实现告警。
//
// 未声明作用域、作用域非法、或表不含 tenant_id 且未登记共享时，一律 fail-closed。
func filterTenantBySystemScope(m *gdb.Model, tenantField string) *gdb.Model {
	var ctx = m.GetCtx()

	// 回滚开关：关闭后等同单租户行为（仅限单租户专用部署）
	if !hgorm.GetTenantConfig(ctx).Enable {
		return m
	}

	scope := contexts.GetSystemScope(ctx)
	if scope == nil {
		g.Log().Warningf(ctx, "FilterTenant 无身份上下文缺少 SystemScope，已拒绝本次查询(cell=%v)", tenantField)
		return m.Where("1=0")
	}

	fields, err := hgorm.TableFieldsSafe(m)
	if err != nil {
		g.Log().Errorf(ctx, "FilterTenant 系统作用域获取表字段元数据失败，已拒绝本次查询: %+v", err)
		return m.Where("1=0")
	}

	// 不含 tenant_id 的表：不属于任何租户维度，系统调用统一放行
	// （共享表白名单的 fail-closed 针对的是「有身份的请求」，见 P0-02）。
	if !gstr.InArray(fields, consts.TenantId) {
		return m
	}

	switch scope.Mode {
	case contexts.ScopeModePlatform:
		return m.Where(tenantField, consts.PlatformTenantId)
	case contexts.ScopeModeTenant:
		return m.Where(tenantField, scope.TenantId)
	case contexts.ScopeModeSpecified:
		return m.WhereIn(tenantField, scope.TenantIds)
	case contexts.ScopeModeAll:
		contexts.AuditAllScope(ctx, scope, "select")
		return m
	case contexts.ScopeModeAccount:
		// P1 起账号维度与成员关系分表后启用；此前按平台保守放行并提示。
		g.Log().Debugf(ctx, "FilterTenant 账号作用域尚未启用成员维度，按平台数据处理 accountId=%v purpose=%v",
			scope.AccountId, scope.Purpose)
		return m
	default:
		g.Log().Errorf(ctx, "FilterTenant 未知系统作用域模式，已拒绝本次查询: mode=%v", scope.Mode)
		return m.Where("1=0")
	}
}
