// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"hotgo/api/admin/role"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/payin"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
)

type (
	IAdminCash interface {
		// Model 提现ORM模型，统一经 handler.Model 入口。
		// P3：hg_admin_cash 已加 tenant_id，租户身份只可见本租户提现记录；
		// View/Payment 限超管（平台）访问，FilterTenant 对平台身份放行，保持跨租户。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// View 获取指定提现信息
		View(ctx context.Context, in *adminin.CashViewInp) (res *adminin.CashViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *adminin.CashListInp) (list []*adminin.CashListModel, totalCount int, err error)
		// Apply 申请提现
		Apply(ctx context.Context, in *adminin.CashApplyInp) (err error)
		// Payment 提现打款处理
		Payment(ctx context.Context, in *adminin.CashPaymentInp) (err error)
	}
	IAdminCreditsLog interface {
		// Model 资产变动ORM模型
		// P0-03：平台超管需跨租户查看成员资金流水（运维），默认声明跨租户读取；
		// 平台普通成员收敛到 tenant_id=0，租户身份仍按本租户过滤。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// SaveBalance 更新余额
		SaveBalance(ctx context.Context, in *adminin.CreditsLogSaveBalanceInp) (res *adminin.CreditsLogSaveBalanceModel, err error)
		// SaveIntegral 更新积分
		SaveIntegral(ctx context.Context, in *adminin.CreditsLogSaveIntegralInp) (res *adminin.CreditsLogSaveIntegralModel, err error)
		// List 获取资产变动列表
		List(ctx context.Context, in *adminin.CreditsLogListInp) (list []*adminin.CreditsLogListModel, totalCount int, err error)
		// Export 导出资产变动
		Export(ctx context.Context, in *adminin.CreditsLogListInp) (err error)
	}
	IAdminDept interface {
		// Model 部门ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *adminin.DeptDeleteInp) (err error)
		// VerifyUnique 验证部门唯一属性
		VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *adminin.DeptEditInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *adminin.DeptMaxSortInp) (res *adminin.DeptMaxSortModel, err error)
		// View 获取指定部门信息
		View(ctx context.Context, in *adminin.DeptViewInp) (res *adminin.DeptViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *adminin.DeptListInp) (res *adminin.DeptListModel, err error)
		// GetName 获取部门名称
		GetName(ctx context.Context, id int64) (name string, err error)
		// VerifyDeptId 验证部门ID
		VerifyDeptId(ctx context.Context, id int64) (err error)
		// Option 获取当前登录用户可选的部门选项
		Option(ctx context.Context, in *adminin.DeptOptionInp) (res *adminin.DeptOptionModel, totalCount int, err error)
		// TreeOption 获取部门关系树选项
		TreeOption(ctx context.Context) (nodes []tree.Node, err error)
	}
	IAdminMember interface {
		// Model 成员ORM模型，统一经 handler.Model 入口。
		// P3：hg_admin_member 已加 tenant_id，租户身份只可见本租户成员，
		// 平台身份（company）跨租户可见；写入由 SaveTenant 维护归属。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// AddBalance 增加余额
		AddBalance(ctx context.Context, in *adminin.MemberAddBalanceInp) (err error)
		// AddIntegral 增加积分
		AddIntegral(ctx context.Context, in *adminin.MemberAddIntegralInp) (err error)
		// UpdateCash 修改提现信息
		UpdateCash(ctx context.Context, in *adminin.MemberUpdateCashInp) (err error)
		// UpdateEmail 换绑邮箱
		UpdateEmail(ctx context.Context, in *adminin.MemberUpdateEmailInp) (err error)
		// UpdateMobile 换绑手机号
		UpdateMobile(ctx context.Context, in *adminin.MemberUpdateMobileInp) (err error)
		// UpdateProfile 更新用户资料
		UpdateProfile(ctx context.Context, in *adminin.MemberUpdateProfileInp) (err error)
		// UpdatePwd 修改登录密码
		UpdatePwd(ctx context.Context, in *adminin.MemberUpdatePwdInp) (err error)
		// ResetPwd 重置密码
		ResetPwd(ctx context.Context, in *adminin.MemberResetPwdInp) (err error)
		// VerifyUnique 验证管理员唯一属性
		VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error)
		// Delete 删除用户
		Delete(ctx context.Context, in *adminin.MemberDeleteInp) (err error)
		// Restore 恢复被软删的成员关系（P5-02）。
		// 租户管理员可恢复本租户成员；恢复后递增 session_version，旧 Token 不复活。
		Restore(ctx context.Context, in *adminin.MemberRestoreInp) (err error)
		// Edit 修改/新增用户
		Edit(ctx context.Context, in *adminin.MemberEditInp) (err error)
		// View 获取用户信息
		View(ctx context.Context, in *adminin.MemberViewInp) (res *adminin.MemberViewModel, err error)
		// List 获取用户列表
		List(ctx context.Context, in *adminin.MemberListInp) (list []*adminin.MemberListModel, totalCount int, err error)
		// Status 更新状态
		Status(ctx context.Context, in *adminin.MemberStatusInp) (err error)
		// GenTree 生成关系树
		GenTree(ctx context.Context, pid int64) (level int, newTree string, err error)
		// LoginMemberInfo 获取登录用户信息
		LoginMemberInfo(ctx context.Context) (res *adminin.LoginMemberInfoModel, err error)
		// MemberLoginStat 用户登录统计
		MemberLoginStat(ctx context.Context, in *adminin.MemberLoginStatInp) (res *adminin.MemberLoginStatModel, err error)
		// GetIdByCode 通过邀请码获取用户ID
		// 邀请码全局唯一，注册/邀请发生在登录前（无身份上下文），平台也可能凭邀请码
		// 定位租户成员，故保持跨租户直连，不走租户过滤（与 LoadSuperAdmin 同口径）。
		GetIdByCode(ctx context.Context, in *adminin.GetIdByCodeInp) (res *adminin.GetIdByCodeModel, err error)
		// Select 获取可选的用户选项
		Select(ctx context.Context, in *adminin.MemberSelectInp) (res []*adminin.MemberSelectModel, err error)
		// GetLowerIds 获取指定用户的所有下级ID集合
		GetLowerIds(ctx context.Context, memberId int64) (ids []int64, err error)
		// GetComplexMemberIds 组合查找符合条件的用户ID
		GetComplexMemberIds(ctx context.Context, memberIdx string, opt string) (ids []int64, err error)
		// GetIdsByKeyword 根据关键词查找符合条件的用户ID
		GetIdsByKeyword(ctx context.Context, ks string) (res []int64, err error)
		// VerifySuperId 验证是否为超管
		//
		// P0-05：除命中超管缓存外，还要求该成员当前的「激活成员关系」仍是平台 super：
		// 平台租户、company 部门、角色 key=super、且未软删/未停用。缓存可能滞后于
		// 关系变更（如角色被改、部门被调、成员被软删），单靠缓存会把已降权成员继续当超管。
		// 该查询按 ID 直连（不计租户），并在 `deleted_at` 列存在时排除软删行。
		VerifySuperId(ctx context.Context, verifyId int64) bool
		// LoadSuperAdmin 加载超管数据
		//
		// P0-05：超管判定必须同时满足「平台租户 tenant_id=0 + company 部门 + super 角色」。
		// 此前仅按 role.key='super' 查询，非平台租户若存在同名 super 角色（开通/存量/人工数据
		// 都可能绕过 Edit 入口），其成员会被误识别为平台超管，导致全部租户守卫失效。
		// 这里同时限定角色与成员两侧：角色取平台行（tenant_id=0），成员取平台成员且所属部门为 company。
		// 直连原因：超管缓存是进程级全局数据，集群同步（无身份）与 Edit 后刷新（可能带租户身份）都会调用，
		// 若走租户过滤会被裁剪成当前租户子集甚至清空。
		LoadSuperAdmin(ctx context.Context)
		// ClusterSyncSuperAdmin 集群同步
		ClusterSyncSuperAdmin(ctx context.Context, message *gredis.Message)
		// FilterAuthModel 过滤用户操作权限
		// 非超管用户只能操作自己的下级角色用户，并且需要满足自身角色的数据权限设置
		FilterAuthModel(ctx context.Context, memberId int64) *gdb.Model
	}
	IAdminMemberPost interface {
		// Model 成员岗位关联ORM模型，统一经 handler.Model 入口
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// UpdatePostIds 更新用户岗位
		UpdatePostIds(ctx context.Context, memberId int64, postIds []int64) (err error)
	}
	IAdminMenu interface {
		// Model Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *adminin.MenuDeleteInp) (err error)
		// VerifyUnique 验证菜单唯一属性
		VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *adminin.MenuEditInp) (err error)
		// List 获取菜单列表
		List(ctx context.Context, in *adminin.MenuListInp) (res *adminin.MenuListModel, err error)
		// GetMenuList 获取菜单列表
		GetMenuList(ctx context.Context, memberId int64) (res *role.DynamicRes, err error)
		// LoginPermissions 获取登录成功后的细粒度权限
		LoginPermissions(ctx context.Context, memberId int64) (lists adminin.MemberLoginPermissions, err error)
		// GrantableMenuTree 获取可授权菜单树（按调用者身份与 scope 强制裁剪）
		GrantableMenuTree(ctx context.Context, in *adminin.GrantableMenusInp) (res *adminin.GrantableMenusModel, err error)
		// GetFastList 获取菜单列表
		GetFastList(ctx context.Context) (res map[int64]*entity.AdminMenu, err error)
	}
	IAdminMonitor interface {
		// StartMonitor 启动服务监控
		StartMonitor(ctx context.Context)
		// GetMeta 获取监控元数据
		GetMeta(ctx context.Context) *model.MonitorData
	}
	IAdminNotice interface {
		// Model Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		//
		// 必须检查影响行数：s.Model 已带租户过滤，越权目标会命中 0 行。
		// 若不校验，删除他租户公告会「返回成功但什么也没删」，调用方误以为操作生效。
		Delete(ctx context.Context, in *adminin.NoticeDeleteInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *adminin.NoticeEditInp) (err error)
		// Status 更新部门状态
		Status(ctx context.Context, in *adminin.NoticeStatusInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *adminin.NoticeMaxSortInp) (res *adminin.NoticeMaxSortModel, err error)
		// View 获取指定字典类型信息
		View(ctx context.Context, in *adminin.NoticeViewInp) (res *adminin.NoticeViewModel, err error)
		// api列表 不需要登陆
		ApiList(ctx context.Context, in *adminin.NoticeListInp) (list []*adminin.NoticeViewModel, totalCount int, err error)
		// List 获取列表
		List(ctx context.Context, in *adminin.NoticeListInp) (list []*adminin.NoticeListModel, totalCount int, err error)
		// PullMessages 拉取未读消息列表
		PullMessages(ctx context.Context, in *adminin.PullMessagesInp) (res *adminin.PullMessagesModel, err error)
		// UnreadCount 获取所有类型消息的未读数量
		UnreadCount(ctx context.Context, in *adminin.NoticeUnreadCountInp) (res *adminin.NoticeUnreadCountModel, err error)
		// UpRead 更新已读
		UpRead(ctx context.Context, in *adminin.NoticeUpReadInp) (err error)
		// ReadAll 已读全部
		ReadAll(ctx context.Context, in *adminin.NoticeReadAllInp) (err error)
		// MessageList 我的消息列表
		MessageList(ctx context.Context, in *adminin.NoticeMessageListInp) (list []*adminin.NoticeMessageListModel, totalCount int, err error)
	}
	IAdminOrder interface {
		// Model 充值订单ORM模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// AcceptRefund 受理申请退款
		AcceptRefund(ctx context.Context, in *adminin.OrderAcceptRefundInp) (err error)
		// ApplyRefund 申请退款
		ApplyRefund(ctx context.Context, in *adminin.OrderApplyRefundInp) (err error)
		// PayNotify 支付成功通知
		PayNotify(ctx context.Context, in *payin.NotifyCallFuncInp) (err error)
		// Create 创建充值订单
		Create(ctx context.Context, in *adminin.OrderCreateInp) (res *adminin.OrderCreateModel, err error)
		// List 获取充值订单列表
		List(ctx context.Context, in *adminin.OrderListInp) (list []*adminin.OrderListModel, totalCount int, err error)
		// Export 导出充值订单
		Export(ctx context.Context, in *adminin.OrderListInp) (err error)
		// Edit 修改/新增充值订单
		Edit(ctx context.Context, in *adminin.OrderEditInp) (err error)
		// Delete 删除充值订单
		Delete(ctx context.Context, in *adminin.OrderDeleteInp) (err error)
		// View 获取充值订单指定信息
		View(ctx context.Context, in *adminin.OrderViewInp) (res *adminin.OrderViewModel, err error)
		// Status 更新充值订单状态
		Status(ctx context.Context, in *adminin.OrderStatusInp) (err error)
	}
	IAdminPost interface {
		// Model 岗位ORM模型，统一经 handler.Model 入口。
		// P3：hg_admin_post 已加 tenant_id，岗位属租户内组织数据，
		// 租户身份只可见本租户岗位；平台预置岗位（tenant_id=0）由平台维护。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *adminin.PostDeleteInp) (err error)
		// VerifyUnique 验证部门唯一属性
		VerifyUnique(ctx context.Context, in *adminin.VerifyUniqueInp) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *adminin.PostEditInp) (err error)
		// MaxSort 最大排序
		MaxSort(ctx context.Context, in *adminin.PostMaxSortInp) (res *adminin.PostMaxSortModel, err error)
		// View 获取指定岗位信息
		View(ctx context.Context, in *adminin.PostViewInp) (res *adminin.PostViewModel, err error)
		// List 获取列表
		List(ctx context.Context, in *adminin.PostListInp) (list []*adminin.PostListModel, totalCount int, err error)
		// Option 岗位选项
		Option(ctx context.Context) (opts []*model.Option, err error)
		// GetMemberByStartName 获取指定用户的第一岗位
		GetMemberByStartName(ctx context.Context, memberId int64) (name string, err error)
		// Status 更新状态
		Status(ctx context.Context, in *adminin.PostStatusInp) (err error)
	}
	IAdminRole interface {
		// Model 角色ORM模型，统一经 handler.Model 入口。
		// P3：hg_admin_role 已加 tenant_id，租户身份只能看到本租户角色，
		// 平台身份（company）跨租户可见；此前本文件全部走 dao.Ctx 直连，
		// 绕过了统一入口，租户过滤与兜底审计都不生效。
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Verify 验证权限
		Verify(ctx context.Context, path string, method string) bool
		// List 获取列表
		List(ctx context.Context, in *adminin.RoleListInp) (res *adminin.RoleListModel, totalCount int, err error)
		// GetName 获取指定角色的名称
		GetName(ctx context.Context, id int64) (name string, err error)
		// GetMemberList 获取指定用户的岗位列表
		GetMemberList(ctx context.Context, id int64) (list []*adminin.RoleListModel, err error)
		// GetPermissions 更改角色菜单权限
		GetPermissions(ctx context.Context, in *adminin.GetPermissionsInp) (res *adminin.GetPermissionsModel, err error)
		// UpdatePermissions 更改角色菜单权限
		UpdatePermissions(ctx context.Context, in *adminin.UpdatePermissionsInp) (err error)
		Edit(ctx context.Context, in *adminin.RoleEditInp) (err error)
		Delete(ctx context.Context, in *adminin.RoleDeleteInp) (err error)
		DataScopeSelect() (res form.Selects)
		DataScopeEdit(ctx context.Context, in *adminin.DataScopeEditInp) (err error)
		// VerifyRoleId 验证角色ID
		VerifyRoleId(ctx context.Context, id int64) (err error)
		// GetSubRoleIds 获取所有下级角色ID
		//
		// P0-03：平台超管需按角色树跨租户判定（开通租户、为租户建号都要引用他租户角色），
		// 故超管使用运维跨租户入口；租户身份仍按本租户过滤，看不到他租户角色。
		GetSubRoleIds(ctx context.Context, roleId int64, isSuper bool) (ids []int64, err error)
	}
	IAdminSite interface {
		// Register 账号注册
		//
		// P0-11：多租户环境禁止现有自助注册。
		// 裸 DAO 注册不会显式设置租户归属（会落到平台 tenant_id=0），且与「全局账号 + 租户成员
		// 关系」目标架构冲突（自助注册无法确定加入哪个租户）。多租户部署一律拒绝；单租户专用
		// 部署可在配置 multiTenant.enable=false 时显式允许（且仍需 basicRegisterSwitch=1）。
		Register(ctx context.Context, in *adminin.RegisterInp) (err error)
		// AccountLogin 账号登录
		AccountLogin(ctx context.Context, in *adminin.AccountLoginInp) (res *adminin.LoginModel, err error)
		// MobileLogin 手机号登录
		MobileLogin(ctx context.Context, in *adminin.MobileLoginInp) (res *adminin.LoginModel, err error)
		// HandoffLogin 原子消费一次性票据并签发独立代理 Token。
		HandoffLogin(ctx context.Context, in *adminin.HandoffLoginInp) (res *adminin.HandoffLoginModel, err error)
		// ApplyViewTenant 校验并设置平台超管代管的目标租户（G-07）。
		//
		// 安全口径（fail-closed）：
		//  1. 真实身份必须是平台（TenantId=0 且部门类型 company）——租户身份携带一律拒绝，
		//     不静默忽略，避免前端误以为已代管而实际仍看到本租户数据；
		//  2. 必须是超管成员（与「后端只认平台超管」的风险应对一致）；
		//  3. 目标租户必须存在、启用、未到期，与登录校验同口径；
		//  4. 只改变读视图（ViewTenantId），不改真实身份，故鉴权与写入归属不受影响。
		ApplyViewTenant(ctx context.Context, tenantId int64) (err error)
		// BindUserContext 绑定用户上下文
		//
		// P2：account 模式下每请求校验账号状态/auth_version 与成员 session_version；
		// 任一与 Token 记录不一致即拒绝，使凭据/账号/成员变更后的旧会话失效。
		BindUserContext(ctx context.Context, claims *model.Identity) (err error)
		// SelectTenant 登录阶段选择租户（P2-03）：原子消费 selectionToken 后签发 Token。
		SelectTenant(ctx context.Context, in *adminin.SelectTenantInp) (res *adminin.LoginModel, err error)
		// MyTenants 当前账号可用成员关系列表（P4-01 前置）。
		MyTenants(ctx context.Context) (list []*adminin.TenantCandidate, err error)
		// SwitchTenant 会话内切换租户（P4-01 前置）：新 Token 先 pending，撤销旧 Token 后激活。
		SwitchTenant(ctx context.Context, in *adminin.SwitchTenantInp) (res *adminin.SwitchTenantModel, err error)
	}
)

