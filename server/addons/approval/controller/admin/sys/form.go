package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/form"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

var Form = cForm{}

type cForm struct{}

func (c *cForm) List(ctx context.Context, req *form.ListReq) (res *form.ListRes, err error) {
	list, totalCount, err := service.SysForm().List(ctx, &req.FormListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.FormListModel{}
	}
	res = new(form.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cForm) View(ctx context.Context, req *form.ViewReq) (res *form.ViewRes, err error) {
	data, err := service.SysForm().View(ctx, &req.FormViewInp)
	if err != nil {
		return
	}
	res = new(form.ViewRes)
	res.FormListModel = data
	return
}

func (c *cForm) Edit(ctx context.Context, req *form.EditReq) (res *form.EditRes, err error) {
	err = service.SysForm().Edit(ctx, &req.FormEditInp)
	return
}

func (c *cForm) Status(ctx context.Context, req *form.StatusReq) (res *form.StatusRes, err error) {
	err = service.SysForm().Status(ctx, &req.FormStatusInp)
	return
}

func (c *cForm) Delete(ctx context.Context, req *form.DeleteReq) (res *form.DeleteRes, err error) {
	err = service.SysForm().Delete(ctx, &req.FormDeleteInp)
	return
}

func (c *cForm) Copy(ctx context.Context, req *form.CopyReq) (res *form.CopyRes, err error) {
	data, err := service.SysForm().Copy(ctx, &req.FormCopyInp)
	if err != nil {
		return
	}
	res = new(form.CopyRes)
	res.FormListModel = data
	return
}

func (c *cForm) Options(ctx context.Context, req *form.OptionsReq) (res *form.OptionsRes, err error) {
	data, err := service.SysForm().Options(ctx)
	if err != nil {
		return
	}
	res = new(form.OptionsRes)
	res.FormOptionsModel = data
	return
}

func (c *cForm) Export(ctx context.Context, req *form.ExportReq) (res *form.ExportRes, err error) {
	data, err := service.SysForm().Export(ctx, &req.FormViewInp)
	if err != nil {
		return
	}
	res = new(form.ExportRes)
	res.FormExportModel = data
	return
}

func (c *cForm) Import(ctx context.Context, req *form.ImportReq) (res *form.ImportRes, err error) {
	data, err := service.SysForm().Import(ctx, &req.FormImportInp)
	if err != nil {
		return
	}
	res = new(form.ImportRes)
	res.FormListModel = data
	return
}

func (c *cForm) DataSources(ctx context.Context, req *form.DataSourcesReq) (res *form.DataSourcesRes, err error) {
	data, err := service.SysForm().DataSources(ctx)
	if err != nil {
		return
	}
	res = new(form.DataSourcesRes)
	res.FormDataSourceListModel = data
	return
}

func (c *cForm) DataSourceQuery(ctx context.Context, req *form.DataSourceQueryReq) (res *form.DataSourceQueryRes, err error) {
	data, err := service.SysForm().QueryDataSource(ctx, &req.FormDataSourceQueryInp)
	if err != nil {
		return
	}
	res = new(form.DataSourceQueryRes)
	res.FormDataSourceQueryModel = data
	return
}
