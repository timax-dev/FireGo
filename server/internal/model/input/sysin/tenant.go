// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

// TenantInsertFields 新增租户字段过滤（平台主数据，不含 tenant_id）
type TenantInsertFields struct {
	Name        string      `json:"name"        dc:"租户名称"`
	Code        string      `json:"code"        dc:"租户编码"`
	Status      int         `json:"status"      dc:"状态"`
	ExpireAt    *gtime.Time `json:"expireAt"    dc:"到期时间"`
	PackageId   int64       `json:"packageId"   dc:"套餐ID"`
	MemberLimit int         `json:"memberLimit" dc:"成员数上限，0表示不限"`
	Domain      string      `json:"domain"      dc:"独立域名"`
	Config      *gjson.Json `json:"config"      dc:"租户扩展配置"`
	Remark      string      `json:"remark"      dc:"备注"`
}

// TenantUpdateFields 修改租户字段过滤
type TenantUpdateFields struct {
	Name        string      `json:"name"        dc:"租户名称"`
	Code        string      `json:"code"        dc:"租户编码"`
	Status      int         `json:"status"      dc:"状态"`
	ExpireAt    *gtime.Time `json:"expireAt"    dc:"到期时间"`
	PackageId   int64       `json:"packageId"   dc:"套餐ID"`
	MemberLimit int         `json:"memberLimit" dc:"成员数上限，0表示不限"`
	Domain      string      `json:"domain"      dc:"独立域名"`
	Config      *gjson.Json `json:"config"      dc:"租户扩展配置"`
	Remark      string      `json:"remark"      dc:"备注"`
}

