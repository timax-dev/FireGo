// Package sysin 审批中心入参出参模型。
package sysin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/engine"
	"hotgo/internal/model"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
)

// ==================== 流程定义 ====================

type FlowListInp struct {
	form.PageReq
	Keyword  string `json:"keyword"  dc:"关键字"`
	Status   int    `json:"status"   dc:"状态"`
	Category string `json:"category" dc:"分类"`
}

func (in *FlowListInp) Filter(ctx context.Context) error { return nil }

type FlowListModel struct {
	Id             int64       `json:"id"             dc:"ID"`
	FlowKey        string      `json:"flowKey"        dc:"流程标识"`
	Name           string      `json:"name"           dc:"流程名称"`
	Category       string      `json:"category"       dc:"分类"`
	CategoryName   string      `json:"categoryName"   dc:"分类名称"`
	Description    string      `json:"description"    dc:"描述"`
	NodesJson      string      `json:"nodesJson"      dc:"审批环节配置"`
	DslJson        string      `json:"dslJson"        dc:"编译后的 DSL"`
	TreeJson       string      `json:"treeJson"       dc:"树形流程 JSON"`
	AdvancedJson   string      `json:"advancedJson"   dc:"流程高级设置 JSON"`
	FormSchemaJson string      `json:"formSchemaJson" dc:"表单 Schema JSON"`
	Icon           string      `json:"icon"           dc:"模板图标"`
	FormId         int64       `json:"formId"         dc:"关联表单模板ID"`
	PublishStatus  string      `json:"publishStatus"  dc:"发布状态"`
	Version        int         `json:"version"        dc:"版本"`
	Status         int         `json:"status"         dc:"状态"`
	Sort           int         `json:"sort"           dc:"排序"`
	InstanceCount  int         `json:"instanceCount"  dc:"历史总审批单数"`
	ActiveCount    int         `json:"activeCount"    dc:"在途审批单数（active/suspended/draft）"`
	CreatedAt      *gtime.Time `json:"createdAt"      dc:"创建时间"`
	UpdatedAt      *gtime.Time `json:"updatedAt"      dc:"更新时间"`
}

type FlowViewInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *FlowViewInp) Filter(ctx context.Context) error { return nil }

type FlowViewModel = FlowListModel

type FlowEditInp struct {
	Id             int64              `json:"id"             dc:"ID（大于0为编辑）"`
	FlowKey        string             `json:"flowKey"        v:"required#流程标识不能为空" dc:"流程标识"`
	Name           string             `json:"name"           v:"required#流程名称不能为空" dc:"流程名称"`
	Category       string             `json:"category"       dc:"分类"`
	Description    string             `json:"description"    dc:"描述"`
	Icon           string             `json:"icon"           dc:"模板图标"`
	FormId         int64              `json:"formId"         dc:"关联表单模板ID"`
	FormSchemaJson string             `json:"formSchemaJson" dc:"表单 Schema JSON"`
	TreeJson       string             `json:"treeJson"       dc:"树形流程 JSON"`
	AdvancedJson   string             `json:"advancedJson"   dc:"流程高级设置 JSON"`
	Nodes          []*engine.NodeSpec `json:"nodes"          dc:"审批环节（1.0 兼容）"`
	PublishStatus  string             `json:"publishStatus"  dc:"发布状态"`
	Status         int                `json:"status"         dc:"状态"`
	Sort           int                `json:"sort"           dc:"排序"`
}

func (in *FlowEditInp) Filter(ctx context.Context) error { return nil }

type FlowStatusInp struct {
	Id     int64 `json:"id"     v:"required#ID不能为空" dc:"ID"`
	Status int   `json:"status" v:"required#状态不能为空" dc:"状态"`
}

func (in *FlowStatusInp) Filter(ctx context.Context) error { return nil }

type FlowDeleteInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

func (in *FlowDeleteInp) Filter(ctx context.Context) error { return nil }

type FlowOptionsInp struct {
	Category string `json:"category" dc:"分类"`
}

func (in *FlowOptionsInp) Filter(ctx context.Context) error { return nil }

type FlowOptionsModel struct {
	List []*sysin.BizApprovalFlowOption `json:"list" dc:"流程选项"`
}

type ApproverUserModel struct {
	Id       int64  `json:"id"       dc:"成员ID"`
	Name     string `json:"name"     dc:"姓名"`
	Username string `json:"username" dc:"账号"`
	Avatar   string `json:"avatar"   dc:"头像"`
	RoleId   int64  `json:"roleId"   dc:"角色ID"`
	DeptId   int64  `json:"deptId"   dc:"部门ID"`
}

type ApproverRoleModel struct {
	Id   int64  `json:"id"   dc:"角色ID"`
	Name string `json:"name" dc:"角色名称"`
	Key  string `json:"key"  dc:"角色标识"`
}

type ApproverDeptModel struct {
	Id   int64  `json:"id"   dc:"部门ID"`
	Pid  int64  `json:"pid"  dc:"父部门ID"`
	Name string `json:"name" dc:"部门名称"`
}

