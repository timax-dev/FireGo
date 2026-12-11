// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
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

// validateAddonDataScope 插件内生成 CRUD 时，校验插件 Scope 与表 DataScope 是否同面（DP2-02，fail-closed）。
//
// 插件路由经 RegisterPlane + PlaneRouterPrefix 按 Skeleton.Scope 整体分流（platform 插件
// 全部路由在 /platform/<name>，tenant/account 插件在 /tenant/<name>）；插件包内的
// genrouter 只有一个 LoginRequiredRouter 注册表。因此跨面组合必然产生 404 或
// 「路由在错误的面暴露」，必须在生成阶段拒绝：
//   - platform 插件：仅允许生成 DataScope == platform 的表；
//   - tenant/account 插件：禁止生成 DataScope == platform 的表（平台共享数据不属于插件面）。
//
// 插件 Scope 解析顺序：先查运行期已注册模块（addons.TryGetModule），未编译注册
// （例如刚执行 gen addon 尚未重编）时回退解析 server/addons/<name>/main.go 中的
// Skeleton.Scope 声明（支持 consts.ModuleScopeXxx 常量与字符串字面量）。
func validateAddonDataScope(ctx context.Context, in *CurdPreviewInput) error {
	if in.options.Step == nil || !in.options.Step.IsAddon || gstr.Trim(in.In.AddonName) == "" {
		return nil
	}

	addonName := gstr.Trim(in.In.AddonName)
	scope, err := resolveAddonScope(ctx, addonName)
	if err != nil {
		return err
	}

	tableScope := in.options.Step.DataScope
	if scope == consts.ModuleScopePlatform {
		if tableScope != DataScopePlatform {
			return gerror.Newf("插件 [%s] 为 %s 域，仅允许生成 platform 归属域的表；当前表为 %s 域，属于跨面生成（会导致路由挂到错误的面并产生 404），已拒绝生成。"+
				"请改用同域插件，或改在主模块生成该表", addonName, scope, tableScope)
		}
		return nil
	}

	// tenant/account 插件：禁止平台共享表。
	if tableScope == DataScopePlatform {
		plane := scope
		if scope == consts.ModuleScopeAccount {
			plane = consts.ModuleScopeTenant // account 插件路由同样落在 /tenant 面
		}
		return gerror.Newf("插件 [%s] 为 %s 域，禁止生成 platform 归属域的表（跨面冲突：平台共享数据经插件路由会暴露到 %s 面），已拒绝生成。"+
			"请改用 platform 域插件承接该表，或改在主模块生成", addonName, scope, plane)
	}
	return nil
}

// resolveAddonScope 解析插件归属域：已注册模块优先，未编译时解析插件 main.go 声明。
func resolveAddonScope(ctx context.Context, addonName string) (string, error) {
	if module, ok := addons.TryGetModule(addonName); ok {
		if sk := module.GetSkeleton(); sk != nil && gstr.Trim(sk.Scope) != "" {
			return gstr.Trim(sk.Scope), nil
		}
	}

	mainGo := gfile.Join(findAddonsRoot(), addonName, "main.go")
	if !gfile.Exists(mainGo) {
		return "", gerror.Newf("插件 [%s] 未编译注册且未找到 %s，无法确认其归属域（Scope），已拒绝生成。"+
			"请先执行 gen addon 生成插件骨架后再生成 CRUD", addonName, mainGo)
	}

	scope, err := readAddonScopeDeclaration(mainGo)
	if err != nil {
		g.Log().Warningf(ctx, "代码生成：解析插件归属域失败 addon=%v file=%v err=%+v", addonName, mainGo, err)
		return "", gerror.Newf("解析插件 [%s] 的 Scope 声明失败（%s），已拒绝生成。"+
			"请检查 main.go 中 addons.Skeleton 的 Scope 字段是否为 consts.ModuleScopePlatform/Tenant/Account 或合法字面量", addonName, mainGo)
	}
	scope = gstr.Trim(scope)
	switch scope {
	case consts.ModuleScopePlatform, consts.ModuleScopeTenant, consts.ModuleScopeAccount:
		return scope, nil
	default:
		return "", gerror.Newf("插件 [%s] 的 main.go 声明的 Scope=%q 不合法，已拒绝生成。"+
			"请在 addons.Skeleton 中显式声明合法 Scope（consts.ModuleScopePlatform/Tenant/Account）", addonName, scope)
	}
}

// readAddonScopeDeclaration 从插件 main.go 中读取 Skeleton.Scope 声明。
// 支持 consts.ModuleScopePlatform/Tenant/Account 常量与双引号/反引号字符串字面量。
func readAddonScopeDeclaration(path string) (string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return "", gerror.Wrapf(err, "解析 %s 失败", path)
	}
	scope := ""
	ast.Inspect(file, func(node ast.Node) bool {
		field, ok := node.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok || key.Name != "Scope" {
			return true
		}
		switch value := field.Value.(type) {
		case *ast.BasicLit:
			if unquoted, unquoteErr := strconv.Unquote(value.Value); unquoteErr == nil {
				scope = unquoted
			}
		case *ast.SelectorExpr:
			switch value.Sel.Name {
			case "ModuleScopePlatform":
				scope = consts.ModuleScopePlatform
			case "ModuleScopeTenant":
				scope = consts.ModuleScopeTenant
			case "ModuleScopeAccount":
				scope = consts.ModuleScopeAccount
			}
		}
		return true
	})
	return scope, nil
}

