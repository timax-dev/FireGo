// Package sysin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sysin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"
)

// 业务审批事件类型常量（业务模块回调使用）。
const (
	BizApprovalEventApproved   = "approved"
	BizApprovalEventRejected   = "rejected"
	BizApprovalEventCanceled   = "canceled"
	BizApprovalEventNodePassed = "node_passed"
)

// BizApprovalFlowOption 租户启用审批流选项（供业务配置页下拉选择）。
type BizApprovalFlowOption struct {
	FlowKey     string `json:"flowKey"     dc:"流程唯一标识"`
	Name        string `json:"name"        dc:"流程名称"`
	Category    string `json:"category"    dc:"流程分类"`
	BizType     string `json:"bizType"     dc:"绑定的外部业务类型（为空表示通用/独立表单流程）"`
	HasForm     bool   `json:"hasForm"     dc:"是否配置了审批中心独立表单（外部业务模块应过滤掉独立表单流）"`
	Description string `json:"description" dc:"流程描述"`
}

// BizApprovalField 业务模块向审批中心声明的可路由/可展示业务变量字段。
type BizApprovalField struct {
	Name        string `json:"name"        dc:"流程变量名（条件表达式通过 msg.<name> 引用）"`
	Label       string `json:"label"       dc:"字段中文标题"`
	Type        string `json:"type"        dc:"字段类型：input/number/switch/select/date"`
	Description string `json:"description" dc:"字段说明"`
}

// BizApprovalModuleMeta 业务模块向审批中心注册的标准接入契约元数据。
// 任意垂直插件（CMS、合同、采购等）通过 service.RegisterBizApprovalModule 一次注册，
// 审批中心设计器/发起页/详情页即可自动发现其模块名称、可用路由变量与回调出口，无需修改审批模块代码。
type BizApprovalModuleMeta struct {
	BizType     string              `json:"bizType"     dc:"全局唯一业务类型标识，如 cms_article"`
	AddonName   string              `json:"addonName"   dc:"所属插件标识（用于运行期启停过滤，主模块留空）"`
	ModuleLabel string              `json:"moduleLabel" dc:"业务模块展示名称，如 政务CMS · 文章发布"`
	Description string              `json:"description" dc:"业务接入与审批流转说明"`
	JumpPath    string              `json:"jumpPath"    dc:"默认业务单据详情跳转路径"`
	Fields      []*BizApprovalField `json:"fields"      dc:"提交审批时透传的业务变量 Schema"`
	Events      []string            `json:"events"      dc:"支持回调处理的事件列表"`
	HasCallback bool                `json:"hasCallback" dc:"是否已注册标准事件回调处理器"`
}

// BizApprovalSubmitInp 业务模块发起审批入参。
type BizApprovalSubmitInp struct {
	BizType   string                 `json:"bizType"   dc:"业务类型，如 cms_article"`
	BizId     int64                  `json:"bizId"     dc:"业务主键ID"`
	BizTitle  string                 `json:"bizTitle"  dc:"单据标题"`
	FlowKey   string                 `json:"flowKey"   dc:"审批流标识"`
	Summary   string                 `json:"summary"   dc:"审批摘要"`
	JumpPath  string                 `json:"jumpPath"  dc:"前端业务详情跳转路径"`
	Variables map[string]interface{} `json:"variables" dc:"流程变量"`
}

// BizApprovalSubmitModel 发起审批返回。
type BizApprovalSubmitModel struct {
	InstanceId  string `json:"instanceId"  dc:"审批实例ID"`
	CurrentNode string `json:"currentNode" dc:"当前审批节点名称"`
	Status      string `json:"status"      dc:"实例状态"`
}

// BizApprovalCancelInp 业务模块撤回审批入参。
type BizApprovalCancelInp struct {
	BizType    string `json:"bizType"    dc:"业务类型"`
	BizId      int64  `json:"bizId"      dc:"业务主键ID"`
	InstanceId string `json:"instanceId" dc:"审批实例ID（优先按实例ID定位）"`
	Reason     string `json:"reason"     dc:"撤回原因"`
}

