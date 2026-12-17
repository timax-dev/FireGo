// Package tenant
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package tenant

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
)

// ListReq 获取租户列表
type ListReq struct {
	g.Meta `path:"/tenant/list" method:"get" tags:"租户" summary:"获取租户列表"`
	sysin.TenantListInp
}

type ListRes struct {
	List []*sysin.TenantListModel `json:"list"   description:"数据列表"`
	form.PageRes
}

// ViewReq 获取指定租户信息
type ViewReq struct {
	g.Meta `path:"/tenant/view" method:"get" tags:"租户" summary:"获取指定租户信息"`
	sysin.TenantViewInp
}

type ViewRes struct {
	*sysin.TenantViewModel
}

// InfoReq 获取本租户信息（租户端只读，租户ID 由登录上下文解析，不接受客户端传入）
type InfoReq struct {
	g.Meta `path:"/tenant/info" method:"get" tags:"租户" summary:"获取本租户信息（只读）"`
}

type InfoRes struct {
	*sysin.TenantInfoModel
}

// HandoffReq 签发给平台超管的一次性租户跳转票据。
type HandoffReq struct {
	g.Meta `path:"/tenant/handoff" method:"post" tags:"租户" summary:"进入租户（新窗口）"`
	sysin.TenantHandoffInp
}

type HandoffRes struct {
	*sysin.TenantHandoffModel
}

// EditReq 修改/新增租户
type EditReq struct {
	g.Meta `path:"/tenant/edit" method:"post" tags:"租户" summary:"修改/新增租户"`
	sysin.TenantEditInp
}

type EditRes struct{}

// DeleteReq 删除租户
type DeleteReq struct {
	g.Meta `path:"/tenant/delete" method:"post" tags:"租户" summary:"删除租户"`
	sysin.TenantDeleteInp
}

type DeleteRes struct{}

// StatusReq 更新租户状态
type StatusReq struct {
	g.Meta `path:"/tenant/status" method:"post" tags:"租户" summary:"更新租户状态"`
	sysin.TenantStatusInp
}

type StatusRes struct{}

// ExportReq 导出租户
type ExportReq struct {
	g.Meta `path:"/tenant/export" method:"get" tags:"租户" summary:"导出租户"`
	sysin.TenantListInp
}

type ExportRes struct{}

// OpenReq 开通租户（编排租户/根部门/管理员角色/菜单授权/负责人账号）
type OpenReq struct {
	g.Meta `path:"/tenant/open" method:"post" tags:"租户" summary:"开通租户"`
	sysin.TenantOpenInp
}

type OpenRes struct {
	*sysin.TenantOpenModel
}

// RenewReq 租户续期
type RenewReq struct {
	g.Meta `path:"/tenant/renew" method:"post" tags:"租户" summary:"租户续期"`
	sysin.TenantRenewInp
}

type RenewRes struct {
	*sysin.TenantRenewModel
}

// StatsReq 租户维度统计（平台端，G-09）
type StatsReq struct {
	g.Meta `path:"/tenant/stats" method:"get" tags:"租户" summary:"租户维度统计"`
	sysin.TenantStatsInp
}

type StatsRes struct {
	List    []*sysin.TenantStatsModel `json:"list"    description:"分租户统计行（含平台自身行）"`
	Summary *sysin.TenantStatsSummary `json:"summary" description:"租户维度汇总（不含平台行）"`
}

// ==================== UPG-UX1：平台运营租户用户/角色运维（仅 /platform 控制面） ====================

// TenantRoleListReq 获取目标租户角色树
type TenantRoleListReq struct {
	g.Meta `path:"/tenant/role/list" method:"get" tags:"租户运维" summary:"获取目标租户角色树"`
	sysin.TenantRoleListInp
}

type TenantRoleListRes struct {
	*sysin.TenantRoleListModel
}

// TenantRoleEditReq 目标租户内新增/更新角色
type TenantRoleEditReq struct {
	g.Meta `path:"/tenant/role/edit" method:"post" tags:"租户运维" summary:"目标租户内新增/更新角色"`
	sysin.TenantRoleEditInp
}

type TenantRoleEditRes struct{}

// TenantRoleDeleteReq 删除目标租户角色
type TenantRoleDeleteReq struct {
	g.Meta `path:"/tenant/role/delete" method:"post" tags:"租户运维" summary:"删除目标租户角色"`
	sysin.TenantRoleDeleteInp
}

type TenantRoleDeleteRes struct{}

