package sys

import (
	"context"

	"hotgo/addons/cms/api/admin/article"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
)

var Article = cArticle{}

type cArticle struct{}

func (c *cArticle) List(ctx context.Context, req *article.ListReq) (res *article.ListRes, err error) {
	list, totalCount, err := service.SysArticle().List(ctx, &req.ArticleListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.ArticleListModel{}
	}
	res = new(article.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cArticle) View(ctx context.Context, req *article.ViewReq) (res *article.ViewRes, err error) {
	data, err := service.SysArticle().View(ctx, &req.ArticleViewInp)
	if err != nil {
		return
	}
	res = new(article.ViewRes)
	res.ArticleViewModel = data
	return
}

func (c *cArticle) Edit(ctx context.Context, req *article.EditReq) (res *article.EditRes, err error) {
	data, err := service.SysArticle().Edit(ctx, &req.ArticleEditInp)
	if err != nil {
		return
	}
	res = new(article.EditRes)
	res.ArticleEditModel = data
	return
}

func (c *cArticle) Delete(ctx context.Context, req *article.DeleteReq) (res *article.DeleteRes, err error) {
	err = service.SysArticle().Delete(ctx, &req.ArticleDeleteInp)
	return
}

func (c *cArticle) Publish(ctx context.Context, req *article.PublishReq) (res *article.PublishRes, err error) {
	data, err := service.SysArticle().Publish(ctx, &req.ArticlePublishInp)
	if err != nil {
		return
	}
	res = new(article.PublishRes)
	res.ArticlePublishModel = data
	return
}

func (c *cArticle) Offline(ctx context.Context, req *article.OfflineReq) (res *article.OfflineRes, err error) {
	err = service.SysArticle().Offline(ctx, &req.ArticleOfflineInp)
	return
}

func (c *cArticle) CancelApproval(ctx context.Context, req *article.CancelApprovalReq) (res *article.CancelApprovalRes, err error) {
	err = service.SysArticle().CancelApproval(ctx, &req.ArticleCancelApprovalInp)
	return
}

func (c *cArticle) ApprovalDetail(ctx context.Context, req *article.ApprovalDetailReq) (res *article.ApprovalDetailRes, err error) {
	data, err := service.SysArticle().ApprovalDetail(ctx, &req.ArticleApprovalDetailInp)
	if err != nil {
		return
	}
	res = new(article.ApprovalDetailRes)
	res.BizApprovalStatusModel = data
	return
}