// TenantListInp 获取租户列表
type TenantListInp struct {
	form.PageReq
	form.StatusReq
	Name      string        `json:"name"      dc:"租户名称"`
	Code      string        `json:"code"      dc:"租户编码"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
	// ExpireAt 到期时间区间，供运维筛选「某段时间内到期」或「已到期」的租户。
	// 注意：不限期租户 expire_at IS NULL，区间筛选天然将其排除，符合筛选语义。
	ExpireAt []*gtime.Time `json:"expireAt" dc:"到期时间"`
}

func (in *TenantListInp) Filter(ctx context.Context) (err error) {
	return
}

type TenantListModel struct {
	entity.SysTenant
	PackageName string   `json:"packageName" dc:"套餐名称（冗余展示）"`
	MemberCount int64    `json:"memberCount" dc:"成员数（批量聚合）"`
	RoleCount   int64    `json:"roleCount"   dc:"角色数（批量聚合）"`
	ModuleCount int      `json:"moduleCount" dc:"已开通业务模块数"`
	ModuleNames []string `json:"moduleNames" dc:"已开通业务模块名称列表"`
	MenuCount   int      `json:"menuCount"   dc:"已开通菜单数"`
}

// TenantViewInp 获取指定租户信息
type TenantViewInp struct {
	Id int64 `json:"id" v:"required#租户ID不能为空" dc:"租户ID"`
}

func (in *TenantViewInp) Filter(ctx context.Context) (err error) {
	return
}

type TenantViewModel struct {
	entity.SysTenant
	PackageName string   `json:"packageName" dc:"套餐名称（冗余展示）"`
	ModuleCount int      `json:"moduleCount" dc:"已开通业务模块数"`
	ModuleNames []string `json:"moduleNames" dc:"已开通业务模块名称列表"`
	MenuCount   int      `json:"menuCount"   dc:"已开通菜单数"`
}

// TenantInfoModel 租户端只读本租户信息（/tenant/info）。
// 仅暴露租户自身的公开字段，不含 Config/Remark 等内部扩展；租户ID 由登录上下文解析，不接受客户端传入。
// 平台身份（tenant_id=0）无所属租户，IsPlatform=true 且其余字段为空。
type TenantInfoModel struct {
	IsPlatform bool        `json:"isPlatform" dc:"是否平台身份（平台无所属租户）"`
	Id         int64       `json:"id"         dc:"租户ID"`
	Name       string      `json:"name"       dc:"租户名称"`
	Code       string      `json:"code"       dc:"租户编码"`
	Status     int         `json:"status"     dc:"状态：1启用 2停用"`
	ExpireAt   *gtime.Time `json:"expireAt"   dc:"到期时间，NULL 表示不限"`
	PackageId  int64       `json:"packageId"  dc:"套餐ID"`
	Domain     string      `json:"domain"     dc:"独立域名"`
	CreatedAt  *gtime.Time `json:"createdAt"  dc:"创建时间"`
}

// TenantHandoffInp 平台管理员申请进入目标租户。
type TenantHandoffInp struct {
	TenantId int64  `json:"tenantId" v:"required|min:1#目标租户不能为空|目标租户不正确" dc:"目标租户ID"`
	Mode     string `json:"mode" dc:"代理模式：super或readonly，默认super"`
}

type TenantHandoffModel struct {
	Ticket           string `json:"ticket" dc:"一次性跳转票据"`
	TargetTenantId   int64  `json:"targetTenantId" dc:"目标租户ID"`
	TargetTenantName string `json:"targetTenantName" dc:"目标租户名称"`
	Mode             string `json:"mode" dc:"代理模式"`
	ExpiresIn        int64  `json:"expiresIn" dc:"票据有效期（秒）"`
}

// TenantEditInp 修改/新增租户
type TenantEditInp struct {
	entity.SysTenant
}

func (in *TenantEditInp) Filter(ctx context.Context) (err error) {
	if in.Name == "" {
		return gerror.New("租户名称不能为空")
	}
	if in.Code == "" {
		return gerror.New("租户编码不能为空")
	}
	if in.Status == 0 {
		in.Status = consts.TenantStatusEnabled
	}
	if !validate.InSlice(consts.TenantStatusSlice, in.Status) {
		return gerror.New("租户状态不正确")
	}
	if in.MemberLimit < 0 {
		return gerror.New("成员数上限不能为负")
	}
	return
}

type TenantEditModel struct{}

// TenantDeleteInp 删除租户
type TenantDeleteInp struct {
	Id interface{} `json:"id" v:"required#租户ID不能为空" dc:"租户ID"`
}

func (in *TenantDeleteInp) Filter(ctx context.Context) (err error) {
	return
}

type TenantDeleteModel struct{}

// TenantStatusInp 更新租户状态
type TenantStatusInp struct {
	Id     int64 `json:"id" v:"required#租户ID不能为空" dc:"租户ID"`
	Status int   `json:"status" dc:"状态"`
}

func (in *TenantStatusInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		return gerror.New("租户ID不能为空")
	}
	if !validate.InSlice(consts.TenantStatusSlice, in.Status) {
		return gerror.New("租户状态不正确")
	}
	return
}

type TenantStatusModel struct{}

// TenantExportModel 导出租户
type TenantExportModel struct {
	Id        int64       `json:"id"        dc:"租户ID"`
	Name      string      `json:"name"      dc:"租户名称"`
	Code      string      `json:"code"      dc:"租户编码"`
	Status    int         `json:"status"    dc:"状态"`
	ExpireAt  *gtime.Time `json:"expireAt"  dc:"到期时间"`
	PackageId int64       `json:"packageId" dc:"套餐ID"`
	Domain    string      `json:"domain"    dc:"独立域名"`
	Remark    string      `json:"remark"    dc:"备注"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
}

