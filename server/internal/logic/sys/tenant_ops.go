// Package sys 平台运营租户用户/角色运维（UPG-UX1 / UX1-06）。
//
// 设计红线：
//   - 每个导出方法首行均调用 hgorm.RequirePlatformIdentity(ctx, "租户运维管理")；
//   - 所有读写显式限定目标 tenantId，且校验目标租户存在未软删；
//   - 跨租户资源（roleId/deptId/memberId/customDept/postId）一律校验归属，杜绝篡改；
//   - 租户角色授权严格复用 partitionPackageMenuSafety 拒绝平台专属菜单及其后代；
//   - 成员写入兼容 C 架构全局账号（accountsync 同事务双写），唯一性冲突给出清晰提示。
package sys

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/grand"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/accountsync"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/tree"
	"hotgo/utility/validate"
)

const tenantOpsGuardAction = "租户运维管理"

func tenantOpsSharedOption() *handler.Option {
	return &handler.Option{FilterAuth: false, SkipFilterTenant: true}
}

// tenantOpsEnsureTenant 校验目标租户存在且未软删（仅平台身份调用前已守卫）。
func (s *sSysTenant) tenantOpsEnsureTenant(ctx context.Context, tenantId int64) (*entity.SysTenant, error) {
	if tenantId <= 0 {
		return nil, gerror.New("租户ID不能为空")
	}
	var tenant *entity.SysTenant
	if err := s.Model(ctx).WherePri(tenantId).Scan(&tenant); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if tenant == nil {
		return nil, gerror.New("租户不存在或已被删除！")
	}
	return tenant, nil
}

// tenantOpsRole 校验角色归属目标租户。
func (s *sSysTenant) tenantOpsRole(ctx context.Context, tenantId, roleId int64) (*entity.AdminRole, error) {
	if roleId <= 0 {
		return nil, gerror.New("角色ID不能为空")
	}
	cols := dao.AdminRole.Columns()
	var role *entity.AdminRole
	if err := handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		WherePri(roleId).Where(cols.TenantId, tenantId).Scan(&role); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if role == nil {
		return nil, gerror.New("角色不存在或不属于该租户")
	}
	return role, nil
}

// tenantOpsMember 校验成员归属目标租户（软删自动过滤）。
func (s *sSysTenant) tenantOpsMember(ctx context.Context, tenantId, memberId int64) (*entity.AdminMember, error) {
	if memberId <= 0 {
		return nil, gerror.New("成员ID不能为空")
	}
	cols := dao.AdminMember.Columns()
	var member *entity.AdminMember
	if err := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
		WherePri(memberId).Where(cols.TenantId, tenantId).Scan(&member); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if member == nil {
		return nil, gerror.New("用户不存在或不属于该租户")
	}
	if service.AdminMember().VerifySuperId(ctx, memberId) {
		return nil, gerror.New("平台超管禁止通过租户运维修改")
	}
	return member, nil
}

func (s *sSysTenant) tenantOpsDeptBelongs(ctx context.Context, tenantId, deptId int64) error {
	if deptId <= 0 {
		return gerror.New("部门ID不能为空")
	}
	cols := dao.AdminDept.Columns()
	exist, err := handler.Model(dao.AdminDept.Ctx(ctx), tenantOpsSharedOption()).
		WherePri(deptId).Where(cols.TenantId, tenantId).Exist()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if !exist {
		return gerror.New("部门不存在或不属于该租户")
	}
	return nil
}

func (s *sSysTenant) tenantOpsValidatePosts(ctx context.Context, tenantId int64, postIds []int64) error {
	ids := convert.UniqueSlice(postIds)
	if len(ids) == 0 {
		return nil
	}
	cols := dao.AdminPost.Columns()
	n, err := handler.Model(dao.AdminPost.Ctx(ctx), tenantOpsSharedOption()).
		WhereIn(cols.Id, ids).WhereIn(cols.TenantId, []int64{0, tenantId}).Count()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if n != len(ids) {
		return gerror.New("岗位不存在或不属于该租户")
	}
	return nil
}

func (s *sSysTenant) tenantOpsRefreshCasbin(ctx context.Context, action string) error {
	if err := global.RefreshCasbinCluster(ctx); err != nil {
		return gerror.Wrapf(err, "%s成功，但权限刷新失败，请稍后重试或联系管理员", action)
	}
	return nil
}

// ==================== 租户角色运维 ====================

// TenantRoleList 获取目标租户角色树
func (s *sSysTenant) TenantRoleList(ctx context.Context, in *sysin.TenantRoleListInp) (res *sysin.TenantRoleListModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return nil, err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return nil, err
	}
	cols := dao.AdminRole.Columns()
	var roles []*entity.AdminRole
	if err = handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		Fields(cols.Id, cols.Pid, cols.Name, cols.Key, cols.DataScope, cols.CustomDept, cols.Level, cols.Tree, cols.Remark, cols.Sort, cols.Status, cols.TenantId, cols.CreatedAt, cols.UpdatedAt).
		Where(cols.TenantId, in.TenantId).Order("sort asc,id asc").Scan(&roles); err != nil {
		return nil, gerror.Wrap(err, "获取租户角色列表失败，请稍后重试！")
	}
	res = &sysin.TenantRoleListModel{List: tenantOpsRoleTree(0, roles)}
	return res, nil
}