// findAddonsRoot 从工作目录向上定位 server 根（含 go.mod）下的 addons 目录。
// CLI 场景工作目录为 server/，测试场景由 t.Chdir 控制到临时 server 目录。
func findAddonsRoot() string {
	dir := gfile.Pwd()
	for {
		if gfile.Exists(gfile.Join(dir, "go.mod")) {
			return gfile.Join(dir, "addons")
		}
		parent := gfile.Dir(dir)
		if parent == dir {
			return gfile.Join(gfile.Pwd(), "addons")
		}
		dir = parent
	}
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

// validatePlatformMenuRegistry 平台/账号归属域的菜单登记校验（fail-closed）。
//
// 仅当「平台或账号归属域」且「勾选生成菜单权限」时校验。要求本模块的
// 权限前缀与全部菜单名（含目录、列表页）已登记到 consts.PlatformOnlyModules，
// 否则开通租户时目录节点会被复制给租户角色。
//
// 未登记直接返回错误、阻止生成——这是「让漏配导致失败」而非静默产出的关键。
func validatePlatformMenuRegistry(ctx context.Context, in *CurdPreviewInput) error {
	if in.options.Step == nil {
		return nil
	}
	scope := in.options.Step.DataScope
	if scope != DataScopePlatform && scope != DataScopeAccount {
		return nil
	}
	// 未生成菜单时无菜单泄漏面，跳过。
	if !in.options.Step.HasMenu {
		return nil
	}

	var missing = collectUnregisteredMenuItems(menuPermissionPrefix(in.options.ApiPrefix), gstr.LcFirst(in.In.VarName))
	if len(missing) > 0 {
		return gerror.Newf("平台/账号归属域的菜单尚未登记到 consts.PlatformOnlyModules，已拒绝生成。"+
			"未登记的目录节点会泄漏给租户角色。缺失项：%s。\n\n"+
			"请在 server/internal/consts/tenant.go 的 PlatformOnlyModules 中追加以下条目后重试：\n\n%s",
			gstr.Join(missing, "、"), platformOnlyModuleSnippet(in))
	}

	// 账号归属域生成后台菜单属于非常规用法：账号级数据（我的设备、通知设置）
	// 语义上属于个人中心，不应出现在租户后台菜单树里。这里不阻断（用户可能
	// 确实需要平台侧管理页），但明确提示，避免默认把自然人数据塞进后台。
	if scope == DataScopeAccount {
		g.Log().Warningf(ctx, "代码生成：account 归属域正在生成后台菜单（varName=%v）。"+
			"账号级页面通常应放个人中心而非后台菜单树，请确认这是有意为之。", in.In.VarName)
	}
	return nil
}

// platformOnlyModuleSnippet 生成可直接粘贴到 PlatformOnlyModules 的登记条目。
//
// 把「改常量表」从一句话变成可复制的代码，缩短漏配修复路径——
// 这是 fail-closed 的可用性补偿，不改变「生成器不自动改 consts」的原则。
func platformOnlyModuleSnippet(in *CurdPreviewInput) string {
	prefix := menuPermissionPrefix(in.options.ApiPrefix)
	dir := gstr.LcFirst(in.In.VarName)
	reason := in.In.TableComment
	if reason == "" {
		reason = in.In.VarName
	}
	return fmt.Sprintf("\t{PermissionPrefix: %q, MenuNames: []string{%q}, Reason: %q},",
		prefix, dir, reason+"（平台/账号专属）")
}

// collectUnregisteredMenuItems 返回未登记的**目录节点**（空切片表示已覆盖）。
//
// 判定口径（与 resolveOpenMenuIds 的实际排除能力对齐）：
//   - 按钮/页面：permissions 形如 "/<apiPrefix>/xxx"，前缀已登记即可被 LIKE 命中，无需逐个登记；
//   - 目录节点：permissions 为空，只能靠 name 精确匹配，**必须**登记 MenuNames。
//
// 因此校验只需两步：前缀已登记 + 目录名（varName）已登记。
// 列表页/按钮名由前缀覆盖，逐个要求登记既不可能也无必要。
func collectUnregisteredMenuItems(prefix string, dirName string) (missing []string) {
	if prefix == "" {
		missing = append(missing, "权限前缀（ApiPrefix 为空，无法判定菜单归属）")
	} else if !consts.IsPlatformOnlyPermission(prefix + "list") {
		missing = append(missing, "权限前缀 "+prefix)
	}
	if dirName == "" {
		missing = append(missing, "目录菜单名（VarName 为空）")
	} else if !consts.IsPlatformOnlyMenuName(dirName) {
		missing = append(missing, "目录菜单名 "+dirName)
	}
	return
}

// AccountScopeSupported 账号归属域运行时能力探测（MT-08 §5 能力探测）。
//
// 生成器据此决定是否允许 dataScope=account：能力未就绪时拒绝生成，
// 避免产出「写 account_id=0、读不隔离」的危险代码。
//
// P8-04 交付的 R1～R4：
//   - R1 写入填充：hook.fillAccountOwnership（组合进 TenantHooks，非独立 .Hook）
//   - R2 读取隔离：handler.FilterAccount（ModelHandler，与 FilterTenant 二选一）
//   - R3 表登记：hgorm.RegisterAccountOwnedTable + TenantTableGuard 放行
//   - R4 唯一性：hgorm.tenantUniqueScope 对「含 account_id 且无 tenant_id」的表
//     按 account_id 建边界
//
// 四项均已完成，故返回 true。若后续回退任一能力，需同步置 false。
func AccountScopeSupported() bool {
	return true
}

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
