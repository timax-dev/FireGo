// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/simple"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

type sAdminSite struct{}

func NewAdminSite() *sAdminSite {
	return &sAdminSite{}
}

func init() {
	service.RegisterAdminSite(NewAdminSite())
}

// Register 账号注册
//
// P0-11：多租户环境禁止现有自助注册。
// 裸 DAO 注册不会显式设置租户归属（会落到平台 tenant_id=0），且与「全局账号 + 租户成员
// 关系」目标架构冲突（自助注册无法确定加入哪个租户）。多租户部署一律拒绝；单租户专用
// 部署可在配置 multiTenant.enable=false 时显式允许（且仍需 basicRegisterSwitch=1）。
func (s *sAdminSite) Register(ctx context.Context, in *adminin.RegisterInp) (err error) {
	if err = s.assertRegisterAllowed(ctx); err != nil {
		return
	}

	config, err := service.SysConfig().GetLogin(ctx)
	if err != nil {
		return
	}

	if config.ForceInvite == 1 && in.InviteCode == "" {
		err = gerror.New("请填写邀请码")
		return
	}

	var data adminin.MemberAddInp

	// 默认上级
	data.Pid = 1

	// 存在邀请人
	if in.InviteCode != "" {
		pmb, err := service.AdminMember().GetIdByCode(ctx, &adminin.GetIdByCodeInp{Code: in.InviteCode})
		if err != nil {
			return err
		}

		if pmb == nil {
			err = gerror.New("邀请人信息不存在")
			return err
		}

		data.Pid = pmb.Id
	}

	if config.RegisterSwitch != 1 {
		err = gerror.New("管理员未开放注册")
		return
	}

	if config.RoleId < 1 {
		err = gerror.New("管理员未配置默认角色")
		return
	}

	if config.DeptId < 1 {
		err = gerror.New("管理员未配置默认部门")
		return
	}

	// 验证唯一性
	err = service.AdminMember().VerifyUnique(ctx, &adminin.VerifyUniqueInp{
		Where: g.Map{
			dao.AdminMember.Columns().Username: in.Username,
			dao.AdminMember.Columns().Mobile:   in.Mobile,
		},
	})
	if err != nil {
		return
	}

	// 验证短信验证码
	err = service.SysSmsLog().VerifyCode(ctx, &sysin.VerifyCodeInp{
		Event:  consts.SmsTemplateRegister,
		Mobile: in.Mobile,
		Code:   in.Code,
	})
	if err != nil {
		return
	}

	data.MemberEditInp = &adminin.MemberEditInp{
		Id:       0,
		RoleId:   config.RoleId,
		PostIds:  config.PostIds,
		DeptId:   config.DeptId,
		Username: in.Username,
		Password: in.Password,
		RealName: "",
		Avatar:   config.Avatar,
		Sex:      3, // 保密
		Mobile:   in.Mobile,
		Status:   consts.StatusEnabled,
	}
	data.Salt = grand.S(6)
	data.InviteCode = grand.S(12)
	data.PasswordHash = gmd5.MustEncryptString(data.Password + data.Salt)
	data.Level, data.Tree, err = service.AdminMember().GenTree(ctx, data.Pid)
	if err != nil {
		return
	}

	// 提交注册信息
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		id, err := dao.AdminMember.Ctx(ctx).Data(data).OmitEmptyData().InsertAndGetId()
		if err != nil {
			err = gerror.Wrap(err, consts.ErrorORM)
			return
		}

		// 更新岗位
		if err = service.AdminMemberPost().UpdatePostIds(ctx, id, config.PostIds); err != nil {
			err = gerror.Wrap(err, consts.ErrorORM)
		}
		return
	})
}

// AccountLogin 账号登录
func (s *sAdminSite) AccountLogin(ctx context.Context, in *adminin.AccountLoginInp) (res *adminin.LoginModel, err error) {
	defer func() {
		service.SysLoginLog().Push(ctx, &sysin.LoginLogPushInp{Response: res, Err: err})
		if err == nil {
			_ = s.delLoginFailTimes(ctx, in.Username)
		}
	}()

	if err = s.verifyMaxFailCount(ctx, in.Username); err != nil {
		return nil, err
	}

	// P2：account 模式下以全局账号为权威登录主体
	if isAccountMode(ctx) {
		res, err = s.accountLoginV2(ctx, in.Username, in.Password)
		if err != nil {
			_ = s.setLoginFailTimes(ctx, in.Username)
		}
		return
	}

	var mb *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).Where("username", in.Username).Scan(&mb); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if mb == nil {
		_ = s.setLoginFailTimes(ctx, in.Username)
		err = gerror.New("用户名或密码错误")
		return
	}

	res = new(adminin.LoginModel)
	res.Id = mb.Id
	res.Username = mb.Username
	if mb.Salt == "" {
		err = gerror.New("用户信息错误")
		return
	}

	if err = simple.CheckPassword(in.Password, mb.Salt, mb.PasswordHash); err != nil {
		_ = s.setLoginFailTimes(ctx, in.Username)
		err = gerror.New("用户名或密码错误")
		return
	}

	if mb.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用")
		return
	}

	res, err = s.handleLogin(ctx, mb)
	return
}

