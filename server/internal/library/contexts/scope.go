// Package contexts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package contexts

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// SystemScope 系统作用域：无身份上下文访问租户数据时的显式授权原语（P0-01）。
//
// 背景：登录前、队列消费者、定时任务等系统内部调用没有 HTTP 身份，
// 旧实现对此类上下文「直接放行」，等价于隐式全租户授权，属于隔离缺口。
// 现在必须由系统代码显式声明访问范围，未声明即 fail-closed（拒绝读取/写入）。
//
// 约束：
//   - 只能由服务端系统代码创建，HTTP 请求无法携带；
//   - 已绑定用户身份时一律以身份为准，作用域不生效（普通 HTTP 身份不可伪造）；
//   - Mode=all 必须提供用途（Purpose），并逐次审计；
//   - Mode=tenant 必须提供有效租户ID；Mode=specified 必须提供非空租户集合。
type SystemScope struct {
	Mode      ScopeMode // 作用域模式
	TenantId  int64     // Mode=tenant 时的目标租户
	TenantIds []int64   // Mode=specified 时的目标租户集合
	AccountId int64     // Mode=account 时的账号ID（P1 起使用）
	Purpose   string    // 调用用途，用于审计追溯
	CreatedAt time.Time // 创建时间
}

// ScopeMode 系统作用域模式
type ScopeMode string

const (
	// ScopeModePlatform 仅平台数据（tenant_id=0）
	ScopeModePlatform ScopeMode = "platform"
	// ScopeModeTenant 单一指定租户
	ScopeModeTenant ScopeMode = "tenant"
	// ScopeModeSpecified 指定租户集合
	ScopeModeSpecified ScopeMode = "specified"
	// ScopeModeAll 全租户（跨租户批处理，需登记用途并审计）
	ScopeModeAll ScopeMode = "all"
	// ScopeModeAccount 账号级（全局账号，P1 起使用）
	ScopeModeAccount ScopeMode = "account"
)

// systemScopeCtxKey 系统作用域上下文键
type systemScopeCtxKey struct{}

// Valid 校验作用域是否自洽
func (s *SystemScope) Valid() bool {
	if s == nil {
		return false
	}
	switch s.Mode {
	case ScopeModePlatform, ScopeModeAll:
		return true
	case ScopeModeTenant:
		return s.TenantId > 0
	case ScopeModeSpecified:
		if len(s.TenantIds) == 0 {
			return false
		}
		for _, id := range s.TenantIds {
			if id <= 0 {
				return false
			}
		}
		return true
	case ScopeModeAccount:
		return s.AccountId > 0
	default:
		return false
	}
}

// WithSystemScope 将系统作用域写入派生上下文。
//
// 若上下文已绑定用户身份，作用域不会生效（GetSystemScope 返回 nil），
// 以避免在已认证请求中绕过身份隔离；此时记录告警便于排查误用。
func WithSystemScope(ctx context.Context, s *SystemScope) context.Context {
	if !s.Valid() {
		g.Log().Warningf(ctx, "contexts.WithSystemScope: 非法作用域被忽略: %+v", s)
		return ctx
	}
	if GetUser(ctx) != nil {
		g.Log().Warningf(ctx, "contexts.WithSystemScope: 已绑定身份的上下文不接受系统作用域，已忽略 mode:%v purpose:%v",
			s.Mode, s.Purpose)
		return ctx
	}
	return context.WithValue(ctx, systemScopeCtxKey{}, s)
}

// GetSystemScope 读取当前上下文的系统作用域。
//
// 已绑定用户身份时返回 nil：身份隔离优先于系统作用域，普通 HTTP 身份不得伪造。
func GetSystemScope(ctx context.Context) *SystemScope {
	if GetUser(ctx) != nil {
		return nil
	}
	v := ctx.Value(systemScopeCtxKey{})
	if v == nil {
		return nil
	}
	s, _ := v.(*SystemScope)
	if !s.Valid() {
		return nil
	}
	return s
}

// HasIdentity 当前上下文是否已绑定用户身份。
// 与 GetTenantId 不同：后者对无身份返回 0（平台），不能用来判断「是否有身份」。
func HasIdentity(ctx context.Context) bool {
	return GetUser(ctx) != nil
}

// NewPlatformScope 创建平台作用域（仅 tenant_id=0）
func NewPlatformScope(purpose string) *SystemScope {
	return &SystemScope{Mode: ScopeModePlatform, Purpose: purpose, CreatedAt: time.Now()}
}

// NewTenantScope 创建单一租户作用域
func NewTenantScope(tenantId int64, purpose string) *SystemScope {
	return &SystemScope{Mode: ScopeModeTenant, TenantId: tenantId, Purpose: purpose, CreatedAt: time.Now()}
}

// NewSpecifiedScope 创建指定租户集合作用域
func NewSpecifiedScope(tenantIds []int64, purpose string) *SystemScope {
	return &SystemScope{Mode: ScopeModeSpecified, TenantIds: tenantIds, Purpose: purpose, CreatedAt: time.Now()}
}

// NewAllScope 创建全租户作用域（必须提供用途）
func NewAllScope(purpose string) *SystemScope {
	return &SystemScope{Mode: ScopeModeAll, Purpose: purpose, CreatedAt: time.Now()}
}

// NewAccountScope 创建账号级作用域（P1 起使用）
func NewAccountScope(accountId int64, purpose string) *SystemScope {
	return &SystemScope{Mode: ScopeModeAccount, AccountId: accountId, Purpose: purpose, CreatedAt: time.Now()}
}

// 全租户审计节流：同一 (purpose, table) 每分钟最多记录一次 Info，
// 避免批处理逐行查询时刷屏，同时保留可追溯的审计记录。
var (
	scopeAuditMu     sync.Mutex
	scopeAuditLastAt = map[string]time.Time{}
)

// scopeAuditInterval 全租户作用域审计日志节流窗口
const scopeAuditInterval = time.Minute

// AuditAllScope 记录一次全租户访问审计。
func AuditAllScope(ctx context.Context, s *SystemScope, table string) {
	if s == nil {
		return
	}
	key := s.Purpose + "\x00" + table
	now := time.Now()

	scopeAuditMu.Lock()
	if last, ok := scopeAuditLastAt[key]; ok && now.Sub(last) < scopeAuditInterval {
		scopeAuditMu.Unlock()
		return
	}
	scopeAuditLastAt[key] = now
	scopeAuditMu.Unlock()

	g.Log().Infof(ctx, "系统作用域审计：全租户访问 table=%v purpose=%v", table, s.Purpose)
}

// 平台跨租户读取审计节流状态
var (
	platformCrossMu     sync.Mutex
	platformCrossLastAt = map[int64]time.Time{}
)

// AuditPlatformCrossTenant 记录一次平台身份的显式跨租户读取（P0-03）。
//
// 平台默认只读 tenant_id=0，跨租户读取必须显式声明并留痕。按 memberId 每分钟
// 最多记录一次，避免列表逐页刷新刷屏，同时保留可追溯的审计记录。
func AuditPlatformCrossTenant(ctx context.Context, memberId int64, table string) {
	now := time.Now()

	platformCrossMu.Lock()
	if last, ok := platformCrossLastAt[memberId]; ok && now.Sub(last) < scopeAuditInterval {
		platformCrossMu.Unlock()
		return
	}
	platformCrossLastAt[memberId] = now
	platformCrossMu.Unlock()

	g.Log().Infof(ctx, "平台跨租户读取审计：memberId=%v table=%v", memberId, table)
}
