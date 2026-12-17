// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"fmt"
	"hotgo/api/admin/role"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/validate"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
)

type sAdminMenu struct{}

func NewAdminMenu() *sAdminMenu {
	return &sAdminMenu{}
}

func init() {
	service.RegisterAdminMenu(NewAdminMenu())
}

// Model Orm模型
func (s *sAdminMenu) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.AdminMenu.Ctx(ctx), option...)
}

// Delete 删除
func (s *sAdminMenu) Delete(ctx context.Context, in *adminin.MenuDeleteInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "菜单管理"); err != nil {
		return
	}
	exist, err := dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Pid, in.Id).One()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	if !exist.IsEmpty() {
		return gerror.New("请先删除该菜单下的所有菜单！")
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 关联行批量删除：0 行合法（该菜单未被任何角色引用）；主表删除在下文用 AssertAffected 兜底。
		if _, err = dao.AdminRoleMenu.Ctx(ctx).Where(dao.AdminRoleMenu.Columns().MenuId, in.Id).Delete(); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		n, e := dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Id, in.Id).Delete()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		return hgorm.AssertAffected(n, "菜单不存在或已被删除")
	})
	if err != nil {
		return
	}
	// 事务提交后再刷新，事务内查库读不到未提交的删除
	if err = global.RefreshCasbinCluster(ctx); err != nil {
		return gerror.Wrap(err, "数据已删除，但权限刷新失败，请联系管理员")
	}
	return
}

// VerifyUnique 验证菜单唯一属性
func (s *sAdminMenu) VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error) {
	if in.Where == nil {
		return
	}

	cols := dao.AdminMenu.Columns()
	msgMap := g.MapStrStr{
		cols.Name:  "菜单编码已存在，请换一个",
		cols.Title: "菜单名称已存在，请换一个",
	}

	for k, v := range in.Where {
		if v == "" {
			continue
		}
		message, ok := msgMap[k]
		if !ok {
			err = gerror.Newf("字段 [ %v ] 未配置唯一属性验证", k)
			return
		}
		if err = hgorm.IsUnique(ctx, &dao.AdminMenu, g.Map{k: v}, message, in.Id); err != nil {
			return
		}
	}
	return
}

// Edit 修改/新增
func (s *sAdminMenu) Edit(ctx context.Context, in *adminin.MenuEditInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "菜单管理"); err != nil {
		return
	}
	// 验证唯一性
	err = s.VerifyUnique(ctx, &adminin.VerifyUniqueInp{
		Id: in.Id,
		Where: g.Map{
			dao.AdminMenu.Columns().Title: in.Title,
			dao.AdminMenu.Columns().Name:  in.Name,
		},
	})
	if err != nil {
		return
	}

	if (in.Type == 1 || in.Type == 2) && len(in.Component) == 0 {
		err = gerror.Newf("请先设置目录组件/路径")
		return
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		in.Pid, in.Level, in.Tree, err = hgorm.AutoUpdateTree(ctx, &dao.AdminMenu, in.Id, in.Pid)
		if err != nil {
			return err
		}

		if in.Id > 0 {
			n, e := dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Id, in.Id).Data(in).Update()
			if e != nil {
				return gerror.Wrap(e, "修改菜单失败！")
			}
			if e = hgorm.AssertAffected(n, "菜单不存在或已被删除"); e != nil {
				return e
			}
		} else {
			if _, err = dao.AdminMenu.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
				err = gerror.Wrap(err, "新增菜单失败！")
				return err
			}
		}
		return nil
	})
	if err != nil {
		return
	}
	// 事务提交后再刷新，事务内查库读不到未提交的修改
	if err = global.RefreshCasbinCluster(ctx); err != nil {
		return gerror.Wrap(err, "数据已保存，但权限刷新失败，请稍后重试保存或联系管理员")
	}
	return
}