// MobileLogin 手机号登录
func (s *sAdminSite) MobileLogin(ctx context.Context, in *adminin.MobileLoginInp) (res *adminin.LoginModel, err error) {
	defer func() {
		service.SysLoginLog().Push(ctx, &sysin.LoginLogPushInp{Response: res, Err: err})
		if err == nil {
			_ = s.delLoginFailTimes(ctx, in.Mobile)
		}
	}()

	if err = s.verifyMaxFailCount(ctx, in.Mobile); err != nil {
		return nil, err
	}

	// P2：account 模式下按手机号定位全局账号
	var mb *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).Where("mobile ", in.Mobile).Scan(&mb); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if mb == nil {
		_ = s.setLoginFailTimes(ctx, in.Mobile)
		err = gerror.New("验证码错误")
		return
	}

	res = new(adminin.LoginModel)
	res.Id = mb.Id
	res.Username = mb.Username

	err = service.SysSmsLog().VerifyCode(ctx, &sysin.VerifyCodeInp{
		Event:  consts.SmsTemplateLogin,
		Mobile: in.Mobile,
		Code:   in.Code,
	})

	if err != nil {
		_ = s.setLoginFailTimes(ctx, in.Mobile)
		return
	}

	if mb.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用")
		return
	}

	res, err = s.handleLogin(ctx, mb)
	return
}

// getLoginFailTimes 读取账号的连续登录失败次数
func (s *sAdminSite) getLoginFailTimes(ctx context.Context, tag string) (res *adminin.LoginFailCount, err error) {
	get, err := cache.Instance().Get(ctx, "loginFailLock:"+tag)
	if err != nil {
		return nil, err
	}
	if err = get.Scan(&res); err != nil {
		return nil, err
	}
	if res == nil {
		res = &adminin.LoginFailCount{Tag: tag}
	}
	return
}

// setLoginFailTimes 累计一次登录失败
func (s *sAdminSite) setLoginFailTimes(ctx context.Context, tag string) (err error) {
	times, err := s.getLoginFailTimes(ctx, tag)
	if err != nil {
		return err
	}
	times.Count++
	times.LastLoginTime = gtime.Timestamp()
	return cache.Instance().Set(ctx, "loginFailLock:"+tag, times, time.Hour*2)
}

// delLoginFailTimes 登录成功后清除失败次数
func (s *sAdminSite) delLoginFailTimes(ctx context.Context, tag string) (err error) {
	_, err = cache.Instance().Remove(ctx, "loginFailLock:"+tag)
	return
}

// verifyMaxFailCount 连续失败达到配置次数后，在锁定时间内拒绝登录
func (s *sAdminSite) verifyMaxFailCount(ctx context.Context, tag string) (err error) {
	cfg := token.GetConfig()
	if cfg == nil || cfg.MaxLoginFailures <= 0 || cfg.LoginLockMinutes <= 0 {
		return
	}
	times, err := s.getLoginFailTimes(ctx, tag)
	if err != nil {
		return err
	}
	if times.Count < cfg.MaxLoginFailures {
		return
	}
	passed := gtime.Timestamp() - times.LastLoginTime
	if passed > int64(cfg.LoginLockMinutes*60) {
		return s.delLoginFailTimes(ctx, tag)
	}
	err = gerror.Newf("登录失败次数过多，请于%v秒后重试！", int64(cfg.LoginLockMinutes*60)-passed)
	return
}

// handleLogin .
func (s *sAdminSite) handleLogin(ctx context.Context, mb *entity.AdminMember) (res *adminin.LoginModel, err error) {
	role, dept, err := s.getLoginRoleAndDept(ctx, mb.RoleId, mb.DeptId)
	if err != nil {
		return nil, err
	}

	tenantId, tenantCode, err := s.resolveTenant(ctx, mb, dept.Type, false)
	if err != nil {
		return nil, err
	}

	// P2：填充账号维度与版本（member 模式下若有 account_id 也带上，供绑定向账号维度收敛）。
	var authVer int64
	if mb.AccountId > 0 {
		if v, e := dao.AdminAccount.Ctx(ctx).Fields(dao.AdminAccount.Columns().AuthVersion).WherePri(mb.AccountId).Value(); e == nil {
			authVer = v.Int64()
		}
	}
	user := &model.Identity{
		AccountId:     mb.AccountId,
		Id:            mb.Id,
		Pid:           mb.Pid,
		DeptId:        dept.Id,
		DeptType:      dept.Type,
		TenantId:      tenantId,
		TenantCode:    tenantCode,
		RoleId:        role.Id,
		RoleKey:       role.Key,
		Username:      mb.Username,
		RealName:      mb.RealName,
		Avatar:        mb.Avatar,
		Email:         mb.Email,
		Mobile:        mb.Mobile,
		App:           consts.AppAdmin,
		LoginAt:       gtime.Now(),
		AuthVersion:   authVer,
		MemberVersion: mb.SessionVersion,
	}

	lt, expires, err := token.Login(ctx, user)
	if err != nil {
		return nil, err
	}

	res = &adminin.LoginModel{
		Username: user.Username,
		Id:       user.Id,
		Token:    lt,
		Expires:  expires,
	}
	return
}

