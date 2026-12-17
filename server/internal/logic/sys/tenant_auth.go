// Package sys 租户功能授权天花板（UPG-AUTH1）。
//
// 第一层权限模型：平台通过「租户功能授权」统一维护每个租户可用的业务模块、细粒度菜单与成员上限
// （hg_sys_tenant_menu + hg_sys_tenant.member_limit / auth_initialized）；
// 第二层权限模型（租户角色授权）的全部读写入口都必须受该天花板约束。
package sys

import (
	"context"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/convert"
	"hotgo/utility/tree"
)

const tenantAuthGuardAction = "租户功能授权"

// tenantAuthIsPlatform 判断当前调用者是否为平台身份（fail-closed）。
func tenantAuthIsPlatform(ctx context.Context) bool {
	user := contexts.GetUser(ctx)
	return user != nil && user.TenantId == consts.PlatformTenantId && user.DeptType == consts.DeptTypeCompany
}

// tenantAuthMenuIsPlatformOnly 判断菜单自身是否命中平台专属菜单名或权限前缀。
func tenantAuthMenuIsPlatformOnly(m *entity.AdminMenu) bool {
	if m == nil {
		return false
	}
	return consts.IsPlatformOnlyMenuName(m.Name) || consts.IsPlatformOnlyMenuPermissions(m.Permissions)
}

// tenantAuthGrantableMenuSet 按与 FilterTenantGrantableMenus 同源规则推导所有可授权菜单 ID：
//  1. 仅保留从根节点（pid==0）可达且整条祖先链均为启用（status==1）的菜单；
//  2. 剔除所有平台专属菜单及其全部后代；
//  3. 自底向上裁剪无剩余子节点的空目录（type==1）。
func tenantAuthGrantableMenuSet(menus []*entity.AdminMenu) map[int64]struct{} {
	childrenByPid := make(map[int64][]*entity.AdminMenu, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		childrenByPid[m.Pid] = append(childrenByPid[m.Pid], m)
	}
	grantable := make(map[int64]struct{}, len(menus))
	visited := make(map[int64]struct{}, len(menus))
	var walk func(node *entity.AdminMenu) bool
	walk = func(node *entity.AdminMenu) bool {
		if node == nil {
			return false
		}
		if _, seen := visited[node.Id]; seen {
			_, ok := grantable[node.Id]
			return ok
		}
		visited[node.Id] = struct{}{}
		if node.Status != consts.StatusEnabled || tenantAuthMenuIsPlatformOnly(node) {
			return false
		}
		keptChild := false
		for _, child := range childrenByPid[node.Id] {
			if walk(child) {
				keptChild = true
			}
		}
		if node.Type == 1 && !keptChild {
			return false
		}
		grantable[node.Id] = struct{}{}
		return true
	}
	for _, root := range childrenByPid[0] {
		walk(root)
	}
	return grantable
}

// tenantAuthCatalog 租户可授权目录：业务模块分组 + 基础系统能力菜单。
type tenantAuthCatalog struct {
	Groups      []*sysin.TenantAuthModuleGroup
	BaseMenuIds []int64
}

