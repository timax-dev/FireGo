package delegate

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type ListReq struct {
	g.Meta `path:"/delegate/list" method:"get" tags:"离岗代审" summary:"获取离岗代审规则列表"`
	sysin.DelegateListInp
}
type ListRes struct {
	form.PageRes
	List []*sysin.DelegateListModel `json:"list"`
}

type EditReq struct {
	g.Meta `path:"/delegate/edit" method:"post" tags:"离岗代审" summary:"新增/编辑离岗代审规则"`
	sysin.DelegateEditInp
}
type EditRes struct {
	Id int64 `json:"id"`
}

type TransferExistingReq struct {
	g.Meta `path:"/delegate/transferExisting" method:"post" tags:"离岗代审" summary:"补转存量待办"`
	sysin.DelegateActionInp
}
type TransferExistingRes struct {
	*sysin.DelegateTransferResult
}

type FinishReq struct {
	g.Meta `path:"/delegate/finish" method:"post" tags:"离岗代审" summary:"提前结束离岗代审"`
	sysin.DelegateActionInp
}
type FinishRes struct{}

type DeleteReq struct {
	g.Meta `path:"/delegate/delete" method:"post" tags:"离岗代审" summary:"删除离岗代审规则"`
	sysin.DelegateActionInp
}
type DeleteRes struct{}
