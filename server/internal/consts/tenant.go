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