// List 获取菜单列表
func (s *sAdminMenu) List(ctx context.Context, in *adminin.MenuListInp) (res *adminin.MenuListModel, err error) {
	// 菜单树是平台统一维护的共享数据，租户不得读取全量结构（会暴露平台专属功能）。
	// 租户侧通过 GetMenuList / LoginPermissions 拿自己被授权的子树。
	if err = hgorm.RequirePlatformIdentity(ctx, "菜单管理"); err != nil {
		return
	}
	var models []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Order("sort asc,id desc").Scan(&models); err != nil {
		return
	}

	scopeMap := ClassifyMenuPlaneScope(models)
	tree := s.treeList(0, models, scopeMap)
	if scope := strings.TrimSpace(in.PlaneScope); scope != "" {
		tree = filterMenuTreeByPlaneScope(tree, scope)
	}

	res = new(adminin.MenuListModel)
	res.List = tree
	return
}

// genNaiveMenus 生成NaiveUI菜单格式
func (s *sAdminMenu) genNaiveMenus(menus []*adminin.MenuRouteSummary) (sources []*adminin.MenuRoute) {
	for _, men := range menus {
		var source = new(adminin.MenuRoute)
		source.Name = men.Name
		source.Path = men.Path
		source.Redirect = men.Redirect
		source.Component = men.Component
		source.Meta = &adminin.MenuRouteMeta{
			Title:      men.Title,
			Icon:       men.Icon,
			KeepAlive:  men.KeepAlive == 1,
			Hidden:     men.Hidden == 1,
			Sort:       men.Sort,
			AlwaysShow: men.AlwaysShow == 1,
			ActiveMenu: men.ActiveMenu,
			IsRoot:     men.IsRoot == 1,
			FrameSrc:   men.FrameSrc,
			//Permissions: men.Permissions,
			Affix: men.Affix == 1,
			Type:  men.Type,
		}
		if len(men.Children) > 0 {
			source.Children = append(source.Children, s.genNaiveMenus(men.Children)...)
		}
		sources = append(sources, source)
	}
	return
}

// getChildrenList 生成菜单树
func (s *sAdminMenu) getChildrenList(menu *adminin.MenuRouteSummary, treeMap map[string][]*adminin.MenuRouteSummary) (err error) {
	menu.Children = treeMap[gconv.String(menu.Id)]
	for i := 0; i < len(menu.Children); i++ {
		if err = s.getChildrenList(menu.Children[i], treeMap); err != nil {
			return
		}
	}
	return
}

// productHiddenMenuNames 生产环境自动隐藏的开发/示例菜单标识（按子项 name 精准隐藏，
// 使运维监控与开发工具合并在「系统运维」下时，生产仍保留运维能力且自动收起开发工具）。
var productHiddenMenuNames = []string{
	"Develops",
	"doc",
	"develop_code",
	"develop_code_deploy",
	"develop_ai_code",
	"apidocs",
	"generateDemo",
}

// filterPlaneMenus 以菜单登记的归属域和 tree 关系剔除另一侧页面。
// 平台超管绕过角色菜单过滤，因此这一步不能只靠 role_menu 授权。
func filterPlaneMenus(allMenus []*adminin.MenuRouteSummary, platform bool) []*adminin.MenuRouteSummary {
	blocked := make(map[int64]struct{})
	tenantRoots := tenantOnlyRootNames()
	for _, menu := range allMenus {
		platformOnly := consts.IsPlatformOnlyMenuName(menu.Name) || consts.IsPlatformOnlyPermission(menu.Permissions)
		_, isTenantRoot := tenantRoots[menu.Name]
		// 插件租户域根菜单统一约定 addon_<name> 命名；测试进程未必加载插件注册表，
		// 以命名约定兜底识别租户专属根菜单（须排除显式登记的平台专属模块），平台超管菜单树不展示租户业务入口。
		isTenantPluginRoot := strings.HasPrefix(menu.Name, "addon_") && !platformOnly
		if platform && (menu.Name == "generateDemo" || isTenantRoot || isTenantPluginRoot) {
			blocked[menu.Id] = struct{}{}
			continue
		}
		if !platform && platformOnly {
			blocked[menu.Id] = struct{}{}
		}
	}
	menus := make([]*adminin.MenuRouteSummary, 0, len(allMenus))
	for _, menu := range allMenus {
		skip := false
		for id := range blocked {
			if menu.Id == id || strings.Contains(menu.Tree, fmt.Sprintf("tr_%d ", id)) {
				skip = true
				break
			}
		}
		if !skip {
			menus = append(menus, menu)
		}
	}
	return menus
}

