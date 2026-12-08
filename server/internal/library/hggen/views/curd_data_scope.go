// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/model/input/sysin"
)

// inferDataScope 按表结构推断数据归属域（MT-08 §6.1）。
//
// 规则（顺序敏感）：
//  1. 显式声明的 platform/tenant/account 直接采用；
//  2. 含 account_id 且不含 tenant_id -> account（账号归属）；
//  3. 含 tenant_id -> tenant；
//  4. 无归属列 -> platform（是否登记共享表由 validateDataScope 另行校验）。
//
// 返回空串表示无法推断，由调用方决定拒绝。
func inferDataScope(declared string, fields []*sysin.GenCodesColumnListModel) (DataScope, string) {
	switch DataScope(declared) {
	case DataScopePlatform, DataScopeTenant, DataScopeAccount:
		return DataScope(declared), "显式声明"
	}

	var hasTenant, hasAccount bool
	for _, f := range fields {
		switch f.Name {
		case "tenant_id":
			hasTenant = true
		case "account_id":
			hasAccount = true
		}
	}

	if hasAccount && !hasTenant {
		return DataScopeAccount, "表含 account_id 且无 tenant_id，推断为账号归属"
	}
	if hasTenant {
		return DataScopeTenant, "表含 tenant_id，推断为租户归属"
	}
	return DataScopePlatform, "表无归属列，推断为平台共享数据"
}

// validateDataScope 校验归属域与表结构/运行时能力是否自洽，返回用户可见错误。
//
// fail-closed 点：
//   - account 域要求运行时能力就绪（AccountScopeSupported），否则拒绝生成；
//   - account 域禁止表同时含 tenant_id（会与租户过滤叠加，语义冲突）；
//   - platform 域若表含归属列，说明推断/声明矛盾，拒绝。
func validateDataScope(scope DataScope, fields []*sysin.GenCodesColumnListModel) error {
	var hasTenant, hasAccount bool
	for _, f := range fields {
		switch f.Name {
		case "tenant_id":
			hasTenant = true
		case "account_id":
			hasAccount = true
		}
	}

	switch scope {
	case DataScopeAccount:
		if !AccountScopeSupported() {
			return gerror.New("account 归属域的运行时能力尚未就绪（缺少 FilterAccount/SaveAccount 等），已拒绝生成。" +
				"请先完成 P8-04，或将表改为租户归属（增加 tenant_id）")
		}
		if hasTenant {
			return gerror.New("account 归属域的表不得同时含 tenant_id：账号级数据跨租户，叠加租户过滤会破坏跨租户一致性")
		}
		if !hasAccount {
			return gerror.New("声明为 account 归属域但表缺少 account_id 字段")
		}
	case DataScopeTenant:
		if !hasTenant {
			return gerror.New("声明为 tenant 归属域但表缺少 tenant_id 字段")
		}
	case DataScopePlatform:
		if hasTenant || hasAccount {
			return gerror.New("声明为 platform 归属域但表含归属列（tenant_id/account_id），请改选 tenant 或 account 域")
		}
	}
	return nil
}

// AccountScopeSupported 账号归属域运行时能力探测（MT-08 §5 能力探测）。
//
// P8-03 阶段运行时能力尚未实现（P8-04 负责），故恒返回 false：
// 生成器据此拒绝 account 域生成，避免产出「写 account_id=0、读不隔离」的危险代码。
// P8-04 完成并接线后改为 true（或在此处做真实能力检测）。
func AccountScopeSupported() bool {
	return accountScopeReady
}

// accountScopeReady 由 P8-04 接线时置 true。当前未实现，保持 false（fail-closed）。
var accountScopeReady = false

// menuPermissionPrefix 由 API 前缀推导菜单权限前缀，用于平台专属登记校验。
//
// 生成的三层菜单中，按钮 permissions 形如 "/<apiPrefix>/<action>"，
// 目录/页面 permissions 为空、只有 name。故前缀需带首尾斜杠。
func menuPermissionPrefix(apiPrefix string) string {
	if apiPrefix == "" {
		return ""
	}
	return "/" + gstr.Trim(apiPrefix, "/") + "/"
}

// moduleMenuNames 推导本模块生成的菜单 name（目录、列表页、按钮）。
//
// 名称规则与 source.sql.template 一致：目录=varName，列表页=varNameIndex，
// 按钮=varName+动作后缀。用于平台域的登记校验。
func moduleMenuNames(varName string, step *CurdStep) []string {
	if varName == "" {
		return nil
	}
	lc := gstr.LcFirst(varName)
	names := []string{lc, lc + "Index"}
	if step != nil {
		if step.HasEdit {
			names = append(names, lc+"Edit")
		}
		if step.HasView {
			names = append(names, lc+"View")
		}
		if step.HasDel {
			names = append(names, lc+"Delete")
		}
		if step.HasStatus {
			names = append(names, lc+"Status")
		}
		if step.HasSwitch {
			names = append(names, lc+"Switch")
		}
		if step.HasExport {
			names = append(names, lc+"Export")
		}
		if step.HasMaxSort {
			names = append(names, lc+"MaxSort")
		}
		if step.IsTreeTable {
			names = append(names, lc+"TreeOption")
		}
	}
	return names
}
