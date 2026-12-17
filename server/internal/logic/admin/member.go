// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/accountsync"
	"hotgo/internal/library/authmode"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/tree"
	"hotgo/utility/validate"
	"sync"
)

// SuperAdmin 超级管理员用户
type SuperAdmin struct {
	sync.RWMutex
	RoleId    int64              // 超管角色ID
	MemberIds map[int64]struct{} // 超管用户ID
}

type sAdminMember struct {
	superAdmin *SuperAdmin
}

func NewAdminMember() *sAdminMember {
	return &sAdminMember{
		superAdmin: new(SuperAdmin),
	}
}

func init() {
	service.RegisterAdminMember(NewAdminMember())
}

// Model 成员ORM模型，统一经 handler.Model 入口。
// P3：hg_admin_member 已加 tenant_id，租户身份只可见本租户成员，
// 平台身份（company）跨租户可见；写入由 SaveTenant 维护归属。
func (s *sAdminMember) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	// P0-03：平台超管需跨租户运维查看（部门/成员/日志/附件/订单等），
	// 默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
	if len(option) == 0 {
		option = append(option, handler.PlatformOpsOption())
	}
	return handler.Model(dao.AdminMember.Ctx(ctx), option...)
}

// AddBalance 增加余额
func (s *sAdminMember) AddBalance(ctx context.Context, in *adminin.MemberAddBalanceInp) (err error) {
	var (
		mb       *entity.AdminMember
		memberId = contexts.GetUserId(ctx)
	)

	if err = s.FilterAuthModel(ctx, memberId).WherePri(in.Id).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		// 更新我的余额
		_, err = service.AdminCreditsLog().SaveBalance(ctx, &adminin.CreditsLogSaveBalanceInp{
			MemberId:    memberId,
			AppId:       in.AppId,
			AddonsName:  in.AddonsName,
			CreditGroup: in.SelfCreditGroup,
			Num:         in.SelfNum,
			Remark:      fmt.Sprintf("为后台用户:%v 操作%v", mb.Id, in.Remark),
		})
		if err != nil {
			return
		}

		// 更新对方余额
		_, err = service.AdminCreditsLog().SaveBalance(ctx, &adminin.CreditsLogSaveBalanceInp{
			MemberId:    mb.Id,
			AppId:       in.AppId,
			AddonsName:  in.AddonsName,
			CreditGroup: in.OtherCreditGroup,
			Num:         in.OtherNum,
			Remark:      fmt.Sprintf("后台用户:%v 为你操作%v", memberId, in.Remark),
		})
		return
	})
}

// AddIntegral 增加积分
func (s *sAdminMember) AddIntegral(ctx context.Context, in *adminin.MemberAddIntegralInp) (err error) {
	var (
		mb       *entity.AdminMember
		memberId = contexts.GetUserId(ctx)
	)

	if err = s.FilterAuthModel(ctx, memberId).WherePri(in.Id).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		// 更新我的余额
		_, err = service.AdminCreditsLog().SaveIntegral(ctx, &adminin.CreditsLogSaveIntegralInp{
			MemberId:    memberId,
			AppId:       in.AppId,
			AddonsName:  in.AddonsName,
			CreditGroup: in.SelfCreditGroup,
			Num:         in.SelfNum,
			Remark:      fmt.Sprintf("为后台用户:%v 操作%v", mb.Id, in.Remark),
		})
		if err != nil {
			return
		}

		// 更新对方余额
		_, err = service.AdminCreditsLog().SaveIntegral(ctx, &adminin.CreditsLogSaveIntegralInp{
			MemberId:    mb.Id,
			AppId:       in.AppId,
			AddonsName:  in.AddonsName,
			CreditGroup: in.OtherCreditGroup,
			Num:         in.OtherNum,
			Remark:      fmt.Sprintf("后台用户:%v 为你操作%v", memberId, in.Remark),
		})
		return
	})
}

// UpdateCash 修改提现信息
func (s *sAdminMember) UpdateCash(ctx context.Context, in *adminin.MemberUpdateCashInp) (err error) {
	memberId := contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var mb entity.AdminMember
	if err = s.Model(ctx).WherePri(memberId).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if gmd5.MustEncryptString(in.Password+mb.Salt) != mb.PasswordHash {
		err = gerror.New("登录密码不正确")
		return
	}

	_, err = s.Model(ctx).WherePri(memberId).
		Data(g.Map{
			dao.AdminMember.Columns().Cash: adminin.MemberCash{
				Name:      in.Name,
				Account:   in.Account,
				PayeeCode: in.PayeeCode,
			},
		}).
		Update()

	if err != nil {
		err = gerror.New("修改提现信息失败！")
		return
	}
	return
}

// UpdateEmail 换绑邮箱
func (s *sAdminMember) UpdateEmail(ctx context.Context, in *adminin.MemberUpdateEmailInp) (err error) {
	memberId := contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var mb *entity.AdminMember
	if err = s.Model(ctx).WherePri(memberId).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	if mb.Email == in.Email {
		err = gerror.New("新旧邮箱不能一样")
		return
	}

	if !validate.IsEmail(in.Email) {
		err = gerror.New("邮箱地址不正确")
		return
	}

	// 存在原绑定号码，需要进行验证
	if mb.Email != "" {
		err = service.SysEmsLog().VerifyCode(ctx, &sysin.VerifyEmsCodeInp{
			Event: consts.EmsTemplateBind,
			Email: mb.Email,
			Code:  in.Code,
		})
		if err != nil {
			return
		}
	}

	update := g.Map{
		dao.AdminMember.Columns().Email: in.Email,
	}

	n, e := s.Model(ctx).WherePri(memberId).Data(update).Update()
	if e != nil {
		err = gerror.Wrap(e, "换绑邮箱失败，请稍后重试！")
		return
	}
	return hgorm.AssertAffected(n, "账号不存在或已被删除")
}

