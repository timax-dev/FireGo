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