// TenantOpenInp 开通租户（编排：租户主数据 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号）。
// 与 TenantEditInp 的区别：Edit 只维护租户主数据行，Open 一次性交付可登录的租户。
// 仅平台超管可执行：开通必然跨租户写入，且负责人账号的角色校验需要看到新租户角色。
type TenantOpenInp struct {
	// 租户主数据
	Name        string      `json:"name"      v:"required#租户名称不能为空" dc:"租户名称"`
	Code        string      `json:"code"      v:"required#租户编码不能为空" dc:"租户编码"`
	ExpireAt    *gtime.Time `json:"expireAt"    dc:"到期时间，留空表示不限"`
	PackageId   int64       `json:"packageId"   dc:"套餐ID（兼容旧入参）"`
	MemberLimit int         `json:"memberLimit" dc:"成员数上限，0表示不限"`
	Domain      string      `json:"domain"      dc:"独立域名"`
	Remark      string      `json:"remark"      dc:"备注"`

	// 根部门（type=tenant）
	DeptName string `json:"deptName" dc:"根部门名称，留空取租户名称"`
	DeptPid  int64  `json:"deptPid"  dc:"上级部门ID，留空取平台根公司部门"`

	// 租户管理员角色
	RoleName         string  `json:"roleName"       dc:"角色名称，留空为租户管理员"`
	RoleKey          string  `json:"roleKey"        dc:"角色编码，留空为 tenant；super 为平台保留"`
	MenuIds          []int64 `json:"menuIds"          dc:"授予该角色的菜单ID；留空且未指定复制来源/模板角色则不授权任何菜单"`
	CopyFromTenantId int64   `json:"copyFromTenantId" dc:"从已有租户复制功能授权（读取其 hg_sys_tenant_menu）；menuIds 优先"`
	TemplateRoleId   int64   `json:"templateRoleId"   dc:"模板角色ID，从中复制菜单授权；兼容旧入参，优先级低于 copyFromTenantId"`

	// 负责人账号
	Username string `json:"username" v:"required#负责人用户名不能为空" dc:"负责人用户名"`
	Password string `json:"password" v:"required#负责人密码不能为空" dc:"负责人密码"`
	RealName string `json:"realName" dc:"负责人姓名，留空取用户名"`
	Mobile   string `json:"mobile"   dc:"负责人手机号"`

	// RequireAcceptance 两阶段开通（P4-02）：true 时租户置 pending+停用、创建 pending 邀请，
	// 需受邀人调用 /site/acceptInvitation 接受后才激活；false 时保持一次性开通（兼容旧行为）。
	RequireAcceptance bool `json:"requireAcceptance" dc:"是否需要受邀人接受后激活（两阶段开通）"`
}

func (in *TenantOpenInp) Filter(ctx context.Context) (err error) {
	if in.DeptName == "" {
		in.DeptName = in.Name
	}
	if in.RoleName == "" {
		in.RoleName = "租户管理员"
	}
	if in.RoleKey == "" {
		in.RoleKey = "tenant"
	}
	if in.RoleKey == consts.SuperRoleKey {
		return gerror.New("编码 super 为平台超管保留，请换一个")
	}
	if in.RealName == "" {
		in.RealName = in.Username
	}
	if in.ExpireAt != nil && in.ExpireAt.Before(gtime.Now()) {
		return gerror.New("到期时间不能早于当前时间")
	}
	if in.MemberLimit < 0 {
		return gerror.New("成员数上限不能为负")
	}
	if in.CopyFromTenantId < 0 {
		return gerror.New("复制来源租户ID不正确")
	}
	return
}

// TenantOpenModel 开通结果
type TenantOpenModel struct {
	TenantId int64   `json:"tenantId" dc:"租户ID"`
	DeptId   int64   `json:"deptId"   dc:"租户根部门ID"`
	RoleId   int64   `json:"roleId"   dc:"租户管理员角色ID"`
	MemberId int64   `json:"memberId" dc:"负责人账号ID"`
	MenuIds  []int64 `json:"menuIds" dc:"实际授予的菜单ID"`
	// PendingAcceptance 是否处于待接受（两阶段开通）
	PendingAcceptance bool  `json:"pendingAcceptance" dc:"是否待受邀人接受"`
	InviteId          int64 `json:"inviteId"          dc:"邀请ID（待接受时）"`
	// InviteToken 明文邀请令牌，仅在开通响应中一次性返回，供平台通过安全渠道交付受邀人；
	// 服务端只保存其散列，接受邀请时必须回传。
	InviteToken        string `json:"inviteToken" dc:"邀请令牌（一次性交付受邀人）"`
	ProvisioningStatus string `json:"provisioningStatus" dc:"租户开通状态"`
}