// loadTenantAuthCatalog 一次性装载菜单与插件骨架并构造目录（供授权抽屉/列表聚合复用，零 N+1）。
func loadTenantAuthCatalog(ctx context.Context) (*tenantAuthCatalog, error) {
	menuCols := dao.AdminMenu.Columns()
	var menus []*entity.AdminMenu
	if err := handler.Model(dao.AdminMenu.Ctx(ctx), tenantOpsSharedOption()).
		Fields(menuCols.Id, menuCols.Pid, menuCols.Type, menuCols.Name, menuCols.Title, menuCols.Permissions, menuCols.Tree, menuCols.Status).
		OrderAsc(menuCols.Id).Scan(&menus); err != nil {
		return nil, gerror.Wrap(err, "读取租户可授权菜单目录失败")
	}
	grantable := tenantAuthGrantableMenuSet(menus)

	rootByName := make(map[string]*entity.AdminMenu)
	for _, m := range menus {
		if m == nil || m.Name == "" {
			continue
		}
		if _, exists := rootByName[m.Name]; !exists {
			rootByName[m.Name] = m
		}
	}

	groups := make([]*sysin.TenantAuthModuleGroup, 0)
	moduleMenuSet := make(map[int64]struct{})
	for _, skeleton := range addons.GetSkeletons() {
		if skeleton == nil || skeleton.Scope == consts.ModuleScopePlatform || skeleton.MenuRoot == "" {
			continue
		}
		root := rootByName[skeleton.MenuRoot]
		if root == nil {
			continue
		}
		ids := make([]int64, 0)
		for _, m := range menus {
			if m == nil {
				continue
			}
			if _, ok := grantable[m.Id]; !ok {
				continue
			}
			if menuInModuleTree(m, root.Id) {
				ids = append(ids, m.Id)
			}
		}
		if len(ids) == 0 {
			continue
		}
		for _, id := range ids {
			moduleMenuSet[id] = struct{}{}
		}
		groups = append(groups, &sysin.TenantAuthModuleGroup{
			Name:       skeleton.Name,
			Label:      skeleton.Label,
			Version:    skeleton.Version,
			Scope:      skeleton.Scope,
			Brief:      skeleton.Brief,
			Enabled:    addons.IsModuleEnabled(ctx, skeleton.Name),
			RootMenuId: root.Id,
			MenuIds:    ids,
		})
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].Name < groups[j].Name
	})

	// 基础系统能力：启用、非平台专属、且不属于任何业务插件（含未注册 addon_* 根菜单）的菜单。
	nonBase := make(map[int64]struct{}, len(moduleMenuSet))
	for id := range moduleMenuSet {
		nonBase[id] = struct{}{}
	}
	addonRoots := make(map[int64]struct{})
	for _, m := range menus {
		if m == nil {
			continue
		}
		if m.Name == "generateDemo" || strings.HasPrefix(m.Name, "addon_") {
			addonRoots[m.Id] = struct{}{}
			nonBase[m.Id] = struct{}{}
		}
	}
	for _, m := range menus {
		if m == nil {
			continue
		}
		if _, skip := nonBase[m.Id]; skip {
			continue
		}
		for _, anc := range tree.GetIds(m.Tree) {
			if _, ok := addonRoots[anc]; ok {
				nonBase[m.Id] = struct{}{}
				break
			}
		}
	}
	baseIds := make([]int64, 0)
	for _, m := range menus {
		if m == nil {
			continue
		}
		if _, ok := grantable[m.Id]; !ok {
			continue
		}
		if _, skip := nonBase[m.Id]; skip {
			continue
		}
		baseIds = append(baseIds, m.Id)
	}
	return &tenantAuthCatalog{Groups: groups, BaseMenuIds: baseIds}, nil
}

// tenantAuthModuleHits 根据已授权菜单集合推导命中的业务模块（按模块 Name 稳定排序）。
func tenantAuthModuleHits(catalog *tenantAuthCatalog, menuSet map[int64]struct{}) (hits []string, labels []string) {
	hits = make([]string, 0)
	labels = make([]string, 0)
	if catalog == nil {
		return
	}
	for _, group := range catalog.Groups {
		matched := false
		for _, menuId := range group.MenuIds {
			if _, ok := menuSet[menuId]; ok {
				matched = true
				break
			}
		}
		if matched {
			hits = append(hits, group.Name)
			labels = append(labels, group.Label)
		}
	}
	return
}

// tenantAuthMenuLabels 解析菜单 ID 列表为可读名称（name → permissions → title → #id）。
func tenantAuthMenuLabels(ctx context.Context, ids []int64) []string {
	if len(ids) == 0 {
		return nil
	}
	cols := dao.AdminMenu.Columns()
	rows, err := handler.Model(dao.AdminMenu.Ctx(ctx), tenantOpsSharedOption()).
		Fields(cols.Id, cols.Name, cols.Permissions, cols.Title).
		WhereIn(cols.Id, ids).All()
	if err != nil {
		return nil
	}
	byId := make(map[int64]string, len(rows))
	for _, r := range rows {
		id := r[cols.Id].Int64()
		label := r[cols.Name].String()
		if label == "" {
			label = r[cols.Permissions].String()
		}
		if label == "" {
			label = r[cols.Title].String()
		}
		if label == "" {
			label = "#" + g.NewVar(id).String()
		}
		byId[id] = label
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if label, ok := byId[id]; ok {
			out = append(out, label)
		} else {
			out = append(out, "#"+g.NewVar(id).String())
		}
	}
	return out
}