type ApproverDictModel struct {
	Key     string          `json:"key"     dc:"字典标识"`
	Label   string          `json:"label"   dc:"字典名称"`
	Options []*model.Option `json:"options" dc:"字典选项"`
}

type ApproverOptionsModel struct {
	Users      []*ApproverUserModel           `json:"users"      dc:"可选审批人"`
	Roles      []*ApproverRoleModel           `json:"roles"      dc:"可选审批角色"`
	Depts      []*ApproverDeptModel           `json:"depts"      dc:"可选审批部门"`
	Dicts      []*ApproverDictModel           `json:"dicts"      dc:"系统字典列表"`
	BizModules []*sysin.BizApprovalModuleMeta `json:"bizModules" dc:"已注册的外部业务接入模块列表"`
}

type TransferOptionsModel struct {
	Users []*ApproverUserModel `json:"users" dc:"可转办成员"`
}

// ==================== 审批任务 ====================

type TaskListInp struct {
	form.PageReq
	Keyword string `json:"keyword" dc:"关键字"`
	Status  string `json:"status"  dc:"实例状态"`
}

func (in *TaskListInp) Filter(ctx context.Context) error { return nil }

type TaskListModel struct {
	TaskId         string      `json:"taskId"         dc:"任务ID"`
	InstanceId     string      `json:"instanceId"     dc:"实例ID"`
	NodeKey        string      `json:"nodeKey"        dc:"节点Key"`
	NodeName       string      `json:"nodeName"       dc:"节点名称"`
	BizType        string      `json:"bizType"        dc:"业务类型"`
	BizId          int64       `json:"bizId"          dc:"业务ID"`
	BizTitle       string      `json:"bizTitle"       dc:"单据标题"`
	Summary        string      `json:"summary"        dc:"摘要"`
	FlowKey        string      `json:"flowKey"        dc:"流程Key"`
	FlowName       string      `json:"flowName"       dc:"流程名称"`
	InstanceStatus string      `json:"instanceStatus" dc:"实例状态"`
	TaskStatus     string      `json:"taskStatus"     dc:"任务状态"`
	Assignee       string      `json:"assignee"       dc:"办理人ID"`
	AssigneeName   string      `json:"assigneeName"   dc:"办理人姓名"`
	Comment        string      `json:"comment"        dc:"审批意见"`
	SubmittedAt    *gtime.Time `json:"submittedAt"    dc:"发起时间"`
	CreatedAt      *gtime.Time `json:"createdAt"      dc:"任务创建时间"`
	EndedAt        *gtime.Time `json:"endedAt"        dc:"办理时间"`
}

// TaskAttachmentInp 审批动作附带的意见附件入参。
type TaskAttachmentInp struct {
	FileName string `json:"fileName" dc:"文件名"`
	FileUrl  string `json:"fileUrl"  dc:"文件地址（本站相对路径或 http(s) URL）"`
	FileSize int64  `json:"fileSize" dc:"文件大小（字节）"`
	MimeType string `json:"mimeType" dc:"MIME 类型"`
}

type TaskApproveInp struct {
	TaskId      string              `json:"taskId"      v:"required#任务ID不能为空" dc:"任务ID"`
	Comment     string              `json:"comment"     dc:"审批意见"`
	Attachments []TaskAttachmentInp `json:"attachments" dc:"审批意见附件"`
}

func (in *TaskApproveInp) Filter(ctx context.Context) error { return nil }

type TaskRejectInp struct {
	TaskId      string              `json:"taskId"      v:"required#任务ID不能为空" dc:"任务ID"`
	Comment     string              `json:"comment"     v:"required#驳回意见不能为空" dc:"驳回意见"`
	Attachments []TaskAttachmentInp `json:"attachments" dc:"驳回意见附件"`
}

func (in *TaskRejectInp) Filter(ctx context.Context) error { return nil }

type TaskTransferInp struct {
	TaskId      string              `json:"taskId"      v:"required#任务ID不能为空" dc:"任务ID"`
	ToUserId    int64               `json:"toUserId"    v:"required#目标成员不能为空" dc:"目标成员ID"`
	Reason      string              `json:"reason"      dc:"转办理由"`
	Attachments []TaskAttachmentInp `json:"attachments" dc:"转办说明附件"`
}

func (in *TaskTransferInp) Filter(ctx context.Context) error { return nil }

// ==================== 审批实例 ====================

type InstanceListInp struct {
	form.PageReq
	Keyword string `json:"keyword" dc:"关键字"`
	Status  string `json:"status"  dc:"状态"`
	BizType string `json:"bizType" dc:"业务类型"`
	FlowKey string `json:"flowKey" dc:"流程Key"`
}

func (in *InstanceListInp) Filter(ctx context.Context) error { return nil }