// AcceptInvitationInp 接受租户开通/加入邀请（P4-02）。
type AcceptInvitationInp struct {
	InviteId int64 `json:"inviteId" v:"required#邀请ID不能为空" dc:"邀请ID"`
	TenantId int64 `json:"tenantId" v:"required#租户ID不能为空" dc:"租户ID"`
	// InviteToken 高熵邀请令牌（明文）。服务端只存其 MD5 散列；接受时必须匹配，
	// 防止仅凭可枚举的自增 inviteId+tenantId 激活任意待接受租户（越权接管）。
	InviteToken string `json:"inviteToken" v:"required#邀请令牌不能为空" dc:"邀请令牌"`
	Password    string `json:"password" dc:"接受时设置的新密码（新账号必填；已有账号可留空沿用原密码）"`
}

type AcceptInvitationModel struct {
	TenantId  int64 `json:"tenantId" dc:"租户ID"`
	MemberId  int64 `json:"memberId" dc:"激活的成员关系ID"`
	AccountId int64 `json:"accountId" dc:"账号ID"`
}

// TenantRenewInp 租户续期。到期拒绝登录已由 resolveTenant 落地，此处提供运维续期入口。
type TenantRenewInp struct {
	Id       int64       `json:"id"       v:"required#租户ID不能为空" dc:"租户ID"`
	ExpireAt *gtime.Time `json:"expireAt" dc:"新的到期时间；留空表示改为不限期"`
}

func (in *TenantRenewInp) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		return gerror.New("租户ID不能为空")
	}
	if in.ExpireAt != nil && in.ExpireAt.Before(gtime.Now()) {
		return gerror.New("续期后的到期时间不能早于当前时间")
	}
	return
}

type TenantRenewModel struct {
	Id       int64       `json:"id"       dc:"租户ID"`
	ExpireAt *gtime.Time `json:"expireAt" dc:"续期后的到期时间"`
}

// TenantStatsInp 租户维度统计入参（G-09，平台端）。
// TenantId=0 返回全部租户并附平台自身行（tenantId=0）；>0 只返回指定租户。
// 本接口为平台运营数据，assertPlatform 守卫；代管态下与 /tenant/list 同口径仍看全量。
type TenantStatsInp struct {
	TenantId int64 `json:"tenantId" dc:"指定租户ID，0 表示全部（含平台行）"`
}

func (in *TenantStatsInp) Filter(ctx context.Context) (err error) {
	if in.TenantId < 0 {
		return gerror.New("租户ID不正确")
	}
	return
}

// TenantStatsModel 单租户统计行。
// MemberCount 为现存成员行（成员表无软删列，删除即物理删除）；OrderCount 为充值订单（hg_admin_order）；
// StorageSize 为附件字节数合计（hg_sys_attachment.size），AttachmentCount 为附件件数。
type TenantStatsModel struct {
	TenantId        int64       `json:"tenantId"        dc:"租户ID，0 为平台自身"`
	TenantName      string      `json:"tenantName"      dc:"租户名称"`
	TenantCode      string      `json:"tenantCode"      dc:"租户编码"`
	Status          int         `json:"status"          dc:"状态：1启用 2停用"`
	ExpireAt        *gtime.Time `json:"expireAt"        dc:"到期时间，NULL 表示不限"`
	MemberCount     int64       `json:"memberCount"     dc:"成员数（现存行）"`
	OrderCount      int64       `json:"orderCount"      dc:"充值订单数"`
	AttachmentCount int64       `json:"attachmentCount" dc:"附件件数"`
	StorageSize     int64       `json:"storageSize"     dc:"附件存储字节数"`
}

// TenantStatsSummary 汇总口径：仅租户行（tenantId>0），不含平台自身行。
type TenantStatsSummary struct {
	TenantCount     int   `json:"tenantCount"     dc:"租户数（不含软删）"`
	EnabledCount    int   `json:"enabledCount"    dc:"启用状态租户数"`
	MemberCount     int64 `json:"memberCount"     dc:"租户成员总数"`
	OrderCount      int64 `json:"orderCount"      dc:"租户订单总数"`
	AttachmentCount int64 `json:"attachmentCount" dc:"租户附件总件数"`
	StorageSize     int64 `json:"storageSize"     dc:"租户附件存储总字节数"`
}

