// Package sysin 政务 CMS 插件入参出参模型。
package sysin

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
)

// ==================== 栏目 ====================

type MenuTreeInp struct {
	Keyword string `json:"keyword" dc:"栏目名称/编码关键字"`
	Status  int    `json:"status"  dc:"状态筛选"`
}

func (in *MenuTreeInp) Filter(ctx context.Context) error { return nil }

type MenuItemModel struct {
	Id              int64            `json:"id"              dc:"ID"`
	Pid             int64            `json:"pid"             dc:"上级ID"`
	Level           int              `json:"level"           dc:"层级"`
	Tree            string           `json:"tree"            dc:"关系树"`
	Name            string           `json:"name"            dc:"栏目名称"`
	Code            string           `json:"code"            dc:"栏目编码"`
	MenuType        int              `json:"menuType"        dc:"栏目类型"`
	LinkUrl         string           `json:"linkUrl"         dc:"链接地址"`
	Icon            string           `json:"icon"            dc:"图标"`
	NeedApproval    int              `json:"needApproval"    dc:"审批策略"`
	ApprovalFlowKey string           `json:"approvalFlowKey" dc:"指定审批流"`
	ShowInNav       int              `json:"showInNav"       dc:"导航显示"`
	Sort            int              `json:"sort"            dc:"排序"`
	Status          int              `json:"status"          dc:"状态"`
	Remark          string           `json:"remark"          dc:"备注"`
	CreatedAt       *gtime.Time      `json:"createdAt"       dc:"创建时间"`
	UpdatedAt       *gtime.Time      `json:"updatedAt"       dc:"更新时间"`
	Children        []*MenuItemModel `json:"children"        dc:"子栏目"`
}

type MenuViewInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *MenuViewInp) Filter(ctx context.Context) error { return nil }

type MenuViewModel = MenuItemModel

type MenuEditInp struct {
	Id              int64  `json:"id"              dc:"ID（大于0为编辑）"`
	Pid             int64  `json:"pid"             dc:"上级栏目ID"`
	Name            string `json:"name"            v:"required#栏目名称不能为空" dc:"栏目名称"`
	Code            string `json:"code"            v:"required#栏目编码不能为空" dc:"栏目编码"`
	MenuType        int    `json:"menuType"        dc:"栏目类型"`
	LinkUrl         string `json:"linkUrl"         dc:"链接地址"`
	Icon            string `json:"icon"            dc:"图标"`
	NeedApproval    int    `json:"needApproval"    dc:"审批策略"`
	ApprovalFlowKey string `json:"approvalFlowKey" dc:"指定审批流"`
	ShowInNav       int    `json:"showInNav"       dc:"导航显示"`
	Sort            int    `json:"sort"            dc:"排序"`
	Status          int    `json:"status"          dc:"状态"`
	Remark          string `json:"remark"          dc:"备注"`
}

func (in *MenuEditInp) Filter(ctx context.Context) error { return nil }

type MenuDeleteInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *MenuDeleteInp) Filter(ctx context.Context) error { return nil }

type MenuStatusInp struct {
	Id     int64 `json:"id"     v:"required#ID不能为空" dc:"ID"`
	Status int   `json:"status" v:"required#状态不能为空" dc:"状态"`
}

func (in *MenuStatusInp) Filter(ctx context.Context) error { return nil }

type MenuOptionsInp struct{}

func (in *MenuOptionsInp) Filter(ctx context.Context) error { return nil }

// ==================== 文章 ====================

type ArticleListInp struct {
	form.PageReq
	Keyword       string `json:"keyword"       dc:"标题关键字"`
	MenuId        int64  `json:"menuId"        dc:"所属栏目"`
	PublishStatus string `json:"publishStatus" dc:"发布状态"`
	IsTop         *int   `json:"isTop"         dc:"是否置顶"`
}

func (in *ArticleListInp) Filter(ctx context.Context) error { return nil }