// UpdateMobile 换绑手机号
func (s *sAdminMember) UpdateMobile(ctx context.Context, in *adminin.MemberUpdateMobileInp) (err error) {
	memberId := contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var mb *entity.AdminMember
	if err = s.Model(ctx).WherePri(memberId).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	if mb.Mobile == in.Mobile {
		err = gerror.New("新旧手机号不能一样")
		return
	}

	if !validate.IsMobile(in.Mobile) {
		err = gerror.New("手机号码不正确")
		return
	}

	// 存在原绑定号码，需要进行验证
	if mb.Mobile != "" {
		err = service.SysSmsLog().VerifyCode(ctx, &sysin.VerifyCodeInp{
			Event:  consts.SmsTemplateBind,
			Mobile: mb.Mobile,
			Code:   in.Code,
		})
		if err != nil {
			return
		}
	}

	update := g.Map{
		dao.AdminMember.Columns().Mobile: in.Mobile,
	}

	n, e := s.Model(ctx).WherePri(memberId).Data(update).Update()
	if e != nil {
		err = gerror.Wrap(e, "换绑手机号失败，请稍后重试！")
		return
	}
	return hgorm.AssertAffected(n, "账号不存在或已被删除")
}

// UpdateProfile 更新用户资料
func (s *sAdminMember) UpdateProfile(ctx context.Context, in *adminin.MemberUpdateProfileInp) (err error) {
	memberId := contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var mb *entity.AdminMember
	if err = s.Model(ctx).WherePri(memberId).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	cols := dao.AdminMember.Columns()
	update := g.Map{
		cols.Avatar:   in.Avatar,
		cols.RealName: in.RealName,
		cols.Qq:       in.Qq,
		cols.Birthday: in.Birthday,
		cols.Sex:      in.Sex,
		cols.CityId:   in.CityId,
		cols.Address:  in.Address,
	}

	n, e := s.Model(ctx).WherePri(memberId).Data(update).Update()
	if e != nil {
		err = gerror.Wrap(e, "更新资料失败，请稍后重试！")
		return
	}
	return hgorm.AssertAffected(n, "账号不存在或已被删除")
}

// UpdatePwd 修改登录密码
func (s *sAdminMember) UpdatePwd(ctx context.Context, in *adminin.MemberUpdatePwdInp) (err error) {
	var mb entity.AdminMember
	if err = s.Model(ctx).WherePri(in.Id).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if gmd5.MustEncryptString(in.OldPassword+mb.Salt) != mb.PasswordHash {
		err = gerror.New("原密码不正确")
		return
	}

	// 与管理员重置密码相同，个人改密也必须同步全局账号并使旧会话失效。
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		update := g.Map{
			dao.AdminMember.Columns().PasswordHash: gmd5.MustEncryptString(in.NewPassword + mb.Salt),
		}
		n, e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Data(update).Update()
		if e != nil {
			return gerror.Wrap(e, "更新登录密码失败，请稍后重试！")
		}
		if err = hgorm.AssertAffected(n, "账号不存在或已被删除"); err != nil {
			return err
		}
		var fresh *entity.AdminMember
		if err = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&fresh); err != nil {
			return gerror.Wrap(err, "改密后读取成员失败")
		}
		_, err = accountsync.SyncFromMember(ctx, tx, fresh, accountsync.CredentialChange{Password: true})
		return err
	})
}

// ResetPwd 重置密码
func (s *sAdminMember) ResetPwd(ctx context.Context, in *adminin.MemberResetPwdInp) (err error) {
	var (
		mb       *entity.AdminMember
		memberId = contexts.GetUserId(ctx)
	)

	// P2-04 权限拆分：密码重置属账号级凭据，禁止租户管理员调用，仅本人或平台可操作。
	if !authmode.CanManageAccountCredential(ctx, contexts.GetTenantId(ctx), memberId, in.Id) {
		err = gerror.New("仅本人或平台管理员可重置密码，租户管理员不能修改账号级凭据")
		return
	}

	// 本人可重置自己的密码：按 ID 直查（FilterAuthModel 的数据权限可能不含本人以外的范围，
	// 但对“自己”必须放行）；平台管理员重置他成员时，目标必须在自身数据权限内。
	scanMod := s.Model(ctx)
	if !(memberId == in.Id) {
		scanMod = s.FilterAuthModel(ctx, memberId)
	}
	if err = scanMod.WherePri(in.Id).Scan(&mb); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if mb == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	// P1-03/P2：同事务双写账号并递增 auth_version，使旧会话失效
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		update := g.Map{
			dao.AdminMember.Columns().PasswordHash: gmd5.MustEncryptString(in.Password + mb.Salt),
		}
		n, e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Data(update).Update()
		if e != nil {
			err = gerror.Wrap(e, "用户密码重置失败，请稍后重试！")
			return
		}
		if e = hgorm.AssertAffected(n, "用户不存在或无权操作"); e != nil {
			err = e
			return
		}
		var fresh *entity.AdminMember
		if e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&fresh); e != nil {
			err = gerror.Wrap(e, "双写读取成员失败")
			return
		}
		if fresh != nil {
			if _, err = accountsync.SyncFromMember(ctx, tx, fresh, accountsync.CredentialChange{Password: true}); err != nil {
				return
			}
		}
		return
	})
}

// VerifyUnique 验证管理员唯一属性
func (s *sAdminMember) VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error) {
	if in.Where == nil {
		return
	}

	// P3：账号（hg_admin_account）是全局唯一权威；成员表已不再唯一。
	// 用户名/手机号/邮箱唯一性改在账号表校验（全局），邀请码仍在成员表（全局唯一，非账号级）。
	accCols := dao.AdminAccount.Columns()
	memberCols := dao.AdminMember.Columns()
	accMsg := g.MapStrStr{
		accCols.Username: "用户名已存在，请换一个",
		accCols.Email:    "邮箱已存在，请换一个",
		accCols.Mobile:   "手机号已存在，请换一个",
	}

	for k, v := range in.Where {
		if v == "" {
			continue
		}
		// 邀请码仍按成员表全局校验
		if k == memberCols.InviteCode {
			if err = hgorm.IsUnique(ctx, &dao.AdminMember, g.Map{k: v}, "邀请码已存在，请换一个", 0); err != nil {
				return
			}
			continue
		}
		message, ok := accMsg[k]
		if !ok {
			err = gerror.Newf("字段 [ %v ] 未配置唯一属性验证", k)
			return
		}
		// 账号级唯一：按 account id 排除自身
		if err = isAccountUnique(ctx, k, gconv.String(v), in.Id); err != nil {
			err = gerror.New(message)
			return
		}
	}
	return
}