func tenantOpsRoleTree(pid int64, nodes []*entity.AdminRole) []*sysin.TenantRoleTree {
	list := make([]*sysin.TenantRoleTree, 0)
	for _, v := range nodes {
		if v == nil || v.Pid != pid {
			continue
		}
		item := &sysin.TenantRoleTree{AdminRole: *v, Label: v.Name, Value: v.Id}
		if children := tenantOpsRoleTree(v.Id, nodes); len(children) > 0 {
			item.Children = children
		}
		list = append(list, item)
	}
	return list
}

// TenantRoleEdit 目标租户内新增/更新角色
func (s *sSysTenant) TenantRoleEdit(ctx context.Context, in *sysin.TenantRoleEditInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if strings.TrimSpace(in.Name) == "" {
		return gerror.New("角色名称不能为空")
	}
	if strings.TrimSpace(in.Key) == "" {
		return gerror.New("角色编码不能为空")
	}
	if in.Key == consts.SuperRoleKey {
		return gerror.New("编码 super 为平台超管保留，请换一个")
	}
	if in.Id > 0 && in.Id == in.Pid {
		return gerror.New("上级角色不能是自己")
	}
	if in.Status == 0 {
		in.Status = consts.StatusEnabled
	}
	if !validate.InSlice([]int{consts.StatusEnabled, consts.StatusDisable}, in.Status) {
		return gerror.New("角色状态不正确")
	}
	if in.DataScope == 0 {
		in.DataScope = consts.RoleDataSelfAndAllSub
	}
	dataScopes := make([]int, 0, len(consts.RoleDataNameMap))
	for k := range consts.RoleDataNameMap {
		dataScopes = append(dataScopes, k)
	}
	if !validate.InSlice(dataScopes, in.DataScope) {
		return gerror.New("数据范围不正确")
	}
	if in.DataScope == consts.RoleDataDeptCustom && len(convert.UniqueSlice(in.CustomDept)) == 0 {
		return gerror.New("自定义权限必须配置自定义部门")
	}
	if len(in.CustomDept) > 0 {
		for _, deptId := range convert.UniqueSlice(in.CustomDept) {
			if e := s.tenantOpsDeptBelongs(ctx, in.TenantId, deptId); e != nil {
				return gerror.Newf("自定义部门[%v]不存在或不属于该租户", deptId)
			}
		}
	}

	cols := dao.AdminRole.Columns()
	var existing *entity.AdminRole
	if in.Id > 0 {
		if existing, err = s.tenantOpsRole(ctx, in.TenantId, in.Id); err != nil {
			return err
		}
	}

	// 同租户 name/key 唯一校验
	mod := handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).Where(cols.TenantId, in.TenantId)
	if in.Id > 0 {
		mod = mod.WhereNot(cols.Id, in.Id)
	}
	if n, e := mod.Where(cols.Name, in.Name).Count(); e != nil {
		return gerror.Wrap(e, consts.ErrorORM)
	} else if n > 0 {
		return gerror.New("角色名称已存在，请换一个")
	}
	mod = handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).Where(cols.TenantId, in.TenantId)
	if in.Id > 0 {
		mod = mod.WhereNot(cols.Id, in.Id)
	}
	if n, e := mod.Where(cols.Key, in.Key).Count(); e != nil {
		return gerror.Wrap(e, consts.ErrorORM)
	} else if n > 0 {
		return gerror.New("角色编码已存在，请换一个")
	}

	// 计算 level/tree 并校验上级归属同租户
	pid, level, tr := int64(0), 1, ""
	if in.Pid > 0 {
		var parent *entity.AdminRole
		if err = handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
			WherePri(in.Pid).Where(cols.TenantId, in.TenantId).Scan(&parent); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if parent == nil {
			return gerror.New("上级角色不存在或不属于该租户")
		}
		if in.Id > 0 && (parent.Id == in.Id || validate.InSlice(tree.GetIds(parent.Tree), in.Id)) {
			return gerror.New("上级角色不能是自己或自己的子级")
		}
		pid = parent.Id
		level = parent.Level + 1
		tr = tree.GenLabel(parent.Tree, parent.Id)
	}

	customDept := gjson.New(convert.UniqueSlice(in.CustomDept))
	data := g.Map{
		cols.Pid:        pid,
		cols.Level:      level,
		cols.Tree:       tr,
		cols.Name:       in.Name,
		cols.Key:        in.Key,
		cols.DataScope:  in.DataScope,
		cols.CustomDept: customDept,
		cols.Remark:     in.Remark,
		cols.Sort:       in.Sort,
		cols.Status:     in.Status,
		cols.TenantId:   in.TenantId,
		cols.UpdatedAt:  gtime.Now(),
	}

	if in.Id > 0 {
		err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			res, e := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
				WherePri(in.Id).Where(cols.TenantId, in.TenantId).Data(data).Update()
			if e != nil {
				return gerror.Wrap(e, "修改角色失败，请稍后重试！")
			}
			if e = hgorm.AssertAffected(res, "角色不存在或无权操作"); e != nil {
				return e
			}
			if existing != nil && (existing.Level != level || existing.Tree != tr) {
				return tenantOpsUpdateRoleChildrenTree(ctx, tx, in.TenantId, in.Id, level, tr)
			}
			return nil
		})
		if err != nil {
			return err
		}
		return s.tenantOpsRefreshCasbin(ctx, "角色保存")
	}

	// 新增
	if _, err = handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		Data(data).Insert(); err != nil {
		return gerror.Wrap(err, "新增角色失败，请稍后重试！")
	}
	return s.tenantOpsRefreshCasbin(ctx, "角色新增")
}