// ==================== UPG-UX1：平台运营租户用户/角色运维模型 ====================

// TenantRoleTree 目标租户角色树节点
type TenantRoleTree struct {
	entity.AdminRole
	Label    string            `json:"label"    dc:"角色名称"`
	Value    int64             `json:"value"    dc:"角色ID"`
	Children []*TenantRoleTree `json:"children" dc:"子角色"`
}

// TenantRoleListInp 查询目标租户角色树
type TenantRoleListInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
}

// TenantRoleListModel 目标租户角色树出参
type TenantRoleListModel struct {
	List []*TenantRoleTree `json:"list"`
}

// TenantRoleEditInp 目标租户内新增/更新角色
type TenantRoleEditInp struct {
	TenantId   int64   `json:"tenantId"   v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id         int64   `json:"id"         dc:"角色ID，0为新增"`
	Name       string  `json:"name"       dc:"角色名称"`
	Key        string  `json:"key"        dc:"角色编码"`
	DataScope  int     `json:"dataScope"  dc:"数据范围"`
	CustomDept []int64 `json:"customDept" dc:"自定义部门"`
	Pid        int64   `json:"pid"        dc:"上级角色ID"`
	Remark     string  `json:"remark"     dc:"备注"`
	Sort       int     `json:"sort"       dc:"排序"`
	Status     int     `json:"status"     dc:"状态"`
}

// TenantRoleDeleteInp 删除目标租户角色
type TenantRoleDeleteInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id       int64 `json:"id"       v:"required|min:1#角色ID不能为空|角色ID不正确"     dc:"角色ID"`
}

// TenantRolePermissionsInp 查询目标租户角色菜单权限
type TenantRolePermissionsInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	RoleId   int64 `json:"roleId"   v:"required|min:1#角色ID不能为空|角色ID不正确" dc:"角色ID"`
}

// TenantRolePermissionsModel 角色菜单权限出参
type TenantRolePermissionsModel struct {
	MenuIds []int64 `json:"menuIds" dc:"已授权菜单ID集合"`
}

// TenantRoleUpdatePermissionsInp 更新目标租户角色菜单权限
type TenantRoleUpdatePermissionsInp struct {
	TenantId int64   `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	RoleId   int64   `json:"roleId"   v:"required|min:1#角色ID不能为空|角色ID不正确" dc:"角色ID"`
	MenuIds  []int64 `json:"menuIds"  dc:"菜单ID集合"`
}

