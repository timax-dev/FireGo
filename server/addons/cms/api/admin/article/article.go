package article

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/cms/model/input/sysin"
	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
)

type ListReq struct {
	g.Meta `path:"/article/list" method:"get" tags:"CMS文章" summary:"获取文章列表"`
	sysin.ArticleListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.ArticleListModel `json:"list" dc:"数据列表"`
}

type ViewReq struct {
	g.Meta `path:"/article/view" method:"get" tags:"CMS文章" summary:"获取文章详情"`
	sysin.ArticleViewInp
}

type ViewRes struct {
	*sysin.ArticleViewModel
}

type EditReq struct {
	g.Meta `path:"/article/edit" method:"post" tags:"CMS文章" summary:"新增/编辑文章"`
	sysin.ArticleEditInp
}

type EditRes struct {
	*sysin.ArticleEditModel
}

type DeleteReq struct {
	g.Meta `path:"/article/delete" method:"post" tags:"CMS文章" summary:"删除文章"`
	sysin.ArticleDeleteInp
}

type DeleteRes struct{}

type PublishReq struct {
	g.Meta `path:"/article/publish" method:"post" tags:"CMS文章" summary:"发布或提交审批"`
	sysin.ArticlePublishInp
}

type PublishRes struct {
	*sysin.ArticlePublishModel
}

type OfflineReq struct {
	g.Meta `path:"/article/offline" method:"post" tags:"CMS文章" summary:"下线文章"`
	sysin.ArticleOfflineInp
}

type OfflineRes struct{}

type CancelApprovalReq struct {
	g.Meta `path:"/article/cancelApproval" method:"post" tags:"CMS文章" summary:"撤回文章审批"`
	sysin.ArticleCancelApprovalInp
}

type CancelApprovalRes struct{}

type ApprovalDetailReq struct {
	g.Meta `path:"/article/approvalDetail" method:"get" tags:"CMS文章" summary:"获取文章审批进度"`
	sysin.ArticleApprovalDetailInp
}

type ApprovalDetailRes struct {
	*mainsysin.BizApprovalStatusModel
}