// TenantRolePermissionsReq 获取目标租户角色菜单权限
type TenantRolePermissionsReq struct {
	g.Meta `path:"/tenant/role/permissions" method:"get" tags:"租户运维" summary:"获取目标租户角色菜单权限"`
	sysin.TenantRolePermissionsInp
}

type TenantRolePermissionsRes struct {
	*sysin.TenantRolePermissionsModel
}

// TenantRoleUpdatePermissionsReq 更新目标租户角色菜单权限
type TenantRoleUpdatePermissionsReq struct {
	g.Meta `path:"/tenant/role/updatePermissions" method:"post" tags:"租户运维" summary:"更新目标租户角色菜单权限"`
	sysin.TenantRoleUpdatePermissionsInp
}

type TenantRoleUpdatePermissionsRes struct{}

// TenantRoleDataScopeEditReq 更新目标租户角色数据权限
type TenantRoleDataScopeEditReq struct {
	g.Meta `path:"/tenant/role/dataScopeEdit" method:"post" tags:"租户运维" summary:"更新目标租户角色数据权限"`
	sysin.TenantRoleDataScopeEditInp
}

type TenantRoleDataScopeEditRes struct{}

// TenantMemberListReq 查询目标租户成员列表
type TenantMemberListReq struct {
	g.Meta `path:"/tenant/member/list" method:"get" tags:"租户运维" summary:"查询目标租户成员列表"`
	sysin.TenantMemberListInp
}

type TenantMemberListRes struct {
	List []*sysin.TenantMemberListModel `json:"list" description:"数据列表"`
	form.PageRes
}

// TenantMemberOptionsReq 获取目标租户成员表单选项
type TenantMemberOptionsReq struct {
	g.Meta `path:"/tenant/member/options" method:"get" tags:"租户运维" summary:"获取目标租户成员表单选项"`
	sysin.TenantMemberOptionsInp
}

type TenantMemberOptionsRes struct {
	*sysin.TenantMemberOptionsModel
}

// TenantMemberEditReq 目标租户内新增/更新成员
type TenantMemberEditReq struct {
	g.Meta `path:"/tenant/member/edit" method:"post" tags:"租户运维" summary:"目标租户内新增/更新成员"`
	sysin.TenantMemberEditInp
}

type TenantMemberEditRes struct{}

// TenantMemberStatusReq 更新目标租户成员状态
type TenantMemberStatusReq struct {
	g.Meta `path:"/tenant/member/status" method:"post" tags:"租户运维" summary:"更新目标租户成员状态"`
	sysin.TenantMemberStatusInp
}

type TenantMemberStatusRes struct{}

// TenantMemberResetPwdReq 重置目标租户成员密码
type TenantMemberResetPwdReq struct {
	g.Meta `path:"/tenant/member/resetPwd" method:"post" tags:"租户运维" summary:"重置目标租户成员密码"`
	sysin.TenantMemberResetPwdInp
}

type TenantMemberResetPwdRes struct{}

// TenantMemberDeleteReq 删除目标租户成员
type TenantMemberDeleteReq struct {
	g.Meta `path:"/tenant/member/delete" method:"post" tags:"租户运维" summary:"删除目标租户成员"`
	sysin.TenantMemberDeleteInp
}

type TenantMemberDeleteRes struct{}

// ==================== UPG-AUTH1：租户功能授权（平台专属，仅 /platform 控制面） ====================

// TenantAuthModuleGroupsReq 获取租户可授权业务模块分组
type TenantAuthModuleGroupsReq struct {
	g.Meta `path:"/tenant/auth/moduleGroups" method:"get" tags:"租户功能授权" summary:"获取租户可授权模块分组"`
}

type TenantAuthModuleGroupsRes struct {
	*sysin.TenantAuthModuleGroupsModel
}

// TenantAuthGetReq 获取目标租户功能授权
type TenantAuthGetReq struct {
	g.Meta `path:"/tenant/auth/get" method:"get" tags:"租户功能授权" summary:"获取目标租户功能授权"`
	sysin.TenantAuthGetInp
}

type TenantAuthGetRes struct {
	*sysin.TenantAuthGetModel
}

// TenantAuthUpdateReq 保存目标租户功能授权
type TenantAuthUpdateReq struct {
	g.Meta `path:"/tenant/auth/update" method:"post" tags:"租户功能授权" summary:"保存目标租户功能授权"`
	sysin.TenantAuthUpdateInp
}

type TenantAuthUpdateRes struct {
	*sysin.TenantAuthUpdateModel
}