// tenantAuthMenuModel 按调用身份选择正确的租户菜单授权表访问入口。
//   - 平台身份（含被授权 /tenant/auth 的非超管平台运维员）：SkipFilterTenant + 显式绑定目标 tenantId，
//     避免 PlatformOpsOption 对非 super 平台成员注入 tenant_id=0 导致空集误删；
//   - 租户身份：FilterAuth=false + FilterTenant 自动收敛本租户。
func (s *sSysTenant) tenantAuthMenuModel(ctx context.Context, tenantId int64) *gdb.Model {
	cols := dao.SysTenantMenu.Columns()
	if tenantAuthIsPlatform(ctx) {
		return handler.Model(dao.SysTenantMenu.Ctx(ctx), tenantOpsSharedOption()).
			Where(cols.TenantId, tenantId)
	}
	return handler.Model(dao.SysTenantMenu.Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where(cols.TenantId, contexts.GetTenantId(ctx))
}

// GetTenantAllowedMenuIds 读取租户功能授权天花板。
//   - auth_initialized == 1：严格以 hg_sys_tenant_menu 为天花板（0 行也代表已收回全部菜单）；
//   - auth_initialized == 0：仅旧单测裸 SQL 构造的临时租户，退回既有行为（enforced=false）。
func (s *sSysTenant) GetTenantAllowedMenuIds(ctx context.Context, tenantId int64) (allowed map[int64]struct{}, enforced bool, err error) {
	if tenantId <= 0 {
		return nil, false, nil
	}
	if !tenantAuthIsPlatform(ctx) {
		own := contexts.GetTenantId(ctx)
		if own <= 0 {
			return nil, false, nil
		}
		// 租户身份忽略客户端传入的 tenantId，强制使用自身租户
		tenantId = own
	}
	tcols := dao.SysTenant.Columns()
	var tenant *entity.SysTenant
	if err = s.Model(ctx).
		Fields(tcols.Id, tcols.AuthInitialized).
		WherePri(tenantId).Scan(&tenant); err != nil {
		return nil, false, gerror.Wrap(err, consts.ErrorORM)
	}
	if tenant == nil || tenant.AuthInitialized != 1 {
		return nil, false, nil
	}
	values, err := s.tenantAuthMenuModel(ctx, tenantId).
		Fields(dao.SysTenantMenu.Columns().MenuId).Array()
	if err != nil {
		return nil, false, gerror.Wrap(err, consts.ErrorORM)
	}
	allowed = make(map[int64]struct{}, len(values))
	for _, v := range values {
		if id := v.Int64(); id > 0 {
			allowed[id] = struct{}{}
		}
	}
	return allowed, true, nil
}

// AssertTenantMemberLimit 成员数上限硬校验：新增/恢复成员时在事务内调用。
func (s *sSysTenant) AssertTenantMemberLimit(ctx context.Context, tenantId int64) error {
	if !tenantAuthIsPlatform(ctx) {
		own := contexts.GetTenantId(ctx)
		if own <= 0 {
			return nil
		}
		tenantId = own
	}
	if tenantId <= 0 {
		return nil
	}
	tcols := dao.SysTenant.Columns()
	tenantQuery := s.Model(ctx).Fields(tcols.Id, tcols.MemberLimit).WherePri(tenantId)
	// 在 PG/MySQL 事务中锁定目标租户行，串行化同租户并发新增/恢复成员，防止 TOCTOU 突破成员上限
	dbType := dao.SysTenant.DB().GetConfig().Type
	if dbType == consts.DBMysql || dbType == consts.DBPgsql {
		tenantQuery = tenantQuery.LockUpdate()
	}
	var tenant *entity.SysTenant
	if err := tenantQuery.Scan(&tenant); err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if tenant == nil || tenant.MemberLimit <= 0 {
		return nil
	}
	mcols := dao.AdminMember.Columns()
	count, err := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
		Where(mcols.TenantId, tenantId).
		WhereNull(mcols.DeletedAt).
		Count()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if count >= tenant.MemberLimit {
		return gerror.Newf("该租户成员数已达上限（%d/%d），请先在租户功能授权中调大上限", count, tenant.MemberLimit)
	}
	return nil
}

// TenantAuthModuleGroups 返回所有非平台域可授权业务模块分组与基础系统能力菜单。
func (s *sSysTenant) TenantAuthModuleGroups(ctx context.Context) (res *sysin.TenantAuthModuleGroupsModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantAuthGuardAction); err != nil {
		return nil, err
	}
	catalog, err := loadTenantAuthCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return &sysin.TenantAuthModuleGroupsModel{
		List:        catalog.Groups,
		BaseMenuIds: catalog.BaseMenuIds,
	}, nil
}

