// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
)

// sSysPackage 套餐档案（A 层：档案 + 租户下拉选择；不含计费）。
//
// 平台级主数据（无 tenant_id），登记在共享表白名单 hg_sys_package；
// 仅平台身份可维护，写操作走统一入口（handler.Model）。
type sSysPackage struct{}

func NewSysPackage() *sSysPackage { return &sSysPackage{} }

func init() {
	service.RegisterSysPackage(NewSysPackage())
}

// Model 套餐ORM模型（平台级主数据，跳过租户过滤）
func (s *sSysPackage) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{SkipFilterTenant: true})
	}
	return handler.Model(dao.SysPackage.Ctx(ctx), option...)
}

// assertPlatform 套餐档案为平台级主数据，仅平台身份可读写。
// 纵深防御：即使「套餐管理」菜单被误授给租户角色（casbin 放行），后端仍拒绝非平台身份。
// 复用 hgorm.RequirePlatformIdentity：同时要求「身份存在 + tenant_id=0 + 部门类型 company」，
// 避免只判 tenant_id 时把身份未加载（GetTenantId 返回0）误当平台放行。
func (s *sSysPackage) assertPlatform(ctx context.Context) error {
	return hgorm.RequirePlatformIdentity(ctx, "套餐管理")
}

// List 获取套餐列表
func (s *sSysPackage) List(ctx context.Context, in *sysin.PackageListInp) (list []*sysin.PackageListModel, totalCount int, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, 0, err
	}
	mod := s.Model(ctx)
	cols := dao.SysPackage.Columns()

	if in.Id > 0 {
		mod = mod.Where(cols.Id, in.Id)
	}
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}
	if in.Code != "" {
		mod = mod.WhereLike(cols.Code, "%"+in.Code+"%")
	}
	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	mod = mod.Page(in.Page, in.PerPage).OrderAsc(cols.Sort).OrderDesc(cols.Id)
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取套餐列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出套餐
func (s *sSysPackage) Export(ctx context.Context, in *sysin.PackageListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}
	tags, err := convert.GetEntityDescTags(sysin.PackageExportModel{})
	if err != nil {
		return
	}
	var (
		fileName  = "导出套餐-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.PackageExportModel
	)
	if err = gconv.Scan(list, &exports); err != nil {
		return
	}
	return excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
}

// Edit 修改/新增套餐
func (s *sSysPackage) Edit(ctx context.Context, in *sysin.PackageEditInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	cols := dao.SysPackage.Columns()

	// 编码唯一（软删行不占用）
	q := dao.SysPackage.Ctx(ctx).Safe().Unscoped().Where(cols.Code, in.Code).WhereNull(cols.DeletedAt)
	if in.Id > 0 {
		q = q.WhereNot(cols.Id, in.Id)
	}
	exist, err := q.Exist()
	if err != nil {
		return gerror.Wrap(err, "校验套餐编码失败，请稍后重试！")
	}
	if exist {
		return gerror.New("套餐编码已存在，请换一个")
	}

	if in.Id > 0 {
		in.UpdatedBy = contexts.GetUserId(ctx)
		n, e := s.Model(ctx).Fields(sysin.PackageUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if e != nil {
			return gerror.Wrap(e, "修改套餐失败，请稍后重试！")
		}
		return hgorm.AssertAffected(n, "套餐不存在或已被删除")
	}

	in.CreatedBy = contexts.GetUserId(ctx)
	// 回填自增 ID：前端「新增后立即配置功能授权」需要它；
	// 否则只能按编码再查一次，多一次往返且并发下不可靠。
	id, err := s.Model(ctx).Fields(sysin.PackageInsertFields{}).Data(in).OmitEmptyData().InsertAndGetId()
	if err != nil {
		return gerror.Wrap(err, "新增套餐失败，请稍后重试！")
	}
	in.Id = id
	return
}

// Delete 删除套餐（软删；被租户引用时拒绝）
func (s *sSysPackage) Delete(ctx context.Context, in *sysin.PackageDeleteInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	id := gconv.Int64(in.Id)
	if id <= 0 {
		return gerror.New("ID不能为空")
	}
	used, err := dao.SysTenant.Ctx(ctx).Safe().Where(dao.SysTenant.Columns().PackageId, id).Exist()
	if err != nil {
		return gerror.Wrap(err, "校验套餐引用失败，请稍后重试！")
	}
	if used {
		return gerror.New("该套餐已被租户使用，无法删除；请先为相关租户更换套餐")
	}
	if _, err = s.Model(ctx).WherePri(id).Data(g.Map{
		dao.SysPackage.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		return gerror.Wrap(err, "删除套餐失败，请稍后重试！")
	}
	return
}

// Status 更新套餐状态
func (s *sSysPackage) Status(ctx context.Context, in *sysin.PackageStatusInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.SysPackage.Columns().Status:    in.Status,
		dao.SysPackage.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新套餐状态失败，请稍后重试！")
	}
	return
}

// MaxSort 获取最大排序
func (s *sSysPackage) MaxSort(ctx context.Context, in *sysin.PackageMaxSortInp) (res *sysin.PackageMaxSortModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	if err = s.Model(ctx).Fields(dao.SysPackage.Columns().Sort).
		OrderDesc(dao.SysPackage.Columns().Sort).Scan(&res); err != nil {
		return nil, gerror.Wrap(err, "获取套餐最大排序失败，请稍后重试！")
	}
	if res == nil {
		res = new(sysin.PackageMaxSortModel)
	}
	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取指定套餐信息
func (s *sSysPackage) View(ctx context.Context, in *sysin.PackageViewInp) (res *sysin.PackageViewModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		return nil, gerror.Wrap(err, "获取套餐信息失败，请稍后重试！")
	}
	return
}

// Option 套餐下拉选项（仅启用套餐；供租户开通/编辑）
func (s *sSysPackage) Option(ctx context.Context, in *sysin.PackageOptionInp) (res *sysin.PackageOptionModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	res = new(sysin.PackageOptionModel)
	cols := dao.SysPackage.Columns()
	var rows []*sysin.PackageOption
	if err = s.Model(ctx).
		Fields(cols.Id, cols.Name, cols.Code, cols.Price, cols.DurationDays, cols.MemberLimit).
		Where(cols.Status, consts.StatusEnabled).
		OrderAsc(cols.Sort).OrderAsc(cols.Id).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "获取套餐选项失败，请稍后重试！")
	}
	res.List = rows
	if res.List == nil {
		res.List = []*sysin.PackageOption{}
	}
	return
}

