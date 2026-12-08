// Package hgorm — 平台级模块身份守卫。
//
// 背景：菜单授权（resolveOpenMenuIds）只强制剔除 /tenant/* 子树，其余平台级模块
// （定时任务、黑名单、菜单、代码生成、插件、许可证、套餐）在没有显式剔除时，
// 仍可能被平台管理员误授给租户角色。这些模块的数据是「平台统一维护」的共享数据
// （多数表不含 tenant_id，因此租户读取走共享表白名单，写入走裸 DAO 完全不受租户过滤约束），
// 一旦租户拿到写权限即可改动影响所有租户的配置，属于跨租户越权。
//
// 因此逻辑层提供统一守卫：不依赖菜单/casbin 配置，按身份 fail-closed 拒绝。
package hgorm

import (
	"context"
	"database/sql"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
)

// RequirePlatformIdentity 要求当前身份必须是平台身份（tenant_id=0 且部门类型 company）。
//
// fail-closed：身份未加载时 contexts.GetUser 返回 nil，而 GetTenantId 对无身份返回 0（平台值）。
// 若只判断 TenantId==0 会把「身份未知」误当平台放行，故必须同时要求身份存在且部门类型为 company。
// 错误码用 CodeSecurityReason(62)，与 casbin 拒绝口径一致，避免被当成服务器内部错误。
//
// 系统内部调用：定时任务、队列消费者等经 TCP RPC 转发的链路没有 HTTP 身份
// （客户端 ctx 由 gctx.New() 创建，登录身份无法跨进程传递）。这类调用由
// HTTP 入口先做平台校验，再在客户端侧显式声明 SystemScope 表明「已鉴权的内部调用」。
// SystemScope 只能由服务端代码创建、HTTP 请求无法携带（见 contexts.SystemScope 约束），
// 因此不会成为绕过入口鉴权的后门；未声明作用域的无身份调用仍 fail-closed。
//
// action 用于错误提示，例如「套餐管理」「定时任务」。
func RequirePlatformIdentity(ctx context.Context, action string) error {
	user := contexts.GetUser(ctx)
	if user == nil {
		// 无身份：仅当显式声明了系统作用域（服务端内部已鉴权调用）才放行
		if scope := contexts.GetSystemScope(ctx); scope != nil && scope.Valid() {
			return nil
		}
		return gerror.NewCode(gcode.CodeSecurityReason, action+"仅限平台身份操作")
	}
	if user.TenantId != consts.PlatformTenantId || user.DeptType != consts.DeptTypeCompany {
		return gerror.NewCode(gcode.CodeSecurityReason, action+"仅限平台身份操作")
	}
	return nil
}

// AssertAffected 校验一次写操作确实命中了目标行。
//
// 背景：本项目所有业务查询都经 handler.Model 带租户过滤，因此「操作他租户的数据」
// 会命中 0 行。但 gf 的 Update/Delete 在 0 行时仍返回 nil error，
// 于是接口对越权操作返回「操作成功」——数据没被改动，调用方却被误导。
// 个别接口（如成员状态变更）后续还会用裸 ID 继续双写，把「假成功」升级成真实越权。
//
// 所有按 id 更新/删除的写操作都应经本函数校验；affected != 1 时返回 notFoundMsg。
func AssertAffected(n sql.Result, notFoundMsg string) error {
	if n == nil {
		return gerror.New(notFoundMsg)
	}
	aff, err := n.RowsAffected()
	if err != nil {
		return gerror.Wrap(err, "获取写操作结果失败")
	}
	if aff != 1 {
		return gerror.New(notFoundMsg)
	}
	return nil
}