// TenantAuthGet 返回目标租户当前已授权的菜单、成员上限与命中模块。
func (s *sSysTenant) TenantAuthGet(ctx context.Context, in *sysin.TenantAuthGetInp) (res *sysin.TenantAuthGetModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantAuthGuardAction); err != nil {
		return nil, err
	}
	if in == nil || in.TenantId <= 0 {
		return nil, gerror.New("租户ID不能为空")
	}
	tenant, err := s.tenantOpsEnsureTenant(ctx, in.TenantId)
	if err != nil {
		return nil, err
	}
	values, err := s.tenantAuthMenuModel(ctx, in.TenantId).
		Fields(dao.SysTenantMenu.Columns().MenuId).
		OrderAsc(dao.SysTenantMenu.Columns().MenuId).Array()
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	menuIds := make([]int64, 0, len(values))
	menuSet := make(map[int64]struct{}, len(values))
	for _, v := range values {
		id := v.Int64()
		if id <= 0 {
			continue
		}
		menuIds = append(menuIds, id)
		menuSet[id] = struct{}{}
	}
	catalog, err := loadTenantAuthCatalog(ctx)
	if err != nil {
		return nil, err
	}
	enabledModules, _ := tenantAuthModuleHits(catalog, menuSet)
	mcols := dao.AdminMember.Columns()
	memberCount, err := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
		Where(mcols.TenantId, in.TenantId).
		WhereNull(mcols.DeletedAt).
		Count()
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	return &sysin.TenantAuthGetModel{
		MenuIds:        menuIds,
		MemberLimit:    tenant.MemberLimit,
		MemberCount:    memberCount,
		EnabledModules: enabledModules,
	}, nil
}

