package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/instance"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

var Instance = cInstance{}

type cInstance struct{}

func (c *cInstance) My(ctx context.Context, req *instance.MyReq) (res *instance.MyRes, err error) {
	list, totalCount, err := service.SysInstance().My(ctx, &req.InstanceListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.InstanceListModel{}
	}
	res = new(instance.MyRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cInstance) List(ctx context.Context, req *instance.ListReq) (res *instance.ListRes, err error) {
	list, totalCount, err := service.SysInstance().List(ctx, &req.InstanceListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.InstanceListModel{}
	}
	res = new(instance.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cInstance) Detail(ctx context.Context, req *instance.DetailReq) (res *instance.DetailRes, err error) {
	data, err := service.SysInstance().Detail(ctx, &req.InstanceDetailInp)
	if err != nil {
		return
	}
	res = new(instance.DetailRes)
	res.InstanceDetailModel = data
	return
}

func (c *cInstance) Cancel(ctx context.Context, req *instance.CancelReq) (res *instance.CancelRes, err error) {
	err = service.SysInstance().Cancel(ctx, &req.InstanceCancelInp)
	return
}

func (c *cInstance) Recall(ctx context.Context, req *instance.RecallReq) (res *instance.RecallRes, err error) {
	err = service.SysInstance().Recall(ctx, &req.InstanceRecallInp)
	return
}

func (c *cInstance) Urge(ctx context.Context, req *instance.UrgeReq) (res *instance.UrgeRes, err error) {
	err = service.SysInstance().Urge(ctx, &req.InstanceUrgeInp)
	return
}
