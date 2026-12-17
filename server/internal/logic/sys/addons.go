// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

type sSysAddons struct{}

func NewSysAddons() *sSysAddons {
	return &sSysAddons{}
}

func init() {
	service.RegisterSysAddons(NewSysAddons())
}

type moduleMenuTree struct {
	RootMenuId int64
	MenuIds    []int64
}

// loadModuleMenuTrees 一次性装载菜单并解析各模块的菜单子树，避免逐模块查询。
func loadModuleMenuTrees(ctx context.Context) (map[string]*moduleMenuTree, error) {
	cols := dao.AdminMenu.Columns()
	var menus []*entity.AdminMenu
	if err := handler.Model(dao.AdminMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(cols.Id, cols.Name, cols.Tree).OrderAsc(cols.Id).Scan(&menus); err != nil {
		return nil, gerror.Wrap(err, "读取模块菜单树失败")
	}
	result := make(map[string]*moduleMenuTree)
	for _, skeleton := range addons.GetSkeletons() {
		if skeleton.MenuRoot == "" {
			continue
		}
		for _, root := range menus {
			if root.Name != skeleton.MenuRoot {
				continue
			}
			tree := &moduleMenuTree{RootMenuId: root.Id, MenuIds: []int64{}}
			for _, menu := range menus {
				if menuInModuleTree(menu, root.Id) {
					tree.MenuIds = append(tree.MenuIds, menu.Id)
				}
			}
			result[skeleton.Name] = tree
			break
		}
	}
	return result, nil
}

func menuInModuleTree(menu *entity.AdminMenu, rootId int64) bool {
	if menu.Id == rootId {
		return true
	}
	token := fmt.Sprintf("tr_%d", rootId)
	for _, part := range strings.Fields(menu.Tree) {
		if part == token {
			return true
		}
	}
	return false
}

// List 获取模块中心列表，先完成全部筛选再计算总数和分页。
func (s *sSysAddons) List(ctx context.Context, in *sysin.AddonsListInp) (list []*sysin.AddonsListModel, totalCount int, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "模块中心"); err != nil {
		return nil, 0, err
	}
	list = make([]*sysin.AddonsListModel, 0)
	skeletons := addons.GetSkeletons()
	if len(skeletons) == 0 {
		return list, 0, nil
	}

	var installRows []*entity.SysAddonsInstall
	if err = addons.GetModel(ctx).OrderAsc(dao.SysAddonsInstall.Columns().Id).Scan(&installRows); err != nil {
		return nil, 0, gerror.Wrap(err, "读取模块运行状态失败")
	}
	installs := make(map[string]*entity.SysAddonsInstall, len(installRows))
	for _, row := range installRows {
		installs[row.Name] = row
	}

	menuTrees, err := loadModuleMenuTrees(ctx)
	if err != nil {
		return nil, 0, err
	}

	sharedOption := &handler.Option{FilterAuth: false, SkipFilterTenant: true}
	var packageRows []*entity.SysPackage
	if err = handler.Model(dao.SysPackage.Ctx(ctx), sharedOption).
		WhereNull(dao.SysPackage.Columns().DeletedAt).
		OrderAsc(dao.SysPackage.Columns().Sort).OrderAsc(dao.SysPackage.Columns().Id).Scan(&packageRows); err != nil {
		return nil, 0, gerror.Wrap(err, "读取模块关联套餐失败")
	}
	packageRefs := make(map[int64]*sysin.ModulePackageRef, len(packageRows))
	packageIds := make([]int64, 0, len(packageRows))
	for _, row := range packageRows {
		packageRefs[row.Id] = &sysin.ModulePackageRef{Id: row.Id, Name: row.Name, Code: row.Code}
		packageIds = append(packageIds, row.Id)
	}

	packageMenus := make(map[int64]map[int64]struct{})
	if len(packageIds) > 0 {
		var packageMenuRows []*entity.SysPackageMenu
		if err = handler.Model(dao.SysPackageMenu.Ctx(ctx), sharedOption).
			WhereIn(dao.SysPackageMenu.Columns().PackageId, packageIds).Scan(&packageMenuRows); err != nil {
			return nil, 0, gerror.Wrap(err, "读取套餐菜单关联失败")
		}
		for _, row := range packageMenuRows {
			if packageMenus[row.PackageId] == nil {
				packageMenus[row.PackageId] = make(map[int64]struct{})
			}
			packageMenus[row.PackageId][row.MenuId] = struct{}{}
		}
	}

	tenantCols := dao.SysTenant.Columns()
	var activeTenants []*entity.SysTenant
	if err = handler.Model(dao.SysTenant.Ctx(ctx), sharedOption).
		Fields(tenantCols.Id, tenantCols.PackageId, tenantCols.AuthInitialized).
		Where(tenantCols.Status, consts.TenantStatusEnabled).
		WhereNull(tenantCols.DeletedAt).Scan(&activeTenants); err != nil {
		return nil, 0, gerror.Wrap(err, "统计模块活跃租户失败")
	}

	// 已初始化租户按功能授权天花板（hg_sys_tenant_menu）统计覆盖模块；
	// auth_initialized=0 的历史夹具租户保留套餐归属回退口径。
	tenantCounts := make(map[int64]int64)
	initializedTenantIds := make([]int64, 0, len(activeTenants))
	for _, tenant := range activeTenants {
		if tenant == nil {
			continue
		}
		if tenant.AuthInitialized == 1 {
			initializedTenantIds = append(initializedTenantIds, tenant.Id)
			continue
		}
		if tenant.PackageId > 0 {
			tenantCounts[tenant.PackageId]++
		}
	}

	ceilingTenantCounts := make(map[string]int64)
	if len(initializedTenantIds) > 0 && len(menuTrees) > 0 {
		menuModuleNames := make(map[int64][]string)
		for name, tree := range menuTrees {
			for _, menuId := range tree.MenuIds {
				menuModuleNames[menuId] = append(menuModuleNames[menuId], name)
			}
		}
		tmCols := dao.SysTenantMenu.Columns()
		var tenantMenuRows []*entity.SysTenantMenu
		if err = handler.Model(dao.SysTenantMenu.Ctx(ctx), sharedOption).
			Fields(tmCols.TenantId, tmCols.MenuId).
			WhereIn(tmCols.TenantId, initializedTenantIds).Scan(&tenantMenuRows); err != nil {
			return nil, 0, gerror.Wrap(err, "读取租户功能授权失败")
		}
		tenantMenuIds := make(map[int64]map[int64]struct{}, len(initializedTenantIds))
		for _, item := range tenantMenuRows {
			if item == nil || item.TenantId <= 0 || item.MenuId <= 0 {
				continue
			}
			if tenantMenuIds[item.TenantId] == nil {
				tenantMenuIds[item.TenantId] = make(map[int64]struct{})
			}
			tenantMenuIds[item.TenantId][item.MenuId] = struct{}{}
		}
		for _, tenantId := range initializedTenantIds {
			hitModules := make(map[string]struct{})
			for menuId := range tenantMenuIds[tenantId] {
				for _, name := range menuModuleNames[menuId] {
					hitModules[name] = struct{}{}
				}
			}
			for name := range hitModules {
				ceilingTenantCounts[name]++
			}
		}
	}

	nameKeyword := strings.ToLower(in.Name)
	filtered := make([]*sysin.AddonsListModel, 0, len(skeletons))
	for _, skeleton := range skeletons {
		row := &sysin.AddonsListModel{
			Skeleton:       *skeleton,
			GroupName:      dict.GetOptionLabel(consts.AddonsGroupOptions, skeleton.Group),
			ScopeName:      dict.GetOptionLabel(consts.ModuleScopeOptions, skeleton.Scope),
			RoutePrefix:    addons.RouterPrefix(ctx, consts.AppAdmin, skeleton.Name),
			Enabled:        true,
			Packages:       []*sysin.ModulePackageRef{},
			InstallStatus:  consts.AddonsInstallStatusNo,
			InstallVersion: "v0.0.0",
		}
		if install := installs[skeleton.Name]; install != nil {
			row.InstallStatus = install.Status
			row.InstallVersion = install.Version
			row.CanSave = gstr.CompareVersion(skeleton.Version, install.Version) > 0
			row.Enabled = install.Status != consts.AddonsInstallStatusUn
		}
		if tree := menuTrees[skeleton.Name]; tree != nil {
			row.MenuId = tree.RootMenuId
			row.MenuCount = len(tree.MenuIds)
			menuIdSet := make(map[int64]struct{}, len(tree.MenuIds))
			for _, menuId := range tree.MenuIds {
				menuIdSet[menuId] = struct{}{}
			}
			for _, packageId := range packageIds {
				linked := false
				for menuId := range packageMenus[packageId] {
					if _, ok := menuIdSet[menuId]; ok {
						linked = true
						break
					}
				}
				if linked {
					row.Packages = append(row.Packages, packageRefs[packageId])
					row.TenantCount += tenantCounts[packageId]
				}
			}
		}
		if count := ceilingTenantCounts[skeleton.Name]; count > 0 {
			row.TenantCount += count
		}
		if row.Logo == "" {
			row.Logo = consts.AddonsGroupIconMap[row.Group]
		}
		if in.Group > 0 && row.Group != in.Group {
			continue
		}
		if in.Scope != "" && row.Scope != in.Scope {
			continue
		}
		if nameKeyword != "" &&
			!strings.Contains(strings.ToLower(row.Label), nameKeyword) &&
			!strings.Contains(strings.ToLower(row.Name), nameKeyword) &&
			!strings.Contains(strings.ToLower(row.Brief), nameKeyword) {
			continue
		}
		if in.Enabled == 1 && !row.Enabled {
			continue
		}
		if in.Enabled == 2 && row.Enabled {
			continue
		}
		if in.Status > 0 && row.InstallStatus != in.Status {
			continue
		}
		filtered = append(filtered, row)
	}

	totalCount = len(filtered)
	_, perPage, offset := form.CalPage(in.Page, in.PerPage)
	if offset >= totalCount {
		return list, totalCount, nil
	}
	end := offset + perPage
	if end > totalCount {
		end = totalCount
	}
	return filtered[offset:end], totalCount, nil
}

