// Package consts 政务 CMS 插件常量与字典枚举。
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("cmsMenuType", "CMS栏目类型选项", CmsMenuTypeOptions)
	dict.RegisterEnums("cmsNeedApproval", "CMS栏目审批策略选项", CmsNeedApprovalOptions)
	dict.RegisterEnums("cmsArticleStatus", "CMS文章发布状态选项", CmsArticleStatusOptions)
}

// 栏目类型
const (
	MenuTypeContent = 1 // 内容栏目
	MenuTypeLink    = 2 // 外链栏目
)

var CmsMenuTypeOptions = []*model.Option{
	dict.GenPrimaryOption(MenuTypeContent, "内容栏目"),
	dict.GenInfoOption(MenuTypeLink, "外链栏目"),
}

// 栏目级审批策略
const (
	NeedApprovalFollow   = 0 // 跟随站点配置
	NeedApprovalRequired = 1 // 强制审批
	NeedApprovalExempt   = 2 // 免审批
)

var CmsNeedApprovalOptions = []*model.Option{
	dict.GenInfoOption(NeedApprovalFollow, "跟随站点配置"),
	dict.GenWarningOption(NeedApprovalRequired, "强制审批"),
	dict.GenSuccessOption(NeedApprovalExempt, "免审批"),
}

// 文章发布状态
const (
	ArticleStatusDraft     = "draft"
	ArticleStatusPending   = "pending"
	ArticleStatusPublished = "published"
	ArticleStatusRejected  = "rejected"
	ArticleStatusOffline   = "offline"
)

var CmsArticleStatusOptions = []*model.Option{
	dict.GenDefaultOption(ArticleStatusDraft, "草稿"),
	dict.GenWarningOption(ArticleStatusPending, "审批中"),
	dict.GenSuccessOption(ArticleStatusPublished, "已发布"),
	dict.GenErrorOption(ArticleStatusRejected, "已驳回"),
	dict.GenInfoOption(ArticleStatusOffline, "已下线"),
}

// 表名
const (
	TableMenu    = "hg_cms_menu"
	TableArticle = "hg_cms_article"
)

// 模块配置分组与键
const (
	ConfigGroupSite    = "site"
	ConfigGroupPublish = "publish"

	ConfigKeySiteName     = "cmsSiteName"
	ConfigKeySiteLogo     = "cmsSiteLogo"
	ConfigKeyGovUnit      = "cmsGovUnit"
	ConfigKeyGovCode      = "cmsGovCode"
	ConfigKeyIcpNo        = "cmsIcpNo"
	ConfigKeyContactPhone = "cmsContactPhone"
	ConfigKeyFooterText   = "cmsFooterText"
	ConfigKeySiteStatus   = "cmsSiteStatus"
	ConfigKeyPublishNeed  = "cmsPublishNeedApproval"
	ConfigKeyPublishFlow  = "cmsPublishFlowKey"
	ConfigKeyAllowBypass  = "cmsAllowDirectPublishOnNoApproval"

	ApprovalBizTypeArticle = "cms_article"
)
