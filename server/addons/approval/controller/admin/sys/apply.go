package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/apply"
	"hotgo/addons/approval/service"
)

var Apply = cApply{}

type cApply struct{}

func (c *cApply) Templates(ctx context.Context, req *apply.TemplatesReq) (res *apply.TemplatesRes, err error) {
	data, err := service.SysApply().Templates(ctx, &req.ApplyTemplatesInp)
	if err != nil {
		return
	}
	res = new(apply.TemplatesRes)
	res.ApplyTemplatesModel = data
	return
}

func (c *cApply) Preview(ctx context.Context, req *apply.PreviewReq) (res *apply.PreviewRes, err error) {
	data, err := service.SysApply().Preview(ctx, &req.ApplyPreviewInp)
	if err != nil {
		return
	}
	res = new(apply.PreviewRes)
	res.ApplyPreviewModel = data
	return
}

func (c *cApply) SaveDraft(ctx context.Context, req *apply.SaveDraftReq) (res *apply.SaveDraftRes, err error) {
	data, err := service.SysApply().SaveDraft(ctx, &req.ApplySaveDraftInp)
	if err != nil {
		return
	}
	res = new(apply.SaveDraftRes)
	res.ApplySaveDraftModel = data
	return
}

func (c *cApply) Submit(ctx context.Context, req *apply.SubmitReq) (res *apply.SubmitRes, err error) {
	data, err := service.SysApply().Submit(ctx, &req.ApplySubmitInp)
	if err != nil {
		return
	}
	res = new(apply.SubmitRes)
	res.ApplySubmitModel = data
	return
}

func (c *cApply) Resubmit(ctx context.Context, req *apply.ResubmitReq) (res *apply.ResubmitRes, err error) {
	data, err := service.SysApply().Resubmit(ctx, &req.ApplyResubmitInp)
	if err != nil {
		return
	}
	res = new(apply.ResubmitRes)
	res.ApplyResubmitModel = data
	return
}