// GetMenuIds 读取套餐已授权的菜单集合（开通租户时套用）。
//
// 平台守卫：套餐为平台级主数据，租户身份不得读取其配置细节。
func (s *sSysPackage) GetMenuIds(ctx context.Context, in *sysin.PackageMenuGetInp) (res *sysin.PackageMenuGetModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	res = new(sysin.PackageMenuGetModel)
	values, err := handler.Model(dao.SysPackageMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(dao.SysPackageMenu.Columns().MenuId).
		Where(dao.SysPackageMenu.Columns().PackageId, in.Id).
		Array()
	if err != nil {
		return nil, gerror.Wrap(err, "获取套餐功能授权失败，请稍后重试！")
	}
	res.MenuIds = g.NewVar(values).Int64s()
	if res.MenuIds == nil {
		res.MenuIds = []int64{}
	}
	return res, nil
}

// UpdateMenuIds 保存套餐功能授权（全量覆盖，同事务替换）。
//
// 设计约束：
//   - 只允许平台身份操作（套餐是平台级主数据）；
//   - 平台专属菜单不得写入套餐：租户开通时会把这些菜单从授权里剔除，
//     若允许存进套餐，会让管理员误以为已授权（实际被静默过滤）。这里直接拒绝并指名。
//   - 全量覆盖语义：先删后插，避免「取消勾选」不生效。
func (s *sSysPackage) UpdateMenuIds(ctx context.Context, in *sysin.PackageMenuUpdateInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}

	// 套餐必须存在（软删过滤自动生效）
	exists, err := s.Model(ctx).WherePri(in.Id).Count()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if exists == 0 {
		return gerror.New("套餐不存在或已被删除")
	}

	menuIds := convert.UniqueSlice(in.MenuIds)

	// 校验菜单真实存在，并拒绝平台专属菜单（见上面设计约束）
	if len(menuIds) > 0 {
		cols := dao.AdminMenu.Columns()
		var rows []*struct {
			Id          int64
			Permissions string
			Name        string
		}
		if err = handler.Model(dao.AdminMenu.Ctx(ctx), &handler.Option{FilterAuth: false}).
			Fields(cols.Id, cols.Permissions, cols.Name).
			WhereIn(cols.Id, menuIds).
			Scan(&rows); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if len(rows) != len(menuIds) {
			return gerror.New("部分菜单不存在或已被删除，请刷新后重试")
		}
		// 统一复用含后代判定的安全分区：避免只校验直接节点而漏检平台专属菜单的后代按钮权限。
		safeIds, blockedIds, partErr := partitionPackageMenuSafety(ctx, menuIds)
		if partErr != nil {
			return partErr
		}
		if len(blockedIds) > 0 {
			blockedSet := make(map[int64]struct{}, len(blockedIds))
			for _, id := range blockedIds {
				blockedSet[id] = struct{}{}
			}
			names := make([]string, 0, len(blockedIds))
			for _, r := range rows {
				if _, ok := blockedSet[r.Id]; !ok {
					continue
				}
				label := r.Name
				if label == "" {
					label = r.Permissions
				}
				names = append(names, label)
			}
			if len(names) == 0 {
				names = append(names, "平台专属菜单")
			}
			return gerror.Newf("菜单「%s」为平台专属功能，不能纳入套餐授权", strings.Join(names, "、"))
		}
		menuIds = safeIds
	}

	return dao.SysPackageMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysPackageMenu.Columns()
		// 全量覆盖：先清空该套餐的授权行
		if _, e := tx.Model(dao.SysPackageMenu.Table()).Safe().Ctx(ctx).
			Where(cols.PackageId, in.Id).Delete(); e != nil {
			return gerror.Wrap(e, "保存套餐功能授权失败，请稍后重试！")
		}
		if len(menuIds) == 0 {
			return nil
		}
		list := make(g.List, 0, len(menuIds))
		for _, menuId := range menuIds {
			list = append(list, g.Map{
				cols.PackageId: in.Id,
				cols.MenuId:    menuId,
				cols.CreatedAt: gtime.Now(),
			})
		}
		if _, e := tx.Model(dao.SysPackageMenu.Table()).Safe().Ctx(ctx).Data(list).Insert(); e != nil {
			return gerror.Wrap(e, "保存套餐功能授权失败，请稍后重试！")
		}
		return nil
	})
}

