package sys

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/cms/consts"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
	mainconsts "hotgo/internal/consts"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type sSysArticle struct{}

func NewSysArticle() *sSysArticle { return &sSysArticle{} }

func init() {
	service.RegisterSysArticle(NewSysArticle())
}

func articleToListItem(row *cmsArticleRow, menuName string) *sysin.ArticleListModel {
	if row == nil {
		return nil
	}
	return &sysin.ArticleListModel{
		Id:                 row.Id,
		MenuId:             row.MenuId,
		MenuName:           menuName,
		Title:              row.Title,
		Subtitle:           row.Subtitle,
		Summary:            row.Summary,
		CoverImage:         row.CoverImage,
		Author:             row.Author,
		Source:             row.Source,
		IsTop:              row.IsTop,
		IsRecommend:        row.IsRecommend,
		PublishStatus:      row.PublishStatus,
		ApprovalInstanceId: row.ApprovalInstanceId,
		ApprovalFlowKey:    row.ApprovalFlowKey,
		ApprovalComment:    row.ApprovalComment,
		PublishedAt:        row.PublishedAt,
		PublishedBy:        row.PublishedBy,
		ViewCount:          row.ViewCount,
		Sort:               row.Sort,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func loadMenuDirectory(ctx context.Context) (map[int64]*cmsMenuRow, error) {
	var rows []*cmsMenuRow
	if err := cmsMenuModel(ctx).OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取栏目目录失败")
	}
	out := make(map[int64]*cmsMenuRow, len(rows))
	for _, r := range rows {
		out[r.Id] = r
	}
	return out, nil
}

func descendantMenuIDs(directory map[int64]*cmsMenuRow, rootId int64) []int64 {
	children := map[int64][]int64{}
	for _, row := range directory {
		children[row.Pid] = append(children[row.Pid], row.Id)
	}
	out := make([]int64, 0)
	seen := map[int64]bool{}
	var walk func(id int64)
	walk = func(id int64) {
		if seen[id] {
			return
		}
		seen[id] = true
		out = append(out, id)
		for _, child := range children[id] {
			walk(child)
		}
	}
	walk(rootId)
	return out
}

func (s *sSysArticle) List(ctx context.Context, in *sysin.ArticleListInp) (list []*sysin.ArticleListModel, totalCount int, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil {
		in = &sysin.ArticleListInp{}
	}
	dir, err := loadMenuDirectory(ctx)
	if err != nil {
		return
	}
	mod := cmsArticleModel(ctx)
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		mod = mod.WhereLike("title", "%"+kw+"%")
	}
	if in.PublishStatus != "" {
		mod = mod.Where("publish_status", in.PublishStatus)
	}
	if in.IsTop != nil {
		mod = mod.Where("is_top", *in.IsTop)
	}
	if in.MenuId > 0 {
		ids := descendantMenuIDs(dir, in.MenuId)
		mod = mod.WhereIn("menu_id", ids)
	}
	page := in.Page
	if page <= 0 {
		page = mainconsts.DefaultPage
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = mainconsts.DefaultPageSize
	}
	var rows []*cmsArticleRow
	if err = mod.Page(page, perPage).OrderDesc("is_top").OrderAsc("sort").OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "查询文章列表失败")
		return
	}
	list = make([]*sysin.ArticleListModel, 0, len(rows))
	for _, row := range rows {
		menuName := ""
		if m := dir[row.MenuId]; m != nil {
			menuName = m.Name
		}
		list = append(list, articleToListItem(row, menuName))
	}
	return
}

func (s *sSysArticle) View(ctx context.Context, in *sysin.ArticleViewInp) (res *sysin.ArticleViewModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("文章ID不能为空")
	}
	row, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return
	}
	dir, _ := loadMenuDirectory(ctx)
	menuName := ""
	if m := dir[row.MenuId]; m != nil {
		menuName = m.Name
	}
	res = &sysin.ArticleViewModel{
		ArticleListModel: *articleToListItem(row, menuName),
		Content:          row.Content,
		Attachments:      row.Attachments,
		CreatedBy:        row.CreatedBy,
	}
	return
}