type ArticleListModel struct {
	Id                 int64       `json:"id"                 dc:"ID"`
	MenuId             int64       `json:"menuId"             dc:"栏目ID"`
	MenuName           string      `json:"menuName"           dc:"栏目名称"`
	Title              string      `json:"title"              dc:"标题"`
	Subtitle           string      `json:"subtitle"           dc:"副标题"`
	Summary            string      `json:"summary"            dc:"摘要"`
	CoverImage         string      `json:"coverImage"         dc:"封面图"`
	Author             string      `json:"author"             dc:"作者"`
	Source             string      `json:"source"             dc:"来源"`
	IsTop              int         `json:"isTop"              dc:"是否置顶"`
	IsRecommend        int         `json:"isRecommend"        dc:"是否推荐"`
	PublishStatus      string      `json:"publishStatus"      dc:"发布状态"`
	ApprovalInstanceId string      `json:"approvalInstanceId" dc:"审批实例ID"`
	ApprovalFlowKey    string      `json:"approvalFlowKey"    dc:"审批流标识"`
	ApprovalComment    string      `json:"approvalComment"    dc:"审批意见"`
	PublishedAt        *gtime.Time `json:"publishedAt"        dc:"发布时间"`
	PublishedBy        int64       `json:"publishedBy"        dc:"发布人ID"`
	ViewCount          int64       `json:"viewCount"          dc:"浏览量"`
	Sort               int         `json:"sort"               dc:"排序"`
	CreatedAt          *gtime.Time `json:"createdAt"          dc:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updatedAt"          dc:"更新时间"`
}

type ArticleViewInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticleViewInp) Filter(ctx context.Context) error { return nil }

type ArticleViewModel struct {
	ArticleListModel
	Content     string `json:"content"     dc:"正文"`
	Attachments string `json:"attachments" dc:"附件JSON"`
	CreatedBy   int64  `json:"createdBy"   dc:"创建人ID"`
}

type ArticleEditInp struct {
	Id          int64  `json:"id"          dc:"ID（大于0为编辑）"`
	MenuId      int64  `json:"menuId"      v:"required#所属栏目不能为空" dc:"所属栏目"`
	Title       string `json:"title"       v:"required#文章标题不能为空" dc:"标题"`
	Subtitle    string `json:"subtitle"    dc:"副标题"`
	Summary     string `json:"summary"     dc:"摘要"`
	CoverImage  string `json:"coverImage"  dc:"封面图"`
	Author      string `json:"author"      dc:"作者"`
	Source      string `json:"source"      dc:"来源"`
	Content     string `json:"content"     dc:"正文"`
	Attachments string `json:"attachments" dc:"附件JSON"`
	IsTop       int    `json:"isTop"       dc:"是否置顶"`
	IsRecommend int    `json:"isRecommend" dc:"是否推荐"`
	Sort        int    `json:"sort"        dc:"排序"`
}

func (in *ArticleEditInp) Filter(ctx context.Context) error { return nil }

type ArticleEditModel struct {
	Id int64 `json:"id" dc:"文章ID"`
}

type ArticleDeleteInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticleDeleteInp) Filter(ctx context.Context) error { return nil }

type ArticlePublishInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticlePublishInp) Filter(ctx context.Context) error { return nil }

type ArticlePublishModel struct {
	Mode            string `json:"mode"           dc:"发布模式：direct/approval"`
	PublishStatus   string `json:"publishStatus"  dc:"发布状态"`
	InstanceId      string `json:"instanceId"     dc:"审批实例ID"`
	ApprovalFlowKey string `json:"approvalFlowKey" dc:"审批流标识"`
	ApprovalPath    string `json:"approvalPath"   dc:"审批中心跳转路径"`
	Message         string `json:"message"        dc:"提示信息"`
}

type ArticleOfflineInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticleOfflineInp) Filter(ctx context.Context) error { return nil }

type ArticleCancelApprovalInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticleCancelApprovalInp) Filter(ctx context.Context) error { return nil }

type ArticleApprovalDetailInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *ArticleApprovalDetailInp) Filter(ctx context.Context) error { return nil }

// ==================== 配置 ====================

type ConfigGetInp struct {
	mainsysin.GetAddonsConfigInp
}

type ConfigGetModel struct {
	Group string `json:"group" dc:"配置分组"`
	List  g.Map  `json:"list"  dc:"配置项"`
}

