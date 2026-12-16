package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/delegate"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

var Delegate = cDelegate{}

type cDelegate struct{}

func (c *cDelegate) List(ctx context.Context, req *delegate.ListReq) (res *delegate.ListRes, err error) {
	list, totalCount, err := service.SysDelegate().List(ctx, &req.DelegateListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.DelegateListModel{}
	}
	res = new(delegate.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cDelegate) Edit(ctx context.Context, req *delegate.EditReq) (res *delegate.EditRes, err error) {
	id, err := service.SysDelegate().Edit(ctx, &req.DelegateEditInp)
	if err != nil {
		return
	}
	res = &delegate.EditRes{Id: id}
	return
}

func (c *cDelegate) TransferExisting(ctx context.Context, req *delegate.TransferExistingReq) (res *delegate.TransferExistingRes, err error) {
	data, err := service.SysDelegate().TransferExisting(ctx, &req.DelegateActionInp)
	if err != nil {
		return
	}
	res = new(delegate.TransferExistingRes)
	res.DelegateTransferResult = data
	return
}

func (c *cDelegate) Finish(ctx context.Context, req *delegate.FinishReq) (res *delegate.FinishRes, err error) {
	err = service.SysDelegate().Finish(ctx, &req.DelegateActionInp)
	return
}

func (c *cDelegate) Delete(ctx context.Context, req *delegate.DeleteReq) (res *delegate.DeleteRes, err error) {
	err = service.SysDelegate().Delete(ctx, &req.DelegateActionInp)
	return
}