// BizApprovalStatusInp 业务模块查询审批状态入参（BizType+BizId 或 InstanceId 二选一）。
type BizApprovalStatusInp struct {
	BizType    string `json:"bizType"    dc:"业务类型"`
	BizId      int64  `json:"bizId"      dc:"业务主键ID"`
	InstanceId string `json:"instanceId" dc:"审批实例ID"`
}

// BizApprovalAttachment 审批意见附件条目（跨模块时间线展示）。
type BizApprovalAttachment struct {
	Id           int64       `json:"id"           dc:"附件ID"`
	InstanceId   string      `json:"instanceId"   dc:"实例ID"`
	TaskId       string      `json:"taskId"       dc:"任务ID"`
	NodeId       string      `json:"nodeId"       dc:"节点Key"`
	NodeName     string      `json:"nodeName"     dc:"节点名称"`
	Action       string      `json:"action"       dc:"动作"`
	UploaderId   int64       `json:"uploaderId"   dc:"上传人ID"`
	UploaderName string      `json:"uploaderName" dc:"上传人姓名"`
	FileName     string      `json:"fileName"     dc:"文件名"`
	FileUrl      string      `json:"fileUrl"      dc:"文件地址"`
	FileSize     int64       `json:"fileSize"     dc:"文件大小（字节）"`
	MimeType     string      `json:"mimeType"     dc:"MIME类型"`
	CreatedAt    *gtime.Time `json:"createdAt"    dc:"上传时间"`
}

// BizApprovalHistoryItem 审批历史记录条目。
type BizApprovalHistoryItem struct {
	TaskId       string                   `json:"taskId"       dc:"任务ID"`
	NodeKey      string                   `json:"nodeKey"      dc:"节点Key"`
	NodeName     string                   `json:"nodeName"     dc:"节点名称"`
	Assignee     string                   `json:"assignee"     dc:"办理人ID"`
	AssigneeName string                   `json:"assigneeName" dc:"办理人姓名"`
	Avatar       string                   `json:"avatar"       dc:"办理人头像"`
	Action       string                   `json:"action"       dc:"动作：approved/rejected/canceled/pending"`
	Comment      string                   `json:"comment"      dc:"审批意见"`
	Status       string                   `json:"status"       dc:"任务状态"`
	CreatedAt    *gtime.Time              `json:"createdAt"    dc:"创建时间"`
	EndedAt      *gtime.Time              `json:"endedAt"      dc:"办理时间"`
	Attachments  []*BizApprovalAttachment `json:"attachments"  dc:"审批意见附件"`
}

// BizApprovalStatusModel 审批状态与时间线。
type BizApprovalStatusModel struct {
	InstanceId  string                    `json:"instanceId"  dc:"审批实例ID"`
	BizType     string                    `json:"bizType"     dc:"业务类型"`
	BizId       int64                     `json:"bizId"       dc:"业务主键ID"`
	BizTitle    string                    `json:"bizTitle"    dc:"单据标题"`
	FlowKey     string                    `json:"flowKey"     dc:"流程Key"`
	FlowName    string                    `json:"flowName"    dc:"流程名称"`
	Status      string                    `json:"status"      dc:"实例状态"`
	CurrentNode string                    `json:"currentNode" dc:"当前节点名称"`
	JumpPath    string                    `json:"jumpPath"    dc:"业务详情跳转路径"`
	History     []*BizApprovalHistoryItem `json:"history"     dc:"审批历史时间线"`
}

