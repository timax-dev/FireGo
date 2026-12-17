package apply

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
)

type TemplatesReq struct {
	g.Meta `path:"/apply/templates" method:"get" tags:"发起申请" summary:"获取可发起模板卡片"`
	sysin.ApplyTemplatesInp
}
type TemplatesRes struct {
	*sysin.ApplyTemplatesModel
}

type PreviewReq struct {
	g.Meta `path:"/apply/preview" method:"post" tags:"发起申请" summary:"预览审批流程路径"`
	sysin.ApplyPreviewInp
}
type PreviewRes struct {
	*sysin.ApplyPreviewModel
}

type SaveDraftReq struct {
	g.Meta `path:"/apply/saveDraft" method:"post" tags:"发起申请" summary:"暂存申请草稿"`
	sysin.ApplySaveDraftInp
}
type SaveDraftRes struct {
	*sysin.ApplySaveDraftModel
}

type SubmitReq struct {
	g.Meta `path:"/apply/submit" method:"post" tags:"发起申请" summary:"提交申请"`
	sysin.ApplySubmitInp
}
type SubmitRes struct {
	*sysin.ApplySubmitModel
}

type ResubmitReq struct {
	g.Meta `path:"/apply/resubmit" method:"post" tags:"发起申请" summary:"退回/驳回后修改并重新提交"`
	sysin.ApplyResubmitInp
}
type ResubmitRes struct {
	*sysin.ApplyResubmitModel
}
