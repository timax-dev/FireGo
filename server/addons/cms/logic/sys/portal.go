package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/addons/cms/consts"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
)

const maxPortalPerPage = 100

type sSysPortal struct{}

func NewSysPortal() *sSysPortal { return &sSysPortal{} }

func init() {
	service.RegisterSysPortal(NewSysPortal())
}

func isPortalSiteEnabled(tenantId int64) bool {
	cfg, err := getConfigGroup(portalTenantCtx(tenantId), consts.ConfigGroupSite)
	if err != nil {
		return true
	}
	if v, ok := cfg[consts.ConfigKeySiteStatus]; ok && v != nil {
		return gconv.Bool(v)
	}
	return true
}

func loadEnabledMenuDirectory(ctx context.Context, tenantId int64) (map[int64]*cmsMenuRow, []int64, error) {
	var rows []*cmsMenuRow
	if err := cmsMenuModel(ctx).
		Where("tenant_id", tenantId).
		Where("status", 1).
		OrderAsc("sort").OrderAsc("id").
		Scan(&rows); err != nil {
		return nil, nil, gerror.Wrap(err, "读取启用栏目目录失败")
	}
	dir := make(map[int64]*cmsMenuRow, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		dir[r.Id] = r
		ids = append(ids, r.Id)
	}
	return dir, ids, nil
}

func (s *sSysPortal) Articles(ctx context.Context, in *sysin.PortalListInp) (list []*sysin.PortalArticleModel, totalCount int, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return nil, 0, err
	}
	if in == nil || in.TenantId <= 0 {
		return nil, 0, gerror.New("租户ID不能为空")
	}
	if !isPortalSiteEnabled(in.TenantId) {
		return []*sysin.PortalArticleModel{}, 0, nil
	}
	sysCtx := systemTenantCtx(in.TenantId, "cms-portal-articles")
	dir, enabledIds, err := loadEnabledMenuDirectory(sysCtx, in.TenantId)
	if err != nil {
		return nil, 0, err
	}
	if len(enabledIds) == 0 {
		return []*sysin.PortalArticleModel{}, 0, nil
	}
	mod := cmsArticleModel(sysCtx).
		Where("tenant_id", in.TenantId).
		Where("publish_status", consts.ArticleStatusPublished).
		WhereIn("menu_id", enabledIds)
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		mod = mod.WhereLike("title", "%"+kw+"%")
	}
	if in.MenuId > 0 {
		if dir[in.MenuId] == nil {
			return []*sysin.PortalArticleModel{}, 0, nil
		}
		mod = mod.WhereIn("menu_id", descendantMenuIDs(dir, in.MenuId))
	}
	page, perPage := in.Page, in.PerPage
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	if perPage > maxPortalPerPage {
		perPage = maxPortalPerPage
	}
	var rows []*cmsArticleRow
	if err = mod.Page(page, perPage).OrderDesc("is_top").OrderAsc("sort").OrderDesc("published_at").OrderDesc("id").
		ScanAndCount(&rows, &totalCount, false); err != nil {
		return nil, 0, gerror.Wrap(err, "查询门户文章失败")
	}
	list = make([]*sysin.PortalArticleModel, 0, len(rows))
	for _, row := range rows {
		menuName := ""
		if m := dir[row.MenuId]; m != nil {
			menuName = m.Name
		}
		list = append(list, &sysin.PortalArticleModel{
			Id:          row.Id,
			MenuId:      row.MenuId,
			MenuName:    menuName,
			Title:       row.Title,
			Subtitle:    row.Subtitle,
			Summary:     row.Summary,
			CoverImage:  row.CoverImage,
			Author:      row.Author,
			Source:      row.Source,
			IsTop:       row.IsTop,
			IsRecommend: row.IsRecommend,
			PublishedAt: row.PublishedAt,
			ViewCount:   row.ViewCount,
		})
	}
	return
}

