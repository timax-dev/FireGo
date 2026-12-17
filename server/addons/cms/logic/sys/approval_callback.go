package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/cms/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type cmsApprovalCallback struct{}

func init() {
	isc.RegisterBizApprovalModule(&sysin.BizApprovalModuleMeta{
		BizType:     consts.ApprovalBizTypeArticle,
		AddonName:   "cms",
		ModuleLabel: "政务CMS · 文章发布",
		Description: "文章提交发布审批时自动透传文章栏目、标题、作者与置顶/推荐标记，审批通过后自动发布，驳回/撤回自动回退状态。",
		JumpPath:    "/cms/article",
		Fields: []*sysin.BizApprovalField{
			{Name: "menuId", Label: "所属栏目ID", Type: "number", Description: "文章所属 CMS 栏目主键"},
			{Name: "title", Label: "文章标题", Type: "input", Description: "待发布文章标题"},
			{Name: "author", Label: "作者", Type: "input", Description: "文章作者姓名"},
			{Name: "source", Label: "文章来源", Type: "input", Description: "文章来源单位或渠道"},
			{Name: "isTop", Label: "是否置顶", Type: "switch", Description: "置顶文章可路由更高层级复审"},
			{Name: "isRecommend", Label: "是否推荐", Type: "switch", Description: "首页推荐标记"},
			{Name: "articleId", Label: "文章ID", Type: "number", Description: "文章主键ID"},
		},
		Events: []string{
			sysin.BizApprovalEventApproved,
			sysin.BizApprovalEventRejected,
			sysin.BizApprovalEventCanceled,
			sysin.BizApprovalEventNodePassed,
		},
	}, &cmsApprovalCallback{})
}

var _ isc.IBizApprovalCallback = (*cmsApprovalCallback)(nil)

// OnApprovalEvent 审批事件回调：驱动文章状态流转（发布/驳回/撤回）。
func (c *cmsApprovalCallback) OnApprovalEvent(ctx context.Context, evt *sysin.BizApprovalEvent) error {
	if evt == nil || evt.TenantId <= 0 || evt.BizId <= 0 {
		return nil
	}
	if !addons.IsModuleEnabled(ctx, "cms") {
		g.Log().Warningf(ctx, "政务CMS 模块已停用，跳过审批回调 bizId=%d instanceId=%s", evt.BizId, evt.InstanceId)
		return nil
	}
	if evt.BizType != "" && evt.BizType != consts.ApprovalBizTypeArticle {
		return nil
	}
	tctx := ctx
	if tctx == nil {
		tctx = systemTenantCtx(evt.TenantId, "cms-approval-callback")
	}
	now := gtime.Now()
	data := g.Map{"updated_at": now}
	comment := strings.TrimSpace(evt.Comment)
	switch evt.EventType {
	case sysin.BizApprovalEventApproved:
		data["publish_status"] = consts.ArticleStatusPublished
		data["published_at"] = now
		data["approval_comment"] = comment
	case sysin.BizApprovalEventRejected:
		data["publish_status"] = consts.ArticleStatusRejected
		data["approval_comment"] = comment
	case sysin.BizApprovalEventCanceled:
		data["publish_status"] = consts.ArticleStatusDraft
		if comment == "" {
			comment = "已撤回"
		}
		data["approval_comment"] = comment
	case sysin.BizApprovalEventNodePassed:
		if comment == "" {
			return nil
		}
		data["approval_comment"] = comment
	default:
		return nil
	}
	mod := cmsArticleModel(tctx).
		Where("tenant_id", evt.TenantId).
		Where("id", evt.BizId).
		Where("publish_status", consts.ArticleStatusPending)
	if strings.TrimSpace(evt.InstanceId) != "" {
		mod = mod.Where("approval_instance_id", strings.TrimSpace(evt.InstanceId))
	}
	if _, err := mod.Data(data).Update(); err != nil {
		return err
	}
	return nil
}
