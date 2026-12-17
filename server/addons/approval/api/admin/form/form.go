package form

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/form/list" method:"get" tags:"审批表单" summary:"获取表单模板列表"`
	sysin.FormListInp
}
type ListRes struct {
	form.PageRes
	List []*sysin.FormListModel `json:"list"`
}

type ViewReq struct {
	g.Meta `path:"/form/view" method:"get" tags:"审批表单" summary:"获取表单模板详情"`
	sysin.FormViewInp
}
type ViewRes struct {
	*sysin.FormListModel
}

type EditReq struct {
	g.Meta `path:"/form/edit" method:"post" tags:"审批表单" summary:"新增/编辑表单模板"`
	sysin.FormEditInp
}
type EditRes struct{}

type StatusReq struct {
	g.Meta `path:"/form/status" method:"post" tags:"审批表单" summary:"更新表单模板状态"`
	sysin.FormStatusInp
}
type StatusRes struct{}

type DeleteReq struct {
	g.Meta `path:"/form/delete" method:"post" tags:"审批表单" summary:"删除表单模板"`
	sysin.FormDeleteInp
}
type DeleteRes struct{}

type CopyReq struct {
	g.Meta `path:"/form/copy" method:"post" tags:"审批表单" summary:"复制表单模板"`
	sysin.FormCopyInp
}
type CopyRes struct {
	*sysin.FormListModel
}

type OptionsReq struct {
	g.Meta `path:"/form/options" method:"get" tags:"审批表单" summary:"获取启用的表单模板选项"`
}
type OptionsRes struct {
	*sysin.FormOptionsModel
}

type ExportReq struct {
	g.Meta `path:"/form/export" method:"get" tags:"审批表单" summary:"导出表单模板 JSON"`
	sysin.FormViewInp
}
type ExportRes struct {
	*sysin.FormExportModel
}

type ImportReq struct {
	g.Meta `path:"/form/import" method:"post" tags:"审批表单" summary:"导入表单模板 JSON"`
	sysin.FormImportInp
}
type ImportRes struct {
	*sysin.FormListModel
}

type DataSourcesReq struct {
	g.Meta `path:"/form/dataSources" method:"get" tags:"审批表单" summary:"获取已注册的受控表单数据源"`
}
type DataSourcesRes struct {
	*sysin.FormDataSourceListModel
}

type DataSourceQueryReq struct {
	g.Meta `path:"/form/dataSourceQuery" method:"post" tags:"审批表单" summary:"查询受控表单数据源选项"`
	sysin.FormDataSourceQueryInp
}
type DataSourceQueryRes struct {
	*sysin.FormDataSourceQueryModel
}