func filterProductMenus(allMenus []*adminin.MenuRouteSummary, isProduct bool) []*adminin.MenuRouteSummary {
	if !isProduct {
		return allMenus
	}

	menus := make([]*adminin.MenuRouteSummary, 0, len(allMenus))
	for _, menu := range allMenus {
		if !validate.InSlice(productHiddenMenuNames, menu.Name) {
			menus = append(menus, menu)
		}
	}
	return menus
}

// GetMenuList 获取菜单列表
func (s *sAdminMenu) GetMenuList(ctx context.Context, memberId int64) (res *role.DynamicRes, err error) {
	var (
		allMenus []*adminin.MenuRouteSummary
		menus    []*adminin.MenuRouteSummary
		treeMap  = make(map[string][]*adminin.MenuRouteSummary)
		mod      = dao.AdminMenu.Ctx(ctx).Where(dao.AdminMenu.Columns().Status, consts.StatusEnabled).WhereIn(dao.AdminMenu.Columns().Type, []int{1, 2})
	)

	// 非超管验证允许的菜单列表
	if !service.AdminMember().VerifySuperId(ctx, memberId) {
		menuIds, err := dao.AdminRoleMenu.Ctx(ctx).Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		if len(menuIds) > 0 {
			pidList, err := dao.AdminMenu.Ctx(ctx).Fields(dao.AdminMenu.Columns().Pid).WhereIn(dao.AdminMenu.Columns().Id, menuIds).Group("pid").Array()
			if err != nil {
				return nil, err
			}
			if len(pidList) > 0 {
				menuIds = append(pidList, menuIds...)
			}
		}
		mod = mod.Where(dao.AdminMenu.Columns().Id, menuIds)
	}

	if err = mod.Order(dao.AdminMenu.Columns().Sort, dao.AdminMenu.Columns().Id, "desc").Scan(&allMenus); err != nil || len(allMenus) == 0 {
		return
	}

	allMenus = filterPlaneMenus(allMenus, contexts.IsPlatform(ctx))
	// 生产环境按菜单标识精准隐藏开发/示例子项，保留同级的运维能力。
	allMenus = filterProductMenus(allMenus, gmode.IsProduct())

	for _, v := range allMenus {
		treeMap[gconv.String(v.Pid)] = append(treeMap[gconv.String(v.Pid)], v)
	}

	menus = treeMap["0"]
	for i := 0; i < len(menus); i++ {
		err = s.getChildrenList(menus[i], treeMap)
	}

	res = new(role.DynamicRes)
	res.List = append(res.List, s.genNaiveMenus(menus)...)
	return
}

// LoginPermissions 获取登录成功后的细粒度权限
func (s *sAdminMenu) LoginPermissions(ctx context.Context, memberId int64) (lists adminin.MemberLoginPermissions, err error) {
	type Permissions struct {
		Permissions string `json:"permissions"`
	}

	var (
		allPermissions []*Permissions
		mod            = dao.AdminMenu.Ctx(ctx).Fields(dao.AdminMenu.Columns().Permissions).
				Where(dao.AdminMenu.Columns().Status, consts.StatusEnabled).
				WhereNot(dao.AdminMenu.Columns().Permissions, "")
	)

	// 非超管验证允许的菜单列表
	if !service.AdminMember().VerifySuperId(ctx, memberId) {
		menuIds, err := dao.AdminRoleMenu.Ctx(ctx).Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		mod = mod.Where("id", menuIds)
	}

	if err = mod.Scan(&allPermissions); err != nil {
		return
	}

	// 无权限
	if len(allPermissions) == 0 {
		lists = append(lists, "value")
		return
	}

	for _, v := range allPermissions {
		for _, p := range gstr.Explode(`,`, v.Permissions) {
			lists = append(lists, p)
		}
	}

	lists = convert.UniqueSlice(lists)
	return
}

// treeList 树状列表（按 pid 组装，并按 scopeMap 写入 PlaneScope）
func (s *sAdminMenu) treeList(pid int64, nodes []*entity.AdminMenu, scopeMap map[int64]string) (list []*adminin.MenuTree) {
	list = make([]*adminin.MenuTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(adminin.MenuTree)
			item.AdminMenu = *v
			item.Label = v.Title
			item.Key = v.Id
			item.PlaneScope = scopeMap[v.Id]
			if item.PlaneScope == "" {
				item.PlaneScope = "shared"
			}

			child := s.treeList(v.Id, nodes, scopeMap)
			if len(child) > 0 {
				item.Children = child
			}
			list = append(list, item)
		}
	}
	return
}

