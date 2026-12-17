// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/casbin"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/tree"
	"hotgo/utility/validate"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type sAdminRole struct{}

func NewAdminRole() *sAdminRole {
	return &sAdminRole{}
}

func init() {
	service.RegisterAdminRole(NewAdminRole())
}

// Model 角色ORM模型，统一经 handler.Model 入口。
// P3：hg_admin_role 已加 tenant_id，租户身份只能看到本租户角色，
// 平台身份（company）跨租户可见；此前本文件全部走 dao.Ctx 直连，
// 绕过了统一入口，租户过滤与兜底审计都不生效。
func (s *sAdminRole) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.AdminRole.Ctx(ctx), option...)
}

// Verify 验证权限
func (s *sAdminRole) Verify(ctx context.Context, path, method string) bool {
	var (
		user = contexts.GetUser(ctx)
		err  error
	)

	if user == nil {
		g.Log().Info(ctx, "admin Verify user = nil")
		return false
	}

	if service.AdminMember().VerifySuperId(ctx, user.Id) {
		return true
	}

	// P3：角色 key 仅租户内唯一，鉴权主体必须带租户维度，避免跨租户同名角色权限串号
	ok, err := casbin.Enforcer.Enforce(casbin.Subject(user.TenantId, user.RoleKey), path, method)
	if err != nil {
		g.Log().Infof(ctx, "admin Verify Enforce err:%+v", err)
		return false
	}
	return ok
}

// List 获取列表
func (s *sAdminRole) List(ctx context.Context, in *adminin.RoleListInp) (res *adminin.RoleListModel, totalCount int, err error) {
	var (
		mod    = s.Model(ctx)
		models []*entity.AdminRole
		pid    int64 = 0
	)

	// 非超管只获取下级角色
	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		pid = contexts.GetRoleId(ctx)
		mod = mod.WhereLike(dao.AdminRole.Columns().Tree, "%"+tree.GetIdLabel(pid)+"%")
	}

	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("sort asc,id asc").Scan(&models); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	res = new(adminin.RoleListModel)
	res.List = s.treeList(pid, models)
	return
}

// GetName 获取指定角色的名称
func (s *sAdminRole) GetName(ctx context.Context, id int64) (name string, err error) {
	r, err := s.Model(ctx).Fields(dao.AdminRole.Columns().Name).WherePri(id).OrderDesc(dao.AdminRole.Columns().Id).Value()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}
	return r.String(), nil
}

// GetMemberList 获取指定用户的岗位列表
func (s *sAdminRole) GetMemberList(ctx context.Context, id int64) (list []*adminin.RoleListModel, err error) {
	if err = s.Model(ctx).WherePri(id).OrderDesc(dao.AdminRole.Columns().Id).Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
	}
	return
}

// GetPermissions 更改角色菜单权限
func (s *sAdminRole) GetPermissions(ctx context.Context, in *adminin.GetPermissionsInp) (res *adminin.GetPermissionsModel, err error) {
	if err = s.verifyRoleScope(ctx, in.RoleId); err != nil {
		return
	}

	values, err := dao.AdminRoleMenu.Ctx(ctx).Fields(dao.AdminRoleMenu.Columns().MenuId).Where(dao.AdminRoleMenu.Columns().RoleId, in.RoleId).Array()
	if err != nil {
		return
	}

	if len(values) == 0 {
		return
	}

	res = new(adminin.GetPermissionsModel)
	for i := 0; i < len(values); i++ {
		res.MenuIds = append(res.MenuIds, values[i].Int64())
	}
	return
}