func tenantOpsUpdateRoleChildrenTree(ctx context.Context, tx gdb.TX, tenantId, parentId int64, parentLevel int, parentTree string) error {
	cols := dao.AdminRole.Columns()
	var children []*entity.AdminRole
	if err := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
		Fields(cols.Id, cols.Pid, cols.Level, cols.Tree).
		Where(cols.Pid, parentId).Where(cols.TenantId, tenantId).Scan(&children); err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	for _, child := range children {
		child.Level = parentLevel + 1
		child.Tree = tree.GenLabel(parentTree, parentId)
		if _, err := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
			WherePri(child.Id).Where(cols.TenantId, tenantId).
			Data(g.Map{cols.Level: child.Level, cols.Tree: child.Tree}).Update(); err != nil {
			return gerror.Wrap(err, consts.ErrorORM)
		}
		if err := tenantOpsUpdateRoleChildrenTree(ctx, tx, tenantId, child.Id, child.Level, child.Tree); err != nil {
			return err
		}
	}
	return nil
}

// TenantRoleDelete 删除目标租户角色（校验归属、无子角色且无同租户成员引用）
func (s *sSysTenant) TenantRoleDelete(ctx context.Context, in *sysin.TenantRoleDeleteInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	role, err := s.tenantOpsRole(ctx, in.TenantId, in.Id)
	if err != nil {
		return err
	}
	if role.Key == consts.SuperRoleKey {
		return gerror.New("超管角色禁止删除！")
	}
	roleCols := dao.AdminRole.Columns()
	childCount, e := handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		Where(roleCols.Pid, in.Id).Where(roleCols.TenantId, in.TenantId).Count()
	if e != nil {
		return gerror.Wrap(e, consts.ErrorORM)
	}
	if childCount > 0 {
		return gerror.New("请先删除该角色下的所有子角色！")
	}
	memberCols := dao.AdminMember.Columns()
	memberCount, e := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
		Where(memberCols.RoleId, in.Id).Where(memberCols.TenantId, in.TenantId).Count()
	if e != nil {
		return gerror.Wrap(e, consts.ErrorORM)
	}
	if memberCount > 0 {
		return gerror.New("请先移除该角色下的所有用户！")
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).
			Where(dao.AdminRoleMenu.Columns().RoleId, in.Id).Delete(); e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		res, e := tx.Model(dao.AdminRole.Table()).Safe().Ctx(ctx).
			WherePri(in.Id).Where(roleCols.TenantId, in.TenantId).Delete()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		return hgorm.AssertAffected(res, "角色不存在或无权操作")
	})
	if err != nil {
		return err
	}
	return s.tenantOpsRefreshCasbin(ctx, "角色删除")
}

// TenantRolePermissions 获取目标租户角色菜单权限
func (s *sSysTenant) TenantRolePermissions(ctx context.Context, in *sysin.TenantRolePermissionsInp) (res *sysin.TenantRolePermissionsModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return nil, err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return nil, err
	}
	if _, err = s.tenantOpsRole(ctx, in.TenantId, in.RoleId); err != nil {
		return nil, err
	}
	values, err := handler.Model(dao.AdminRoleMenu.Ctx(ctx), tenantOpsSharedOption()).
		Fields(dao.AdminRoleMenu.Columns().MenuId).
		Where(dao.AdminRoleMenu.Columns().RoleId, in.RoleId).Array()
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	res = &sysin.TenantRolePermissionsModel{MenuIds: make([]int64, 0, len(values))}
	for _, v := range values {
		res.MenuIds = append(res.MenuIds, v.Int64())
	}
	return res, nil
}

// TenantRoleUpdatePermissions 更新目标租户角色菜单权限（严格拒绝平台专属菜单及其后代）
func (s *sSysTenant) TenantRoleUpdatePermissions(ctx context.Context, in *sysin.TenantRoleUpdatePermissionsInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if _, err = s.tenantOpsRole(ctx, in.TenantId, in.RoleId); err != nil {
		return err
	}
	menuIds := convert.UniqueSlice(in.MenuIds)
	if len(menuIds) > 0 {
		// 校验菜单真实存在
		mcols := dao.AdminMenu.Columns()
		menuCount, e := handler.Model(dao.AdminMenu.Ctx(ctx), tenantOpsSharedOption()).
			WhereIn(mcols.Id, menuIds).Count()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		if menuCount != len(menuIds) {
			return gerror.New("部分菜单不存在或已被删除，请刷新后重试")
		}
		safe, blocked, e := partitionPackageMenuSafety(ctx, menuIds)
		if e != nil {
			return e
		}
		if len(blocked) > 0 {
			names := make([]string, 0, len(blocked))
			for _, id := range blocked {
				v, _ := handler.Model(dao.AdminMenu.Ctx(ctx), tenantOpsSharedOption()).
					Fields(mcols.Name, mcols.Permissions, mcols.Title).WherePri(id).One()
				label := ""
				if v != nil && !v.IsEmpty() {
					label = v["name"].String()
					if label == "" {
						label = v["permissions"].String()
					}
					if label == "" {
						label = v["title"].String()
					}
				}
				if label == "" {
					label = fmt.Sprintf("#%d", id)
				}
				names = append(names, label)
			}
			return gerror.Newf("租户角色不能授予平台专属菜单或权限：%s", strings.Join(names, "、"))
		}
		menuIds = safe
	}
	// UPG-AUTH1：目标租户已启用功能授权天花板时，角色授权不得越界
	if len(menuIds) > 0 {
		allowed, enforced, e := s.GetTenantAllowedMenuIds(ctx, in.TenantId)
		if e != nil {
			return e
		}
		if enforced {
			exceeded := make([]int64, 0)
			for _, menuId := range menuIds {
				if _, ok := allowed[menuId]; !ok {
					exceeded = append(exceeded, menuId)
				}
			}
			if len(exceeded) > 0 {
				labels := tenantAuthMenuLabels(ctx, exceeded)
				if len(labels) == 0 {
					labels = []string{"超出功能授权范围"}
				}
				return gerror.Newf("角色不能授予租户未开通的菜单或权限：%s，请先在租户功能授权中开通对应模块或菜单", strings.Join(labels, "、"))
			}
		}
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rmCols := dao.AdminRoleMenu.Columns()
		if _, e := tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).
			Where(rmCols.RoleId, in.RoleId).Delete(); e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		if len(menuIds) == 0 {
			return nil
		}
		list := make(g.List, 0, len(menuIds))
		for _, menuId := range menuIds {
			list = append(list, g.Map{rmCols.RoleId: in.RoleId, rmCols.MenuId: menuId})
		}
		if _, e := tx.Model(dao.AdminRoleMenu.Table()).Safe().Ctx(ctx).Data(list).Insert(); e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.tenantOpsRefreshCasbin(ctx, "角色菜单权限保存")
}