func (s *sSysArticle) Edit(ctx context.Context, in *sysin.ArticleEditInp) (res *sysin.ArticleEditModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return nil, err
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if in == nil {
		return nil, gerror.New("参数不能为空")
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return nil, gerror.New("文章标题不能为空")
	}
	if in.MenuId <= 0 {
		return nil, gerror.New("所属栏目不能为空")
	}
	if _, merr := loadMenuByID(ctx, in.MenuId); merr != nil {
		return nil, gerror.New("所属栏目不存在")
	}
	attachments := strings.TrimSpace(in.Attachments)
	if attachments == "" {
		attachments = "[]"
	}
	now := gtime.Now()
	data := g.Map{
		"menu_id":      in.MenuId,
		"title":        in.Title,
		"subtitle":     in.Subtitle,
		"summary":      in.Summary,
		"cover_image":  in.CoverImage,
		"author":       in.Author,
		"source":       in.Source,
		"content":      in.Content,
		"attachments":  attachments,
		"is_top":       in.IsTop,
		"is_recommend": in.IsRecommend,
		"sort":         in.Sort,
		"updated_by":   userId,
		"updated_at":   now,
	}
	if in.Id > 0 {
		existing, lerr := loadArticleByID(ctx, in.Id)
		if lerr != nil {
			return nil, lerr
		}
		if existing.PublishStatus == consts.ArticleStatusPending {
			return nil, gerror.New("文章正在审批中，请先撤回后再编辑")
		}
		if existing.PublishStatus == consts.ArticleStatusPublished {
			return nil, gerror.New("文章已发布，请先下线后再编辑")
		}
		if _, err = cmsArticleModel(ctx).Where("id", in.Id).Data(data).Update(); err != nil {
			return nil, gerror.Wrap(err, "更新文章失败")
		}
		return &sysin.ArticleEditModel{Id: in.Id}, nil
	}
	data["tenant_id"] = tenantId
	data["publish_status"] = consts.ArticleStatusDraft
	data["created_by"] = userId
	data["created_at"] = now
	newId, err := cmsArticleModel(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return nil, gerror.Wrap(err, "创建文章失败")
	}
	return &sysin.ArticleEditModel{Id: newId}, nil
}

func (s *sSysArticle) Delete(ctx context.Context, in *sysin.ArticleDeleteInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("文章ID不能为空")
	}
	existing, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return err
	}
	if existing.PublishStatus == consts.ArticleStatusPending {
		return gerror.New("文章正在审批中，请先撤回后再删除")
	}
	now := gtime.Now()
	if _, err = cmsArticleModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now,
		"deleted_by": userId,
		"updated_by": userId,
		"updated_at": now,
	}).Update(); err != nil {
		return gerror.Wrap(err, "删除文章失败")
	}
	return nil
}

func (s *sSysArticle) directPublish(ctx context.Context, article *cmsArticleRow, userId int64, message string) (*sysin.ArticlePublishModel, error) {
	now := gtime.Now()
	if _, err := cmsArticleModel(ctx).Where("id", article.Id).Data(g.Map{
		"publish_status":       consts.ArticleStatusPublished,
		"published_at":         now,
		"published_by":         userId,
		"approval_instance_id": "",
		"approval_flow_key":    "",
		"approval_comment":     "",
		"updated_by":           userId,
		"updated_at":           now,
	}).Update(); err != nil {
		return nil, gerror.Wrap(err, "发布文章失败")
	}
	return &sysin.ArticlePublishModel{
		Mode:          "direct",
		PublishStatus: consts.ArticleStatusPublished,
		Message:       message,
	}, nil
}

