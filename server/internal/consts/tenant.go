// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("tenantStatus", "租户状态选项", TenantStatusOptions)
}

// 租户状态
const (
	TenantStatusEnabled  int = 1 // 启用
	TenantStatusDisabled int = 2 // 停用
)

// TenantStatusSlice 租户状态可选值
var TenantStatusSlice = []int{TenantStatusEnabled, TenantStatusDisabled}

// TenantStatusOptions 租户状态选项
var TenantStatusOptions = []*model.Option{
	dict.GenSuccessOption(TenantStatusEnabled, "启用"),
	dict.GenErrorOption(TenantStatusDisabled, "停用"),
}

// PlatformTenantId 平台租户ID（平台用户/平台数据固定为0）
// 租户ID字段名复用 consts.TenantId（见 debris.go）
const PlatformTenantId int64 = 0

// PlatformOnlyPermissionPrefixes 平台专属权限前缀（租户角色不得获得）。
//
// 这些模块操作的是平台统一维护的共享数据（多数表不含 tenant_id，读写不受租户过滤约束），
// 一旦授予租户角色，租户即可改动影响所有租户的配置（定时任务、黑名单、菜单、代码生成、
// 插件安装、服务许可证、套餐档案）。
//
// 同时用于两处：
//   - 开通租户时的菜单授权裁剪（resolveOpenMenuIds），从源头不授予；
//   - 逻辑层守卫 hgorm.RequirePlatformIdentity，防止菜单/casbin 被误配置后越权。
//
// 注意：/role、/dept、/member 等属于租户可自管的业务模块，不在此列。
var PlatformOnlyPermissionPrefixes = []string{
	"/tenant/",
	"/menu/",
	"/cron/",
	"/cronGroup/",
	"/blacklist/",
	"/genCodes/",
	"/addons/",
	"/serveLicense/",
	"/package/",
}

// IsPlatformOnlyPermission 判断权限标识是否属于平台专属模块。
func IsPlatformOnlyPermission(permission string) bool {
	for _, prefix := range PlatformOnlyPermissionPrefixes {
		if len(permission) >= len(prefix) && permission[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