// TenantRoleDataScopeEdit 更新目标租户角色数据权限（校验角色与自定义部门归属 tenantId）
func (s *sSysTenant) TenantRoleDataScopeEdit(ctx context.Context, in *sysin.TenantRoleDataScopeEditInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	role, err := s.tenantOpsRole(ctx, in.TenantId, in.Id)
	if err != nil {
		return err
	}
	if role.Key == consts.SuperRoleKey {
		return gerror.New("超管角色拥有全部权限，无需修改！")
	}
	dataScopes := make([]int, 0, len(consts.RoleDataNameMap))
	for k := range consts.RoleDataNameMap {
		dataScopes = append(dataScopes, k)
	}
	if !validate.InSlice(dataScopes, in.DataScope) {
		return gerror.New("数据范围不正确")
	}
	customDept := convert.UniqueSlice(in.CustomDept)
	if in.DataScope == consts.RoleDataDeptCustom && len(customDept) == 0 {
		return gerror.New("自定义权限必须配置自定义部门！")
	}
	for _, deptId := range customDept {
		if e := s.tenantOpsDeptBelongs(ctx, in.TenantId, deptId); e != nil {
			return gerror.Newf("自定义部门[%v]不存在或不属于该租户", deptId)
		}
	}
	cols := dao.AdminRole.Columns()
	res, e := handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		WherePri(in.Id).Where(cols.TenantId, in.TenantId).
		Data(g.Map{
			cols.DataScope:  in.DataScope,
			cols.CustomDept: gjson.New(customDept),
			cols.UpdatedAt:  gtime.Now(),
		}).Update()
	if e != nil {
		return gerror.Wrap(e, "修改数据权限失败，请稍后重试！")
	}
	if e = hgorm.AssertAffected(res, "角色不存在或无权操作"); e != nil {
		return e
	}
	return nil
}

// ==================== 租户成员运维 ====================

