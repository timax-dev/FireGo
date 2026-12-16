package portal

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/cms/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ArticlesReq struct {
	g.Meta `path:"/cms/articles" method:"get" tags:"CMS门户" summary:"获取已发布文章列表"`
	sysin.PortalListInp
}

type ArticlesRes struct {
	form.PageRes
	List []*sysin.PortalArticleModel `json:"list" dc:"文章列表"`
}

type ArticleReq struct {
	g.Meta `path:"/cms/article" method:"get" tags:"CMS门户" summary:"获取已发布文章详情"`
	sysin.PortalArticleViewInp
}

type ArticleRes struct {
	*sysin.PortalArticleViewModel
}

type MenusReq struct {
	g.Meta `path:"/cms/menus" method:"get" tags:"CMS门户" summary:"获取门户导航栏目"`
	sysin.PortalMenuInp
}

type MenusRes struct {
	List []*sysin.PortalMenuModel `json:"list" dc:"栏目树"`
}

type SiteReq struct {
	g.Meta `path:"/cms/site" method:"get" tags:"CMS门户" summary:"获取门户网站配置"`
	sysin.PortalSiteInp
}

type SiteRes struct {
	*sysin.PortalSiteModel
}