// resolveTenant 解析并校验成员所属租户。
// 平台（公司部门）用户固定 tenantId=0；非平台用户必须关联有效租户，
// 否则拒绝登录/请求，避免历史回填遗漏时被误判为平台身份而越权。
// 每次请求均以数据库解析为准，Token 中携带的租户仅作辅助。
//
// useCache（G-10）：仅每请求身份绑定路径传 true，走短时缓存降低 DB 压力；
// 登录等低频敏感路径恒传 false 直查 DB。缓存命中后 checkTenantUsable 仍每次执行，
// 到期按当前时间实时判定；状态变更由租户服务主动失效缓存。
func (s *sAdminSite) resolveTenant(ctx context.Context, mb *entity.AdminMember, deptType string, useCache bool) (tenantId int64, tenantCode string, err error) {
	// 平台用户
	if deptType == consts.DeptTypeCompany {
		return consts.PlatformTenantId, "", nil
	}

	// 非平台用户必须已关联租户
	if mb.TenantId <= 0 {
		return 0, "", gerror.New("账号未关联租户，请联系管理员")
	}

	var tenant *entity.SysTenant
	if useCache {
		tenant, err = tenantconf.GetTenantCached(ctx, mb.TenantId)
		if err != nil {
			return 0, "", err
		}
	} else {
		if err = dao.SysTenant.Ctx(ctx).WherePri(mb.TenantId).Scan(&tenant); err != nil {
			return 0, "", gerror.Wrap(err, consts.ErrorORM)
		}
	}

	if err = checkTenantUsable(tenant); err != nil {
		return 0, "", err
	}

	return tenant.Id, tenant.Code, nil
}

// checkTenantUsable 租户可用性统一校验：存在 + 启用 + 未到期。
// 登录/每请求身份绑定与平台代管切换共用同一口径，避免两处判断漂移。
func checkTenantUsable(tenant *entity.SysTenant) error {
	if tenant == nil {
		return gerror.New("租户不存在或已被删除")
	}
	if tenant.Status != consts.TenantStatusEnabled {
		return gerror.New("租户已被停用，如有疑问请联系管理员")
	}
	if tenant.ExpireAt != nil && tenant.ExpireAt.Before(gtime.Now()) {
		return gerror.New("租户已到期，请联系管理员续期")
	}
	return nil
}

// ApplyViewTenant 校验并设置平台超管代管的目标租户（G-07）。
//
// 安全口径（fail-closed）：
//  1. 真实身份必须是平台（TenantId=0 且部门类型 company）——租户身份携带一律拒绝，
//     不静默忽略，避免前端误以为已代管而实际仍看到本租户数据；
//  2. 必须是超管成员（与「后端只认平台超管」的风险应对一致）；
//  3. 目标租户必须存在、启用、未到期，与登录校验同口径；
//  4. 只改变读视图（ViewTenantId），不改真实身份，故鉴权与写入归属不受影响。
func (s *sAdminSite) ApplyViewTenant(ctx context.Context, tenantId int64) (err error) {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gerror.New("获取用户信息失败，请重新登录！")
	}
	if user.TenantId != consts.PlatformTenantId || user.DeptType != consts.DeptTypeCompany {
		return gerror.New("仅平台管理员可切换租户")
	}
	if !service.AdminMember().VerifySuperId(ctx, user.Id) {
		return gerror.New("仅平台超级管理员可切换租户")
	}
	if tenantId <= 0 {
		return gerror.New("切换租户参数无效")
	}

	var tenant *entity.SysTenant
	if err = dao.SysTenant.Ctx(ctx).WherePri(tenantId).Scan(&tenant); err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if err = checkTenantUsable(tenant); err != nil {
		return err
	}

	if !contexts.SetViewTenant(ctx, tenant.Id) {
		return gerror.New("设置代管租户失败，请重新登录！")
	}
	return nil
}