// TenantMemberList 查询目标租户成员列表（脱敏 passwordHash/salt）
func (s *sSysTenant) TenantMemberList(ctx context.Context, in *sysin.TenantMemberListInp) (list []*sysin.TenantMemberListModel, totalCount int, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return nil, 0, err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return nil, 0, err
	}
	cols := dao.AdminMember.Columns()
	mod := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
		FieldsEx(cols.PasswordHash, cols.Salt).
		Where(cols.TenantId, in.TenantId)
	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}
	if in.RoleId > 0 {
		mod = mod.Where(cols.RoleId, in.RoleId)
	}
	if in.DeptId > 0 {
		mod = mod.Where(cols.DeptId, in.DeptId)
	}
	if in.Username != "" {
		mod = mod.WhereLike(cols.Username, "%"+in.Username+"%")
	}
	if in.RealName != "" {
		mod = mod.WhereLike(cols.RealName, "%"+in.RealName+"%")
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("("+cols.Username+" LIKE ? OR "+cols.RealName+" LIKE ? OR "+cols.Mobile+" LIKE ?)", like, like, like)
	}
	if totalCount, err = mod.Count(); err != nil {
		return nil, 0, gerror.Wrap(err, "获取租户成员列表失败！")
	}
	if totalCount == 0 {
		return make([]*sysin.TenantMemberListModel, 0), 0, nil
	}
	page, perPage := in.Page, in.PerPage
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	var members []*entity.AdminMember
	if err = mod.Page(page, perPage).OrderDesc(cols.Id).Scan(&members); err != nil {
		return nil, 0, gerror.Wrap(err, "获取租户成员列表失败！")
	}

	memberIds := make([]int64, 0, len(members))
	deptIds := make([]int64, 0, len(members))
	roleIds := make([]int64, 0, len(members))
	accountIds := make([]int64, 0, len(members))
	for _, m := range members {
		memberIds = append(memberIds, m.Id)
		if m.DeptId > 0 {
			deptIds = append(deptIds, m.DeptId)
		}
		if m.RoleId > 0 {
			roleIds = append(roleIds, m.RoleId)
		}
		if m.AccountId > 0 {
			accountIds = append(accountIds, m.AccountId)
		}
	}

	deptNames := make(map[int64]string)
	if len(deptIds) > 0 {
		dcols := dao.AdminDept.Columns()
		var depts []*entity.AdminDept
		if e := handler.Model(dao.AdminDept.Ctx(ctx), tenantOpsSharedOption()).
			Fields(dcols.Id, dcols.Name).WhereIn(dcols.Id, convert.UniqueSlice(deptIds)).Scan(&depts); e == nil {
			for _, d := range depts {
				deptNames[d.Id] = d.Name
			}
		}
	}
	roleNames := make(map[int64]string)
	if len(roleIds) > 0 {
		rcols := dao.AdminRole.Columns()
		var roles []*entity.AdminRole
		if e := handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
			Fields(rcols.Id, rcols.Name).WhereIn(rcols.Id, convert.UniqueSlice(roleIds)).Scan(&roles); e == nil {
			for _, r := range roles {
				roleNames[r.Id] = r.Name
			}
		}
	}
	postMap := make(map[int64][]int64)
	if len(memberIds) > 0 {
		mpCols := dao.AdminMemberPost.Columns()
		var mps []*entity.AdminMemberPost
		if e := handler.Model(dao.AdminMemberPost.Ctx(ctx), tenantOpsSharedOption()).
			Fields(mpCols.MemberId, mpCols.PostId).
			WhereIn(mpCols.MemberId, memberIds).Where(mpCols.TenantId, in.TenantId).Scan(&mps); e == nil {
			for _, mp := range mps {
				postMap[mp.MemberId] = append(postMap[mp.MemberId], mp.PostId)
			}
		}
	}
	accountMap := make(map[int64]*entity.AdminAccount)
	if len(accountIds) > 0 {
		acols := dao.AdminAccount.Columns()
		var accounts []*entity.AdminAccount
		if e := dao.AdminAccount.Ctx(ctx).Unscoped().
			Fields(acols.Id, acols.Username, acols.Mobile, acols.RealName, acols.Avatar, acols.Status).
			WhereIn(acols.Id, convert.UniqueSlice(accountIds)).Scan(&accounts); e == nil {
			for _, a := range accounts {
				accountMap[a.Id] = a
			}
		}
	}

	list = make([]*sysin.TenantMemberListModel, 0, len(members))
	for _, m := range members {
		row := &sysin.TenantMemberListModel{
			Id: m.Id, TenantId: m.TenantId, AccountId: m.AccountId,
			DeptId: m.DeptId, RoleId: m.RoleId,
			Username: m.Username, RealName: m.RealName, Avatar: m.Avatar,
			Sex: m.Sex, Qq: m.Qq, Email: m.Email, Mobile: m.Mobile,
			Birthday: m.Birthday, CityId: m.CityId, Address: m.Address, Remark: m.Remark,
			Status: m.Status, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
			DeptName: deptNames[m.DeptId], RoleName: roleNames[m.RoleId],
			PostIds: postMap[m.Id],
		}
		if row.PostIds == nil {
			row.PostIds = []int64{}
		}
		if a := accountMap[m.AccountId]; a != nil {
			row.AccountUsername = a.Username
			row.AccountMobile = a.Mobile
			row.AccountRealName = a.RealName
			row.AccountAvatar = a.Avatar
			row.AccountStatus = a.Status
		}
		list = append(list, row)
	}
	return list, totalCount, nil
}

// TenantMemberOptions 返回目标租户部门树、角色树、岗位列表
func (s *sSysTenant) TenantMemberOptions(ctx context.Context, in *sysin.TenantMemberOptionsInp) (res *sysin.TenantMemberOptionsModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return nil, err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return nil, err
	}
	res = &sysin.TenantMemberOptionsModel{
		DeptTree: make([]*sysin.TenantDeptTree, 0),
		RoleTree: make([]*sysin.TenantRoleTree, 0),
		PostList: make([]*entity.AdminPost, 0),
	}
	dcols := dao.AdminDept.Columns()
	var depts []*entity.AdminDept
	if err = handler.Model(dao.AdminDept.Ctx(ctx), tenantOpsSharedOption()).
		Where(dcols.TenantId, in.TenantId).Order("sort asc,id asc").Scan(&depts); err != nil {
		return nil, gerror.Wrap(err, "获取租户部门树失败，请稍后重试！")
	}
	res.DeptTree = tenantOpsDeptTree(depts)
	rcols := dao.AdminRole.Columns()
	var roles []*entity.AdminRole
	if err = handler.Model(dao.AdminRole.Ctx(ctx), tenantOpsSharedOption()).
		Where(rcols.TenantId, in.TenantId).Order("sort asc,id asc").Scan(&roles); err != nil {
		return nil, gerror.Wrap(err, "获取租户角色树失败，请稍后重试！")
	}
	res.RoleTree = tenantOpsRoleTree(0, roles)
	pcols := dao.AdminPost.Columns()
	var posts []*entity.AdminPost
	if err = handler.Model(dao.AdminPost.Ctx(ctx), tenantOpsSharedOption()).
		WhereIn(pcols.TenantId, []int64{0, in.TenantId}).Order("sort asc,id asc").Scan(&posts); err != nil {
		return nil, gerror.Wrap(err, "获取岗位列表失败，请稍后重试！")
	}
	res.PostList = posts
	return res, nil
}