// isAccountUnique 账号级唯一校验（username/mobile/email），排除指定成员所属账号自身。
func isAccountUnique(ctx context.Context, field string, value string, excludeMemberId int64) error {
	m := dao.AdminAccount.Ctx(ctx).Safe()
	cols := dao.AdminAccount.Columns()
	// 手机号空值不参与唯一
	if value == "" {
		return nil
	}
	if field == cols.Mobile && value == "" {
		return nil
	}
	m = m.Where(field, value)
	if excludeMemberId > 0 {
		if accId, _ := g.DB().Model(dao.AdminMember.Table()).Ctx(ctx).Fields(dao.AdminMember.Columns().AccountId).WherePri(excludeMemberId).Value(); accId.Int64() > 0 {
			m = m.WhereNot(cols.Id, accId.Int64())
		}
	}
	exist, err := m.Exist()
	if err != nil {
		return err
	}
	if exist {
		return gerror.New("重复")
	}
	return nil
}

// translateMemberUniqueErr 将 username/mobile 全局唯一索引的重复键错误转为友好提示。
//
// G-05（决策 D1）：登录按 username/mobile 跨租户解析，故两者全局唯一。
// 为何不在服务层做全局预检：租户身份下对含 tenant_id 的表发起无租户条件的查询，
// 会被多租户审计钩子（blockOnMissing）正当拦截——SkipFilterTenant 只跳过过滤、不跳过审计。
// 为预检而开审计豁免等于自掘隔离绕过口子，与 DoD-3 相背。
// 因此以 DB 唯一索引为权威保证（并发安全，预检做不到），此处仅做错误语义翻译；
// 同租户重复仍由 VerifyUnique 的租户内预检提前给出提示。
// 两种方言的索引名一致（见 p5_member_unique_*.sql），故按约束名识别即可。
func translateMemberUniqueErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	// P3：账号级唯一索引名（p9 迁移）
	case gstr.Contains(msg, "uk_admin_account_username"):
		return gerror.New("用户名已被使用（全局唯一），请更换后重试！")
	case gstr.Contains(msg, "uk_admin_account_mobile"):
		return gerror.New("手机号已被使用（全局唯一），请更换后重试！")
	// 兼容 P1/P2 成员级唯一索引（若尚未执行 p10）
	case gstr.Contains(msg, "uk_admin_member_username"):
		return gerror.New("用户名已被使用，请更换后重试！")
	case gstr.Contains(msg, "uk_admin_member_mobile"):
		return gerror.New("手机号已被使用，请更换后重试！")
	// 活跃成员唯一（同账号同租户）
	case gstr.Contains(msg, "uk_admin_member_account_tenant"):
		return gerror.New("该账号已在本租户拥有成员关系")
	default:
		return err
	}
}

// Delete 删除用户
func (s *sAdminMember) Delete(ctx context.Context, in *adminin.MemberDeleteInp) (err error) {
	memberId := contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var list []*entity.AdminMember
	if err = s.FilterAuthModel(ctx, memberId).WherePri(in.Id).Scan(&list); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if len(list) == 0 {
		err = gerror.New("需要删除的用户不存在或已删除！")
		return
	}

	for _, v := range list {
		if s.VerifySuperId(ctx, v.Id) {
			err = gerror.New("超管账号禁止删除！")
			return
		}
		count, err := s.Model(ctx).Where(dao.AdminMember.Columns().Pid, v.Id).Count()
		if err != nil {
			err = gerror.Wrap(err, "删除用户检查失败，请稍后重试！")
			return err
		}
		if count > 0 {
			err = gerror.Newf("用户[%v]存在下级，请先删除TA的下级用户！", v.Id)
			return err
		}
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		// P5-02：软删除成员关系（保留账号），并递增 session_version 使旧 Token 不复活。
		// 账号本身保留；仅移出本租户。恢复时再递增一次 session_version。
		cols := dao.AdminMember.Columns()
		if _, err = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).
			WherePri(in.Id).Data(g.Map{cols.DeletedAt: gtime.Now()}).Update(); err != nil {
			err = gerror.Wrap(err, "删除用户失败，请稍后重试！")
			return
		}
		delId := gconv.Int64(in.Id)
		if err = accountsync.BumpSessionVersion(ctx, tx, delId); err != nil {
			return
		}

		// 岗位关联表按成员批量清理：0 行合法（该成员没有岗位）。
		if _, err = handler.Model(dao.AdminMemberPost.Ctx(ctx)).Where(dao.AdminMemberPost.Columns().MemberId, delId).Delete(); err != nil {
			err = gerror.Wrap(err, "删除用户岗位失败，请稍后重试！")
		}
		return
	})
}

// Restore 恢复被软删的成员关系（P5-02）。
// 租户管理员可恢复本租户成员；恢复后递增 session_version，旧 Token 不复活。
func (s *sAdminMember) Restore(ctx context.Context, in *adminin.MemberRestoreInp) (err error) {
	if in.Id <= 0 {
		return gerror.New("成员ID不能为空")
	}
	cols := dao.AdminMember.Columns()
	var mb *entity.AdminMember
	if err = s.FilterAuthModel(ctx, contexts.GetUserId(ctx)).Unscoped().WherePri(in.Id).Scan(&mb); err != nil {
		return gerror.Wrap(err, "获取成员信息失败")
	}
	if mb == nil {
		return gerror.New("成员不存在")
	}
	if mb.DeletedAt == nil {
		return gerror.New("成员未被删除，无需恢复")
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if mb.TenantId > 0 {
			if err = service.SysTenant().AssertTenantMemberLimit(ctx, mb.TenantId); err != nil {
				return err
			}
		}
		// Unscoped：行已被软删，普通 Update 会被 deleted_at IS NULL 过滤而影响 0 行
		if _, err = tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).Unscoped().
			WherePri(mb.Id).Data(g.Map{cols.DeletedAt: gdb.Raw("NULL")}).Update(); err != nil {
			return gerror.Wrap(err, "恢复成员失败")
		}
		return accountsync.BumpSessionVersion(ctx, tx, mb.Id)
	})
}