var (
	localAdminCash       IAdminCash
	localAdminCreditsLog IAdminCreditsLog
	localAdminDept       IAdminDept
	localAdminMember     IAdminMember
	localAdminMemberPost IAdminMemberPost
	localAdminMenu       IAdminMenu
	localAdminMonitor    IAdminMonitor
	localAdminNotice     IAdminNotice
	localAdminOrder      IAdminOrder
	localAdminPost       IAdminPost
	localAdminRole       IAdminRole
	localAdminSite       IAdminSite
)

func AdminCash() IAdminCash {
	if localAdminCash == nil {
		panic("implement not found for interface IAdminCash, forgot register?")
	}
	return localAdminCash
}

func RegisterAdminCash(i IAdminCash) {
	localAdminCash = i
}

func AdminCreditsLog() IAdminCreditsLog {
	if localAdminCreditsLog == nil {
		panic("implement not found for interface IAdminCreditsLog, forgot register?")
	}
	return localAdminCreditsLog
}

func RegisterAdminCreditsLog(i IAdminCreditsLog) {
	localAdminCreditsLog = i
}

func AdminDept() IAdminDept {
	if localAdminDept == nil {
		panic("implement not found for interface IAdminDept, forgot register?")
	}
	return localAdminDept
}

func RegisterAdminDept(i IAdminDept) {
	localAdminDept = i
}