func (s *sSysPortal) Article(ctx context.Context, in *sysin.PortalArticleViewInp) (res *sysin.PortalArticleViewModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return nil, err
	}
	if in == nil || in.TenantId <= 0 || in.Id <= 0 {
		return nil, gerror.New("租户ID与文章ID不能为空")
	}
	if !isPortalSiteEnabled(in.TenantId) {
		return nil, gerror.New("站点暂未开放访问")
	}
	sysCtx := systemTenantCtx(in.TenantId, "cms-portal-article")
	var row *cmsArticleRow
	if err = cmsArticleModel(sysCtx).
		Where("tenant_id", in.TenantId).
		Where("id", in.Id).
		Where("publish_status", consts.ArticleStatusPublished).
		Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取门户文章失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("文章不存在或未发布")
	}
	dir, _, err := loadEnabledMenuDirectory(sysCtx, in.TenantId)
	if err != nil {
		return nil, err
	}
	menu := dir[row.MenuId]
	if menu == nil {
		return nil, gerror.New("文章不存在或未发布")
	}
	menuName := menu.Name
	res = &sysin.PortalArticleViewModel{
		PortalArticleModel: sysin.PortalArticleModel{
			Id:          row.Id,
			MenuId:      row.MenuId,
			MenuName:    menuName,
			Title:       row.Title,
			Subtitle:    row.Subtitle,
			Summary:     row.Summary,
			CoverImage:  row.CoverImage,
			Author:      row.Author,
			Source:      row.Source,
			IsTop:       row.IsTop,
			IsRecommend: row.IsRecommend,
			PublishedAt: row.PublishedAt,
			ViewCount:   row.ViewCount,
		},
		Content:     row.Content,
		Attachments: row.Attachments,
	}
	return res, nil
}

func (s *sSysPortal) Menus(ctx context.Context, in *sysin.PortalMenuInp) (list []*sysin.PortalMenuModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return nil, err
	}
	if in == nil || in.TenantId <= 0 {
		return nil, gerror.New("租户ID不能为空")
	}
	if !isPortalSiteEnabled(in.TenantId) {
		return []*sysin.PortalMenuModel{}, nil
	}
	sysCtx := systemTenantCtx(in.TenantId, "cms-portal-menus")
	var rows []*cmsMenuRow
	if err = cmsMenuModel(sysCtx).
		Where("tenant_id", in.TenantId).
		Where("status", 1).
		Where("show_in_nav", 1).
		OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取门户栏目失败")
	}
	nodes := make(map[int64]*sysin.PortalMenuModel, len(rows))
	order := make([]int64, 0, len(rows))
	for _, row := range rows {
		nodes[row.Id] = &sysin.PortalMenuModel{
			Id:       row.Id,
			Pid:      row.Pid,
			Name:     row.Name,
			Code:     row.Code,
			MenuType: row.MenuType,
			LinkUrl:  row.LinkUrl,
			Icon:     row.Icon,
			Sort:     row.Sort,
			Children: []*sysin.PortalMenuModel{},
		}
		order = append(order, row.Id)
	}
	list = make([]*sysin.PortalMenuModel, 0)
	for _, id := range order {
		node := nodes[id]
		parent, ok := nodes[node.Pid]
		if node.Pid > 0 && ok && node.Pid != node.Id {
			parent.Children = append(parent.Children, node)
		} else {
			list = append(list, node)
		}
	}
	return list, nil
}

func (s *sSysPortal) Site(ctx context.Context, in *sysin.PortalSiteInp) (res *sysin.PortalSiteModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return nil, err
	}
	if in == nil || in.TenantId <= 0 {
		return nil, gerror.New("租户ID不能为空")
	}
	pCtx := portalTenantCtx(in.TenantId)
	cfg, err := getConfigGroup(pCtx, consts.ConfigGroupSite)
	if err != nil {
		return nil, err
	}
	res = &sysin.PortalSiteModel{
		SiteName:     gconv.String(cfg[consts.ConfigKeySiteName]),
		SiteLogo:     gconv.String(cfg[consts.ConfigKeySiteLogo]),
		GovUnit:      gconv.String(cfg[consts.ConfigKeyGovUnit]),
		GovCode:      gconv.String(cfg[consts.ConfigKeyGovCode]),
		IcpNo:        gconv.String(cfg[consts.ConfigKeyIcpNo]),
		ContactPhone: gconv.String(cfg[consts.ConfigKeyContactPhone]),
		FooterText:   gconv.String(cfg[consts.ConfigKeyFooterText]),
		SiteStatus:   true,
	}
	if v, ok := cfg[consts.ConfigKeySiteStatus]; ok && v != nil {
		res.SiteStatus = gconv.Bool(v)
	}
	return res, nil
}