// Edit 修改/新增用户
func (s *sAdminMember) Edit(ctx context.Context, in *adminin.MemberEditInp) (err error) {
	opMemberId := contexts.GetUserId(ctx)
	if opMemberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	if in.Username == "" {
		err = gerror.New("帐号不能为空")
		return
	}

	cols := dao.AdminMember.Columns()
	err = s.VerifyUnique(ctx, &adminin.VerifyUniqueInp{
		Id: in.Id,
		Where: g.Map{
			cols.Username: in.Username,
			cols.Mobile:   in.Mobile,
			cols.Email:    in.Email,
		},
	})
	if err != nil {
		return
	}

	// 验证角色ID
	if err = service.AdminRole().VerifyRoleId(ctx, in.RoleId); err != nil {
		return
	}

	// 验证部门ID
	if err = service.AdminDept().VerifyDeptId(ctx, in.DeptId); err != nil {
		return
	}

	needLoadSuperAdmin := false
	defer func() {
		if needLoadSuperAdmin {
			// 本地先更新
			s.LoadSuperAdmin(ctx)
			// 推送消息让所有集群再同步一次
			global.PublishClusterSync(ctx, consts.ClusterSyncSysSuperAdmin, nil)
		}
	}()

	// 修改
	if in.Id > 0 {
		if s.VerifySuperId(ctx, in.Id) {
			err = gerror.New("超管账号禁止编辑！")
			return
		}

		mod := s.FilterAuthModel(ctx, opMemberId)

		// 部门与成员必须同租户：身份类型（DeptType）与租户都从部门行解析，而 tenant_id
		// 在更新分支不会被改写（MemberEditInp 不含该字段）。若允许把成员挂到他租户部门，
		// 会得到「tenant_id 属 A、部门属 B」的错位关系，既锁死该账号（resolveTenant
		// fail-closed），也可能因部门类型变化导致身份语义漂移。
		// 读取当前归属仍走 FilterAuthModel（已受数据权限约束），避免成为越权探测口。
		if err = s.assertSameTenantDept(ctx, mod, in.Id, in.DeptId); err != nil {
			return err
		}

		if in.Password != "" {
			// 修改密码，需要获取到密码盐
			salt, err := s.FilterAuthModel(ctx, opMemberId).Fields(cols.Salt).WherePri(in.Id).Value()
			if err != nil {
				err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
				return err
			}
			if salt.IsEmpty() {
				err = gerror.New("该用户没有设置密码盐，请联系管理员！")
				return err
			}
			in.PasswordHash = gmd5.MustEncryptString(in.Password + salt.String())
		} else {
			mod = mod.FieldsEx(cols.PasswordHash)
		}

		// P1-03 双写：先读出成员当前值，用于判定哪些凭据字段真正变化。
		var before *entity.AdminMember
		if err = s.Model(ctx).WherePri(in.Id).Scan(&before); err != nil {
			err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
			return err
		}

		return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
			aff, uerr := mod.WherePri(in.Id).Data(in).Update()
			if uerr != nil {
				if uErr := translateMemberUniqueErr(uerr); uErr != uerr {
					return uErr
				}
				err = gerror.Wrap(uerr, "修改用户信息失败，请稍后重试！")
				return
			}
			// 越权目标会命中 0 行却返回 nil；不校验会让「改他租户成员」显示成功，
			// 随后还会用裸 tx 双写账号。
			if err = hgorm.AssertAffected(aff, "需要编辑的用户不存在或已删除！"); err != nil {
				return
			}

			// 更新岗位
			if err = service.AdminMemberPost().UpdatePostIds(ctx, in.Id, in.PostIds); err != nil {
				err = gerror.Wrap(err, "更新用户岗位失败，请稍后重试！")
			}

			// P1-03：同事务双写全局账号（凭据变化递增 auth_version）。
			var after *entity.AdminMember
			if e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&after); e != nil {
				err = gerror.Wrap(e, "双写读取成员失败")
				return
			}
			if after != nil {
				change := accountsync.CredentialChange{
					Password:   in.Password != "",
					Mobile:     before != nil && before.Mobile != after.Mobile,
					Status:     before != nil && before.Status != after.Status,
					Username:   before != nil && before.Username != after.Username,
					ResetToken: before != nil && before.PasswordResetToken != after.PasswordResetToken,
				}
				if _, err = accountsync.SyncFromMember(ctx, tx, after, change); err != nil {
					return
				}
				// 成员停用：递增会话版本，旧 Token 不复活
				if change.Status && after.Status != consts.StatusEnabled {
					if err = accountsync.BumpSessionVersion(ctx, tx, after.Id); err != nil {
						return
					}
				}
			}

			needLoadSuperAdmin = in.RoleId == s.superAdmin.RoleId
			return
		})
	}

	// 新增用户时的额外属性
	var data adminin.MemberAddInp
	data.MemberEditInp = in
	data.Salt = grand.S(6)
	data.InviteCode = grand.S(12)
	data.PasswordHash = gmd5.MustEncryptString(data.Password + data.Salt)

	// 关系树
	data.Pid = opMemberId
	data.Level, data.Tree, err = s.GenTree(ctx, opMemberId)
	if err != nil {
		return
	}

	// 默认头像留空：由前端按 username/realName/id 生成确定性 Boring Avatars beam 头像，
	// 不再落库历史默认图 config.Avatar，确保新增用户开箱即用专属默认头像。

	// 新增成员的租户归属以目标部门为准：平台代租户建号时上下文租户为0，
	// SaveTenant 对平台身份不重写归属，必须显式指定；租户身份下 SaveTenant
	// 会再以上下文租户覆盖（与部门归属一致），此处显式赋值保证两种身份都确定。
	// P0-03：平台默认只读 tenant_id=0，代租户建号需跨租户读取目标部门，故走运维入口。
	deptTenantId, err := handler.Model(dao.AdminDept.Ctx(ctx), handler.PlatformOpsOption()).
		Fields(dao.AdminDept.Columns().TenantId).WherePri(in.DeptId).Value()
	if err != nil {
		return gerror.Wrap(err, "获取部门租户归属失败！")
	}
	data.TenantId = deptTenantId.Int64()

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if data.TenantId > 0 {
			if err = service.SysTenant().AssertTenantMemberLimit(ctx, data.TenantId); err != nil {
				return err
			}
		}
		id, err := s.Model(ctx).Data(data).OmitEmptyData().InsertAndGetId()
		if err != nil {
			if uErr := translateMemberUniqueErr(err); uErr != err {
				return uErr
			}
			err = gerror.Wrap(err, "新增用户失败，请稍后重试！")
			return
		}

		// 更新岗位
		if err = service.AdminMemberPost().UpdatePostIds(ctx, id, in.PostIds); err != nil {
			err = gerror.Wrap(err, "新增用户岗位失败，请稍后重试！")
		}

		// P1-03：同事务双写全局账号（新账号 auth_version=0）。
		var created *entity.AdminMember
		if e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(id).Scan(&created); e != nil {
			err = gerror.Wrap(e, "双写读取新成员失败")
			return
		}
		if created != nil {
			if _, err = accountsync.SyncFromMember(ctx, tx, created, accountsync.CredentialChange{}); err != nil {
				return
			}
		}

		needLoadSuperAdmin = in.RoleId == s.superAdmin.RoleId
		return
	})
}