// tenantOpsDeptTree 以「父节点不在结果集内」为根构建部门树（兼容租户根部门 pid 指向平台部门）。
func tenantOpsDeptTree(depts []*entity.AdminDept) []*sysin.TenantDeptTree {
	byId := make(map[int64]*entity.AdminDept, len(depts))
	for _, d := range depts {
		byId[d.Id] = d
	}
	children := make(map[int64][]*entity.AdminDept)
	roots := make([]*entity.AdminDept, 0)
	for _, d := range depts {
		if _, ok := byId[d.Pid]; ok && d.Pid != d.Id {
			children[d.Pid] = append(children[d.Pid], d)
		} else {
			roots = append(roots, d)
		}
	}
	var build func(d *entity.AdminDept) *sysin.TenantDeptTree
	build = func(d *entity.AdminDept) *sysin.TenantDeptTree {
		node := &sysin.TenantDeptTree{AdminDept: *d, Label: d.Name, Value: d.Id}
		for _, c := range children[d.Id] {
			node.Children = append(node.Children, build(c))
		}
		return node
	}
	out := make([]*sysin.TenantDeptTree, 0, len(roots))
	for _, r := range roots {
		out = append(out, build(r))
	}
	return out
}

func tenantOpsValidatePassword(password string) error {
	if password == "" {
		return gerror.New("密码不能为空")
	}
	n := len([]rune(password))
	if n < 6 || n > 16 {
		return gerror.New("密码长度需在6~16之间")
	}
	return nil
}

func tenantOpsTranslateUniqueErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case gstr.Contains(msg, "uk_admin_account_username"):
		return gerror.New("用户名已被使用（全局唯一），请更换后重试！")
	case gstr.Contains(msg, "uk_admin_account_mobile"):
		return gerror.New("手机号已被使用（全局唯一），请更换后重试！")
	case gstr.Contains(msg, "uk_admin_member_account_tenant"):
		return gerror.New("该账号已在本租户拥有成员关系")
	default:
		return err
	}
}

func tenantOpsCheckAccountUnique(ctx context.Context, username, mobile, email string, excludeAccountId int64) error {
	acols := dao.AdminAccount.Columns()
	check := func(field, value, label string) error {
		if strings.TrimSpace(value) == "" {
			return nil
		}
		m := dao.AdminAccount.Ctx(ctx).Safe().Unscoped().Where(field, value)
		if excludeAccountId > 0 {
			m = m.WhereNot(acols.Id, excludeAccountId)
		}
		exist, e := m.Exist()
		if e != nil {
			return gerror.Wrap(e, consts.ErrorORM)
		}
		if exist {
			return gerror.Newf("%s已被使用（全局唯一），请更换后重试！", label)
		}
		return nil
	}
	if e := check(acols.Username, username, "用户名"); e != nil {
		return e
	}
	if e := check(acols.Mobile, mobile, "手机号"); e != nil {
		return e
	}
	return check(acols.Email, email, "邮箱")
}