type ConfigUpdateInp struct {
	mainsysin.UpdateAddonsConfigInp
}

type ConfigMetaModel struct {
	ApprovalEnabled  bool                               `json:"approvalEnabled"  dc:"审批模块是否启用"`
	ApprovalFlowPath string                             `json:"approvalFlowPath" dc:"审批中心流程设计页动态路由路径"`
	Flows            []*mainsysin.BizApprovalFlowOption `json:"flows"            dc:"适用于CMS的启用审批流选项"`
	Message          string                             `json:"message"          dc:"提示信息"`
}

// ==================== 门户只读 ====================

type PortalListInp struct {
	form.PageReq
	TenantId int64  `json:"tenantId" v:"required#租户ID不能为空" dc:"租户ID"`
	MenuId   int64  `json:"menuId"   dc:"栏目ID"`
	Keyword  string `json:"keyword"  dc:"关键字"`
}

func (in *PortalListInp) Filter(ctx context.Context) error { return nil }

type PortalArticleModel struct {
	Id          int64       `json:"id"          dc:"ID"`
	MenuId      int64       `json:"menuId"      dc:"栏目ID"`
	MenuName    string      `json:"menuName"    dc:"栏目名称"`
	Title       string      `json:"title"       dc:"标题"`
	Subtitle    string      `json:"subtitle"    dc:"副标题"`
	Summary     string      `json:"summary"     dc:"摘要"`
	CoverImage  string      `json:"coverImage"  dc:"封面图"`
	Author      string      `json:"author"      dc:"作者"`
	Source      string      `json:"source"      dc:"来源"`
	IsTop       int         `json:"isTop"       dc:"是否置顶"`
	IsRecommend int         `json:"isRecommend" dc:"是否推荐"`
	PublishedAt *gtime.Time `json:"publishedAt" dc:"发布时间"`
	ViewCount   int64       `json:"viewCount"   dc:"浏览量"`
}

type PortalArticleViewInp struct {
	TenantId int64 `json:"tenantId" v:"required#租户ID不能为空" dc:"租户ID"`
	Id       int64 `json:"id"       v:"required#文章ID不能为空"   dc:"文章ID"`
}

func (in *PortalArticleViewInp) Filter(ctx context.Context) error { return nil }

type PortalArticleViewModel struct {
	PortalArticleModel
	Content     string `json:"content"     dc:"正文"`
	Attachments string `json:"attachments" dc:"附件JSON"`
}

type PortalMenuInp struct {
	TenantId int64 `json:"tenantId" v:"required#租户ID不能为空" dc:"租户ID"`
}

func (in *PortalMenuInp) Filter(ctx context.Context) error { return nil }

type PortalMenuModel struct {
	Id       int64              `json:"id"       dc:"栏目ID"`
	Pid      int64              `json:"pid"      dc:"上级ID"`
	Name     string             `json:"name"     dc:"栏目名称"`
	Code     string             `json:"code"     dc:"栏目编码"`
	MenuType int                `json:"menuType" dc:"栏目类型"`
	LinkUrl  string             `json:"linkUrl"  dc:"链接地址"`
	Icon     string             `json:"icon"     dc:"图标"`
	Sort     int                `json:"sort"     dc:"排序"`
	Children []*PortalMenuModel `json:"children" dc:"子栏目"`
}

type PortalSiteInp struct {
	TenantId int64 `json:"tenantId" v:"required#租户ID不能为空" dc:"租户ID"`
}

func (in *PortalSiteInp) Filter(ctx context.Context) error { return nil }

type PortalSiteModel struct {
	SiteName     string `json:"siteName"     dc:"网站名称"`
	SiteLogo     string `json:"siteLogo"     dc:"网站Logo"`
	GovUnit      string `json:"govUnit"      dc:"主办单位"`
	GovCode      string `json:"govCode"      dc:"政务编码"`
	IcpNo        string `json:"icpNo"        dc:"ICP备案号"`
	ContactPhone string `json:"contactPhone" dc:"联系电话"`
	FooterText   string `json:"footerText"   dc:"页脚文字"`
	SiteStatus   bool   `json:"siteStatus"   dc:"网站状态"`
}
