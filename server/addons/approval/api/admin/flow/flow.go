package flow

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/flow/list" method:"get" tags:"审批流程" summary:"获取流程定义列表"`
	sysin.FlowListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.FlowListModel `json:"list" dc:"数据列表"`
}

type ViewReq struct {
	g.Meta `path:"/flow/view" method:"get" tags:"审批流程" summary:"获取流程定义详情"`
	sysin.FlowViewInp
}

type ViewRes struct {
	*sysin.FlowViewModel
}

type EditReq struct {
	g.Meta `path:"/flow/edit" method:"post" tags:"审批流程" summary:"新增/编辑流程定义"`
	sysin.FlowEditInp
}

type EditRes struct{}

type StatusReq struct {
	g.Meta `path:"/flow/status" method:"post" tags:"审批流程" summary:"更新流程定义状态"`
	sysin.FlowStatusInp
}

type StatusRes struct{}

type DeleteReq struct {
	g.Meta `path:"/flow/delete" method:"post" tags:"审批流程" summary:"删除流程定义"`
	sysin.FlowDeleteInp
}

type DeleteRes struct{}

type OptionsReq struct {
	g.Meta `path:"/flow/options" method:"get" tags:"审批流程" summary:"获取启用的流程选项"`
	sysin.FlowOptionsInp
}

type OptionsRes struct {
	*sysin.FlowOptionsModel
}

type ApproverOptionsReq struct {
	g.Meta `path:"/flow/approverOptions" method:"get" tags:"审批流程" summary:"获取可选审批人与角色"`
}

type ApproverOptionsRes struct {
	*sysin.ApproverOptionsModel
}

type SaveDraftReq struct {
	g.Meta `path:"/flow/saveDraft" method:"post" tags:"审批流程" summary:"保存流程草稿"`
	sysin.FlowSaveInp
}
type SaveDraftRes struct {
	*sysin.FlowListModel
}

type PublishReq struct {
	g.Meta `path:"/flow/publish" method:"post" tags:"审批流程" summary:"发布流程上线"`
	sysin.FlowSaveInp
}
type PublishRes struct {
	*sysin.FlowListModel
}

type VersionsReq struct {
	g.Meta `path:"/flow/versions" method:"get" tags:"审批流程" summary:"查看流程历史版本"`
	sysin.FlowVersionsInp
}
type VersionsRes struct {
	*sysin.FlowVersionsModel
}

type CopyReq struct {
	g.Meta `path:"/flow/copy" method:"post" tags:"审批流程" summary:"复制流程为新草稿"`
	sysin.FlowCopyInp
}
type CopyRes struct {
	*sysin.FlowListModel
}

type ExportReq struct {
	g.Meta `path:"/flow/export" method:"get" tags:"审批流程" summary:"导出流程 JSON"`
	sysin.FlowViewInp
}
type ExportRes struct {
	*sysin.FlowExportModel
}

type ImportReq struct {
	g.Meta `path:"/flow/import" method:"post" tags:"审批流程" summary:"导入流程 JSON"`
	sysin.FlowImportInp
}
type ImportRes struct {
	*sysin.FlowListModel
}

type CategoryListReq struct {
	g.Meta `path:"/flow/categoryList" method:"get" tags:"审批流程" summary:"获取流程分类树"`
}

type CategoryListRes struct {
	*sysin.FlowCategoryListModel
}

type CategoryEditReq struct {
	g.Meta `path:"/flow/categoryEdit" method:"post" tags:"审批流程" summary:"新增/编辑流程分类"`
	sysin.FlowCategoryEditInp
}

type CategoryEditRes struct{}

type CategoryDeleteReq struct {
	g.Meta `path:"/flow/categoryDelete" method:"post" tags:"审批流程" summary:"删除流程分类"`
	sysin.FlowCategoryDeleteInp
}

type CategoryDeleteRes struct{}
