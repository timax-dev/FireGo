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
	// CrossTenant 平台身份显式跨租户读取（P0-03）。
	// 默认平台身份只读 tenant_id=0；只有经权限校验后显式置位才允许跨租户，
	// 且每次跨租户读取都会写入审计日志。租户身份忽略该选项。
	CrossTenant bool
	// AccountOwned 该模型按全局账号维度隔离（P8，account 数据归属域）。
	//
	// 置位后 handler.Model 挂载 FilterAccount 而非 FilterTenant：数据归属为
	// account_id，不随租户切换变化。必须同时 FilterAuth=false，否则会因当前
	// 激活成员关系的角色 DataScope 反向污染账号级数据（见 MT-08 §5.1）。
	AccountOwned bool
}

// DefaultOption 默认预处理选项
var DefaultOption = &Option{
	FilterAuth: true,
}

// Override 以调用方 option 为基础，按位覆盖后返回新切片。
//
// 背景：Model 只读取 opt[0]，因此生成代码里 `append(option, &Option{...})` 的写法
// 在调用方已传 option 时会被静默忽略。需要「强制某字段」的场景（如 account 域强制
// FilterAuth=false）必须用本函数合并，不能追加。
//
// 语义：
//   - 入参为空 / 首元素为 nil 时以 DefaultOption 为基底（复制，不引用全局指针）；
//   - 永不修改入参切片与入参 Option 指针（返回副本）；
//   - fn 中只应设置本场景关心的字段，其余字段沿用调用方原值。
func Override(opt []*Option, fn func(*Option)) []*Option {
	var cp Option
	if len(opt) > 0 && opt[0] != nil {
		cp = *opt[0]
	} else {
		// 基底来自全局 DefaultOption 时先复制，避免 fn 污染全局默认值。
		cp = *DefaultOption
	}
	fn(&cp)
	return []*Option{&cp}
}

// PlatformOpsOption 平台运维端点的跨租户读取选项（P0-03）。
//
// 用于需要平台超管跨租户查看的运维模块（部门、成员、日志、附件、订单等）。
// 只有平台超管（super 角色）会真正跨租户读取并写审计；平台普通成员仍收敛到
// tenant_id=0，租户身份完全不受影响（仍按本租户过滤）。
// 返回新实例，避免调用方改写污染全局默认值。
func PlatformOpsOption() *Option {
	return &Option{FilterAuth: true, CrossTenant: true}
}

// tenantHooks 合并「Select 兜底审计」与「写入归属维护」两个钩子。
// tenantHooks 指向统一的租户钩子组合器（P0-06）。
// 组合逻辑集中在 hook.TenantHooks，确保守卫顺序与「Hook 覆盖语义」问题只在一处维护。
var tenantHooks = hook.TenantHooks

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
	// 归属域二选一：账号域按 account_id 隔离，租户域按 tenant_id 隔离。
	// 两者语义不同（账号跨租户、租户随成员关系切换），叠加会把账号级数据
	// 裁到当前租户，破坏跨租户一致性，故 AccountOwned 时不再挂 FilterTenant。
	if option.AccountOwned {
		m = m.Handler(FilterAccount)
	} else if !option.SkipFilterTenant {
		if option.CrossTenant {
			m = m.Handler(FilterTenantPlatformCross)
		} else {
			m = m.Handler(FilterTenant)
		}
	}
	return m.Hook(tenantHooks)
}