func (s *sSysArticle) Publish(ctx context.Context, in *sysin.ArticlePublishInp) (res *sysin.ArticlePublishModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("文章ID不能为空")
	}
	article, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if article.PublishStatus == consts.ArticleStatusPending {
		return nil, gerror.New("文章正在审批中，请勿重复提交")
	}
	if article.PublishStatus == consts.ArticleStatusPublished {
		return nil, gerror.New("文章已发布，请下线后再重新发布")
	}
	menu, err := loadMenuByID(ctx, article.MenuId)
	if err != nil {
		return nil, gerror.New("所属栏目不存在")
	}
	publishCfg, err := getConfigGroup(ctx, consts.ConfigGroupPublish)
	if err != nil {
		return nil, err
	}
	siteNeed, siteFlow, allowBypass := publishPolicyFromConfig(publishCfg)
	needApproval, flowKey := siteNeed, siteFlow
	switch menu.NeedApproval {
	case consts.NeedApprovalRequired:
		needApproval = true
		if strings.TrimSpace(menu.ApprovalFlowKey) != "" {
			flowKey = strings.TrimSpace(menu.ApprovalFlowKey)
		}
	case consts.NeedApprovalExempt:
		needApproval = false
	}

	if !needApproval {
		return s.directPublish(ctx, article, userId, "已直接发布")
	}
	approvalAvailable := isc.HasBizApproval() && isc.BizApproval().IsAvailable(ctx)
	if !approvalAvailable {
		if allowBypass {
			return s.directPublish(ctx, article, userId, "审批模块未启用，已按配置允许直接发布")
		}
		return nil, gerror.New("审批模块未启用，请先开启审批中心模块后再提交发布")
	}
	// 单一生产源智能兜底：当全站未指定默认流（或未在栏目覆盖且配置流不在有效列表），
	// 且审批中心恰好只绑定了 1 条 CMS 审批流时自动命中，避免管理员在两边重复配置。
	if strings.TrimSpace(flowKey) == "" {
		if allFlows, ferr := isc.BizApproval().ListEnabledFlows(ctx, ""); ferr == nil {
			if cmsFlows := filterCmsApprovalFlows(allFlows); len(cmsFlows) == 1 {
				flowKey = strings.TrimSpace(cmsFlows[0].FlowKey)
			}
		}
	}
	if strings.TrimSpace(flowKey) == "" {
		return nil, gerror.New("未配置默认审批流，请先在审批中心创建绑定「CMS 文章发布」的流程或在网站配置中指定默认流")
	}
	// CAS 抢占 pending 状态，防止并发双提交产生孤儿流程实例。
	prevStatus := article.PublishStatus
	now := gtime.Now()
	lockRes, err := cmsArticleModel(ctx).
		Where("id", article.Id).
		Where("publish_status", prevStatus).
		Data(g.Map{
			"publish_status":    consts.ArticleStatusPending,
			"approval_flow_key": flowKey,
			"approval_comment":  "",
			"updated_by":        userId,
			"updated_at":        now,
		}).Update()
	if err != nil {
		return nil, gerror.Wrap(err, "锁定文章审批状态失败")
	}
	if affected, _ := lockRes.RowsAffected(); affected == 0 {
		return nil, gerror.New("文章状态已变更或正在审批中，请勿重复提交")
	}
	jumpPath := menuRoutePath(ctx, "cms_article", "/cms/article") + "?articleId=" + strconv.FormatInt(article.Id, 10)
	summary := strings.TrimSpace(article.Summary)
	if summary == "" {
		summary = article.Title
	}
	submitted, err := isc.BizApproval().SubmitApproval(ctx, &mainsysin.BizApprovalSubmitInp{
		BizType:  consts.ApprovalBizTypeArticle,
		BizId:    article.Id,
		BizTitle: article.Title,
		FlowKey:  flowKey,
		Summary:  summary,
		JumpPath: jumpPath,
		Variables: map[string]interface{}{
			"articleId":   article.Id,
			"menuId":      article.MenuId,
			"title":       article.Title,
			"author":      article.Author,
			"source":      article.Source,
			"isTop":       article.IsTop == 1,
			"isRecommend": article.IsRecommend == 1,
		},
	})
	if err != nil {
		_, _ = cmsArticleModel(ctx).
			Where("id", article.Id).
			Where("publish_status", consts.ArticleStatusPending).
			Data(g.Map{
				"publish_status": prevStatus,
				"updated_by":     userId,
				"updated_at":     gtime.Now(),
			}).Update()
		return nil, gerror.Wrap(err, "提交发布审批失败")
	}
	if _, err = cmsArticleModel(ctx).Where("id", article.Id).Data(g.Map{
		"approval_instance_id": submitted.InstanceId,
		"updated_by":           userId,
		"updated_at":           gtime.Now(),
	}).Update(); err != nil {
		return nil, gerror.Wrap(err, "更新文章审批实例失败")
	}
	approvalPath := menuRoutePath(ctx, "approval_task", "/approval/task") + "?instanceId=" + url.QueryEscape(submitted.InstanceId)
	return &sysin.ArticlePublishModel{
		Mode:            "approval",
		PublishStatus:   consts.ArticleStatusPending,
		InstanceId:      submitted.InstanceId,
		ApprovalFlowKey: flowKey,
		ApprovalPath:    approvalPath,
		Message:         "已提交发布审批",
	}, nil
}

