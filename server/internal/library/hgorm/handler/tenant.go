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
//   - 无身份上下文：系统内部调用（登录前、定时任务、队列等），不做行级过滤；
//   - 平台（company）身份：跨租户，不做行级过滤；
//   - 非平台身份：表含 tenant_id 即按本租户过滤，商户/用户身份再叠加 merchant_id/user_id；
//   - 表不含任何归属字段：视为平台共享数据（配置、字典、菜单等），放行；
//   - 元数据不可用或身份异常：fail-closed，拒绝本次查询。
func FilterTenant(m *gdb.Model) *gdb.Model {
	return filterTenant(m, consts.TenantId)
}

// FilterTenantWithField 与 FilterTenant 完全同语义，但用指定（可带表名/别名限定）的租户字段。
// 供 LeftJoin 多表均含 tenant_id 时避免「列引用歧义」：调用方在 Model 传 SkipFilterTenant:true，
// 再 .Handler(handler.FilterTenantWithField("主表.tenant_id")) 自行限定主表租户列。
// 其余守卫（无身份放行、平台跨租户、回滚开关、元数据 fail-closed、缺租户ID 拒绝）与 FilterTenant 一致。
func FilterTenantWithField(filterField string) func(m *gdb.Model) *gdb.Model {
	return func(m *gdb.Model) *gdb.Model {
		return filterTenant(m, filterField)
	}
}

func filterTenant(m *gdb.Model, tenantField string) *gdb.Model {
	var (
		ctx      = m.GetCtx()
		identity = contexts.GetUser(ctx)
	)

	// 无身份上下文属于系统内部调用，与 FilterAuth 的处理方式保持一致
	if identity == nil {
		return m
	}

	// 平台（公司）身份默认跨租户，不做行级过滤。
	// 例外：平台超管显式代管某租户时，读视图必须收敛到该租户（G-07），
	// 否则前端显示「正在代管 X」而实际仍返回平台全量数据，比不做代管更危险。
	if contexts.IsCompanyDept(ctx) {
		if !contexts.IsImpersonating(ctx) {
			return m
		}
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