// UpdatePermissions 更改角色菜单权限
func (s *sAdminRole) UpdatePermissions(ctx context.Context, in *adminin.UpdatePermissionsInp) (err error) {
	in.MenuIds = convert.UniqueSlice(in.MenuIds)
	isSuper := service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx))
	if !isSuper {
		if err = s.VerifyRoleId(ctx, in.RoleId); err != nil {
			return
		}
	}

	// UPG-UX1：租户角色（tenant_id > 0）不得授予任何平台专属菜单及其后代，
	// 即使调用方是平台超管（平台运维跨租户配置角色）也必须拦截。
	if len(in.MenuIds) > 0 {
		roleCols := dao.AdminRole.Columns()
		var targetRole *entity.AdminRole
		// 平台身份可跨租户定位目标角色；租户身份必须带本租户过滤（避免多租户审计拦截）
		roleOpt := &handler.Option{FilterAuth: false}
		if contexts.IsCompanyDept(ctx) {
			roleOpt = &handler.Option{FilterAuth: false, SkipFilterTenant: true}
		}
		if err = handler.Model(dao.AdminRole.Ctx(ctx), roleOpt).
			Fields(roleCols.Id, roleCols.TenantId).
			WherePri(in.RoleId).Scan(&targetRole); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if targetRole == nil {
			return gerror.New("角色不存在或已被删除")
		}
		if targetRole.TenantId > 0 {
			var blockedNames []string
			if blockedNames, err = blockedPlatformOnlyMenuNames(ctx, in.MenuIds); err != nil {
				return
			}
			if len(blockedNames) > 0 {
				return gerror.Newf("租户角色不能授予平台专属菜单或权限：%s", strings.Join(blockedNames, "、"))
			}
			// UPG-AUTH1：目标租户已启用功能授权天花板时，角色授权不得越界
			allowed, enforced, e := service.SysTenant().GetTenantAllowedMenuIds(ctx, targetRole.TenantId)
			if e != nil {
				return e
			}
			if enforced {
				exceeded := make([]int64, 0)
				for _, menuId := range in.MenuIds {
					if _, ok := allowed[menuId]; !ok {
						exceeded = append(exceeded, menuId)
					}
				}
				if len(exceeded) > 0 {
					return gerror.Newf("角色不能授予租户未开通的菜单或权限：%s，请先在租户功能授权中开通对应模块或菜单", strings.Join(roleMenuLabels(ctx, exceeded), "、"))
				}
			}
		}
	}

	err = dao.AdminRoleMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if !isSuper && len(in.MenuIds) > 0 {
			// 加锁防止校验后、写入前目标菜单被并发改动
			existingQuery := dao.AdminRoleMenu.Ctx(ctx).
				Fields(dao.AdminRoleMenu.Columns().MenuId).
				Where(dao.AdminRoleMenu.Columns().RoleId, in.RoleId)
			// SQLite 不支持 FOR UPDATE；读后库被改的话写入会报 BUSY 失败，不会带着过期校验写入
			dbType := dao.AdminRoleMenu.DB().GetConfig().Type
			if dbType == consts.DBMysql || dbType == consts.DBPgsql {
				existingQuery = existingQuery.LockUpdate()
			}
			existingValues, err := existingQuery.Array()
			if err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}

			values, err := dao.AdminRoleMenu.Ctx(ctx).
				Fields(dao.AdminRoleMenu.Columns().MenuId).
				Where(dao.AdminRoleMenu.Columns().RoleId, contexts.GetRoleId(ctx)).
				Array()
			if err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}

			existing := make(map[int64]struct{}, len(existingValues))
			for _, v := range existingValues {
				existing[v.Int64()] = struct{}{}
			}
			owned := make(map[int64]struct{}, len(values))
			for _, v := range values {
				owned[v.Int64()] = struct{}{}
			}

			// 目标原有的菜单可能超出调用者权限，原样保留不算授予
			for _, menuId := range in.MenuIds {
				if _, ok := existing[menuId]; ok {
					continue
				}
				if _, ok := owned[menuId]; !ok {
					return gerror.New("不能授予自己没有的权限")
				}
			}
		}

		// 关联行批量删除：0 行合法（该角色本就没有授权），不做 1 行断言。
		// 越权由上方 VerifyRoleId / verifyRoleScope 拦截，role_id 必属本租户。
		if _, err = dao.AdminRoleMenu.Ctx(ctx).Where("role_id", in.RoleId).Delete(); err != nil {
			err = gerror.Wrap(err, consts.ErrorORM)
			return
		}

		if in.MenuIds = convert.UniqueSlice(in.MenuIds); len(in.MenuIds) == 0 {
			return
		}

		list := make(g.List, 0, len(in.MenuIds))
		for _, v := range in.MenuIds {
			list = append(list, g.Map{
				"role_id": in.RoleId,
				"menu_id": v,
			})
		}

		if _, err = dao.AdminRoleMenu.Ctx(ctx).Data(list).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, consts.ErrorORM)
			return
		}
		return
	})

	if err != nil {
		return
	}
	return global.RefreshCasbinCluster(ctx)
}

