// Package service 政务 CMS 插件内接口声明与注册。
package service

import (
	"context"

	"hotgo/addons/cms/model/input/sysin"
	mainsysin "hotgo/internal/model/input/sysin"
)

type (
	ISysMenu interface {
		Tree(ctx context.Context, in *sysin.MenuTreeInp) (list []*sysin.MenuItemModel, err error)
		View(ctx context.Context, in *sysin.MenuViewInp) (res *sysin.MenuViewModel, err error)
		Edit(ctx context.Context, in *sysin.MenuEditInp) (err error)
		Delete(ctx context.Context, in *sysin.MenuDeleteInp) (err error)
		Status(ctx context.Context, in *sysin.MenuStatusInp) (err error)
		Options(ctx context.Context, in *sysin.MenuOptionsInp) (list []*sysin.MenuItemModel, err error)
	}
	ISysArticle interface {
		List(ctx context.Context, in *sysin.ArticleListInp) (list []*sysin.ArticleListModel, totalCount int, err error)
		View(ctx context.Context, in *sysin.ArticleViewInp) (res *sysin.ArticleViewModel, err error)
		Edit(ctx context.Context, in *sysin.ArticleEditInp) (res *sysin.ArticleEditModel, err error)
		Delete(ctx context.Context, in *sysin.ArticleDeleteInp) (err error)
		Publish(ctx context.Context, in *sysin.ArticlePublishInp) (res *sysin.ArticlePublishModel, err error)
		Offline(ctx context.Context, in *sysin.ArticleOfflineInp) (err error)
		CancelApproval(ctx context.Context, in *sysin.ArticleCancelApprovalInp) (err error)
		ApprovalDetail(ctx context.Context, in *sysin.ArticleApprovalDetailInp) (res *mainsysin.BizApprovalStatusModel, err error)
	}
	ISysConfig interface {
		Get(ctx context.Context, in *sysin.ConfigGetInp) (res *sysin.ConfigGetModel, err error)
		Update(ctx context.Context, in *sysin.ConfigUpdateInp) (err error)
		Meta(ctx context.Context) (res *sysin.ConfigMetaModel, err error)
	}
	ISysPortal interface {
		Articles(ctx context.Context, in *sysin.PortalListInp) (list []*sysin.PortalArticleModel, totalCount int, err error)
		Article(ctx context.Context, in *sysin.PortalArticleViewInp) (res *sysin.PortalArticleViewModel, err error)
		Menus(ctx context.Context, in *sysin.PortalMenuInp) (list []*sysin.PortalMenuModel, err error)
		Site(ctx context.Context, in *sysin.PortalSiteInp) (res *sysin.PortalSiteModel, err error)
	}
)

var (
	localSysMenu    ISysMenu
	localSysArticle ISysArticle
	localSysConfig  ISysConfig
	localSysPortal  ISysPortal
)

func SysMenu() ISysMenu {
	if localSysMenu == nil {
		panic("implement not found for interface ISysMenu, forgot register?")
	}
	return localSysMenu
}
func RegisterSysMenu(i ISysMenu) { localSysMenu = i }

func SysArticle() ISysArticle {
	if localSysArticle == nil {
		panic("implement not found for interface ISysArticle, forgot register?")
	}
	return localSysArticle
}
func RegisterSysArticle(i ISysArticle) { localSysArticle = i }

func SysConfig() ISysConfig {
	if localSysConfig == nil {
		panic("implement not found for interface ISysConfig, forgot register?")
	}
	return localSysConfig
}
func RegisterSysConfig(i ISysConfig) { localSysConfig = i }

func SysPortal() ISysPortal {
	if localSysPortal == nil {
		panic("implement not found for interface ISysPortal, forgot register?")
	}
	return localSysPortal
}
func RegisterSysPortal(i ISysPortal) { localSysPortal = i }