// BizApprovalEvent 审批引擎事件（主模块回调业务模块时携带）。
type BizApprovalEvent struct {
	TenantId   int64                  `json:"tenantId"    dc:"租户ID"`
	BizType    string                 `json:"bizType"     dc:"业务类型"`
	BizId      int64                  `json:"bizId"       dc:"业务主键ID"`
	InstanceId string                 `json:"instanceId"  dc:"审批实例ID"`
	FlowKey    string                 `json:"flowKey"     dc:"流程Key"`
	FlowName   string                 `json:"flowName"    dc:"流程名称"`
	EventType  string                 `json:"eventType"   dc:"事件类型：approved/rejected/canceled/node_passed"`
	NodeKey    string                 `json:"nodeKey"     dc:"节点Key"`
	NodeName   string                 `json:"nodeName"    dc:"节点名称"`
	OperatorId int64                  `json:"operatorId"  dc:"操作人ID"`
	Operator   string                 `json:"operator"    dc:"操作人姓名"`
	Comment    string                 `json:"comment"     dc:"审批意见"`
	Status     string                 `json:"status"      dc:"业务/实例状态快照"`
	Variables  map[string]interface{} `json:"variables"   dc:"流程变量"`
	OccurredAt *gtime.Time            `json:"occurredAt"  dc:"事件发生时间"`
}

// BizApprovalTaskQuery 跨模块审批待办查询入参。
type BizApprovalTaskQuery struct {
	Page    int    `json:"page"    dc:"页码"`
	PerPage int    `json:"perPage" dc:"每页数量"`
	Keyword string `json:"keyword" dc:"关键字"`
}

// BizApprovalTaskItem 跨模块审批任务项（待办/已办视图）。
type BizApprovalTaskItem struct {
	TaskId     string `json:"taskId"     dc:"任务ID"`
	InstanceId string `json:"instanceId" dc:"实例ID"`
	NodeKey    string `json:"nodeKey"    dc:"节点Key"`
	NodeName   string `json:"nodeName"   dc:"节点名称"`
	BizType    string `json:"bizType"    dc:"业务类型"`
	BizId      int64  `json:"bizId"      dc:"业务ID"`
	BizTitle   string `json:"bizTitle"   dc:"单据标题"`
	FlowKey    string `json:"flowKey"    dc:"流程Key"`
	FlowName   string `json:"flowName"   dc:"流程名称"`
	Assignee   string `json:"assignee"   dc:"办理人ID"`
	Status     string `json:"status"     dc:"任务/实例状态"`
	Comment    string `json:"comment"    dc:"审批意见"`
}

// BizApprovalTaskActionInp 跨模块审批任务动作入参（同意/驳回）。
type BizApprovalTaskActionInp struct {
	TaskId  string `json:"taskId"  dc:"任务ID"`
	Comment string `json:"comment" dc:"审批意见"`
}

// BizApprovalTransferInp 跨模块审批任务转办入参。
type BizApprovalTransferInp struct {
	TaskId   string `json:"taskId"   dc:"任务ID"`
	ToUserId int64  `json:"toUserId" dc:"目标成员ID"`
	Reason   string `json:"reason"   dc:"转办理由"`
}

// ==================== 受控表单数据源注册中心 ====================

// FormDataSourceMeta 受控数据源元数据（供表单设计器下拉选择）。
type FormDataSourceMeta struct {
	Key         string `json:"key"         dc:"数据源唯一标识"`
	Label       string `json:"label"       dc:"数据源展示名"`
	Description string `json:"description" dc:"数据源说明"`
}

// FormDataSourceOption 受控数据源选项（支持树形 children 与附加信息）。
type FormDataSourceOption struct {
	Label    string                  `json:"label"    dc:"选项展示名"`
	Value    interface{}             `json:"value"    dc:"选项值"`
	Children []*FormDataSourceOption `json:"children,omitempty" dc:"子选项"`
	Extra    map[string]interface{}  `json:"extra,omitempty"    dc:"附加元数据"`
}

// FormDataSourceQueryInp 受控数据源查询入参（tenantId 由服务端从上下文提取，禁止客户端传入）。
type FormDataSourceQueryInp struct {
	Key     string                 `json:"key"     dc:"数据源标识"`
	Keyword string                 `json:"keyword" dc:"关键字过滤"`
	Params  map[string]interface{} `json:"params"  dc:"附加查询参数"`
}

// FormDataSourceResolver 受控数据源解析器：强制接收服务端提取的 tenantId。
type FormDataSourceResolver func(ctx context.Context, tenantId int64, keyword string, params map[string]interface{}) ([]*FormDataSourceOption, error)