// TenantRoleDataScopeEditInp 更新目标租户角色数据权限
type TenantRoleDataScopeEditInp struct {
	TenantId   int64   `json:"tenantId"   v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id         int64   `json:"id"         v:"required|min:1#角色ID不能为空|角色ID不正确" dc:"角色ID"`
	DataScope  int     `json:"dataScope"  dc:"数据范围"`
	CustomDept []int64 `json:"customDept" dc:"自定义部门"`
}

// TenantDeptTree 目标租户部门树节点
type TenantDeptTree struct {
	entity.AdminDept
	Label    string            `json:"label"    dc:"部门名称"`
	Value    int64             `json:"value"    dc:"部门ID"`
	Children []*TenantDeptTree `json:"children" dc:"子部门"`
}

// TenantMemberListInp 查询目标租户成员列表
type TenantMemberListInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	form.PageReq
	Status   int    `json:"status"   dc:"状态筛选"`
	Keyword  string `json:"keyword"  dc:"关键词：用户名/姓名/手机号"`
	Username string `json:"username" dc:"用户名筛选"`
	RealName string `json:"realName" dc:"真实姓名筛选"`
	RoleId   int64  `json:"roleId"   dc:"角色筛选"`
	DeptId   int64  `json:"deptId"   dc:"部门筛选"`
}

// TenantMemberListModel 目标租户成员列表行（显式排除 passwordHash/salt 等敏感字段）
type TenantMemberListModel struct {
	Id              int64       `json:"id"              dc:"成员ID"`
	TenantId        int64       `json:"tenantId"        dc:"租户ID"`
	AccountId       int64       `json:"accountId"       dc:"全局账号ID"`
	DeptId          int64       `json:"deptId"          dc:"部门ID"`
	RoleId          int64       `json:"roleId"          dc:"角色ID"`
	Username        string      `json:"username"        dc:"用户名"`
	RealName        string      `json:"realName"        dc:"姓名"`
	Avatar          string      `json:"avatar"          dc:"头像"`
	Sex             int         `json:"sex"             dc:"性别"`
	Qq              string      `json:"qq"              dc:"QQ"`
	Email           string      `json:"email"           dc:"邮箱"`
	Mobile          string      `json:"mobile"          dc:"手机号"`
	Birthday        *gtime.Time `json:"birthday"        dc:"生日"`
	CityId          int64       `json:"cityId"          dc:"城市编码"`
	Address         string      `json:"address"         dc:"联系地址"`
	Remark          string      `json:"remark"          dc:"备注"`
	Status          int         `json:"status"          dc:"状态"`
	CreatedAt       *gtime.Time `json:"createdAt"       dc:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updatedAt"       dc:"修改时间"`
	DeptName        string      `json:"deptName"        dc:"所属部门"`
	RoleName        string      `json:"roleName"        dc:"所属角色"`
	PostIds         []int64     `json:"postIds"         dc:"岗位ID集合"`
	AccountUsername string      `json:"accountUsername" dc:"账号用户名"`
	AccountMobile   string      `json:"accountMobile"   dc:"账号手机号"`
	AccountRealName string      `json:"accountRealName" dc:"账号姓名"`
	AccountAvatar   string      `json:"accountAvatar"   dc:"账号头像"`
	AccountStatus   int         `json:"accountStatus"   dc:"账号状态"`
}

// TenantMemberOptionsInp 查询目标租户成员表单选项
type TenantMemberOptionsInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
}

// TenantMemberOptionsModel 目标租户成员表单选项
type TenantMemberOptionsModel struct {
	DeptTree []*TenantDeptTree   `json:"deptTree" dc:"部门树"`
	RoleTree []*TenantRoleTree   `json:"roleTree" dc:"角色树"`
	PostList []*entity.AdminPost `json:"postList" dc:"岗位列表"`
}

// TenantMemberEditInp 目标租户内新增/更新成员
type TenantMemberEditInp struct {
	TenantId int64       `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id       int64       `json:"id"       dc:"成员ID，0为新增"`
	RoleId   int64       `json:"roleId"   dc:"角色ID"`
	PostIds  []int64     `json:"postIds"  dc:"岗位ID集合"`
	DeptId   int64       `json:"deptId"   dc:"部门ID"`
	Username string      `json:"username" dc:"用户名"`
	Password string      `json:"password" dc:"密码（新增必填，更新留空不改）"`
	RealName string      `json:"realName" dc:"姓名"`
	Avatar   string      `json:"avatar"   dc:"头像（允许留空走前端确定性默认头像）"`
	Sex      int         `json:"sex"      dc:"性别"`
	Qq       string      `json:"qq"       dc:"QQ"`
	Email    string      `json:"email"    dc:"邮箱"`
	Mobile   string      `json:"mobile"   dc:"手机号"`
	Remark   string      `json:"remark"   dc:"备注"`
	Status   int         `json:"status"   dc:"状态"`
	Birthday *gtime.Time `json:"birthday" dc:"生日"`
	CityId   int64       `json:"cityId"   dc:"城市编码"`
	Address  string      `json:"address"  dc:"联系地址"`
}

// TenantMemberStatusInp 更新目标租户成员状态
type TenantMemberStatusInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id       int64 `json:"id"       v:"required|min:1#成员ID不能为空|成员ID不正确" dc:"成员ID"`
	Status   int   `json:"status"   dc:"状态"`
}

// TenantMemberResetPwdInp 重置目标租户成员密码
type TenantMemberResetPwdInp struct {
	TenantId int64  `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id       int64  `json:"id"       v:"required|min:1#成员ID不能为空|成员ID不正确" dc:"成员ID"`
	Password string `json:"password" dc:"新密码"`
}

