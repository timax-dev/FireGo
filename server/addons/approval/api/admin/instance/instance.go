package instance

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type MyReq struct {
	g.Meta `path:"/instance/my" method:"get" tags:"审批实例" summary:"获取我发起的审批"`
	sysin.InstanceListInp
}

type MyRes struct {
	form.PageRes
	List []*sysin.InstanceListModel `json:"list" dc:"数据列表"`
}

type ListReq struct {
	g.Meta `path:"/instance/list" method:"get" tags:"审批实例" summary:"获取本租户全部审批台账"`
	sysin.InstanceListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.InstanceListModel `json:"list" dc:"数据列表"`
}

type DetailReq struct {
	g.Meta `path:"/instance/detail" method:"get" tags:"审批实例" summary:"获取审批实例详情"`
	sysin.InstanceDetailInp
}

type DetailRes struct {
	*sysin.InstanceDetailModel
}

type CancelReq struct {
	g.Meta `path:"/instance/cancel" method:"post" tags:"审批实例" summary:"撤回审批实例"`
	sysin.InstanceCancelInp
}

type CancelRes struct{}

type RecallReq struct {
	g.Meta `path:"/instance/recall" method:"post" tags:"审批实例" summary:"收回审批（含终态窗口期收回）"`
	sysin.InstanceRecallInp
}
type RecallRes struct{}

type UrgeReq struct {
	g.Meta `path:"/instance/urge" method:"post" tags:"审批实例" summary:"催办审批"`
	sysin.InstanceUrgeInp
}
type UrgeRes struct{}
