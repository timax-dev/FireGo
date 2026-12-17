// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysTenant struct{}

func NewSysTenant() *sSysTenant {
	return &sSysTenant{}
}

func init() {
	service.RegisterSysTenant(NewSysTenant())
}

// Model 租户主数据ORM模型。
// 租户主数据为平台级数据，本身不含 tenant_id，仅平台角色可访问（由路由 + casbin 菜单权限控制），
// 因此显式跳过多租户过滤与数据权限过滤；统一经 handler.Model 入口。
func (s *sSysTenant) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{SkipFilterTenant: true})
	}
	return handler.Model(dao.SysTenant.Ctx(ctx), option...)
}

// assertPlatform 平台身份显式守卫（G-04 纵深防御）。
//
// 租户主数据为平台级且 Model 显式跳过租户过滤，一旦 casbin 误将 /tenant/* 授给租户角色，
// 即可读写全部租户。本守卫不依赖菜单授权，在 logic 层兜底拒绝，与路由/casbin 构成两层防线。
//
// fail-closed：身份未加载时 GetUser 为 nil，而 GetTenantId 对无身份返回 0（平台值），
// 若仅判 IsPlatform 会把「身份未知」误当平台放行，故必须同时要求身份存在。
// 错误码用 CodeSecurityReason(62)，与 casbin 拒绝口径一致，避免被当成服务器内部错误。
func (s *sSysTenant) assertPlatform(ctx context.Context) error {
	user := contexts.GetUser(ctx)
	if user == nil || user.TenantId != consts.PlatformTenantId {
		return gerror.NewCode(gcode.CodeSecurityReason, "租户管理仅限平台身份操作")
	}
	return nil
}

// List 获取租户列表
func (s *sSysTenant) List(ctx context.Context, in *sysin.TenantListInp) (list []*sysin.TenantListModel, totalCount int, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	mod := s.Model(ctx)
	cols := dao.SysTenant.Columns()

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

	// 到期区间筛选。不限期租户 expire_at IS NULL，不会被区间命中（符合筛选语义）。
	if len(in.ExpireAt) == 2 {
		mod = mod.WhereBetween(cols.ExpireAt, in.ExpireAt[0], in.ExpireAt[1])
	}

	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.Wrap(err, "获取租户列表失败！")
		return
	}

	if totalCount == 0 {
		return
	}

	err = mod.Page(in.Page, in.PerPage).OrderDesc(cols.Id).Scan(&list)
	if err != nil {
		return
	}
	// 冗余填充套餐名称与成员/角色/功能授权统计（平台级主数据，批量查询零 N+1）
	fillTenantPackageName(ctx, list)
	fillTenantListStats(ctx, list)
	fillTenantAuthListStats(ctx, list)
	return
}

// View 获取指定租户信息
func (s *sSysTenant) View(ctx context.Context, in *sysin.TenantViewInp) (res *sysin.TenantViewModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取租户信息失败，请稍后重试！")
		return
	}
	if res != nil && res.PackageId > 0 {
		if pkg := getPackageName(ctx, res.PackageId); pkg != "" {
			res.PackageName = pkg
		}
	}
	// 与 Info 口径一致：查不到必须报错。否则已软删/不存在的租户会返回
	// res=nil 且 err=nil，HTTP 侧成了「成功但数据为空」，调用方无从分辨。
	if res == nil {
		err = gerror.New("租户不存在或已被删除！")
		return
	}
	fillTenantAuthViewStats(ctx, res)
	return
}

// Info 获取本租户信息（租户端只读）。
// 租户ID 一律以 contexts.GetTenantId(ctx) 为准，忽略任何客户端传入，杜绝越权读取他租户。
// hg_sys_tenant 为平台主数据（无 tenant_id 列），复用 SkipFilterTenant 的 Model 并显式 WherePri(本租户)；
// 该表不含 tenant_id，兜底审计不会命中，阻断态下亦可正常读取。
// 平台身份（tenant_id<=0）无所属租户，返回 IsPlatform=true。
func (s *sSysTenant) Info(ctx context.Context) (res *sysin.TenantInfoModel, err error) {
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return &sysin.TenantInfoModel{IsPlatform: true}, nil
	}
	if err = s.Model(ctx).WherePri(tenantId).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取本租户信息失败，请稍后重试！")
		return
	}
	if res == nil {
		err = gerror.New("租户不存在或已被删除！")
		return
	}
	return
}