// Build 在线构建已停用，新模块只能通过代码仓库接入。
func (s *sSysAddons) Build(ctx context.Context, in *sysin.AddonsBuildInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "模块中心"); err != nil {
		return err
	}
	return gerror.New("在线构建插件脚手架已停用，请通过代码仓库与 AI 集成规范接入新模块")
}

// Status 更新模块运行状态。
func (s *sSysAddons) Status(ctx context.Context, in *sysin.AddonsStatusInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "模块中心"); err != nil {
		return err
	}
	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		return gerror.New("模块运行状态仅限平台超管修改")
	}
	if contexts.IsImpersonating(ctx) || contexts.GetViewTenantId(ctx) > 0 {
		return gerror.New("只读代管状态下不能修改模块运行状态")
	}
	module, ok := addons.TryGetModule(in.Name)
	if !ok {
		return gerror.Newf("模块「%s」未注册", in.Name)
	}
	if err = addons.SetRuntimeStatus(ctx, module, in.Status); err != nil {
		return err
	}
	addons.InvalidateModuleEnabledCache(ctx, in.Name)
	global.PublishClusterSync(ctx, consts.ClusterSyncModuleRuntime, in.Name)
	return nil
}

// Install 安装模块
func (s *sSysAddons) Install(ctx context.Context, in *sysin.AddonsInstallInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "插件管理"); err != nil {
		return
	}
	return addons.Install(in.GetModule())
}

// Upgrade 更新模块
func (s *sSysAddons) Upgrade(ctx context.Context, in *sysin.AddonsUpgradeInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "插件管理"); err != nil {
		return
	}
	return addons.Upgrade(in.GetModule())
}

// UnInstall 卸载模块
func (s *sSysAddons) UnInstall(ctx context.Context, in *sysin.AddonsUnInstallInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "插件管理"); err != nil {
		return
	}
	return addons.UnInstall(in.GetModule())
}