// TenantMemberEdit 目标租户内新增/更新成员（兼容 C 架构全局账号双写）
func (s *sSysTenant) TenantMemberEdit(ctx context.Context, in *sysin.TenantMemberEditInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if strings.TrimSpace(in.Username) == "" {
		return gerror.New("用户名不能为空")
	}
	if in.RoleId <= 0 {
		return gerror.New("角色不能为空")
	}
	if in.DeptId <= 0 {
		return gerror.New("部门不能为空")
	}
	if in.Status == 0 {
		in.Status = consts.StatusEnabled
	}
	if !validate.InSlice([]int{consts.StatusEnabled, consts.StatusDisable}, in.Status) {
		return gerror.New("状态不正确")
	}
	if in.Id == 0 {
		if err = tenantOpsValidatePassword(in.Password); err != nil {
			return err
		}
	} else if in.Password != "" {
		if err = tenantOpsValidatePassword(in.Password); err != nil {
			return err
		}
	}
	if err = s.tenantOpsDeptBelongs(ctx, in.TenantId, in.DeptId); err != nil {
		return err
	}
	if _, err = s.tenantOpsRole(ctx, in.TenantId, in.RoleId); err != nil {
		return err
	}
	if err = s.tenantOpsValidatePosts(ctx, in.TenantId, in.PostIds); err != nil {
		return err
	}

	mcols := dao.AdminMember.Columns()
	if in.Id > 0 {
		existing, err := s.tenantOpsMember(ctx, in.TenantId, in.Id)
		if err != nil {
			return err
		}
		if err = tenantOpsCheckAccountUnique(ctx, in.Username, in.Mobile, in.Email, existing.AccountId); err != nil {
			return err
		}
		var passwordHash string
		if in.Password != "" {
			if existing.Salt == "" {
				return gerror.New("该用户没有设置密码盐，请使用重置密码功能")
			}
			passwordHash = gmd5.MustEncryptString(in.Password + existing.Salt)
		}
		data := g.Map{
			mcols.DeptId:    in.DeptId,
			mcols.RoleId:    in.RoleId,
			mcols.Username:  in.Username,
			mcols.RealName:  in.RealName,
			mcols.Avatar:    in.Avatar, // 允许空 avatar，前端自动使用确定性默认头像
			mcols.Sex:       in.Sex,
			mcols.Qq:        in.Qq,
			mcols.Email:     in.Email,
			mcols.Mobile:    in.Mobile,
			mcols.Remark:    in.Remark,
			mcols.Status:    in.Status,
			mcols.Birthday:  in.Birthday,
			mcols.CityId:    in.CityId,
			mcols.Address:   in.Address,
			mcols.TenantId:  in.TenantId, // 强制锁定归属，防跨租户篡改
			mcols.UpdatedAt: gtime.Now(),
		}
		if passwordHash != "" {
			data[mcols.PasswordHash] = passwordHash
		}
		return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (e error) {
			res, ue := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
				WherePri(in.Id).Where(mcols.TenantId, in.TenantId).Data(data).Update()
			if ue != nil {
				if te := tenantOpsTranslateUniqueErr(ue); te != ue {
					return te
				}
				return gerror.Wrap(ue, "修改用户信息失败，请稍后重试！")
			}
			if e = hgorm.AssertAffected(res, "用户不存在或无权操作"); e != nil {
				return e
			}
			if e = tenantOpsReplaceMemberPosts(ctx, tx, in.TenantId, in.Id, in.PostIds); e != nil {
				return e
			}
			var fresh *entity.AdminMember
			if e = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&fresh); e != nil {
				return gerror.Wrap(e, "读取成员信息失败")
			}
			if fresh != nil {
				change := accountsync.CredentialChange{
					Password:   in.Password != "",
					Mobile:     existing.Mobile != fresh.Mobile,
					Status:     existing.Status != fresh.Status,
					Username:   existing.Username != fresh.Username,
					ResetToken: existing.PasswordResetToken != fresh.PasswordResetToken,
				}
				if _, e = accountsync.SyncFromMember(ctx, tx, fresh, change); e != nil {
					if te := tenantOpsTranslateUniqueErr(e); te != e {
						return te
					}
					return e
				}
				if change.Status && fresh.Status != consts.StatusEnabled {
					if e = accountsync.BumpSessionVersion(ctx, tx, fresh.Id); e != nil {
						return e
					}
				}
			}
			return nil
		})
	}

	// 新增成员
	if err = tenantOpsCheckAccountUnique(ctx, in.Username, in.Mobile, in.Email, 0); err != nil {
		return err
	}
	salt := grand.S(6)
	data := g.Map{
		mcols.DeptId:       in.DeptId,
		mcols.RoleId:       in.RoleId,
		mcols.Username:     in.Username,
		mcols.Salt:         salt,
		mcols.PasswordHash: gmd5.MustEncryptString(in.Password + salt),
		mcols.RealName:     in.RealName,
		mcols.Avatar:       in.Avatar,
		mcols.Sex:          in.Sex,
		mcols.Qq:           in.Qq,
		mcols.Email:        in.Email,
		mcols.Mobile:       in.Mobile,
		mcols.Remark:       in.Remark,
		mcols.Status:       in.Status,
		mcols.Birthday:     in.Birthday,
		mcols.CityId:       in.CityId,
		mcols.Address:      in.Address,
		mcols.TenantId:     in.TenantId,
		mcols.Pid:          0,
		mcols.Level:        1,
		mcols.Tree:         "",
		mcols.InviteCode:   grand.S(12),
		mcols.CreatedAt:    gtime.Now(),
		mcols.UpdatedAt:    gtime.Now(),
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (e error) {
		if e = s.AssertTenantMemberLimit(ctx, in.TenantId); e != nil {
			return e
		}
		id, ie := handler.Model(dao.AdminMember.Ctx(ctx), tenantOpsSharedOption()).
			Data(data).InsertAndGetId()
		if ie != nil {
			if te := tenantOpsTranslateUniqueErr(ie); te != ie {
				return te
			}
			return gerror.Wrap(ie, "新增用户失败，请稍后重试！")
		}
		if e = tenantOpsReplaceMemberPosts(ctx, tx, in.TenantId, id, in.PostIds); e != nil {
			return e
		}
		var created *entity.AdminMember
		if e = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(id).Scan(&created); e != nil {
			return gerror.Wrap(e, "读取新成员失败")
		}
		if created != nil {
			if _, e = accountsync.SyncFromMember(ctx, tx, created, accountsync.CredentialChange{}); e != nil {
				if te := tenantOpsTranslateUniqueErr(e); te != e {
					return te
				}
				return e
			}
		}
		return nil
	})
}

func tenantOpsReplaceMemberPosts(ctx context.Context, tx gdb.TX, tenantId, memberId int64, postIds []int64) error {
	mpCols := dao.AdminMemberPost.Columns()
	if _, err := tx.Model(dao.AdminMemberPost.Table()).Safe().Ctx(ctx).
		Where(mpCols.MemberId, memberId).Delete(); err != nil {
		return gerror.Wrap(err, "清理用户岗位失败，请稍后重试！")
	}
	ids := convert.UniqueSlice(postIds)
	if len(ids) == 0 {
		return nil
	}
	list := make(g.List, 0, len(ids))
	for _, postId := range ids {
		list = append(list, g.Map{
			mpCols.MemberId: memberId,
			mpCols.PostId:   postId,
			mpCols.TenantId: tenantId,
		})
	}
	if _, err := tx.Model(dao.AdminMemberPost.Table()).Safe().Ctx(ctx).Data(list).Insert(); err != nil {
		return gerror.Wrap(err, "更新用户岗位失败，请稍后重试！")
	}
	return nil
}