// assertCodeAvailable 租户编码可用性预检（G-12）
//
// 软删除后行仍在库中且可恢复，uk_sys_tenant_code 保持全局唯一（含已软删行），
// 编码必须继续保留、不可复用。而 hgorm.IsUnique 走默认软删过滤看不到已删行，
// 若只做常规预检会放行，随后撞 DB 唯一键抛出难懂的原始错误。
// 故这里补一次 Unscoped 预检，把冲突翻译成可操作的提示。
func (s *sSysTenant) assertCodeAvailable(ctx context.Context, code string, excludeId int64) (err error) {
	cols := dao.SysTenant.Columns()
	if err = hgorm.IsUnique(ctx, &dao.SysTenant, g.Map{cols.Code: code}, "租户编码已存在，请换一个", excludeId); err != nil {
		return
	}

	m := dao.SysTenant.Ctx(ctx).Unscoped().
		Where(cols.Code, code).
		WhereNotNull(cols.DeletedAt)
	if excludeId > 0 {
		m = m.WhereNot(cols.Id, excludeId)
	}
	deleted, err := m.Count()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if deleted > 0 {
		return gerror.New("该编码已被一个已删除的租户占用（数据保留可恢复，编码不再释放），请换一个")
	}
	return
}

// Edit 修改/新增租户
func (s *sSysTenant) Edit(ctx context.Context, in *sysin.TenantEditInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}

	// 编码唯一性（含已软删租户占用）
	if err = s.assertCodeAvailable(ctx, in.Code, in.Id); err != nil {
		return
	}

	// 修改
	if in.Id > 0 {
		n, e := s.Model(ctx).Fields(sysin.TenantUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if e != nil {
			return e
		}
		if err = hgorm.AssertAffected(n, "租户不存在或已被删除"); err != nil {
			return
		}
		// 状态/到期等变更可能影响可用性，立即失效短时缓存并广播至集群（G-10/G-11）
		s.invalidateUsableCache(ctx, in.Id)
		return
	}

	// 新增
	_, err = s.Model(ctx).Fields(sysin.TenantInsertFields{}).Data(in).OmitEmptyData().Insert()
	return
}

// Delete 删除租户（G-12，决策 D3：软删除 + 停用）
//
// 语义：只做软删除，数据全部保留、可恢复，不物理删除任何行，因此不会产生孤儿数据。
// 同事务把 status 置为停用，作为双保险：即便某处漏了软删过滤，
// checkTenantUsable 仍会因停用而拒绝登录与代管。
//
// 与旧实现的差别：旧版是硬删除且「租户下有成员即拒删」。改为软删除后该前置限制取消——
// 成员数据原样保留，其登录会被 checkTenantUsable 拒绝（租户已停用且已软删），
// 不存在孤儿数据；若将来需要恢复租户，成员关系仍完整可用。
func (s *sSysTenant) Delete(ctx context.Context, in *sysin.TenantDeleteInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	// Id 为 interface{}，单个与批量共用同一入口，统一归一为去重后的 ID 列表。
	ids := make([]int64, 0)
	seen := make(map[int64]bool)
	for _, id := range gconv.Int64s(in.Id) {
		if id <= 0 {
			return gerror.New("租户ID不合法")
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return gerror.New("请选择要删除的租户")
	}

	cols := dao.SysTenant.Columns()
	// 存在性校验走默认软删过滤：已删租户不可重复删除。
	// 要求全部命中，避免批量里混入不存在的 ID 时静默「部分成功」。
	exists, err := s.Model(ctx).WhereIn(cols.Id, ids).Count()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if exists != len(ids) {
		return gerror.New("部分租户不存在或已被删除，请刷新后重试！")
	}

	err = dao.SysTenant.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 先停用，再软删；两步必须同事务，避免留下「已删但仍启用」的中间态。
		// 批量操作：上方已用 Count 校验全部命中，这里再校验实际影响行数，
		// 防止校验后到写入前被并发删除，导致「部分成功」却返回成功。
		n1, e := s.Model(ctx).WhereIn(cols.Id, ids).Data(cols.Status, consts.TenantStatusDisabled).Update()
		if e != nil {
			return gerror.Wrap(e, "停用租户失败，请稍后重试！")
		}
		if aff, _ := n1.RowsAffected(); aff != int64(len(ids)) {
			return gerror.New("部分租户状态已被改变，请刷新后重试")
		}
		n2, e := s.Model(ctx).WhereIn(cols.Id, ids).Delete()
		if e != nil {
			return gerror.Wrap(e, "删除租户失败，请稍后重试！")
		}
		if aff, _ := n2.RowsAffected(); aff != int64(len(ids)) {
			return gerror.New("部分租户已被删除，请刷新后重试")
		}
		return nil
	})
	if err == nil {
		// 删除即停用，立即失效可用性缓存，成员下一请求即被拒（G-10/G-11）
		for _, id := range ids {
			s.invalidateUsableCache(ctx, id)
		}
	}
	return
}

