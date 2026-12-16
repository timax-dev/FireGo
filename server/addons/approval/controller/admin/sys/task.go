package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/task"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

var Task = cTask{}

type cTask struct{}

func (c *cTask) Todo(ctx context.Context, req *task.TodoReq) (res *task.TodoRes, err error) {
	list, totalCount, err := service.SysTask().Todo(ctx, &req.TaskListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.TaskListModel{}
	}
	res = new(task.TodoRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cTask) Done(ctx context.Context, req *task.DoneReq) (res *task.DoneRes, err error) {
	list, totalCount, err := service.SysTask().Done(ctx, &req.TaskListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.TaskListModel{}
	}
	res = new(task.DoneRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cTask) Approve(ctx context.Context, req *task.ApproveReq) (res *task.ApproveRes, err error) {
	err = service.SysTask().Approve(ctx, &req.TaskApproveInp)
	return
}

func (c *cTask) Reject(ctx context.Context, req *task.RejectReq) (res *task.RejectRes, err error) {
	err = service.SysTask().Reject(ctx, &req.TaskRejectInp)
	return
}

func (c *cTask) Transfer(ctx context.Context, req *task.TransferReq) (res *task.TransferRes, err error) {
	err = service.SysTask().Transfer(ctx, &req.TaskTransferInp)
	return
}

func (c *cTask) TransferOptions(ctx context.Context, req *task.TransferOptionsReq) (res *task.TransferOptionsRes, err error) {
	data, err := service.SysTask().TransferOptions(ctx)
	if err != nil {
		return
	}
	res = new(task.TransferOptionsRes)
	res.TransferOptionsModel = data
	return
}

func (c *cTask) Inbox(ctx context.Context, req *task.InboxReq) (res *task.InboxRes, err error) {
	list, totalCount, err := service.SysTask().Inbox(ctx, &req.InboxInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.InboxItemModel{}
	}
	res = new(task.InboxRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cTask) Buckets(ctx context.Context, req *task.BucketsReq) (res *task.BucketsRes, err error) {
	data, err := service.SysTask().Buckets(ctx, req.Keyword)
	if err != nil {
		return
	}
	res = new(task.BucketsRes)
	res.BucketsModel = data
	return
}

func (c *cTask) Claim(ctx context.Context, req *task.ClaimReq) (res *task.ClaimRes, err error) {
	err = service.SysTask().Claim(ctx, &req.TaskClaimInp)
	return
}

func (c *cTask) Unclaim(ctx context.Context, req *task.UnclaimReq) (res *task.UnclaimRes, err error) {
	err = service.SysTask().Unclaim(ctx, &req.TaskClaimInp)
	return
}

func (c *cTask) BatchApprove(ctx context.Context, req *task.BatchApproveReq) (res *task.BatchApproveRes, err error) {
	data, err := service.SysTask().BatchApprove(ctx, &req.TaskBatchInp)
	if err != nil {
		return
	}
	res = new(task.BatchApproveRes)
	res.TaskBatchResultModel = data
	return
}

func (c *cTask) BatchReject(ctx context.Context, req *task.BatchRejectReq) (res *task.BatchRejectRes, err error) {
	data, err := service.SysTask().BatchReject(ctx, &req.TaskBatchInp)
	if err != nil {
		return
	}
	res = new(task.BatchRejectRes)
	res.TaskBatchResultModel = data
	return
}

func (c *cTask) Delegate(ctx context.Context, req *task.DelegateReq) (res *task.DelegateRes, err error) {
	err = service.SysTask().Delegate(ctx, &req.TaskDelegateInp)
	return
}

func (c *cTask) Resolve(ctx context.Context, req *task.ResolveReq) (res *task.ResolveRes, err error) {
	err = service.SysTask().Resolve(ctx, &req.TaskResolveInp)
	return
}

func (c *cTask) Return(ctx context.Context, req *task.ReturnReq) (res *task.ReturnRes, err error) {
	err = service.SysTask().Return(ctx, &req.TaskReturnInp)
	return
}

func (c *cTask) AddSign(ctx context.Context, req *task.AddSignReq) (res *task.AddSignRes, err error) {
	err = service.SysTask().AddSign(ctx, &req.TaskAddSignInp)
	return
}

func (c *cTask) ReduceSign(ctx context.Context, req *task.ReduceSignReq) (res *task.ReduceSignRes, err error) {
	err = service.SysTask().ReduceSign(ctx, &req.TaskReduceSignInp)
	return
}

func (c *cTask) Comments(ctx context.Context, req *task.CommentsReq) (res *task.CommentsRes, err error) {
	list, err := service.SysTask().Comments(ctx, &req.TaskCommentListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.TaskCommentModel{}
	}
	res = &task.CommentsRes{List: list}
	return
}

func (c *cTask) Comment(ctx context.Context, req *task.CommentReq) (res *task.CommentRes, err error) {
	id, err := service.SysTask().AddComment(ctx, &req.TaskCommentAddInp)
	if err != nil {
		return
	}
	res = &task.CommentRes{Id: id}
	return
}