// TenantMemberStatus 更新目标租户成员状态
func (s *sSysTenant) TenantMemberStatus(ctx context.Context, in *sysin.TenantMemberStatusInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if !validate.InSlice([]int{consts.StatusEnabled, consts.StatusDisable}, in.Status) {
		return gerror.New("状态不正确")
	}
	member, err := s.tenantOpsMember(ctx, in.TenantId, in.Id)
	if err != nil {
		return err
	}
	mcols := dao.AdminMember.Columns()
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (e error) {
		res, ue := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			WherePri(in.Id).Where(mcols.TenantId, in.TenantId).
			Data(g.Map{mcols.Status: in.Status, mcols.UpdatedAt: gtime.Now()}).Update()
		if ue != nil {
			return gerror.Wrap(ue, "更新用户状态失败，请稍后重试！")
		}
		if e = hgorm.AssertAffected(res, "用户不存在或无权操作"); e != nil {
			return e
		}
		var fresh *entity.AdminMember
		if e = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&fresh); e != nil {
			return gerror.Wrap(e, "读取成员信息失败")
		}
		if fresh != nil {
			change := accountsync.CredentialChange{Status: member.Status != fresh.Status}
			if _, e = accountsync.SyncFromMember(ctx, tx, fresh, change); e != nil {
				return e
			}
			if e = accountsync.BumpSessionVersion(ctx, tx, fresh.Id); e != nil {
				return e
			}
		}
		return nil
	})
}

// TenantMemberResetPwd 重置目标租户成员密码并同步账号 + 递增 auth_version
func (s *sSysTenant) TenantMemberResetPwd(ctx context.Context, in *sysin.TenantMemberResetPwdInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if err = tenantOpsValidatePassword(in.Password); err != nil {
		return err
	}
	member, err := s.tenantOpsMember(ctx, in.TenantId, in.Id)
	if err != nil {
		return err
	}
	if member.Salt == "" {
		return gerror.New("该用户没有设置密码盐，无法重置密码")
	}
	mcols := dao.AdminMember.Columns()
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (e error) {
		res, ue := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			WherePri(in.Id).Where(mcols.TenantId, in.TenantId).
			Data(g.Map{
				mcols.PasswordHash: gmd5.MustEncryptString(in.Password + member.Salt),
				mcols.UpdatedAt:    gtime.Now(),
			}).Update()
		if ue != nil {
			return gerror.Wrap(ue, "重置用户密码失败，请稍后重试！")
		}
		if e = hgorm.AssertAffected(res, "用户不存在或无权操作"); e != nil {
			return e
		}
		var fresh *entity.AdminMember
		if e = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&fresh); e != nil {
			return gerror.Wrap(e, "读取成员信息失败")
		}
		if fresh != nil {
			if _, e = accountsync.SyncFromMember(ctx, tx, fresh, accountsync.CredentialChange{Password: true}); e != nil {
				return e
			}
		}
		return nil
	})
}

// TenantMemberDelete 删除目标租户成员（软删除成员关系，保留全局账号）
func (s *sSysTenant) TenantMemberDelete(ctx context.Context, in *sysin.TenantMemberDeleteInp) (err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, tenantOpsGuardAction); err != nil {
		return err
	}
	if _, err = s.tenantOpsEnsureTenant(ctx, in.TenantId); err != nil {
		return err
	}
	if _, err = s.tenantOpsMember(ctx, in.TenantId, in.Id); err != nil {
		return err
	}
	mcols := dao.AdminMember.Columns()
	mpCols := dao.AdminMemberPost.Columns()
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (e error) {
		res, ue := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			WherePri(in.Id).Where(mcols.TenantId, in.TenantId).
			Data(g.Map{mcols.DeletedAt: gtime.Now(), mcols.UpdatedAt: gtime.Now()}).Update()
		if ue != nil {
			return gerror.Wrap(ue, "删除用户失败，请稍后重试！")
		}
		if e = hgorm.AssertAffected(res, "用户不存在或无权操作"); e != nil {
			return e
		}
		if e = accountsync.BumpSessionVersion(ctx, tx, in.Id); e != nil {
			return e
		}
		if _, e = tx.Model(dao.AdminMemberPost.Table()).Safe().Ctx(ctx).
			Where(mpCols.MemberId, in.Id).Delete(); e != nil {
			return gerror.Wrap(e, "删除用户岗位失败，请稍后重试！")
		}
		return nil
	})
}

// fillTenantListStats 为租户列表批量填充成员数与角色数（两条 GROUP BY，零 N+1）。
func fillTenantListStats(ctx context.Context, list []*sysin.TenantListModel) {
	ids := make([]int64, 0, len(list))
	for _, v := range list {
		if v != nil && v.Id > 0 {
			ids = append(ids, v.Id)
		}
	}
	if len(ids) == 0 {
		return
	}
	ids = convert.UniqueSlice(ids)
	opt := &handler.Option{FilterAuth: false, SkipFilterTenant: true}

	memberMap := make(map[int64]int64)
	var memberAggs []*statsAgg
	if err := handler.Model(dao.AdminMember.Ctx(ctx), opt).
		Fields("tenant_id, COUNT(*) AS cnt").
		WhereIn(dao.AdminMember.Columns().TenantId, ids).
		Group("tenant_id").Scan(&memberAggs); err == nil {
		for _, a := range memberAggs {
			memberMap[a.TenantId] = a.Cnt
		}
	}

	roleMap := make(map[int64]int64)
	var roleAggs []*statsAgg
	if err := handler.Model(dao.AdminRole.Ctx(ctx), opt).
		Fields("tenant_id, COUNT(*) AS cnt").
		WhereIn(dao.AdminRole.Columns().TenantId, ids).
		Group("tenant_id").Scan(&roleAggs); err == nil {
		for _, a := range roleAggs {
			roleMap[a.TenantId] = a.Cnt
		}
	}

	for _, v := range list {
		if v == nil {
			continue
		}
		v.MemberCount = memberMap[v.Id]
		v.RoleCount = roleMap[v.Id]
	}
}