// Status 更新租户状态
func (s *sSysTenant) Status(ctx context.Context, in *sysin.TenantStatusInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	n, e := s.Model(ctx).WherePri(in.Id).Data(dao.SysTenant.Columns().Status, in.Status).Update()
	if e != nil {
		return e
	}
	if err = hgorm.AssertAffected(n, "租户不存在或已被删除"); err != nil {
		return
	}
	// 停用/启用立即生效，不等 TTL（G-10/G-11）
	s.invalidateUsableCache(ctx, in.Id)
	return
}

// Export 导出租户
func (s *sSysTenant) Export(ctx context.Context, in *sysin.TenantListInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	tags, err := convert.GetEntityDescTags(sysin.TenantExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出租户-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.TenantExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Open 开通租户：单事务编排「租户主数据 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号」。
//
// 与 Edit 的分工：Edit 只维护租户主数据行（历史回填/改资料），Open 交付一个可登录的租户。
// 仅平台超管可执行，原因有二：
//  1. 开通必然跨租户写入（新 tenant_id 下的部门/角色/成员），平台身份下 SaveTenant 不重写归属，
//     必须显式赋值，属平台代租户写入；
//  2. 负责人账号复用 AdminMember().Edit()，其 VerifyRoleId 对非超管会按租户过滤裁剪角色，
//     看不到刚建的新租户角色。
//
// 任一步失败整体回滚（gf 嵌套事务走保存点，内层 Edit 的事务不会独立提交）。
func (s *sSysTenant) Open(ctx context.Context, in *sysin.TenantOpenInp) (res *sysin.TenantOpenModel, err error) {
	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		return nil, gerror.New("开通租户仅限平台超管操作")
	}
	if in.MemberLimit < 0 {
		return nil, gerror.New("成员数上限不能为负")
	}
	if in.CopyFromTenantId < 0 {
		return nil, gerror.New("复制来源租户ID不正确")
	}

	cols := dao.SysTenant.Columns()
	if err = s.assertCodeAvailable(ctx, in.Code, 0); err != nil {
		return nil, err
	}

	// 用户名全局预检：G-05（决策 D1）已把唯一索引收口为全局唯一（uk_admin_member_username），
	// 登录按 username 跨租户定位账号（site.go 登录路径），重名会造成登录歧义。
	// 此处按全局口径预检；DB 唯一索引才是并发安全的权威，预检只为提前给出友好提示。
	// 平台身份不受租户过滤与审计限制，此处显式跳过过滤以取得全局视角。
	exist, err := handler.Model(dao.AdminMember.Ctx(ctx), &handler.Option{SkipFilterTenant: true, FilterAuth: false}).
		Where(dao.AdminMember.Columns().Username, in.Username).Exist()
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if exist {
		return nil, gerror.New("负责人用户名已被占用（含其他租户），请换一个")
	}

	// 套餐：校验存在/启用；未显式指定到期时间时，按套餐默认时长自动计算
	if in.PackageId > 0 {
		pkg, perr := getEnabledPackage(ctx, in.PackageId)
		if perr != nil {
			return nil, perr
		}
		if in.ExpireAt == nil && pkg.DurationDays > 0 {
			in.ExpireAt = gtime.Now().AddDate(0, 0, pkg.DurationDays)
		}
	}

	// 菜单授权范围：显式 menuIds 优先，否则从模板角色复制；都没有则不授权（最小权限）。
	menuIds, err := s.resolveOpenMenuIds(ctx, in)
	if err != nil {
		return nil, err
	}

	res = new(sysin.TenantOpenModel)
	res.MenuIds = menuIds

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 1. 租户主数据
		tStatus := consts.TenantStatusEnabled
		tProv := ProvisioningActive
		if in.RequireAcceptance {
			tStatus = consts.TenantStatusDisabled
			tProv = ProvisioningPending
		}
		tenantId, err := s.Model(ctx).Data(g.Map{
			cols.Name:               in.Name,
			cols.Code:               in.Code,
			cols.Status:             tStatus,
			cols.ExpireAt:           in.ExpireAt,
			cols.PackageId:          in.PackageId,
			cols.MemberLimit:        in.MemberLimit,
			cols.AuthInitialized:    1,
			cols.Domain:             in.Domain,
			cols.Remark:             in.Remark,
			cols.ProvisioningStatus: tProv,
		}).OmitEmptyData().InsertAndGetId()
		if err != nil {
			return gerror.Wrap(err, "开通租户失败：写入租户主数据出错")
		}
		res.TenantId = tenantId

		// 2. 根部门（type=tenant），归属显式指向新租户
		deptPid := in.DeptPid
		if deptPid <= 0 {
			deptPid, err = s.platformRootDeptId(ctx)
			if err != nil {
				return err
			}
		}
		deptCols := dao.AdminDept.Columns()
		pid, level, tr, err := hgorm.AutoUpdateTree(ctx, &dao.AdminDept, 0, deptPid)
		if err != nil {
			return gerror.Wrap(err, "开通租户失败：生成部门关系树出错")
		}
		deptId, err := handler.Model(dao.AdminDept.Ctx(ctx), &handler.Option{FilterAuth: false}).Data(g.Map{
			deptCols.Pid:      pid,
			deptCols.Name:     in.DeptName,
			deptCols.Type:     consts.DeptTypeTenant,
			deptCols.Level:    level,
			deptCols.Tree:     tr,
			deptCols.Status:   consts.StatusEnabled,
			deptCols.TenantId: tenantId,
		}).OmitEmptyData().InsertAndGetId()
		if err != nil {
			return gerror.Wrap(err, "开通租户失败：创建根部门出错")
		}
		res.DeptId = deptId

		// 3. 租户管理员角色。RoleInsertFields 白名单不含 tenant_id，无法复用 AdminRole().Edit()
		//    （会落平台归属），故经统一入口显式赋归属。
		//    pid=0：租户内自治根角色，不挂平台角色下，避免跨租户角色血缘。
		roleCols := dao.AdminRole.Columns()
		rolePid, roleLevel, roleTree, err := hgorm.GenSubTree(ctx, &dao.AdminRole, 0)
		if err != nil {
			return gerror.Wrap(err, "开通租户失败：生成角色关系树出错")
		}
		roleId, err := handler.Model(dao.AdminRole.Ctx(ctx), &handler.Option{FilterAuth: false}).Data(g.Map{
			roleCols.Pid:       rolePid,
			roleCols.Name:      in.RoleName,
			roleCols.Key:       in.RoleKey,
			roleCols.Level:     roleLevel,
			roleCols.Tree:      roleTree,
			roleCols.DataScope: consts.RoleDataSelfAndAllSub,
			roleCols.Status:    consts.StatusEnabled,
			roleCols.TenantId:  tenantId,
		}).OmitEmptyData().InsertAndGetId()
		if err != nil {
			return gerror.Wrap(err, "开通租户失败：创建管理员角色出错")
		}
		res.RoleId = roleId

		// 4. 菜单授权（hg_admin_role_menu 无 tenant_id，属平台定义表）
		if len(menuIds) > 0 {
			list := make(g.List, 0, len(menuIds))
			for _, v := range menuIds {
				list = append(list, g.Map{"role_id": roleId, "menu_id": v})
			}
			if _, err = handler.Model(dao.AdminRoleMenu.Ctx(ctx)).Data(list).OmitEmptyData().Insert(); err != nil {
				return gerror.Wrap(err, "开通租户失败：授予菜单权限出错")
			}
			// UPG-AUTH1：同步写入租户功能授权天花板，新租户开箱即拥有完整能力边界
			tmCols := dao.SysTenantMenu.Columns()
			tmList := make(g.List, 0, len(menuIds))
			for _, v := range menuIds {
				tmList = append(tmList, g.Map{
					tmCols.TenantId:  tenantId,
					tmCols.MenuId:    v,
					tmCols.CreatedAt: gtime.Now(),
				})
			}
			if _, err = tx.Model(dao.SysTenantMenu.Table()).Safe().Ctx(ctx).Data(tmList).Insert(); err != nil {
				return gerror.Wrap(err, "开通租户失败：写入租户功能授权出错")
			}
		}

		// 5. 负责人账号：复用成员 Edit，归属自动按目标部门推导（已被 M01～M03 覆盖），
		//    密码盐/邀请码/关系树/头像均由其统一处理。内层事务走保存点，随外层一并回滚。
		memberStatus := consts.StatusEnabled
		if in.RequireAcceptance {
			memberStatus = consts.StatusDisable // 接受后激活
		}
		memberInp := &adminin.MemberEditInp{
			Username: in.Username,
			Password: in.Password,
			RealName: in.RealName,
			Mobile:   in.Mobile,
			DeptId:   deptId,
			RoleId:   roleId,
			Status:   memberStatus,
		}
		if err = service.AdminMember().Edit(ctx, memberInp); err != nil {
			return gerror.Wrap(err, "开通租户失败：创建负责人账号出错")
		}
		res.MemberId = memberInp.Id
		if res.MemberId <= 0 {
			// Edit 新增分支不一定回填 Id，按用户名回查（本事务内可见）。
			// P0-03：平台默认只读 tenant_id=0，回查刚建在他租户的负责人需跨租户读取。
			id, e := handler.Model(dao.AdminMember.Ctx(ctx), handler.PlatformOpsOption()).
				Fields(dao.AdminMember.Columns().Id).Where(dao.AdminMember.Columns().Username, in.Username).Value()
			if e != nil {
				return gerror.Wrap(e, "开通租户失败：回查负责人账号出错")
			}
			res.MemberId = id.Int64()
		}
		if res.MemberId <= 0 {
			return gerror.New("开通租户失败：负责人账号未创建成功")
		}

		// P4-02 两阶段开通：创建 pending 邀请，绑定租户/成员/账号快照
		if in.RequireAcceptance {
			accId, _ := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
				Fields(dao.AdminMember.Columns().AccountId).WherePri(res.MemberId).Value()
			invId, rawTok, ierr := CreateInviteWithToken(ctx, tx, &entity.AdminTenantInvite{
				TenantId: tenantId, AccountId: accId.Int64(), MemberId: res.MemberId,
				DeptId: deptId, RoleId: roleId, Username: in.Username, Mobile: in.Mobile,
			})
			if ierr != nil {
				return gerror.Wrap(ierr, "开通租户失败：创建接受邀请出错")
			}
			res.InviteId = invId
			res.InviteToken = rawTok
			res.PendingAcceptance = true
		}
		res.ProvisioningStatus = tProv
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 权限刷新放在事务提交后，与 AdminRole().Edit() 口径一致
	if len(menuIds) > 0 {
		if err = global.RefreshCasbinCluster(ctx); err != nil {
			return nil, gerror.Wrap(err, "租户已开通，但权限刷新失败，请稍后在角色管理中重新保存或联系管理员")
		}
	}
	return res, nil
}

// resolveOpenMenuIds 解析开通时的菜单授权范围，并剔除平台专属菜单。
//
// 安全约束：租户角色不得获得租户管理菜单。SysTenant.Model 显式跳过租户过滤（主数据为平台级），
// 一旦租户角色拿到 /tenant/* 权限，即可读写全部租户，故在此强制排除该子树。
func (s *sSysTenant) resolveOpenMenuIds(ctx context.Context, in *sysin.TenantOpenInp) (ids []int64, err error) {
	// 授权来源优先级：显式 menuIds > 模板角色 > 所选套餐的功能授权 > 不授权（最小权限）。
	// 套餐授权放在模板角色之后：显式选择永远优先，套餐作为「有默认值可省事」的兜底。
	// 都没有时保持最小权限，不隐式放开全量。
	if len(in.MenuIds) > 0 {
		ids = convert.UniqueSlice(in.MenuIds)
	} else if in.CopyFromTenantId > 0 {
		var source *entity.SysTenant
		if err = s.Model(ctx).Fields(dao.SysTenant.Columns().Id).WherePri(in.CopyFromTenantId).Scan(&source); err != nil {
			return nil, gerror.Wrap(err, consts.ErrorORM)
		}
		if source == nil {
			return nil, gerror.New("复制来源租户不存在或已被删除")
		}
		values, e := handler.Model(dao.SysTenantMenu.Ctx(ctx), handler.PlatformOpsOption()).
			Fields(dao.SysTenantMenu.Columns().MenuId).
			Where(dao.SysTenantMenu.Columns().TenantId, in.CopyFromTenantId).Array()
		if e != nil {
			return nil, gerror.Wrap(e, consts.ErrorORM)
		}
		ids = g.NewVar(values).Int64s()
	} else if in.TemplateRoleId > 0 {
		var role *entity.AdminRole
		// P0-03：模板角色可能属于目标租户，平台开通需跨租户读取。
		if err = handler.Model(dao.AdminRole.Ctx(ctx), handler.PlatformOpsOption()).
			WherePri(in.TemplateRoleId).Scan(&role); err != nil {
			return nil, gerror.Wrap(err, consts.ErrorORM)
		}
		if role == nil {
			return nil, gerror.New("模板角色不存在")
		}
		values, err := handler.Model(dao.AdminRoleMenu.Ctx(ctx)).
			Fields(dao.AdminRoleMenu.Columns().MenuId).
			Where(dao.AdminRoleMenu.Columns().RoleId, in.TemplateRoleId).Array()
		if err != nil {
			return nil, gerror.Wrap(err, consts.ErrorORM)
		}
		ids = g.NewVar(values).Int64s()
	} else if in.PackageId > 0 {
		// 套餐功能范围：把套餐固化的菜单集合作为该租户管理员角色的初始授权。
		// 表为平台级配置（无 tenant_id），跨租户读取不受租户过滤影响；
		// 此处已由 Open 的「平台超管 + 套餐启用」前置校验兜底，故直接读取。
		values, e := handler.Model(dao.SysPackageMenu.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
			Fields(dao.SysPackageMenu.Columns().MenuId).
			Where(dao.SysPackageMenu.Columns().PackageId, in.PackageId).
			Array()
		if e != nil {
			return nil, gerror.Wrap(e, consts.ErrorORM)
		}
		ids = g.NewVar(values).Int64s()
	}
	if len(ids) == 0 {
		return nil, nil
	}

	// 排除平台专属菜单及其按钮子树。
	//
	// 不能只排除 /tenant/*：定时任务、黑名单、菜单、代码生成、插件安装、服务许可证、
	// 套餐档案都是平台统一维护的共享数据（表无 tenant_id，读写不受租户过滤约束），
	// 授予租户角色等于给出跨租户写权限。清单集中在 consts.PlatformOnlyModules，
	// 与逻辑层守卫 hgorm.RequirePlatformIdentity、套餐授权校验、代码生成器同源。
	//
	// 两类节点必须分别处理：
	//   - 按钮/页面：permissions 以 "/" 开头的权限路径，按前缀 LIKE 命中；
	//   - 目录/无权限菜单：permissions 为空、只有 name，按登记表 MenuNames 精确匹配。
	// 只做前缀匹配会让目录节点漏网，租户侧残留空目录。
	menuCols := dao.AdminMenu.Columns()
	mod := handler.Model(dao.AdminMenu.Ctx(ctx)).Fields(menuCols.Id)
	menuNames := consts.PlatformOnlyMenuNames()
	conds := make([]string, 0, len(consts.PlatformOnlyPermissionPrefixes)+1)
	args := make([]any, 0, len(consts.PlatformOnlyPermissionPrefixes)+1)
	for _, prefix := range consts.PlatformOnlyPermissionPrefixes {
		conds = append(conds, menuCols.Permissions+" LIKE ?")
		args = append(args, prefix+"%")
	}
	// 页面级菜单用 name 标识（如 system_tenant），无 permissions，按登记表精确匹配。
	if len(menuNames) > 0 {
		conds = append(conds, menuCols.Name+" IN (?)")
		args = append(args, menuNames)
	}
	blocked, err := mod.Where(gstr.Join(conds, " OR "), args...).Array()
	if err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	exclude := make(map[int64]struct{})
	for _, v := range g.NewVar(blocked).Int64s() {
		exclude[v] = struct{}{}
	}
	// 按钮子级按 tree 整词匹配一并排除
	for _, v := range g.NewVar(blocked).Int64s() {
		children, e := handler.Model(dao.AdminMenu.Ctx(ctx)).Fields(menuCols.Id).
			WhereLike(menuCols.Tree, "%"+tree.GetIdLabel(v)+"%").Array()
		if e != nil {
			return nil, gerror.Wrap(e, consts.ErrorORM)
		}
		for _, c := range g.NewVar(children).Int64s() {
			exclude[c] = struct{}{}
		}
	}

	kept := make([]int64, 0, len(ids))
	for _, v := range ids {
		if _, ok := exclude[v]; ok {
			continue
		}
		kept = append(kept, v)
	}
	return kept, nil
}

// platformRootDeptId 取平台根公司部门ID（type=company 且 pid=0），作为新租户根部门的默认上级。
func (s *sSysTenant) platformRootDeptId(ctx context.Context) (id int64, err error) {
	cols := dao.AdminDept.Columns()
	val, err := handler.Model(dao.AdminDept.Ctx(ctx), &handler.Option{FilterAuth: false}).
		Fields(cols.Id).Where(cols.Type, consts.DeptTypeCompany).Where(cols.Pid, 0).OrderAsc(cols.Id).Value()
	if err != nil {
		return 0, gerror.Wrap(err, consts.ErrorORM)
	}
	id = val.Int64()
	if id <= 0 {
		return 0, gerror.New("未找到平台根公司部门，请先初始化组织或显式指定 deptPid")
	}
	return id, nil
}

// Renew 租户续期。到期拒绝登录/请求已由 resolveTenant 落地，这里提供运维续期入口。
// expireAt 留空表示改为不限期（写 NULL）。
func (s *sSysTenant) Renew(ctx context.Context, in *sysin.TenantRenewInp) (res *sysin.TenantRenewModel, err error) {
	if !service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx)) {
		return nil, gerror.New("租户续期仅限平台超管操作")
	}

	var tenant *entity.SysTenant
	if err = s.Model(ctx).WherePri(in.Id).Scan(&tenant); err != nil {
		return nil, gerror.Wrap(err, consts.ErrorORM)
	}
	if tenant == nil {
		return nil, gerror.New("租户不存在或已被删除")
	}

	// 显式写 NULL 需绕过 OmitEmptyData，故用 Data 指定列
	n, e := s.Model(ctx).WherePri(in.Id).Data(dao.SysTenant.Columns().ExpireAt, in.ExpireAt).Update()
	if e != nil {
		return nil, gerror.Wrap(e, "租户续期失败，请稍后重试！")
	}
	if e = hgorm.AssertAffected(n, "租户不存在或已被删除"); e != nil {
		return nil, e
	}
	// 到期时间变更立即失效缓存，续期/缩短即时生效（G-10/G-11）
	s.invalidateUsableCache(ctx, in.Id)
	return &sysin.TenantRenewModel{Id: in.Id, ExpireAt: in.ExpireAt}, nil
}