// ---------------- UPG-UX1：菜单归属面分类与可授权菜单树 ----------------

// menuPermissionsPlatformOnly 判断权限串（可能是逗号分隔多项）是否命中平台专属前缀。
func menuPermissionsPlatformOnly(permissions string) bool {
	return consts.IsPlatformOnlyMenuPermissions(permissions)
}

// menuNodeIsPlatformOnly 判断单个菜单节点自身是否为平台专属。
func menuNodeIsPlatformOnly(name, permissions string) bool {
	return consts.IsPlatformOnlyMenuName(name) || menuPermissionsPlatformOnly(permissions)
}

// tenantOnlyRootNames 返回租户专属业务根菜单名（generateDemo / tenant|account 插件 MenuRoot）。
func tenantOnlyRootNames() map[string]struct{} {
	roots := map[string]struct{}{"generateDemo": {}}
	for _, skeleton := range addons.GetSkeletons() {
		if skeleton == nil || skeleton.MenuRoot == "" {
			continue
		}
		if skeleton.Scope == consts.ModuleScopeTenant || skeleton.Scope == consts.ModuleScopeAccount {
			roots[skeleton.MenuRoot] = struct{}{}
		}
	}
	return roots
}

// ClassifyMenuPlaneScope 实时推导每个菜单节点的归属面（不改数据库表）：
//   - platform：节点自身或任一祖先命中平台专属菜单名/权限前缀；
//   - tenant：租户专属业务菜单（generateDemo 或 tenant/account 插件根菜单及其后代）；
//   - shared：其余平台与租户均可授权使用的通用菜单。
func ClassifyMenuPlaneScope(menus []*entity.AdminMenu) map[int64]string {
	byId := make(map[int64]*entity.AdminMenu, len(menus))
	for _, m := range menus {
		if m != nil {
			byId[m.Id] = m
		}
	}
	tenantRoots := tenantOnlyRootNames()
	res := make(map[int64]string, len(menus))
	for _, m := range menus {
		if m == nil {
			continue
		}
		isPlatform, isTenant := false, false
		_, selfTenantRoot := tenantRoots[m.Name]
		selfPlatform := !selfTenantRoot && menuNodeIsPlatformOnly(m.Name, m.Permissions)
		// 收集自身 + 祖先链（优先 pid 链，补充 tree 字段以兼容历史数据）
		visited := map[int64]struct{}{}
		addNode := func(node *entity.AdminMenu) {
			if node == nil {
				return
			}
			if menuNodeIsPlatformOnly(node.Name, node.Permissions) {
				isPlatform = true
			}
			if _, ok := tenantRoots[node.Name]; ok {
				isTenant = true
			}
		}
		addNode(m)
		for cur := m; cur != nil && cur.Pid > 0; {
			if _, seen := visited[cur.Pid]; seen {
				break
			}
			visited[cur.Pid] = struct{}{}
			parent := byId[cur.Pid]
			if parent == nil {
				break
			}
			addNode(parent)
			cur = parent
		}
		if m.Tree != "" {
			for _, id := range parseTreeIds(m.Tree) {
				if _, seen := visited[id]; !seen {
					visited[id] = struct{}{}
					addNode(byId[id])
				}
			}
		}
		switch {
		case selfPlatform:
			res[m.Id] = "platform"
		case isTenant:
			// 租户专属业务根菜单（如 generateDemo / tenant 插件）即使挂在共享/运维目录下也归 tenant
			res[m.Id] = "tenant"
		case isPlatform:
			res[m.Id] = "platform"
		default:
			res[m.Id] = "shared"
		}
	}
	return res
}

