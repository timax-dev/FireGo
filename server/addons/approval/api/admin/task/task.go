package task

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type TodoReq struct {
	g.Meta `path:"/task/todo" method:"get" tags:"审批任务" summary:"获取我的待办"`
	sysin.TaskListInp
}

type TodoRes struct {
	form.PageRes
	List []*sysin.TaskListModel `json:"list" dc:"数据列表"`
}

type DoneReq struct {
	g.Meta `path:"/task/done" method:"get" tags:"审批任务" summary:"获取我的已办"`
	sysin.TaskListInp
}

type DoneRes struct {
	form.PageRes
	List []*sysin.TaskListModel `json:"list" dc:"数据列表"`
}

type ApproveReq struct {
	g.Meta `path:"/task/approve" method:"post" tags:"审批任务" summary:"同意审批"`
	sysin.TaskApproveInp
}

type ApproveRes struct{}

type RejectReq struct {
	g.Meta `path:"/task/reject" method:"post" tags:"审批任务" summary:"驳回审批"`
	sysin.TaskRejectInp
}

type RejectRes struct{}

type TransferReq struct {
	g.Meta `path:"/task/transfer" method:"post" tags:"审批任务" summary:"转办审批"`
	sysin.TaskTransferInp
}

type TransferRes struct{}

type TransferOptionsReq struct {
	g.Meta `path:"/task/transferOptions" method:"get" tags:"审批任务" summary:"获取可转办成员选项"`
}

type TransferOptionsRes struct {
	*sysin.TransferOptionsModel
}

type InboxReq struct {
	g.Meta `path:"/task/inbox" method:"get" tags:"审批任务" summary:"统一收件箱"`
	sysin.InboxInp
}
type InboxRes struct {
	form.PageRes
	List []*sysin.InboxItemModel `json:"list"`
}

type BucketsReq struct {
	g.Meta  `path:"/task/buckets" method:"get" tags:"审批任务" summary:"收件箱视图状态桶计数"`
	Keyword string `json:"keyword"`
}
type BucketsRes struct {
	*sysin.BucketsModel
}

type ClaimReq struct {
	g.Meta `path:"/task/claim" method:"post" tags:"审批任务" summary:"签收候选任务"`
	sysin.TaskClaimInp
}
type ClaimRes struct{}

type UnclaimReq struct {
	g.Meta `path:"/task/unclaim" method:"post" tags:"审批任务" summary:"取消签收任务"`
	sysin.TaskClaimInp
}
type UnclaimRes struct{}

type BatchApproveReq struct {
	g.Meta `path:"/task/batchApprove" method:"post" tags:"审批任务" summary:"批量同意"`
	sysin.TaskBatchInp
}
type BatchApproveRes struct {
	*sysin.TaskBatchResultModel
}

type BatchRejectReq struct {
	g.Meta `path:"/task/batchReject" method:"post" tags:"审批任务" summary:"批量拒绝"`
	sysin.TaskBatchInp
}
type BatchRejectRes struct {
	*sysin.TaskBatchResultModel
}

type DelegateReq struct {
	g.Meta `path:"/task/delegate" method:"post" tags:"审批任务" summary:"委派任务"`
	sysin.TaskDelegateInp
}
type DelegateRes struct{}

type ResolveReq struct {
	g.Meta `path:"/task/resolve" method:"post" tags:"审批任务" summary:"委派归还"`
	sysin.TaskResolveInp
}
type ResolveRes struct{}

type ReturnReq struct {
	g.Meta `path:"/task/return" method:"post" tags:"审批任务" summary:"回退到指定已办节点"`
	sysin.TaskReturnInp
}
type ReturnRes struct{}

type AddSignReq struct {
	g.Meta `path:"/task/addSign" method:"post" tags:"审批任务" summary:"加签"`
	sysin.TaskAddSignInp
}
type AddSignRes struct{}

type ReduceSignReq struct {
	g.Meta `path:"/task/reduceSign" method:"post" tags:"审批任务" summary:"减签"`
	sysin.TaskReduceSignInp
}
type ReduceSignRes struct{}

type CommentsReq struct {
	g.Meta `path:"/task/comments" method:"get" tags:"审批任务" summary:"获取任务评论列表"`
	sysin.TaskCommentListInp
}
type CommentsRes struct {
	List []*sysin.TaskCommentModel `json:"list"`
}

type CommentReq struct {
	g.Meta `path:"/task/comment" method:"post" tags:"审批任务" summary:"添加任务评论"`
	sysin.TaskCommentAddInp
}
type CommentRes struct {
	Id string `json:"id"`
}