func (s *sAdminRole) Edit(ctx context.Context, in *adminin.RoleEditInp) (err error) {
	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		if in.Id > 0 {
			if err = s.VerifyRoleId(ctx, in.Id); err != nil {
				return
			}
		}

		if in.Pid != contexts.GetRoleId(ctx) {
			if err = s.VerifyRoleId(ctx, in.Pid); err != nil {
				return
			}
		}

		if err = s.keepDataScope(ctx, in); err != nil {
			return
		}
	}

	if err = hgorm.IsUnique(ctx, &dao.AdminRole, g.Map{dao.AdminRole.Columns().Name: in.Name}, "名称已存在", in.Id); err != nil {
		return
	}

	if err = hgorm.IsUnique(ctx, &dao.AdminRole, g.Map{dao.AdminRole.Columns().Key: in.Key}, "编码已存在", in.Id); err != nil {
		return
	}

	// super 为平台超管保留编码，全局不允许第二个角色使用：
	// buildRules 会排除 key=super 的角色（超管走 VerifySuperId 直接放行），
	// Delete/DataScopeEdit 也对该 key 有保护分支。若允许租户自建同名角色，
	// 该角色将拿不到任何策略（一律拒绝）且无法删除，故在此显式保留。
	if in.Key == consts.SuperRoleKey {
		var existing *entity.AdminRole
		if in.Id > 0 {
			// 仅平台行（tenant_id=0）才可能通过下面的保留校验，故直接把查询限定到平台行：
			// 既保持语义等价（他租户角色查不到→existing=nil→同样拒绝），
			// 又让 SQL 带上租户条件，避免绕过审计被 blockOnMissing 误阻断。
			if err = s.Model(ctx, &handler.Option{SkipFilterTenant: true}).
				WherePri(in.Id).Where(dao.AdminRole.Columns().TenantId, consts.PlatformTenantId).Scan(&existing); err != nil {
				return gerror.Wrap(err, consts.ErrorORM)
			}
		}
		if existing == nil || existing.TenantId != 0 || existing.Key != consts.SuperRoleKey {
			return gerror.New("编码 super 为平台超管保留，请换一个")
		}
	}

	if in.Pid, in.Level, in.Tree, err = hgorm.GenSubTree(ctx, &dao.AdminRole, in.Pid); err != nil {
		return
	}

	// 修改
	if in.Id > 0 {
		err = dao.AdminRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			// 更新数据
			n, e := s.Model(ctx).Fields(adminin.RoleUpdateFields{}).WherePri(in.Id).Data(in).Update()
			if e != nil {
				return gerror.Wrap(e, consts.ErrorORM)
			}
			// 跨租户目标命中 0 行时 Update 仍返回 nil，须显式校验，
			// 否则接口会返回「操作成功」但实际未改动（且随后还会去改子级角色树）。
			if e = hgorm.AssertAffected(n, "角色不存在或无权操作"); e != nil {
				return e
			}

			// 如果当前角色有子级,更新子级tree关系树
			return s.updateRoleChildrenTree(ctx, in.Id, in.Level, in.Tree)
		})
		if err != nil {
			return
		}
		// 角色状态影响权限，事务提交后再刷新
		if err = global.RefreshCasbinCluster(ctx); err != nil {
			return gerror.Wrap(err, "数据已保存，但权限刷新失败，请稍后重试保存或联系管理员")
		}
		return
	}

	// 新增
	if _, err = s.Model(ctx).Fields(adminin.RoleInsertFields{}).Data(in).OmitEmptyData().Insert(); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}
	return
}

func (s *sAdminRole) updateRoleChildrenTree(ctx context.Context, _id int64, _level int, _tree string) (err error) {
	var list []*entity.AdminRole
	if err = s.Model(ctx).Where("pid", _id).Scan(&list); err != nil {
		return
	}
	for _, child := range list {
		child.Level = _level + 1
		child.Tree = tree.GenLabel(_tree, child.Pid)

		// 子级角色关系树逐个维护：child.Id 来自刚查出的列表，行应存在；
		// 并发删除子级时 0 行不视为错误。
		if _, err = s.Model(ctx).Where("id", child.Id).Data("level", child.Level, "tree", child.Tree).Update(); err != nil {
			return
		}

		if err = s.updateRoleChildrenTree(ctx, child.Id, child.Level, child.Tree); err != nil {
			return
		}
	}
	return
}

