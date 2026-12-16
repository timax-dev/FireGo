package task

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type TodoReq struct {
	g.Meta `path:"/task/todo" method:"get" tags:"审批任务" summary:"获取我的待办"`
	sysin.TaskListInp
}

type TodoRes struct {
	form.PageRes
	List []*sysin.TaskListModel `json:"list" dc:"数据列表"`
}

type DoneReq struct {
	g.Meta `path:"/task/done" method:"get" tags:"审批任务" summary:"获取我的已办"`
	sysin.TaskListInp
}

type DoneRes struct {
	form.PageRes
	List []*sysin.TaskListModel `json:"list" dc:"数据列表"`
}

type ApproveReq struct {
	g.Meta `path:"/task/approve" method:"post" tags:"审批任务" summary:"同意审批"`
	sysin.TaskApproveInp
}

type ApproveRes struct{}

type RejectReq struct {
	g.Meta `path:"/task/reject" method:"post" tags:"审批任务" summary:"驳回审批"`
	sysin.TaskRejectInp
}

type RejectRes struct{}

type TransferReq struct {
	g.Meta `path:"/task/transfer" method:"post" tags:"审批任务" summary:"转办审批"`
	sysin.TaskTransferInp
}

type TransferRes struct{}

type TransferOptionsReq struct {
	g.Meta `path:"/task/transferOptions" method:"get" tags:"审批任务" summary:"获取可转办成员选项"`
}

type TransferOptionsRes struct {
	*sysin.TransferOptionsModel
}