// parseTreeIds 解析 tree 字段（格式 "tr_1 tr_2 "）中的祖先 ID 列表。
func parseTreeIds(treeStr string) []int64 {
	ids := make([]int64, 0)
	for _, part := range strings.Split(treeStr, " ") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "tr_") {
			if id := gconv.Int64(strings.TrimPrefix(part, "tr_")); id > 0 {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// FilterTenantGrantableMenus 统一租户可授权菜单裁剪：
//  1. 仅保留 status==启用 的菜单；
//  2. 剔除所有平台专属菜单及其全部后代；
//  3. 自底向上裁剪无剩余子节点的空目录（type==1）。
func FilterTenantGrantableMenus(nodes []*adminin.MenuTree) []*adminin.MenuTree {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*adminin.MenuTree, 0, len(nodes))
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if n.Status != consts.StatusEnabled {
			continue
		}
		if menuNodeIsPlatformOnly(n.Name, n.Permissions) {
			continue
		}
		children := FilterTenantGrantableMenus(n.Children)
		if n.Type == 1 && len(children) == 0 {
			continue
		}
		cp := *n
		cp.Children = children
		out = append(out, &cp)
	}
	return out
}

// FilterEnabledMenuTree 仅保留启用菜单及其子树（停用节点连同后代剔除）。
func FilterEnabledMenuTree(nodes []*adminin.MenuTree) []*adminin.MenuTree {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*adminin.MenuTree, 0, len(nodes))
	for _, n := range nodes {
		if n == nil || n.Status != consts.StatusEnabled {
			continue
		}
		cp := *n
		cp.Children = FilterEnabledMenuTree(n.Children)
		if n.Type == 1 && len(cp.Children) == 0 {
			continue
		}
		out = append(out, &cp)
	}
	return out
}

// filterMenuTreeByAllowedIds 按允许的菜单 ID 集合裁剪树（保留命中节点完整祖先链，自底向上裁剪空目录）。
func filterMenuTreeByAllowedIds(nodes []*adminin.MenuTree, allowed map[int64]struct{}) []*adminin.MenuTree {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*adminin.MenuTree, 0, len(nodes))
	for _, n := range nodes {
		if n == nil {
			continue
		}
		children := filterMenuTreeByAllowedIds(n.Children, allowed)
		if n.Type == 1 && len(children) == 0 {
			continue
		}
		_, ok := allowed[n.Id]
		if !ok && len(children) == 0 {
			continue
		}
		cp := *n
		cp.Children = children
		out = append(out, &cp)
	}
	return out
}

// filterMenuTreeByPlaneScope 按 planeScope 过滤并保留命中节点的祖先路径。
func filterMenuTreeByPlaneScope(nodes []*adminin.MenuTree, scope string) []*adminin.MenuTree {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*adminin.MenuTree, 0, len(nodes))
	for _, n := range nodes {
		if n == nil {
			continue
		}
		children := filterMenuTreeByPlaneScope(n.Children, scope)
		if n.PlaneScope != scope && len(children) == 0 {
			continue
		}
		cp := *n
		cp.Children = children
		out = append(out, &cp)
	}
	return out
}

// identityIsPlatform 判断当前调用者是否为平台身份（fail-closed：无身份不算平台）。
func identityIsPlatform(ctx context.Context) bool {
	user := contexts.GetUser(ctx)
	return user != nil && user.TenantId == consts.PlatformTenantId && contexts.IsCompanyDept(ctx)
}