// View 获取用户信息
func (s *sAdminMember) View(ctx context.Context, in *adminin.MemberViewInp) (res *adminin.MemberViewModel, err error) {
	cols := dao.AdminMember.Columns()
	if err = s.FilterAuthModel(ctx, contexts.GetUserId(ctx)).FieldsEx(cols.PasswordHash, cols.Salt).Hook(hook.MemberInfo).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}
	if res != nil {
		res.PasswordHash = ""
		res.Salt = ""
	}
	return
}

// List 获取用户列表
func (s *sAdminMember) List(ctx context.Context, in *adminin.MemberListInp) (list []*adminin.MemberListModel, totalCount int, err error) {
	mod := s.FilterAuthModel(ctx, contexts.GetUserId(ctx))
	cols := dao.AdminMember.Columns()

	if in.RealName != "" {
		mod = mod.WhereLike(cols.RealName, "%"+in.RealName+"%")
	}

	if in.Username != "" {
		mod = mod.WhereLike(cols.Username, "%"+in.Username+"%")
	}

	if in.Mobile > 0 {
		mod = mod.Where(cols.Mobile, in.Mobile)
	}

	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}

	if in.DeptId > 0 {
		mod = mod.Where(cols.DeptId, in.DeptId)
	}

	if in.RoleId > 0 {
		mod = mod.Where(cols.RoleId, in.RoleId)
	}

	if in.Id > 0 {
		mod = mod.Where(cols.Id, in.Id)
	}

	if in.Pid > 0 {
		mod = mod.Where(cols.Pid, in.Pid)
	}

	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	if err = mod.FieldsEx(cols.PasswordHash, cols.Salt).Hook(hook.MemberInfo).Page(in.Page, in.PerPage).OrderDesc(cols.Id).ScanAndCount(&list, &totalCount, true); err != nil {
		err = gerror.Wrap(err, "获取用户列表失败！")
		return
	}

	// P5-01：批量 Join 账号信息（账号资料以账号表为准）
	accIds := make([]int64, 0, len(list))
	for _, v := range list {
		if v.AccountId > 0 {
			accIds = append(accIds, v.AccountId)
		}
	}
	accMap := map[int64]*entity.AdminAccount{}
	if len(accIds) > 0 {
		cols := dao.AdminAccount.Columns()
		var accs []*entity.AdminAccount
		if e := dao.AdminAccount.Ctx(ctx).Unscoped().Fields(cols.Id, cols.Username, cols.Mobile, cols.RealName, cols.Avatar, cols.Status).
			WhereIn(cols.Id, accIds).Scan(&accs); e == nil {
			for _, a := range accs {
				accMap[a.Id] = a
			}
		}
	}

	for _, v := range list {
		v.PasswordHash = ""
		v.Salt = ""
		columns, err := handler.Model(dao.AdminMemberPost.Ctx(ctx)).Fields(dao.AdminMemberPost.Columns().PostId).Where(dao.AdminMemberPost.Columns().MemberId, v.Id).Array()
		if err != nil {
			err = gerror.Wrap(err, "获取用户岗位数据失败！")
			return nil, 0, err
		}
		v.PostIds = g.NewVar(columns).Int64s()
		if a := accMap[v.AccountId]; a != nil {
			v.AccountUsername = a.Username
			v.AccountMobile = a.Mobile
			v.AccountRealName = a.RealName
			v.AccountAvatar = a.Avatar
			v.AccountStatus = a.Status
		}
	}
	return
}

// Status 更新状态
func (s *sAdminMember) Status(ctx context.Context, in *adminin.MemberStatusInp) (err error) {
	if s.VerifySuperId(ctx, in.Id) {
		err = gerror.New("超管账号不能更改状态")
		return
	}

	// 越权修复：先按数据权限确认目标可见，再更新。
	//
	// 原实现直接 Update 且不检查影响行数——越权目标命中 0 行也被当作成功，
	// 随后又用裸 tx.Model 按 ID 把对方成员读出来双写账号，等于「什么都能改」。
	// 实测：租户 B 用租户 A 的成员 ID 调本接口会返回成功并禁用对方账号。
	// 这里强制要求目标在当前身份的数据权限范围内，否则直接拒绝。
	var visible *entity.AdminMember
	if err = s.FilterAuthModel(ctx, contexts.GetUserId(ctx)).WherePri(in.Id).Scan(&visible); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}
	if visible == nil {
		err = gerror.New("需要操作的用户不存在或已删除！")
		return
	}

	// P1-03：状态变更属凭据类变更，需同事务双写账号并递增版本使旧会话失效。
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if _, err = s.FilterAuthModel(ctx, contexts.GetUserId(ctx)).WherePri(in.Id).
			Data(dao.AdminMember.Columns().Status, in.Status).Update(); err != nil {
			err = gerror.Wrap(err, "更新用户状态失败，请稍后重试！")
			return
		}
		var mb *entity.AdminMember
		if e := tx.Model(dao.AdminMember.Table()).Safe().Ctx(ctx).WherePri(in.Id).Scan(&mb); e != nil {
			err = gerror.Wrap(e, "双写读取成员失败")
			return
		}
		if mb != nil {
			if _, err = accountsync.SyncFromMember(ctx, tx, mb, accountsync.CredentialChange{Status: true}); err != nil {
				return
			}
			if err = accountsync.BumpSessionVersion(ctx, tx, mb.Id); err != nil {
				return
			}
		}
		return
	})
}