// invalidateUsableCache 失效租户可用性缓存：先清本进程，再广播至集群其他节点（G-11）。
//
// 本地失效保证处理变更的节点立即生效；广播使其他节点不等 TTL（默认 30 秒）即收敛，
// 避免「已停用租户在另一节点仍可操作」的安全窗口。
// 广播沿用既有集群通道（redis 发布订阅，system.isCluster 开启时生效），
// 未开启集群或 redis 异常时只记 warning，不影响本地失效与鉴权。
func (s *sSysTenant) invalidateUsableCache(ctx context.Context, tenantId int64) {
	tenantconf.InvalidateTenantCache(ctx, tenantId)
	global.PublishClusterSync(ctx, consts.ClusterSyncTenantUsable, tenantId)
}

// statsAgg 跨租户聚合行（GROUP BY tenant_id）。
type statsAgg struct {
	TenantId int64 `orm:"tenant_id"`
	Cnt      int64 `orm:"cnt"`
	Size     int64 `orm:"size"`
}

// Stats 租户维度基础统计（G-09：成员数/订单数/附件存储）。
//
// 口径：
//   - 平台运营数据，assertPlatform 守卫（与 List 同级）；代管态下与 /tenant/list 一致仍看全量。
//   - 成员数为现存成员行（hg_admin_member 无软删列，删除即物理删除）；租户列表排除软删（G-12）；
//     订单为 hg_admin_order 充值订单；存储为 hg_sys_attachment.size 字节合计。
//   - 汇总（summary）仅统计租户行（tenantId>0），平台自身行单列供参照。
//   - 三条 GROUP BY 聚合一次取回，避免逐租户 N+1 查询。
//
// 跨租户聚合必须显式 SkipFilterTenant（同时关闭 FilterAuth 数据权限裁剪），
// 与租户主数据 Model 同口径；assertPlatform 已保证平台身份，审计钩子对平台永不触发，
// 不存在隔离绕过（G-04/G-05 口径）。
func (s *sSysTenant) Stats(ctx context.Context, in *sysin.TenantStatsInp) (list []*sysin.TenantStatsModel, summary *sysin.TenantStatsSummary, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return
	}
	summary = new(sysin.TenantStatsSummary)
	list = make([]*sysin.TenantStatsModel, 0)

	opt := &handler.Option{SkipFilterTenant: true}
	scope := func(m *gdb.Model) *gdb.Model {
		if in.TenantId > 0 {
			return m.Where("tenant_id", in.TenantId)
		}
		return m
	}

	// 1. 成员数（hg_admin_member 无软删列，删除即物理删除，现存行即有效成员）
	var memberAggs []*statsAgg
	if err = scope(handler.Model(dao.AdminMember.Ctx(ctx), opt)).
		Fields("tenant_id, COUNT(*) AS cnt").
		Group("tenant_id").Scan(&memberAggs); err != nil {
		return nil, nil, gerror.Wrap(err, "统计租户成员数失败")
	}
	memberMap := make(map[int64]int64, len(memberAggs))
	for _, a := range memberAggs {
		memberMap[a.TenantId] = a.Cnt
	}

	// 2. 充值订单数（hg_admin_order 无软删列）
	var orderAggs []*statsAgg
	if err = scope(handler.Model(dao.AdminOrder.Ctx(ctx), opt)).
		Fields("tenant_id, COUNT(*) AS cnt").
		Group("tenant_id").Scan(&orderAggs); err != nil {
		return nil, nil, gerror.Wrap(err, "统计租户订单数失败")
	}
	orderMap := make(map[int64]int64, len(orderAggs))
	for _, a := range orderAggs {
		orderMap[a.TenantId] = a.Cnt
	}

	// 3. 附件件数与存储字节（hg_sys_attachment 无软删列）
	var attachAggs []*statsAgg
	if err = scope(handler.Model(dao.SysAttachment.Ctx(ctx), opt)).
		Fields("tenant_id, COUNT(*) AS cnt, COALESCE(SUM(size), 0) AS size").
		Group("tenant_id").Scan(&attachAggs); err != nil {
		return nil, nil, gerror.Wrap(err, "统计租户附件存储失败")
	}
	attachCntMap := make(map[int64]int64, len(attachAggs))
	attachSizeMap := make(map[int64]int64, len(attachAggs))
	for _, a := range attachAggs {
		attachCntMap[a.TenantId] = a.Cnt
		attachSizeMap[a.TenantId] = a.Size
	}

	buildRow := func(id int64, name, code string, status int, expireAt *gtime.Time) *sysin.TenantStatsModel {
		return &sysin.TenantStatsModel{
			TenantId:        id,
			TenantName:      name,
			TenantCode:      code,
			Status:          status,
			ExpireAt:        expireAt,
			MemberCount:     memberMap[id],
			OrderCount:      orderMap[id],
			AttachmentCount: attachCntMap[id],
			StorageSize:     attachSizeMap[id],
		}
	}

	// 4. 平台自身行（仅全量统计时返回）
	if in.TenantId == 0 {
		list = append(list, buildRow(consts.PlatformTenantId, "平台", "platform", consts.TenantStatusEnabled, nil))
	}

	// 5. 租户行（软删由 gf 软删机制自动排除），并累计租户维度汇总
	var tenants []*entity.SysTenant
	tmod := s.Model(ctx)
	if in.TenantId > 0 {
		tmod = tmod.Where(dao.SysTenant.Columns().Id, in.TenantId)
	}
	if err = tmod.OrderAsc(dao.SysTenant.Columns().Id).Scan(&tenants); err != nil {
		return nil, nil, gerror.Wrap(err, "获取租户列表失败")
	}
	for _, t := range tenants {
		row := buildRow(t.Id, t.Name, t.Code, t.Status, t.ExpireAt)
		list = append(list, row)
		summary.TenantCount++
		if t.Status == consts.TenantStatusEnabled {
			summary.EnabledCount++
		}
		summary.MemberCount += row.MemberCount
		summary.OrderCount += row.OrderCount
		summary.AttachmentCount += row.AttachmentCount
		summary.StorageSize += row.StorageSize
	}
	return
}

