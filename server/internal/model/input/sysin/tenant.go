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
	Name      string      `json:"name"      dc:"租户名称"`
	Code      string      `json:"code"      dc:"租户编码"`
	Status    int         `json:"status"    dc:"状态"`
	ExpireAt  *gtime.Time `json:"expireAt"  dc:"到期时间"`
	PackageId int64       `json:"packageId" dc:"套餐ID"`
	Domain    string      `json:"domain"    dc:"独立域名"`
	Config    *gjson.Json `json:"config"    dc:"租户扩展配置"`
	Remark    string      `json:"remark"    dc:"备注"`
}

// TenantUpdateFields 修改租户字段过滤
type TenantUpdateFields struct {
	Name      string      `json:"name"      dc:"租户名称"`
	Code      string      `json:"code"      dc:"租户编码"`
	Status    int         `json:"status"    dc:"状态"`
	ExpireAt  *gtime.Time `json:"expireAt"  dc:"到期时间"`
	PackageId int64       `json:"packageId" dc:"套餐ID"`
	Domain    string      `json:"domain"    dc:"独立域名"`
	Config    *gjson.Json `json:"config"    dc:"租户扩展配置"`
	Remark    string      `json:"remark"    dc:"备注"`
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
	PackageName string `json:"packageName" dc:"套餐名称（冗余展示）"`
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
	PackageName string `json:"packageName" dc:"套餐名称（冗余展示）"`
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
	Name      string      `json:"name"      v:"required#租户名称不能为空" dc:"租户名称"`
	Code      string      `json:"code"      v:"required#租户编码不能为空" dc:"租户编码"`
	ExpireAt  *gtime.Time `json:"expireAt"  dc:"到期时间，留空表示不限"`
	PackageId int64       `json:"packageId" dc:"套餐ID"`
	Domain    string      `json:"domain"    dc:"独立域名"`
	Remark    string      `json:"remark"    dc:"备注"`

	// 根部门（type=tenant）
	DeptName string `json:"deptName" dc:"根部门名称，留空取租户名称"`
	DeptPid  int64  `json:"deptPid"  dc:"上级部门ID，留空取平台根公司部门"`

	// 租户管理员角色
	RoleName       string  `json:"roleName"       dc:"角色名称，留空为租户管理员"`
	RoleKey        string  `json:"roleKey"        dc:"角色编码，留空为 tenant；super 为平台保留"`
	MenuIds        []int64 `json:"menuIds"        dc:"授予该角色的菜单ID；留空且未指定模板角色则不授权任何菜单"`
	TemplateRoleId int64   `json:"templateRoleId" dc:"模板角色ID，从中复制菜单授权；与 menuIds 二选一，menuIds 优先"`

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