func (s *sAdminRole) Delete(ctx context.Context, in *adminin.RoleDeleteInp) (err error) {
	if err = s.verifyRoleScope(ctx, in.Id); err != nil {
		return
	}

	var models *entity.AdminRole
	if err = s.Model(ctx).Where("id", in.Id).Scan(&models); err != nil {
		return
	}

	if models == nil {
		return gerror.New("数据不存在或已删除！")
	}

	if models.Key == consts.SuperRoleKey {
		return gerror.New("超管角色禁止删除！")
	}

	exist, err := s.Model(ctx).Where("pid", models.Id).Exist()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if exist {
		return gerror.New("请先删除该角色下得所有子级！")
	}

	// P3：成员含 tenant_id，引用校验限本租户，避免他租户成员引用阻断本租户角色删除
	exist, err = handler.Model(dao.AdminMember.Ctx(ctx)).Where("role_id", models.Id).Exist()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if exist {
		return gerror.New("请先删除该角色下得所有用户账号！")
	}

	err = dao.AdminRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 关联行批量删除：0 行合法；主表删除在下文用 AssertAffected 兜底。
		if _, err = dao.AdminRoleMenu.Ctx(ctx).Where(dao.AdminRoleMenu.Columns().RoleId, in.Id).Delete(); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		n, e := s.Model(ctx).Where(dao.AdminRole.Columns().Id, in.Id).Delete()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		if e = hgorm.AssertAffected(n, "角色不存在或无权操作"); e != nil {
			return e
		}
		return nil
	})
	if err != nil {
		return
	}
	// 角色删除后其权限不该继续生效，事务提交后再刷新
	if err = global.RefreshCasbinCluster(ctx); err != nil {
		return gerror.Wrap(err, "数据已删除，但权限刷新失败，请联系管理员")
	}
	return
}

func (s *sAdminRole) DataScopeSelect() (res form.Selects) {
	for k, v := range consts.RoleDataNameMap {
		res = append(res, &form.Select{
			Value: k,
			Name:  v,
			Label: v,
		})
	}
	sort.Sort(res)
	return res
}

func (s *sAdminRole) DataScopeEdit(ctx context.Context, in *adminin.DataScopeEditInp) (err error) {
	if err = s.verifyRoleScope(ctx, in.Id); err != nil {
		return
	}

	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		all, err := s.callerDataScopeAll(ctx)
		if err != nil {
			return err
		}
		if !all {
			return gerror.New("只有数据范围为全部权限的角色才能修改下级的数据范围")
		}
	}

	var models *entity.AdminRole
	if err = s.Model(ctx).Where("id", in.Id).Scan(&models); err != nil {
		return
	}

	if models == nil {
		return gerror.New("角色不存在")
	}

	if models.Key == consts.SuperRoleKey {
		return gerror.New("超管角色拥有全部权限，无需修改！")
	}

	if in.DataScope == consts.RoleDataDeptCustom && len(convert.UniqueSlice(in.CustomDept)) == 0 {
		return gerror.New("自定义权限必须配置自定义部门！")
	}

	models.DataScope = in.DataScope
	models.CustomDept = gjson.New(convert.UniqueSlice(in.CustomDept))

	_, err = s.Model(ctx).
		Fields(dao.AdminRole.Columns().DataScope, dao.AdminRole.Columns().CustomDept).
		Where("id", in.Id).
		Data(models).
		Update()
	return
}

// treeList 角色树列表
func (s *sAdminRole) treeList(pid int64, nodes []*entity.AdminRole) (list []*adminin.RoleTree) {
	list = make([]*adminin.RoleTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(adminin.RoleTree)
			item.AdminRole = *v
			item.Label = v.Name
			item.Value = v.Id

			child := s.treeList(v.Id, nodes)
			if len(child) > 0 {
				item.Children = child
			}
			list = append(list, item)
		}
	}
	return
}

func (s *sAdminRole) callerDataScopeAll(ctx context.Context) (all bool, err error) {
	var role *entity.AdminRole
	if err = s.Model(ctx).
		Fields(dao.AdminRole.Columns().DataScope).
		Where(dao.AdminRole.Columns().Id, contexts.GetRoleId(ctx)).
		Scan(&role); err != nil {
		return false, gerror.Wrap(err, consts.ErrorORM)
	}
	return role != nil && role.DataScope == consts.RoleDataAll, nil
}

