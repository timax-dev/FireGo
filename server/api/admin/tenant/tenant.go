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