// partitionPackageMenuSafety 过滤平台专属菜单及其后代，保留输入顺序并去重。
func partitionPackageMenuSafety(ctx context.Context, menuIds []int64) (safe []int64, blocked []int64, err error) {
	menuIds = convert.UniqueSlice(menuIds)
	safe = make([]int64, 0, len(menuIds))
	blocked = make([]int64, 0)
	if len(menuIds) == 0 {
		return safe, blocked, nil
	}
	cols := dao.AdminMenu.Columns()
	var menus []*entity.AdminMenu
	if err = handler.Model(dao.AdminMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(cols.Id, cols.Name, cols.Permissions, cols.Tree).Scan(&menus); err != nil {
		return nil, nil, gerror.Wrap(err, "校验套餐菜单安全范围失败")
	}
	blockedSet := make(map[int64]struct{})
	for _, menu := range menus {
		if consts.IsPlatformOnlyMenuName(menu.Name) || consts.IsPlatformOnlyMenuPermissions(menu.Permissions) {
			blockedSet[menu.Id] = struct{}{}
		}
	}
	for blockedId := range blockedSet {
		for _, menu := range menus {
			if menuInModuleTree(menu, blockedId) {
				blockedSet[menu.Id] = struct{}{}
			}
		}
	}
	for _, menuId := range menuIds {
		if _, ok := blockedSet[menuId]; ok {
			blocked = append(blocked, menuId)
			continue
		}
		safe = append(safe, menuId)
	}
	return safe, blocked, nil
}

// ModuleGroups 返回非平台域模块的可授权菜单子树。
func (s *sSysPackage) ModuleGroups(ctx context.Context) (list []*sysin.PackageModuleGroup, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	list = make([]*sysin.PackageModuleGroup, 0)
	menuTrees, err := loadModuleMenuTrees(ctx)
	if err != nil {
		return nil, err
	}
	for _, skeleton := range addons.GetSkeletons() {
		if skeleton.Scope == consts.ModuleScopePlatform || skeleton.MenuRoot == "" {
			continue
		}
		tree := menuTrees[skeleton.Name]
		if tree == nil {
			continue
		}
		safeMenuIds, _, err := partitionPackageMenuSafety(ctx, tree.MenuIds)
		if err != nil {
			return nil, err
		}
		list = append(list, &sysin.PackageModuleGroup{
			Name: skeleton.Name, Label: skeleton.Label, Version: skeleton.Version,
			Scope: skeleton.Scope, Brief: skeleton.Brief, RootMenuId: tree.RootMenuId, MenuIds: safeMenuIds,
		})
	}
	return list, nil
}

// SyncToTenants 将套餐菜单只增不减地同步至存量租户的 pid=0 根角色。
func (s *sSysPackage) SyncToTenants(ctx context.Context, in *sysin.PackageSyncTenantsInp) (res *sysin.PackageSyncTenantsModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	if contexts.IsImpersonating(ctx) || contexts.GetViewTenantId(ctx) > 0 {
		return nil, gerror.New("只读代管状态下不能同步套餐至存量租户")
	}
	if in.Id <= 0 {
		return nil, gerror.New("套餐ID不能为空")
	}
	var pkg *entity.SysPackage
	if err = s.Model(ctx).WherePri(in.Id).Where(dao.SysPackage.Columns().Status, consts.StatusEnabled).Scan(&pkg); err != nil {
		return nil, gerror.Wrap(err, "读取套餐失败")
	}
	if pkg == nil {
		return nil, gerror.New("套餐不存在、已删除或已停用")
	}
	res = &sysin.PackageSyncTenantsModel{PackageId: in.Id, DryRun: in.DryRun}

	packageMenuValues, err := handler.Model(dao.SysPackageMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(dao.SysPackageMenu.Columns().MenuId).Where(dao.SysPackageMenu.Columns().PackageId, in.Id).Array()
	if err != nil {
		return nil, gerror.Wrap(err, "读取套餐菜单授权失败")
	}
	packageMenuIds, _, err := partitionPackageMenuSafety(ctx, g.NewVar(packageMenuValues).Int64s())
	if err != nil {
		return nil, err
	}

	var tenants []*entity.SysTenant
	if err = handler.Model(dao.SysTenant.Ctx(ctx), handler.PlatformOpsOption()).
		Fields(dao.SysTenant.Columns().Id).
		Where(dao.SysTenant.Columns().PackageId, in.Id).
		WhereNull(dao.SysTenant.Columns().DeletedAt).Scan(&tenants); err != nil {
		return nil, gerror.Wrap(err, "读取套餐存量租户失败")
	}
	res.TenantCount = len(tenants)

	err = dao.AdminRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, tenant := range tenants {
			var role *entity.AdminRole
			roleErr := handler.Model(dao.AdminRole.Ctx(ctx), handler.PlatformOpsOption()).
				Where(dao.AdminRole.Columns().TenantId, tenant.Id).
				Where(dao.AdminRole.Columns().Pid, 0).
				Where(dao.AdminRole.Columns().Status, consts.StatusEnabled).
				OrderAsc(dao.AdminRole.Columns().Id).Limit(1).Scan(&role)
			if roleErr != nil {
				return gerror.Wrap(roleErr, "读取租户管理员根角色失败")
			}
			if role == nil {
				res.SkippedTenantCount++
				g.Log().Warningf(ctx, "套餐同步跳过：租户缺失启用的 pid=0 根角色 tenantId:%d packageId:%d", tenant.Id, in.Id)
				continue
			}
			res.RoleCount++
			existingValues, queryErr := handler.Model(dao.AdminRoleMenu.Ctx(ctx)).
				Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, role.Id).Array()
			if queryErr != nil {
				return gerror.Wrap(queryErr, "读取租户既有角色授权失败")
			}
			existing := make(map[int64]struct{})
			for _, menuId := range g.NewVar(existingValues).Int64s() {
				existing[menuId] = struct{}{}
			}
			toAdd := make([]int64, 0, len(packageMenuIds))
			for _, menuId := range packageMenuIds {
				if _, ok := existing[menuId]; !ok {
					toAdd = append(toAdd, menuId)
				}
			}
			res.AddedGrantCount += len(toAdd)
			if in.DryRun || len(toAdd) == 0 {
				continue
			}
			rows := make(g.List, 0, len(toAdd))
			for _, menuId := range toAdd {
				rows = append(rows, g.Map{dao.AdminRoleMenu.Columns().RoleId: role.Id, dao.AdminRoleMenu.Columns().MenuId: menuId})
			}
			if _, insertErr := handler.Model(dao.AdminRoleMenu.Ctx(ctx)).Data(rows).Insert(); insertErr != nil {
				return gerror.Wrap(insertErr, "写入租户增量角色授权失败")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !in.DryRun {
		if err = casbin.Refresh(ctx); err != nil {
			return nil, gerror.Wrap(err, "套餐已同步，但 Casbin 权限刷新失败")
		}
		global.PublishClusterSync(ctx, consts.ClusterSyncCasbin, nil)
	}
	return res, nil
}

// 确保 hgorm 被引用（共享表白名单登记在 hgorm 包内）
var _ = hgorm.IsSharedTable