// GenTree 生成关系树
func (s *sAdminMember) GenTree(ctx context.Context, pid int64) (level int, newTree string, err error) {
	var pmb *entity.AdminMember
	if err = s.Model(ctx).WherePri(pid).Scan(&pmb); err != nil {
		return
	}

	if pmb == nil {
		err = gerror.New("上级信息不存在")
		return
	}

	level = pmb.Level + 1
	newTree = tree.GenLabel(pmb.Tree, pmb.Id)
	return
}

// LoginMemberInfo 获取登录用户信息
func (s *sAdminMember) LoginMemberInfo(ctx context.Context) (res *adminin.LoginMemberInfoModel, err error) {
	// 本函数解析的全部是登录者「自身」数据（身份、权限、登录统计、openid），
	// 一律以真实身份为准。代管态若沿用读视图，平台超管会因 tenant_id=0 查不到自己，
	// 故此处显式解除代管视图（G-07）。业务数据查询不得套用本处理。
	ctx = contexts.WithRealIdentity(ctx)

	var memberId = contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("用户身份异常，请重新登录！")
		return
	}

	// hook.MemberInfo 内部已串联租户审计（Hook 是覆盖语义，不能简单叠加），
	// 直接挂载即可同时保留审计与成员信息补全。
	if err = s.Model(ctx).Hook(hook.MemberInfo).WherePri(memberId).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
		return
	}

	if res == nil {
		err = gerror.New("用户不存在！")
		return
	}

	// 细粒度权限
	permissions, err := service.AdminMenu().LoginPermissions(ctx, memberId)
	if err != nil {
		return
	}
	res.Permissions = permissions
	res.IsSuper = s.VerifySuperId(ctx, memberId)

	// 登录统计
	stat, err := s.MemberLoginStat(ctx, &adminin.MemberLoginStatInp{MemberId: memberId})
	if err != nil {
		return
	}

	res.MemberLoginStatModel = stat
	res.Mobile = gstr.HideStr(res.Mobile, 40, `*`)
	res.Email = gstr.HideStr(res.Email, 40, `*`)
	// 仅存在 HTTP 请求上下文时提取本次登录的 openId；非 HTTP 调用（内部任务/测试）跳过
	if ghttp.RequestFromCtx(ctx) != nil {
		res.OpenId, _ = service.CommonWechat().GetOpenId(ctx)
	}
	res.DeptType = contexts.GetDeptType(ctx)
	res.TenantId = contexts.GetTenantId(ctx)
	res.TenantCode = contexts.GetTenantCode(ctx)

	// UPG-UX1：下发全局/租户默认菜单与外观配置（个人配置优先，此值仅作兜底）。
	// 读配置失败仅告警降级为代码默认值，不阻断登录。
	if theme, themeErr := service.SysConfig().GetThemeDefault(ctx); themeErr != nil {
		g.Log().Warningf(ctx, "LoginMemberInfo 读取默认主题配置失败，已降级为默认值: %+v", themeErr)
		res.DefaultTheme = model.DefaultThemeConfig()
	} else {
		res.DefaultTheme = theme
	}
	return
}

// MemberLoginStat 用户登录统计
func (s *sAdminMember) MemberLoginStat(ctx context.Context, in *adminin.MemberLoginStatInp) (res *adminin.MemberLoginStatModel, err error) {
	var (
		models *entity.SysLoginLog
		cols   = dao.SysLoginLog.Columns()
	)

	err = handler.Model(dao.SysLoginLog.Ctx(ctx)).Fields(cols.LoginAt, cols.LoginIp).
		Where(cols.MemberId, in.MemberId).
		Where(cols.Status, consts.StatusEnabled).
		OrderDesc(cols.Id).
		Scan(&models)

	if err != nil {
		return
	}

	res = new(adminin.MemberLoginStatModel)
	if models == nil {
		return
	}

	res.LastLoginAt = models.LoginAt
	res.LastLoginIp = models.LoginIp
	res.LoginCount, err = handler.Model(dao.SysLoginLog.Ctx(ctx)).
		Where(cols.MemberId, in.MemberId).
		Where(cols.Status, consts.StatusEnabled).
		Count()
	return
}

// GetIdByCode 通过邀请码获取用户ID
// 邀请码全局唯一，注册/邀请发生在登录前（无身份上下文），平台也可能凭邀请码
// 定位租户成员，故保持跨租户直连，不走租户过滤（与 LoadSuperAdmin 同口径）。
func (s *sAdminMember) GetIdByCode(ctx context.Context, in *adminin.GetIdByCodeInp) (res *adminin.GetIdByCodeModel, err error) {
	if err = dao.AdminMember.Ctx(ctx).Fields(adminin.GetIdByCodeModel{}).Where(dao.AdminMember.Columns().InviteCode, in.Code).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取用户信息失败，请稍后重试！")
	}
	return
}

// Select 获取可选的用户选项
func (s *sAdminMember) Select(ctx context.Context, in *adminin.MemberSelectInp) (res []*adminin.MemberSelectModel, err error) {
	fields := fmt.Sprintf("%s as value,%s as label,%s,%s", dao.AdminMember.Columns().Id, dao.AdminMember.Columns().RealName, dao.AdminMember.Columns().Username, dao.AdminMember.Columns().Avatar)
	err = s.Model(ctx).Fields(fields).
		Handler(handler.FilterAuthWithField("id")).
		Scan(&res)
	if err != nil {
		err = gerror.Wrap(err, "获取可选用户选项失败，请稍后重试！")
	}
	return
}

