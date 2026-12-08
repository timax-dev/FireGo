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
// action 用于错误提示，例如「套餐管理」「定时任务」。
func RequirePlatformIdentity(ctx context.Context, action string) error {
	user := contexts.GetUser(ctx)
	if user == nil || user.TenantId != consts.PlatformTenantId || user.DeptType != consts.DeptTypeCompany {
		return gerror.NewCode(gcode.CodeSecurityReason, action+"仅限平台身份操作")
	}
	return nil
}