func AdminMember() IAdminMember {
	if localAdminMember == nil {
		panic("implement not found for interface IAdminMember, forgot register?")
	}
	return localAdminMember
}

func RegisterAdminMember(i IAdminMember) {
	localAdminMember = i
}

func AdminMemberPost() IAdminMemberPost {
	if localAdminMemberPost == nil {
		panic("implement not found for interface IAdminMemberPost, forgot register?")
	}
	return localAdminMemberPost
}

func RegisterAdminMemberPost(i IAdminMemberPost) {
	localAdminMemberPost = i
}

func AdminMenu() IAdminMenu {
	if localAdminMenu == nil {
		panic("implement not found for interface IAdminMenu, forgot register?")
	}
	return localAdminMenu
}

func RegisterAdminMenu(i IAdminMenu) {
	localAdminMenu = i
}

func AdminMonitor() IAdminMonitor {
	if localAdminMonitor == nil {
		panic("implement not found for interface IAdminMonitor, forgot register?")
	}
	return localAdminMonitor
}

func RegisterAdminMonitor(i IAdminMonitor) {
	localAdminMonitor = i
}

func AdminNotice() IAdminNotice {
	if localAdminNotice == nil {
		panic("implement not found for interface IAdminNotice, forgot register?")
	}
	return localAdminNotice
}

func RegisterAdminNotice(i IAdminNotice) {
	localAdminNotice = i
}

func AdminOrder() IAdminOrder {
	if localAdminOrder == nil {
		panic("implement not found for interface IAdminOrder, forgot register?")
	}
	return localAdminOrder
}

func RegisterAdminOrder(i IAdminOrder) {
	localAdminOrder = i
}

func AdminPost() IAdminPost {
	if localAdminPost == nil {
		panic("implement not found for interface IAdminPost, forgot register?")
	}
	return localAdminPost
}

func RegisterAdminPost(i IAdminPost) {
	localAdminPost = i
}

func AdminRole() IAdminRole {
	if localAdminRole == nil {
		panic("implement not found for interface IAdminRole, forgot register?")
	}
	return localAdminRole
}

func RegisterAdminRole(i IAdminRole) {
	localAdminRole = i
}

func AdminSite() IAdminSite {
	if localAdminSite == nil {
		panic("implement not found for interface IAdminSite, forgot register?")
	}
	return localAdminSite
}

func RegisterAdminSite(i IAdminSite) {
	localAdminSite = i
}
