package api

import (
	"context"

	"hotgo/addons/cms/api/api/portal"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
)

var Portal = cPortal{}

type cPortal struct{}

func (c *cPortal) Articles(ctx context.Context, req *portal.ArticlesReq) (res *portal.ArticlesRes, err error) {
	list, totalCount, err := service.SysPortal().Articles(ctx, &req.PortalListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.PortalArticleModel{}
	}
	res = new(portal.ArticlesRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cPortal) Article(ctx context.Context, req *portal.ArticleReq) (res *portal.ArticleRes, err error) {
	data, err := service.SysPortal().Article(ctx, &req.PortalArticleViewInp)
	if err != nil {
		return
	}
	res = new(portal.ArticleRes)
	res.PortalArticleViewModel = data
	return
}

func (c *cPortal) Menus(ctx context.Context, req *portal.MenusReq) (res *portal.MenusRes, err error) {
	list, err := service.SysPortal().Menus(ctx, &req.PortalMenuInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.PortalMenuModel{}
	}
	res = new(portal.MenusRes)
	res.List = list
	return
}

func (c *cPortal) Site(ctx context.Context, req *portal.SiteReq) (res *portal.SiteRes, err error) {
	data, err := service.SysPortal().Site(ctx, &req.PortalSiteInp)
	if err != nil {
		return
	}
	res = new(portal.SiteRes)
	res.PortalSiteModel = data
	return
}