// GetLowerIds 获取指定用户的所有下级ID集合
func (s *sAdminMember) GetLowerIds(ctx context.Context, memberId int64) (ids []int64, err error) {
	array, err := s.Model(ctx).
		Fields(dao.AdminMember.Columns().Id).
		WhereLike(dao.AdminMember.Columns().Tree, "%"+tree.GenLabel("", memberId)+"%").
		Array()
	if err != nil {
		return nil, err
	}

	for _, v := range array {
		ids = append(ids, v.Int64())
	}
	return
}

// GetComplexMemberIds 组合查找符合条件的用户ID
func (s *sAdminMember) GetComplexMemberIds(ctx context.Context, memberIdx, opt string) (ids []int64, err error) {
	memberId := gconv.Int64(memberIdx)
	count, err := s.FilterAuthModel(ctx, contexts.GetUserId(ctx)).WherePri(memberId).Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return
	}

	switch opt {
	case "1": // 仅查自己
		ids = append(ids, memberId)
	case "2": // 仅查下级
		ids, err = s.GetLowerIds(ctx, memberId)
		if err != nil {
			return nil, err
		}
	default: // 查全部
		ids, err = s.GetLowerIds(ctx, memberId)
		if err != nil {
			return nil, err
		}
		ids = append(ids, memberId)
	}
	ids = convert.UniqueSlice(ids)
	return
}

// GetIdsByKeyword 根据关键词查找符合条件的用户ID
func (s *sAdminMember) GetIdsByKeyword(ctx context.Context, ks string) (res []int64, err error) {
	ks = gstr.Trim(ks)
	if len(ks) == 0 {
		return
	}
	cols := dao.AdminMember.Columns()
	array, err := s.Model(ctx).Fields(cols.Id).
		Where(
			g.Model().Builder().
				WhereOr(cols.Id, ks).
				WhereOr(cols.RealName, ks).
				WhereOr(cols.Username, ks).
				WhereOr(cols.Mobile, ks),
		).
		Array()
	if err != nil {
		err = gerror.Wrap(err, "根据关键词获取用户ID失败，请稍后重试！")
	}
	res = gvar.New(array).Int64s()
	return
}

// VerifySuperId 验证是否为超管
//
// P0-05：除命中超管缓存外，还要求该成员当前的「激活成员关系」仍是平台 super：
// 平台租户、company 部门、角色 key=super、且未软删/未停用。缓存可能滞后于
// 关系变更（如角色被改、部门被调、成员被软删），单靠缓存会把已降权成员继续当超管。
// 该查询按 ID 直连（不计租户），并在 `deleted_at` 列存在时排除软删行。
func (s *sAdminMember) VerifySuperId(ctx context.Context, verifyId int64) bool {
	if verifyId <= 0 {
		return false
	}

	s.superAdmin.RLock()
	ids := s.superAdmin.MemberIds
	s.superAdmin.RUnlock()
	if ids == nil {
		g.Log().Error(ctx, "superAdmin is not initialized.")
		return false
	}
	if _, ok := ids[verifyId]; !ok {
		return false
	}

	// 二次校验：以数据库当前成员关系为准，防止缓存滞后导致的超管残留。
	valid, err := s.isActivePlatformSuper(ctx, verifyId)
	if err != nil {
		g.Log().Errorf(ctx, "VerifySuperId 校验成员关系失败，按非超管处理 memberId:%v err:%+v", verifyId, err)
		return false
	}
	return valid
}

// assertSameTenantDept 校验「被编辑成员」与「目标部门」属于同一租户。
//
// mod 必须是已受数据权限约束的成员模型，用它读取当前租户归属：
// 操作者看不到的成员会得到空值并直接返回「不存在」，不会泄漏他租户归属。
// 目标部门允许跨租户读取的原因：其归属只用于一致性比对，且部门 id 本身不是敏感信息。
func (s *sAdminMember) assertSameTenantDept(ctx context.Context, mod *gdb.Model, memberId, deptId int64) error {
	// 必须用 One() 而非 Value() 判存在：平台成员 tenant_id=0，
	// 而 gvar.IsEmpty(0) 为 true，用 IsEmpty 会把平台成员误判成「不存在」。
	cur, err := mod.Fields(dao.AdminMember.Columns().TenantId).WherePri(memberId).One()
	if err != nil {
		return gerror.Wrap(err, "获取成员归属失败，请稍后重试！")
	}
	if cur.IsEmpty() {
		return gerror.New("需要编辑的用户不存在或已删除！")
	}
	target, err := handler.Model(dao.AdminDept.Ctx(ctx), handler.PlatformOpsOption()).
		Fields(dao.AdminDept.Columns().TenantId).WherePri(deptId).One()
	if err != nil {
		return gerror.Wrap(err, "获取部门归属失败，请稍后重试！")
	}
	if target.IsEmpty() {
		return gerror.New("目标部门不存在或已删除！")
	}
	if cur[dao.AdminMember.Columns().TenantId].Int64() != target[dao.AdminDept.Columns().TenantId].Int64() {
		return gerror.New("不能将成员调整到其他租户的部门，跨租户加入请使用邀请流程")
	}
	return nil
}