// fillTenantPackageName 为租户列表批量填充套餐名称（平台级主数据）。
func fillTenantPackageName(ctx context.Context, list []*sysin.TenantListModel) {
	ids := make([]int64, 0, len(list))
	for _, v := range list {
		if v.PackageId > 0 {
			ids = append(ids, v.PackageId)
		}
	}
	if len(ids) == 0 {
		return
	}
	rows, err := dao.SysPackage.Ctx(ctx).Safe().Unscoped().
		Fields(dao.SysPackage.Columns().Id, dao.SysPackage.Columns().Name).
		WhereIn(dao.SysPackage.Columns().Id, convert.UniqueSlice(ids)).All()
	if err != nil {
		return
	}
	names := make(map[int64]string, len(rows))
	for _, r := range rows {
		names[r["id"].Int64()] = r["name"].String()
	}
	for _, v := range list {
		v.PackageName = names[v.PackageId]
	}
}

// getPackageName 查询单个套餐名称。
func getPackageName(ctx context.Context, id int64) string {
	v, err := dao.SysPackage.Ctx(ctx).Safe().Unscoped().
		Fields(dao.SysPackage.Columns().Name).WherePri(id).Value()
	if err != nil {
		return ""
	}
	return v.String()
}

// getEnabledPackage 读取并校验套餐（存在、启用）。
func getEnabledPackage(ctx context.Context, id int64) (pkg *entity.SysPackage, err error) {
	if err = dao.SysPackage.Ctx(ctx).Safe().WherePri(id).Scan(&pkg); err != nil {
		return nil, gerror.Wrap(err, "读取套餐失败，请稍后重试！")
	}
	if pkg == nil {
		return nil, gerror.New("套餐不存在")
	}
	if pkg.Status != consts.StatusEnabled {
		return nil, gerror.New("套餐已停用，请选择其他套餐")
	}
	return pkg, nil
}