// GrantableMenuTree 双面可授权菜单树。修复租户面角色管理调用菜单树 404/无权限问题。
//   - 租户身份：强制锁定 scope=tenant（忽略客户端传参），返回「当前登录者角色已授权菜单（含祖先）∩ 租户可授权菜单」；
//   - 平台身份 scope=tenant：返回 FilterTenantGrantableMenus(全部启用菜单)（套餐/开通/租户角色授权用）；
//   - 平台身份 scope=platform（默认）：返回全部启用菜单树并携带 planeScope（平台自身角色授权用）。
func (s *sAdminMenu) GrantableMenuTree(ctx context.Context, in *adminin.GrantableMenusInp) (res *adminin.GrantableMenusModel, err error) {
	isPlatform := identityIsPlatform(ctx)
	scope := strings.ToLower(strings.TrimSpace(in.Scope))
	if !isPlatform {
		scope = "tenant"
	} else {
		if scope == "" {
			scope = "platform"
		}
		if scope != "tenant" && scope != "platform" {
			return nil, gerror.New("scope 参数仅支持 tenant 或 platform")
		}
	}

	var models []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Order("sort asc,id desc").Scan(&models); err != nil {
		return nil, gerror.Wrap(err, "获取菜单列表失败，请稍后重试！")
	}
	scopeMap := ClassifyMenuPlaneScope(models)
	tree := s.treeList(0, models, scopeMap)

	if scope == "platform" {
		res = new(adminin.GrantableMenusModel)
		res.List = FilterEnabledMenuTree(tree)
		return res, nil
	}

	// scope == tenant
	tenantTree := FilterTenantGrantableMenus(tree)
	if !isPlatform {
		allowed := make(map[int64]struct{})
		roleId := contexts.GetRoleId(ctx)
		if roleId > 0 {
			values, e := dao.AdminRoleMenu.Ctx(ctx).
				Fields(dao.AdminRoleMenu.Columns().MenuId).
				Where(dao.AdminRoleMenu.Columns().RoleId, roleId).Array()
			if e != nil {
				return nil, gerror.Wrap(e, consts.ErrorORM)
			}
			byId := make(map[int64]*entity.AdminMenu, len(models))
			for _, m := range models {
				byId[m.Id] = m
			}
			for _, v := range values {
				id := v.Int64()
				if id <= 0 {
					continue
				}
				allowed[id] = struct{}{}
				// 补齐全部祖先目录
				for cur := byId[id]; cur != nil && cur.Pid > 0; {
					allowed[cur.Pid] = struct{}{}
					parent := byId[cur.Pid]
					if parent == nil {
						break
					}
					cur = parent
				}
			}
		}
		tenantTree = filterMenuTreeByAllowedIds(tenantTree, allowed)

		// 租户身份：忽略客户端 targetTenantId，强制按自身租户功能授权天花板裁剪
		ceiling, enforced, e := service.SysTenant().GetTenantAllowedMenuIds(ctx, contexts.GetTenantId(ctx))
		if e != nil {
			return nil, e
		}
		if enforced {
			tenantTree = filterMenuTreeByAllowedIds(tenantTree, ceiling)
		}
	} else if in.TargetTenantId > 0 {
		// 平台身份指定目标租户：按该租户功能授权天花板裁剪（自动补齐命中节点祖先目录）
		ceiling, enforced, e := service.SysTenant().GetTenantAllowedMenuIds(ctx, in.TargetTenantId)
		if e != nil {
			return nil, e
		}
		if enforced {
			tenantTree = filterMenuTreeByAllowedIds(tenantTree, ceiling)
		}
	}

	res = new(adminin.GrantableMenusModel)
	res.List = tenantTree
	return res, nil
}

// blockedPlatformOnlyMenuNames 返回菜单集合中命中「平台专属菜单或其后代」的名称列表。
// 供角色授权等写入口防线复用（与 ClassifyMenuPlaneScope 同源）。
func blockedPlatformOnlyMenuNames(ctx context.Context, menuIds []int64) ([]string, error) {
	if len(menuIds) == 0 {
		return nil, nil
	}
	var models []*entity.AdminMenu
	if err := dao.AdminMenu.Ctx(ctx).Scan(&models); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	scopeMap := ClassifyMenuPlaneScope(models)
	want := make(map[int64]struct{}, len(menuIds))
	for _, id := range menuIds {
		want[id] = struct{}{}
	}
	names := make([]string, 0)
	seen := make(map[string]struct{})
	for _, m := range models {
		if m == nil {
			continue
		}
		if _, ok := want[m.Id]; !ok {
			continue
		}
		if scopeMap[m.Id] != "platform" {
			continue
		}
		label := m.Name
		if label == "" {
			label = m.Permissions
		}
		if label == "" {
			label = m.Title
		}
		if label == "" {
			continue
		}
		if _, dup := seen[label]; dup {
			continue
		}
		seen[label] = struct{}{}
		names = append(names, label)
	}
	return names, nil
}

// GetFastList 获取菜单列表
func (s *sAdminMenu) GetFastList(ctx context.Context) (res map[int64]*entity.AdminMenu, err error) {
	var models []*entity.AdminMenu
	if err = dao.AdminMenu.Ctx(ctx).Scan(&models); err != nil {
		return
	}

	res = make(map[int64]*entity.AdminMenu, len(models))
	for _, v := range models {
		res[v.Id] = v
	}
	return
}