// isActivePlatformSuper 判断成员当前是否为激活的平台超管关系。
func (s *sAdminMember) isActivePlatformSuper(ctx context.Context, memberId int64) (bool, error) {
	var (
		memberCols = dao.AdminMember.Columns()
		roleCols   = dao.AdminRole.Columns()
		deptCols   = dao.AdminDept.Columns()
	)

	m := g.Model(gstr.Join([]string{dao.AdminMember.Table(), "m"}, " ")).Ctx(ctx).
		LeftJoin(gstr.Join([]string{dao.AdminDept.Table(), "d"}, " "), "m.dept_id=d.id").
		LeftJoin(gstr.Join([]string{dao.AdminRole.Table(), "r"}, " "), "m.role_id=r.id").
		Fields("m."+memberCols.Id).
		Where("m."+memberCols.Id, memberId).
		Where("m."+memberCols.TenantId, consts.PlatformTenantId).
		Where("m."+memberCols.Status, consts.StatusEnabled).
		Where("d."+deptCols.Type, consts.DeptTypeCompany).
		Where("r."+roleCols.Key, consts.SuperRoleKey).
		Where("r."+roleCols.TenantId, consts.PlatformTenantId)

	// 成员表存在 deleted_at 时排除软删行（列可能尚未迁移，故用元数据判断）。
	fields, ferr := hgorm.TableFieldsSafe(g.DB().Model(dao.AdminMember.Table()).Ctx(ctx).Safe())
	if ferr == nil && gstr.InArray(fields, "deleted_at") {
		m = m.WhereNull("m.deleted_at")
	}

	v, err := m.Value()
	if err != nil {
		return false, err
	}
	return !v.IsEmpty() && !v.IsNil(), nil
}

// LoadSuperAdmin 加载超管数据
//
// P0-05：超管判定必须同时满足「平台租户 tenant_id=0 + company 部门 + super 角色」。
// 此前仅按 role.key='super' 查询，非平台租户若存在同名 super 角色（开通/存量/人工数据
// 都可能绕过 Edit 入口），其成员会被误识别为平台超管，导致全部租户守卫失效。
// 这里同时限定角色与成员两侧：角色取平台行（tenant_id=0），成员取平台成员且所属部门为 company。
// 直连原因：超管缓存是进程级全局数据，集群同步（无身份）与 Edit 后刷新（可能带租户身份）都会调用，
// 若走租户过滤会被裁剪成当前租户子集甚至清空。
func (s *sAdminMember) LoadSuperAdmin(ctx context.Context) {
	roleCols := dao.AdminRole.Columns()
	value, err := dao.AdminRole.Ctx(ctx).
		Fields(roleCols.Id).
		Where(roleCols.Key, consts.SuperRoleKey).
		Where(roleCols.TenantId, consts.PlatformTenantId).
		Value()
	if err != nil {
		g.Log().Errorf(ctx, "LoadSuperAdmin AdminRole err:%+v", err)
		return
	}

	if value.IsEmpty() || value.IsNil() {
		g.Log().Error(ctx, "the superAdmin role must be configured.")
		return
	}

	// 成员必须同属平台租户且部门类型为 company，避免他租户同名 super 角色成员被误判。
	var (
		memberCols = dao.AdminMember.Columns()
		deptCols   = dao.AdminDept.Columns()
		array      []gdb.Value
	)
	array, err = g.Model(gstr.Join([]string{dao.AdminMember.Table(), "m"}, " ")).Ctx(ctx).
		LeftJoin(gstr.Join([]string{dao.AdminDept.Table(), "d"}, " "), "m.dept_id=d.id").
		Fields("m."+memberCols.Id).
		Where("m."+memberCols.RoleId, value).
		Where("m."+memberCols.TenantId, consts.PlatformTenantId).
		Where("d."+deptCols.Type, consts.DeptTypeCompany).
		Array()
	if err != nil {
		g.Log().Errorf(ctx, "LoadSuperAdmin AdminMember err:%+v", err)
		return
	}

	s.superAdmin.Lock()
	defer s.superAdmin.Unlock()

	s.superAdmin.MemberIds = make(map[int64]struct{}, len(array))
	for _, v := range array {
		s.superAdmin.MemberIds[v.Int64()] = struct{}{}
	}
	s.superAdmin.RoleId = value.Int64()
}

// ClusterSyncSuperAdmin 集群同步
func (s *sAdminMember) ClusterSyncSuperAdmin(ctx context.Context, message *gredis.Message) {
	s.LoadSuperAdmin(ctx)
}

// FilterAuthModel 过滤用户操作权限
// 非超管用户只能操作自己的下级角色用户，并且需要满足自身角色的数据权限设置
func (s *sAdminMember) FilterAuthModel(ctx context.Context, memberId int64) *gdb.Model {
	m := s.Model(ctx)
	if s.VerifySuperId(ctx, memberId) {
		return m
	}

	var roleId int64
	if contexts.GetUserId(ctx) == memberId {
		// 当前登录用户直接从上下文中取角色ID
		roleId = contexts.GetRoleId(ctx)
	} else {
		// 权限判定基础设施：必须按目标成员的真实角色计算数据权限，不能先被
		// 调用方租户过滤裁剪（否则跨租户目标 roleId=0 会算出异常权限）。
		// 返回的模型 m 仍带租户过滤与 FilterAuth，越权目标最终匹配不到行。
		ro, err := dao.AdminMember.Ctx(ctx).Fields(dao.AdminMember.Columns().RoleId).Where(dao.AdminMember.Columns().Id, memberId).Value()
		if err != nil {
			g.Log().Panicf(ctx, "failed to get role information, err:%+v", err)
			return nil
		}
		roleId = ro.Int64()
	}

	// 租户身份：本租户内的成员都应可见（再叠加角色数据权限做行级收敛）。
	//
	// 原实现只按「下级角色」过滤，而租户管理员的角色是 pid=0 的自治根角色、
	// tree 为空，它不在自己的下级集合里，导致租户管理员的成员列表恒为空
	// （能建成员但看不到）。租户边界由 m（s.Model）的租户过滤保证，
	// 「本租户成员之间」不构成越权；行级范围仍由 FilterAuthWithField 按角色数据权限收敛。
	if mb := contexts.GetUser(ctx); mb != nil && mb.TenantId > 0 {
		return m.Where("id <> ?", memberId).Handler(handler.FilterAuthWithField("id"))
	}

	roleIds, err := service.AdminRole().GetSubRoleIds(ctx, roleId, false)
	if err != nil {
		g.Log().Panicf(ctx, "get the subordinate role permission exception, err:%+v", err)
		return nil
	}
	return m.Where("id <> ?", memberId).WhereIn("role_id", roleIds).Handler(handler.FilterAuthWithField("id"))
}
