package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/flow"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	mainsysin "hotgo/internal/model/input/sysin"
)

var Flow = cFlow{}

type cFlow struct{}

func (c *cFlow) List(ctx context.Context, req *flow.ListReq) (res *flow.ListRes, err error) {
	list, totalCount, err := service.SysFlow().List(ctx, &req.FlowListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.FlowListModel{}
	}
	res = new(flow.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cFlow) View(ctx context.Context, req *flow.ViewReq) (res *flow.ViewRes, err error) {
	data, err := service.SysFlow().View(ctx, &req.FlowViewInp)
	if err != nil {
		return
	}
	res = new(flow.ViewRes)
	res.FlowViewModel = data
	return
}

func (c *cFlow) Edit(ctx context.Context, req *flow.EditReq) (res *flow.EditRes, err error) {
	err = service.SysFlow().Edit(ctx, &req.FlowEditInp)
	return
}

func (c *cFlow) Status(ctx context.Context, req *flow.StatusReq) (res *flow.StatusRes, err error) {
	err = service.SysFlow().Status(ctx, &req.FlowStatusInp)
	return
}

func (c *cFlow) Delete(ctx context.Context, req *flow.DeleteReq) (res *flow.DeleteRes, err error) {
	err = service.SysFlow().Delete(ctx, &req.FlowDeleteInp)
	return
}

func (c *cFlow) Options(ctx context.Context, req *flow.OptionsReq) (res *flow.OptionsRes, err error) {
	data, err := service.SysFlow().Options(ctx, &req.FlowOptionsInp)
	if err != nil {
		return
	}
	if data == nil {
		data = &sysin.FlowOptionsModel{List: []*mainsysin.BizApprovalFlowOption{}}
	}
	if data.List == nil {
		data.List = []*mainsysin.BizApprovalFlowOption{}
	}
	res = new(flow.OptionsRes)
	res.FlowOptionsModel = data
	return
}

func (c *cFlow) ApproverOptions(ctx context.Context, req *flow.ApproverOptionsReq) (res *flow.ApproverOptionsRes, err error) {
	data, err := service.SysFlow().ApproverOptions(ctx)
	if err != nil {
		return
	}
	res = new(flow.ApproverOptionsRes)
	res.ApproverOptionsModel = data
	return
}

func (c *cFlow) SaveDraft(ctx context.Context, req *flow.SaveDraftReq) (res *flow.SaveDraftRes, err error) {
	data, err := service.SysFlow().SaveDraft(ctx, &req.FlowSaveInp)
	if err != nil {
		return
	}
	res = new(flow.SaveDraftRes)
	res.FlowListModel = data
	return
}

func (c *cFlow) Publish(ctx context.Context, req *flow.PublishReq) (res *flow.PublishRes, err error) {
	data, err := service.SysFlow().Publish(ctx, &req.FlowSaveInp)
	if err != nil {
		return
	}
	res = new(flow.PublishRes)
	res.FlowListModel = data
	return
}

func (c *cFlow) Versions(ctx context.Context, req *flow.VersionsReq) (res *flow.VersionsRes, err error) {
	data, err := service.SysFlow().Versions(ctx, &req.FlowVersionsInp)
	if err != nil {
		return
	}
	res = new(flow.VersionsRes)
	res.FlowVersionsModel = data
	return
}

func (c *cFlow) Copy(ctx context.Context, req *flow.CopyReq) (res *flow.CopyRes, err error) {
	data, err := service.SysFlow().Copy(ctx, &req.FlowCopyInp)
	if err != nil {
		return
	}
	res = new(flow.CopyRes)
	res.FlowListModel = data
	return
}

func (c *cFlow) Export(ctx context.Context, req *flow.ExportReq) (res *flow.ExportRes, err error) {
	data, err := service.SysFlow().Export(ctx, &req.FlowViewInp)
	if err != nil {
		return
	}
	res = new(flow.ExportRes)
	res.FlowExportModel = data
	return
}

func (c *cFlow) Import(ctx context.Context, req *flow.ImportReq) (res *flow.ImportRes, err error) {
	data, err := service.SysFlow().Import(ctx, &req.FlowImportInp)
	if err != nil {
		return
	}
	res = new(flow.ImportRes)
	res.FlowListModel = data
	return
}

func (c *cFlow) CategoryList(ctx context.Context, req *flow.CategoryListReq) (res *flow.CategoryListRes, err error) {
	data, err := service.SysFlow().Categories(ctx)
	if err != nil {
		return
	}
	if data == nil {
		data = &sysin.FlowCategoryListModel{
			List: []*sysin.FlowCategoryModel{},
			Tree: []*sysin.FlowCategoryModel{},
		}
	}
	if data.List == nil {
		data.List = []*sysin.FlowCategoryModel{}
	}
	if data.Tree == nil {
		data.Tree = []*sysin.FlowCategoryModel{}
	}
	res = new(flow.CategoryListRes)
	res.FlowCategoryListModel = data
	return
}

func (c *cFlow) CategoryEdit(ctx context.Context, req *flow.CategoryEditReq) (res *flow.CategoryEditRes, err error) {
	err = service.SysFlow().CategoryEdit(ctx, &req.FlowCategoryEditInp)
	return
}

func (c *cFlow) CategoryDelete(ctx context.Context, req *flow.CategoryDeleteReq) (res *flow.CategoryDeleteRes, err error) {
	err = service.SysFlow().CategoryDelete(ctx, &req.FlowCategoryDeleteInp)
	return
}