func (s *sSysArticle) Offline(ctx context.Context, in *sysin.ArticleOfflineInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("文章ID不能为空")
	}
	article, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return err
	}
	if article.PublishStatus != consts.ArticleStatusPublished {
		return gerror.New("仅已发布文章可下线")
	}
	if _, err = cmsArticleModel(ctx).Where("id", in.Id).Data(g.Map{
		"publish_status": consts.ArticleStatusOffline,
		"updated_by":     userId,
		"updated_at":     gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "下线文章失败")
	}
	return nil
}

func (s *sSysArticle) CancelApproval(ctx context.Context, in *sysin.ArticleCancelApprovalInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("文章ID不能为空")
	}
	article, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return err
	}
	if article.PublishStatus != consts.ArticleStatusPending || article.ApprovalInstanceId == "" {
		return gerror.New("文章当前不在审批中")
	}
	if !isc.HasBizApproval() || !isc.BizApproval().IsAvailable(ctx) {
		return gerror.New("审批模块未启用，无法撤回审批")
	}
	if err = isc.BizApproval().CancelApproval(ctx, &mainsysin.BizApprovalCancelInp{
		BizType:    consts.ApprovalBizTypeArticle,
		BizId:      article.Id,
		InstanceId: article.ApprovalInstanceId,
		Reason:     "文章作者撤回",
	}); err != nil {
		return gerror.Wrap(err, "撤回发布审批失败")
	}
	if _, err = cmsArticleModel(ctx).Where("id", article.Id).Data(g.Map{
		"publish_status":   consts.ArticleStatusDraft,
		"approval_comment": "已撤回",
		"updated_by":       userId,
		"updated_at":       gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新文章撤回状态失败")
	}
	return nil
}

func (s *sSysArticle) ApprovalDetail(ctx context.Context, in *sysin.ArticleApprovalDetailInp) (res *mainsysin.BizApprovalStatusModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("文章ID不能为空")
	}
	article, err := loadArticleByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	if article.ApprovalInstanceId == "" {
		return nil, gerror.New("文章尚未提交审批")
	}
	if !isc.HasBizApproval() || !isc.BizApproval().IsAvailable(ctx) {
		return nil, gerror.New("审批模块未启用，无法查看审批进度")
	}
	res, err = isc.BizApproval().GetBizApprovalStatus(ctx, &mainsysin.BizApprovalStatusInp{
		BizType:    consts.ApprovalBizTypeArticle,
		BizId:      article.Id,
		InstanceId: article.ApprovalInstanceId,
	})
	if err != nil {
		return nil, gerror.Wrap(err, "查询审批进度失败")
	}
	return res, nil
}