// TenantAuthUpdate 保存目标租户功能授权（全量覆盖 + 事务内级联裁剪全部角色授权 + 刷新 Casbin）。
func (s *sSysTenant) TenantAuthUpdate(ctx context.Context, in *sysin.TenantAuthUpdateInp) (res *sysin.TenantAuthUpdateModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantAuthGuardAction); err != nil {
		return nil, err
	}
	if contexts.IsImpersonating(ctx) || contexts.GetViewTenantId(ctx) > 0 {
		return nil, gerror.New("只读代管状态下不能修改租户功能授权")
	}
	if in == nil || in.TenantId <= 0 {
		return nil, gerror.New("租户ID不能为空")
	}
	if in.MemberLimit != nil && *in.MemberLimit < 0 {
		return nil, gerror.New("成员数上限不能为负")
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return nil, err
	}

	menuIds := convert.UniqueSlice(in.MenuIds)
	for _, id := range menuIds {
		if id <= 0 {
			return nil, gerror.New("菜单ID不合法")
		}
	}
	if len(menuIds) > 0 {
		mcols := dao.AdminMenu.Columns()
		n, e := handler.Model(dao.AdminMenu.Ctx(ctx), tenantOpsSharedOption()).
			WhereIn(mcols.Id, menuIds).Count()
		if e != nil {
			return nil, gerror.Wrap(e, consts.ErrorORM)
		}
		if n != len(menuIds) {
			return nil, gerror.New("部分菜单不存在或已被删除，请刷新后重试")
		}
		safe, blocked, e := partitionPackageMenuSafety(ctx, menuIds)
		if e != nil {
			return nil, e
		}
		if len(blocked) > 0 {
			labels := tenantAuthMenuLabels(ctx, blocked)
			if len(labels) == 0 {
				labels = []string{"平台专属菜单"}
			}
			return nil, gerror.Newf("租户功能授权不能包含平台专属菜单或权限：%s", strings.Join(labels, "、"))
		}
		menuIds = safe
	}

	txCols := dao.SysTenant.Columns()
	tmCols := dao.SysTenantMenu.Columns()
	roleCols := dao.AdminRole.Columns()
	rmCols := dao.AdminRoleMenu.Columns()

	var (
		prunedRoleCount  int
		prunedMenuCount  int
		addedToRootCount int
	)
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 0. 锁定目标租户行并读取更新前天花板，用于计算真正「新增」到天花板的菜单差集
		tenantLockQuery := tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			Fields(txCols.Id, txCols.AuthInitialized).
			WherePri(in.TenantId)
		dbType := dao.SysTenant.DB().GetConfig().Type
		if dbType == consts.DBMysql || dbType == consts.DBPgsql {
			tenantLockQuery = tenantLockQuery.LockUpdate()
		}
		var lockedTenant *entity.SysTenant
		if e := tenantLockQuery.Scan(&lockedTenant); e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		prevAuthInit := 0
		if lockedTenant != nil {
			prevAuthInit = lockedTenant.AuthInitialized
		}
		prevValues, e := tx.Model(dao.SysTenantMenu.Table()).Safe().Ctx(ctx).
			Fields(tmCols.MenuId).
			Where(tmCols.TenantId, in.TenantId).Array()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		prevSet := make(map[int64]struct{}, len(prevValues))
		for _, v := range prevValues {
			if id := v.Int64(); id > 0 {
				prevSet[id] = struct{}{}
			}
		}

		// 1. 全量替换租户功能授权天花板
		if _, e := tx.Model(dao.SysTenantMenu.Table()).Safe().Ctx(ctx).
			Where(tmCols.TenantId, in.TenantId).Delete(); e != nil {
			return gerror.Wrap(e, "保存租户功能授权失败，请稍后重试！")
		}
		if len(menuIds) > 0 {
			list := make(g.List, 0, len(menuIds))
			for _, menuId := range menuIds {
				list = append(list, g.Map{
					tmCols.TenantId:  in.TenantId,
					tmCols.MenuId:    menuId,
					tmCols.CreatedAt: gtime.Now(),
				})
			}
			if _, e := tx.Model(dao.SysTenantMenu.Table()).Safe().Ctx(ctx).Data(list).Insert(); e != nil {
				return gerror.Wrap(e, "保存租户功能授权失败，请稍后重试！")
			}
		}

		// 2. 更新租户成员上限 / 授权初始化标记
		tenantData := g.Map{
			txCols.AuthInitialized: 1,
			txCols.UpdatedAt:       gtime.Now(),
		}
		if in.MemberLimit != nil {
			tenantData[txCols.MemberLimit] = *in.MemberLimit
		}
		if _, e := tx.Model(dao.SysTenant.Table()).Safe().Ctx(ctx).
			WherePri(in.TenantId).Data(tenantData).Update(); e != nil {
			return gerror.Wrap(e, "更新租户功能授权配置失败，请稍后重试！")
		}

		// 3. 硬回收：事务内级联裁剪该租户全部角色超过新天花板的授权
		roleValues, e := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
			Fields(roleCols.Id).Where(roleCols.TenantId, in.TenantId).Array()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		roleIds := g.NewVar(roleValues).Int64s()
		newSet := make(map[int64]struct{}, len(menuIds))
		for _, id := range menuIds {
			newSet[id] = struct{}{}
		}
		if len(roleIds) > 0 {
			type roleMenuRow struct {
				RoleId int64 `orm:"role_id"`
				MenuId int64 `orm:"menu_id"`
			}
			var rows []*roleMenuRow
			if e = tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).
				Fields(rmCols.RoleId, rmCols.MenuId).
				WhereIn(rmCols.RoleId, roleIds).Scan(&rows); e != nil {
				return gerror.Wrap(e, consts.ErrorORM)
			}
			removedRoles := make(map[int64]struct{})
			for _, row := range rows {
				if row == nil {
					continue
				}
				if _, ok := newSet[row.MenuId]; ok {
					continue
				}
				prunedMenuCount++
				removedRoles[row.RoleId] = struct{}{}
			}
			prunedRoleCount = len(removedRoles)
			if prunedMenuCount > 0 {
				del := tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).
					WhereIn(rmCols.RoleId, roleIds)
				if len(menuIds) > 0 {
					del = del.WhereNotIn(rmCols.MenuId, menuIds)
				}
				if _, e = del.Delete(); e != nil {
					return gerror.Wrap(e, "回收角色菜单权限失败，请稍后重试！")
				}
			}
		}

		// 4. 新增同步：仅将本次新加入天花板的菜单（首次初始化时取全量）幂等追加到租户 pid=0 的启用根角色，
		//    避免把根角色此前主动取消勾选的菜单静默复活。
		if in.SyncRootRole && len(menuIds) > 0 {
			syncIds := make([]int64, 0, len(menuIds))
			if prevAuthInit == 0 {
				syncIds = menuIds
			} else {
				for _, menuId := range menuIds {
					if _, existed := prevSet[menuId]; !existed {
						syncIds = append(syncIds, menuId)
					}
				}
			}
			if len(syncIds) > 0 {
				rootValues, e := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
					Fields(roleCols.Id).
					Where(roleCols.TenantId, in.TenantId).
					Where(roleCols.Pid, 0).
					Where(roleCols.Status, consts.StatusEnabled).Array()
				if e != nil {
					return gerror.Wrap(e, consts.ErrorORM)
				}
				rootRoleIds := g.NewVar(rootValues).Int64s()
				for _, rootRoleId := range rootRoleIds {
					existingValues, e := tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).
						Fields(rmCols.MenuId).
						Where(rmCols.RoleId, rootRoleId).Array()
					if e != nil {
						return gerror.Wrap(e, consts.ErrorORM)
					}
					existing := make(map[int64]struct{}, len(existingValues))
					for _, v := range existingValues {
						existing[v.Int64()] = struct{}{}
					}
					addList := make(g.List, 0)
					for _, menuId := range syncIds {
						if _, ok := existing[menuId]; ok {
							continue
						}
						addList = append(addList, g.Map{
							rmCols.RoleId: rootRoleId,
							rmCols.MenuId: menuId,
						})
					}
					if len(addList) == 0 {
						continue
					}
					if _, e = tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).Data(addList).Insert(); e != nil {
						return gerror.Wrap(e, "同步根角色菜单权限失败，请稍后重试！")
					}
					addedToRootCount += len(addList)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err = global.RefreshCasbinCluster(ctx); err != nil {
		return nil, gerror.Wrap(err, "租户功能授权已保存，但权限刷新失败，请稍后重试或联系管理员")
	}
	return &sysin.TenantAuthUpdateModel{
		MenuCount:        len(menuIds),
		PrunedRoleCount:  prunedRoleCount,
		PrunedMenuCount:  prunedMenuCount,
		AddedToRootCount: addedToRootCount,
	}, nil
}

