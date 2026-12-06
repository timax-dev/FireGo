// Package handler
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package handler

// handler.
import (
	"github.com/gogf/gf/v2/database/gdb"

	"hotgo/internal/library/hgorm/hook"
)

// Option 预处理选项
type Option struct {
	FilterAuth       bool // 过滤权限
	ForceCache       bool // 强制缓存
	SkipFilterTenant bool // 显式跳过多租户过滤（仅限平台级主数据，如租户表本身）
}

// DefaultOption 默认预处理选项
var DefaultOption = &Option{
	FilterAuth: true,
}

// tenantHooks 合并「Select 兜底审计」与「写入归属维护」两个钩子。
//
// 注意：gf 的 Model.Hook 是**覆盖**语义（gdb_model_hook.go: model.hookHandler = hook），
// 链式调用 m.Hook(A).Hook(B) 会让 B 顶掉 A，而不是叠加。
// 因此必须显式合并各操作回调。两者操作互不重叠：审计只有 Select，SaveTenant 只有 Insert/Update。
var tenantHooks = gdb.HookHandler{
	Select: hook.AuditTenantSelect.Select,
	Insert: hook.SaveTenant.Insert,
	Update: hook.SaveTenant.Update,
}

// Model 统一 ORM 预处理入口
// 多租户过滤默认开启：FilterTenant 自身只对【含 tenant_id 且非平台身份】的查询生效，
// 平台身份、无身份上下文的系统调用、以及不含归属字段的平台共享表都会自动放行。
// 采用 opt-out（SkipFilterTenant）而非 opt-in，避免调用方传 &Option{FilterAuth:false}
// 时整体覆盖默认值、导致租户隔离被静默关闭。
//
// 同时无条件挂载 Select 兜底审计：即使调用方显式 SkipFilterTenant，
// 只要目标表含 tenant_id 且为非平台身份，缺失租户条件仍会被审计告警（可配置阻断）。
//
// P3 起无条件挂载 SaveTenant 写入钩子：此前它只在演示插件订单表挂载，
// 导致其余表的写入不会自动维护租户归属。挂载后所有经统一入口的写入
// 都会按上下文维护 tenant_id/merchant_id/user_id 并拒绝跨租户提交；
// 无身份的系统调用与不含归属字段的表自动放行，平台身份可代租户写入。
// 注意：gf v2.10.6 的 Model.GetFieldsStr() 返回【表的全部字段】（源自 TableFields），
// 而非显式 Fields() 设置的字段，故任何经统一入口的写入都会触发 SaveTenant 自动填充。
// 仍需显式赋值 TenantId 的场景：平台身份代租户写入（SaveTenant 不重写平台归属）、
// 无身份系统调用（不介入归属）、以及归属主体≠上下文操作者（如资产流水按目标成员归属）。
func Model(m *gdb.Model, opt ...*Option) *gdb.Model {
	var option *Option
	if len(opt) > 0 {
		option = opt[0]
	} else {
		option = DefaultOption
	}
	if option.FilterAuth {
		m = m.Handler(FilterAuth)
	}
	if option.ForceCache {
		m = m.Handler(ForceCache)
	}
	if !option.SkipFilterTenant {
		m = m.Handler(FilterTenant)
	}
	return m.Hook(tenantHooks)
}