// getLoginRoleAndDept 获取登录的角色和部门信息
func (s *sAdminSite) getLoginRoleAndDept(ctx context.Context, roleId, deptId int64) (role *entity.AdminRole, dept *entity.AdminDept, err error) {
	if err = dao.AdminRole.Ctx(ctx).Fields(dao.AdminRole.Columns().Id, dao.AdminRole.Columns().Key, dao.AdminRole.Columns().Status).WherePri(roleId).Scan(&role); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if role == nil {
		err = gerror.New("角色不存在或已被删除")
		return
	}

	if role.Status != consts.StatusEnabled {
		err = gerror.New("角色已被禁用，如有疑问请联系管理员")
		return
	}

	if err = dao.AdminDept.Ctx(ctx).Fields(dao.AdminDept.Columns().Id, dao.AdminDept.Columns().Type, dao.AdminDept.Columns().Status).WherePri(deptId).Scan(&dept); err != nil {
		err = gerror.Wrap(err, "获取部门信息失败，请稍后重试！")
		return
	}

	if dept == nil {
		err = gerror.New("部门不存在或已被删除")
		return
	}

	if dept.Status != consts.StatusEnabled {
		err = gerror.New("部门已被禁用，如有疑问请联系管理员")
		return
	}
	return
}

// BindUserContext 绑定用户上下文
//
// P2：account 模式下每请求校验账号状态/auth_version 与成员 session_version；
// 任一与 Token 记录不一致即拒绝，使凭据/账号/成员变更后的旧会话失效。
func (s *sAdminSite) BindUserContext(ctx context.Context, claims *model.Identity) (err error) {
	//// 如果不想每次访问都重新加载用户信息，可以放开注释。但在本次登录未失效前，用户信息不会刷新
	// contexts.SetUser(ctx, claims)
	// return

	var mb *entity.AdminMember
	if err = dao.AdminMember.Ctx(ctx).WherePri(claims.Id).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("账号不存在或已被删除！")
		return
	}

	if mb.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用，如有疑问请联系管理员")
		return
	}

	// P2 版本校验：仅当 Token 携带账号维度（AccountId>0）时生效，member 回滚模式跳过。
	if claims.AccountId > 0 {
		var acc *entity.AdminAccount
		if err = dao.AdminAccount.Ctx(ctx).WherePri(claims.AccountId).Scan(&acc); err != nil {
			err = gerror.Wrap(err, "获取账号信息失败，请稍后重试！")
			return
		}
		if acc == nil {
			err = gerror.New("账号不存在或已被删除！")
			return
		}
		if acc.Status != consts.StatusEnabled {
			err = gerror.New("账号已被禁用，如有疑问请联系管理员")
			return
		}
		// 成员关系必须归属该账号
		if mb.AccountId != 0 && mb.AccountId != acc.Id {
			err = gerror.New("成员关系与账号不匹配，请重新登录！")
			return
		}
		// auth_version 一致
		if claims.AuthVersion != acc.AuthVersion {
			err = gerror.New("账号凭据已变更，请重新登录！")
			return
		}
		// 成员 session_version 一致
		if claims.MemberVersion != mb.SessionVersion {
			err = gerror.New("成员关系已变更，请重新登录！")
			return
		}
	}

	role, dept, err := s.getLoginRoleAndDept(ctx, mb.RoleId, mb.DeptId)
	if err != nil {
		return err
	}

	tenantId, tenantCode, err := s.resolveTenant(ctx, mb, dept.Type, true)
	if err != nil {
		return err
	}

	user := &model.Identity{
		AccountId:     mb.AccountId,
		Id:            mb.Id,
		Pid:           mb.Pid,
		DeptId:        dept.Id,
		DeptType:      dept.Type,
		TenantId:      tenantId,
		TenantCode:    tenantCode,
		RoleId:        mb.RoleId,
		RoleKey:       role.Key,
		Username:      mb.Username,
		RealName:      mb.RealName,
		Avatar:        mb.Avatar,
		Email:         mb.Email,
		Mobile:        mb.Mobile,
		App:           claims.App,
		LoginAt:       claims.LoginAt,
		AuthVersion:   claims.AuthVersion,
		MemberVersion: mb.SessionVersion,
	}

	contexts.SetUser(ctx, user)
	return
}

// assertRegisterAllowed 多租户环境禁止自助注册（P0-11）。
//
// 规则：
//   - multiTenant.enable=true（多租户部署）：一律拒绝，返回明确提示；
//   - 单租户专用部署（multiTenant.enable=false）：放行到后续开关校验（basicRegisterSwitch）。
//
// 抽成独立方法便于单测与复用，不依赖具体注册载荷。
func (s *sAdminSite) assertRegisterAllowed(ctx context.Context) error {
	if !hgorm.GetTenantConfig(ctx).Enable {
		return nil
	}
	return gerror.New("当前为多租户部署，已关闭自助注册；如需加入租户，请联系租户管理员邀请")
}