// fillTenantAuthListStats 批量聚合租户功能授权统计（菜单数/模块数/模块名，零 N+1）。
func fillTenantAuthListStats(ctx context.Context, list []*sysin.TenantListModel) {
	if len(list) == 0 {
		return
	}
	ids := make([]int64, 0, len(list))
	for _, v := range list {
		if v != nil && v.Id > 0 {
			ids = append(ids, v.Id)
		}
		if v != nil {
			v.ModuleNames = []string{}
			v.ModuleCount = 0
			v.MenuCount = 0
		}
	}
	if len(ids) == 0 {
		return
	}
	ids = convert.UniqueSlice(ids)
	catalog, err := loadTenantAuthCatalog(ctx)
	if err != nil {
		return
	}

	type tenantMenuRow struct {
		TenantId int64 `orm:"tenant_id"`
		MenuId   int64 `orm:"menu_id"`
	}
	cols := dao.SysTenantMenu.Columns()
	var rows []*tenantMenuRow
	if err := handler.Model(dao.SysTenantMenu.Ctx(ctx), tenantOpsSharedOption()).
		Fields(cols.TenantId, cols.MenuId).
		WhereIn(cols.TenantId, ids).Scan(&rows); err != nil {
		return
	}
	byTenant := make(map[int64]map[int64]struct{}, len(ids))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if byTenant[row.TenantId] == nil {
			byTenant[row.TenantId] = make(map[int64]struct{})
		}
		byTenant[row.TenantId][row.MenuId] = struct{}{}
	}
	for _, v := range list {
		if v == nil {
			continue
		}
		set := byTenant[v.Id]
		v.MenuCount = len(set)
		_, labels := tenantAuthModuleHits(catalog, set)
		v.ModuleCount = len(labels)
		if labels != nil {
			v.ModuleNames = labels
		}
	}
}

// fillTenantAuthViewStats 单租户聚合功能授权统计（TenantView 用）。
func fillTenantAuthViewStats(ctx context.Context, res *sysin.TenantViewModel) {
	if res == nil || res.Id <= 0 {
		return
	}
	res.ModuleNames = []string{}
	res.ModuleCount = 0
	res.MenuCount = 0
	catalog, err := loadTenantAuthCatalog(ctx)
	if err != nil {
		return
	}
	values, err := handler.Model(dao.SysTenantMenu.Ctx(ctx), tenantOpsSharedOption()).
		Fields(dao.SysTenantMenu.Columns().MenuId).
		Where(dao.SysTenantMenu.Columns().TenantId, res.Id).Array()
	if err != nil {
		return
	}
	set := make(map[int64]struct{}, len(values))
	for _, v := range values {
		set[v.Int64()] = struct{}{}
	}
	res.MenuCount = len(set)
	_, labels := tenantAuthModuleHits(catalog, set)
	res.ModuleCount = len(labels)
	if labels != nil {
		res.ModuleNames = labels
	}
}