// keepDataScope 防止没有全部数据权限的调用者借编辑角色放大数据范围
func (s *sAdminRole) keepDataScope(ctx context.Context, in *adminin.RoleEditInp) (err error) {
	all, err := s.callerDataScopeAll(ctx)
	if err != nil {
		return err
	}
	if all {
		return nil
	}

	roleId := in.Pid
	if in.Id > 0 {
		roleId = in.Id
	}

	var source *entity.AdminRole
	if err = s.Model(ctx).
		Fields(dao.AdminRole.Columns().DataScope, dao.AdminRole.Columns().CustomDept).
		Where(dao.AdminRole.Columns().Id, roleId).
		Scan(&source); err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if source == nil {
		return gerror.New("角色不存在")
	}

	in.DataScope = source.DataScope
	in.CustomDept = source.CustomDept
	return nil
}

// verifyRoleScope 防止非超管改自己或上级角色给自己提权
func (s *sAdminRole) verifyRoleScope(ctx context.Context, roleId int64) (err error) {
	if service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		return nil
	}
	return s.VerifyRoleId(ctx, roleId)
}

// VerifyRoleId 验证角色ID
func (s *sAdminRole) VerifyRoleId(ctx context.Context, id int64) (err error) {
	mb := contexts.GetUser(ctx)
	if mb == nil {
		err = gerror.New("用户信息获取失败！")
		return
	}

	isSuper := service.AdminMember().VerifySuperId(ctx, mb.Id)

	// 租户身份：本租户内的角色均可选。
	//
	// 原实现只允许「下级角色」（按角色树 tree 包含关系判定），但开通租户时创建的
	// 租户管理员角色是 pid=0 的自治根角色、tree 为空，它自己不在自己的下级集合里，
	// 导致租户管理员连给自己建成员都做不到（新建成员必填 roleId，恒报「角色ID是无效的」）。
	// 租户范围由 Model 的租户过滤保证，本租户角色之间不构成越权。
	if !isSuper && mb.TenantId > 0 {
		exist, e := s.Model(ctx).Fields(dao.AdminRole.Columns().Id).WherePri(id).Count()
		if e != nil {
			err = gerror.New("验证角色信息失败！")
			return
		}
		if exist == 0 {
			err = gerror.New("角色ID是无效的")
			return
		}
		return nil
	}

	ids, err := s.GetSubRoleIds(ctx, mb.RoleId, isSuper)
	if err != nil {
		err = gerror.New("验证角色信息失败！")
		return
	}

	if !validate.InSlice(ids, id) {
		err = gerror.New("角色ID是无效的")
		return
	}
	return
}

// GetSubRoleIds 获取所有下级角色ID
//
// P0-03：平台超管需按角色树跨租户判定（开通租户、为租户建号都要引用他租户角色），
// 故超管使用运维跨租户入口；租户身份仍按本租户过滤，看不到他租户角色。
func (s *sAdminRole) GetSubRoleIds(ctx context.Context, roleId int64, isSuper bool) (ids []int64, err error) {
	var mod *gdb.Model
	if isSuper {
		mod = s.Model(ctx, handler.PlatformOpsOption()).Fields(dao.AdminRole.Columns().Id)
	} else {
		mod = s.Model(ctx).Fields(dao.AdminRole.Columns().Id).
			WhereNot(dao.AdminRole.Columns().Id, roleId).
			WhereLike(dao.AdminRole.Columns().Tree, "%"+tree.GetIdLabel(roleId)+"%")
	}

	columns, err := mod.Array()
	if err != nil {
		return nil, err
	}

	ids = g.NewVar(columns).Int64s()
	return
}

// roleMenuLabels 解析菜单 ID 列表为可读名称，用于授权越界提示。
func roleMenuLabels(ctx context.Context, ids []int64) []string {
	if len(ids) == 0 {
		return nil
	}
	cols := dao.AdminMenu.Columns()
	rows, err := handler.Model(dao.AdminMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(cols.Id, cols.Name, cols.Permissions, cols.Title).WhereIn(cols.Id, ids).All()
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
