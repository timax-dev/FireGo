// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"regexp"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
)

// tenantCondPattern 匹配 SQL 中真正作用于 tenant_id 的查询条件。
// 要求字段名后紧跟比较运算符，避免把 SELECT 字段列表、ORDER BY 中的同名列误判为已过滤。
// 兼容 PostgreSQL 双引号、MySQL 反引号与表别名限定（如 "u"."tenant_id"=?）。
var tenantCondPattern = regexp.MustCompile(`(?i)tenant_id["` + "`" + `]?\s*(=|<>|!=|>=|<=|>|<|\bin\b|\bis\b|\blike\b|\bbetween\b)`)

// AuditTenantSelect 多租户 Select 兜底审计
// 在非平台身份下，若目标表含 tenant_id 而最终 SQL 未带租户条件，说明该查询绕过了
// handler.Model 的统一隔离入口，记录告警；配置 multiTenant.blockOnMissing=true 时阻断。
//
// 说明：gf v2.10.6 的 Hook 只能按模型注册，没有数据库级全局 Hook，
// 因此本钩子由 handler.Model 统一挂载，并导出供需要显式附加的原始模型使用。
// 默认仅告警不阻断，待核心业务表补齐 tenant_id（P2-8）后再开启阻断。
var AuditTenantSelect = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		if !needAudit(ctx) {
			return in.Next(ctx)
		}

		cfg := hgorm.GetTenantConfig(ctx)
		if !cfg.Enable || !cfg.AuditSelect {
			return in.Next(ctx)
		}

		fields, err := hgorm.TableFieldsSafe(in.Model)
		if err != nil {
			// 元数据不可用时 FilterTenant 已 fail-closed，此处不重复阻断
			return in.Next(ctx)
		}
		if !gstr.InArray(fields, consts.TenantId) {
			// 平台共享表，无租户归属字段
			return in.Next(ctx)
		}

		// 已被 fail-closed 拒绝的查询无需再告警
		if gstr.Contains(in.Sql, "1=0") {
			return in.Next(ctx)
		}

		if tenantCondPattern.MatchString(in.Sql) {
			return in.Next(ctx)
		}

		var (
			identity = contexts.GetUser(ctx)
			tenantId = contexts.GetTenantId(ctx)
		)
		g.Log().Warningf(ctx,
			"多租户审计：查询缺少 tenant_id 条件，疑似绕过统一隔离入口 table=%v memberId=%v deptType=%v tenantId=%v sql=%v",
			in.Table, identity.Id, identity.DeptType, tenantId, in.Sql)

		if cfg.BlockOnMissing {
			return nil, gerror.Newf("多租户审计拦截：表[%v]查询缺少租户隔离条件", in.Table)
		}
		return in.Next(ctx)
	},
}

// needAudit 判断当前上下文是否需要租户审计
func needAudit(ctx context.Context) bool {
	identity := contexts.GetUser(ctx)
	if identity == nil {
		// 系统内部调用（登录前、定时任务、队列）无身份上下文
		return false
	}
	if contexts.IsCompanyDept(ctx) {
		// 平台身份本就跨租户
		return false
	}
	// 租户ID 缺失已由 FilterTenant fail-closed 处理
	return contexts.GetTenantId(ctx) > 0
}