type InstanceListModel struct {
	Id            int64       `json:"id"            dc:"台账ID"`
	InstanceId    string      `json:"instanceId"    dc:"实例ID"`
	FlowKey       string      `json:"flowKey"       dc:"流程Key"`
	FlowName      string      `json:"flowName"      dc:"流程名称"`
	BizType       string      `json:"bizType"       dc:"业务类型"`
	BizId         int64       `json:"bizId"         dc:"业务ID"`
	BizTitle      string      `json:"bizTitle"      dc:"单据标题"`
	Summary       string      `json:"summary"       dc:"摘要"`
	JumpPath      string      `json:"jumpPath"      dc:"业务跳转路径"`
	SubmitterId   int64       `json:"submitterId"   dc:"发起人ID"`
	SubmitterName string      `json:"submitterName" dc:"发起人姓名"`
	CurrentNode   string      `json:"currentNode"   dc:"当前节点"`
	Status        string      `json:"status"        dc:"状态"`
	LastComment   string      `json:"lastComment"   dc:"最近审批意见"`
	FinishedAt    *gtime.Time `json:"finishedAt"    dc:"完成时间"`
	CreatedAt     *gtime.Time `json:"createdAt"     dc:"发起时间"`
	UpdatedAt     *gtime.Time `json:"updatedAt"     dc:"更新时间"`
}

type InstanceDetailInp struct {
	InstanceId string `json:"instanceId" v:"required#实例ID不能为空" dc:"实例ID"`
}

func (in *InstanceDetailInp) Filter(ctx context.Context) error { return nil }

type InstanceNodeProgress struct {
	NodeKey  string `json:"nodeKey"   dc:"节点Key"`
	NodeName string `json:"nodeName"  dc:"节点名称"`
	SignMode int    `json:"signMode"  dc:"审批方式"`
	Status   string `json:"status"    dc:"状态：pending/current/approved/rejected"`
}

type InstanceDetailModel struct {
	InstanceListModel
	BizTypeLabel            string                               `json:"bizTypeLabel"            dc:"业务模块展示名称（优先取标准注册元数据）"`
	ActionableTaskId        string                               `json:"actionableTaskId"        dc:"当前用户可处理的任务ID（含已分配与角色候选池待认领任务）"`
	Nodes                   []*InstanceNodeProgress              `json:"nodes"                   dc:"节点进度"`
	History                 []*sysin.BizApprovalHistoryItem      `json:"history"                 dc:"审批历史时间线"`
	EngineDetail            interface{}                          `json:"engineDetail"            dc:"gflow-engine 原生实例详情"`
	ActionPermissions       map[string]interface{}               `json:"actionPermissions"       dc:"当前用户可执行动作权限"`
	ReturnableNodes         interface{}                          `json:"returnableNodes"         dc:"可回退节点"`
	CurrentUserActivityTask interface{}                          `json:"currentUserActivityTask" dc:"当前用户活动任务"`
	FormSchemaJson          string                               `json:"formSchemaJson"          dc:"表单 Schema JSON"`
	Variables               map[string]interface{}               `json:"variables"               dc:"流程变量/表单数据"`
	Upcoming                interface{}                          `json:"upcoming"                dc:"后续待审节点预测"`
	Comments                []*TaskCommentModel                  `json:"comments"                dc:"任务评论列表"`
	DelegateSource          string                               `json:"delegateSource"          dc:"离岗代审来源提示"`
	FallbackNotice          string                               `json:"fallbackNotice"          dc:"空审批人兜底留痕提示"`
	Attachments             []*TaskAttachmentModel               `json:"attachments"             dc:"审批意见附件列表"`
	FormSnapshots           []*FormSnapshotModel                 `json:"formSnapshots"           dc:"表单历史快照（按版本倒序）"`
	CanResubmit             bool                                 `json:"canResubmit"             dc:"当前用户是否可修改并重新提交"`
	FlowStatus              int                                  `json:"flowStatus"              dc:"流程定义状态：1启用 2已停用"`
	TreeJson                string                               `json:"treeJson"                dc:"流程树形配置 JSON（只读运行时）"`
	NodeRuntimeStates       map[string]*InstanceNodeRuntimeState `json:"nodeRuntimeStates" dc:"各节点实时运行态"`
	MatchedBranchKeys       []string                             `json:"matchedBranchKeys"       dc:"已实际走过的条件分支 key 列表"`
}

type InstanceNodeRuntimeState struct {
	Status      string                       `json:"status"      dc:"current/completed/rejected/pending"`
	Assignees   []string                     `json:"assignees"   dc:"当前待办人姓名列表"`
	StayMinutes int64                        `json:"stayMinutes" dc:"当前进行中节点停留分钟数"`
	Records     []*InstanceNodeRuntimeRecord `json:"records"     dc:"节点办理记录"`
}

type InstanceNodeRuntimeRecord struct {
	TaskId   string      `json:"taskId"   dc:"任务ID"`
	UserId   string      `json:"userId"   dc:"办理人ID"`
	UserName string      `json:"userName" dc:"办理人姓名"`
	Action   string      `json:"action"   dc:"动作：approved/rejected/pending/canceled"`
	Time     *gtime.Time `json:"time"     dc:"办理时间"`
	Comment  string      `json:"comment"  dc:"意见摘要"`
}

type InstanceCancelInp struct {
	InstanceId string `json:"instanceId" v:"required#实例ID不能为空" dc:"实例ID"`
	Reason     string `json:"reason"     dc:"撤回原因"`
}

func (in *InstanceCancelInp) Filter(ctx context.Context) error { return nil }