// TenantMemberDeleteInp 删除目标租户成员（软删除成员关系）
type TenantMemberDeleteInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	Id       int64 `json:"id"       v:"required|min:1#成员ID不能为空|成员ID不正确" dc:"成员ID"`
}

// ==================== UPG-AUTH1：租户功能授权天花板（平台专属） ====================

// TenantAuthModuleGroup 可授权业务模块分组（非平台域插件模块）
type TenantAuthModuleGroup struct {
	Name       string  `json:"name"       dc:"模块编码"`
	Label      string  `json:"label"      dc:"模块名称"`
	Version    string  `json:"version"    dc:"模块版本"`
	Scope      string  `json:"scope"      dc:"归属域"`
	Brief      string  `json:"brief"      dc:"模块简介"`
	Enabled    bool    `json:"enabled"    dc:"运行期是否启用"`
	RootMenuId int64   `json:"rootMenuId" dc:"模块菜单根节点ID"`
	MenuIds    []int64 `json:"menuIds"    dc:"模块菜单ID集合"`
}

// TenantAuthModuleGroupsModel 租户功能授权模块分组出参
type TenantAuthModuleGroupsModel struct {
	List        []*TenantAuthModuleGroup `json:"list"        dc:"业务模块分组（按 Name 稳定排序）"`
	BaseMenuIds []int64                  `json:"baseMenuIds" dc:"基础系统能力菜单ID集合（不属于任何业务插件）"`
}

// TenantAuthGetInp 查询目标租户功能授权
type TenantAuthGetInp struct {
	TenantId int64 `json:"tenantId" v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
}

func (in *TenantAuthGetInp) Filter(ctx context.Context) (err error) {
	if in.TenantId <= 0 {
		return gerror.New("租户ID不能为空")
	}
	return
}

// TenantAuthGetModel 目标租户功能授权详情
type TenantAuthGetModel struct {
	MenuIds        []int64  `json:"menuIds"        dc:"已授权菜单ID集合"`
	MemberLimit    int      `json:"memberLimit"    dc:"成员数上限，0表示不限"`
	MemberCount    int      `json:"memberCount"    dc:"当前有效成员数"`
	EnabledModules []string `json:"enabledModules" dc:"已命中模块编码列表"`
}

// TenantAuthUpdateInp 保存目标租户功能授权（全量覆盖）
type TenantAuthUpdateInp struct {
	TenantId     int64   `json:"tenantId"     v:"required|min:1#租户ID不能为空|租户ID不正确" dc:"目标租户ID"`
	MenuIds      []int64 `json:"menuIds"      dc:"租户菜单天花板（空数组表示收回全部菜单）"`
	MemberLimit  *int    `json:"memberLimit"  dc:"成员数上限（nil 表示不修改，0 表示不限）"`
	SyncRootRole bool    `json:"syncRootRole" d:"true" dc:"是否将新增授权同步到租户管理员根角色，默认 true"`
}

func (in *TenantAuthUpdateInp) Filter(ctx context.Context) (err error) {
	if in.TenantId <= 0 {
		return gerror.New("租户ID不能为空")
	}
	if in.MemberLimit != nil && *in.MemberLimit < 0 {
		return gerror.New("成员数上限不能为负")
	}
	return
}

// TenantAuthUpdateModel 保存租户功能授权结果摘要
type TenantAuthUpdateModel struct {
	MenuCount        int `json:"menuCount"        dc:"保存后菜单总数"`
	PrunedRoleCount  int `json:"prunedRoleCount"  dc:"被裁剪授权的角色数"`
	PrunedMenuCount  int `json:"prunedMenuCount"  dc:"从角色回收的权限条数"`
	AddedToRootCount int `json:"addedToRootCount" dc:"同步追加到根角色的菜单条数"`
}
