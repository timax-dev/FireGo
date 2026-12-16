package sysin

import (
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/engine"
	"hotgo/internal/model/input/form"
)

// ==================== 表单模板 ====================

type FormListInp struct {
	form.PageReq
	Keyword  string `json:"keyword"  dc:"关键字"`
	Status   int    `json:"status"   dc:"状态"`
	Category string `json:"category" dc:"分类"`
}

type FormListModel struct {
	Id          int64       `json:"id"          dc:"ID"`
	FormKey     string      `json:"formKey"     dc:"表单标识"`
	Name        string      `json:"name"        dc:"表单名称"`
	Category    string      `json:"category"    dc:"分类"`
	Description string      `json:"description" dc:"描述"`
	SchemaJson  string      `json:"schemaJson"  dc:"表单 Schema JSON"`
	Status      int         `json:"status"      dc:"状态"`
	Sort        int         `json:"sort"        dc:"排序"`
	CreatedAt   *gtime.Time `json:"createdAt"   dc:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   dc:"更新时间"`
}

type FormViewInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

type FormEditInp struct {
	Id          int64  `json:"id"          dc:"ID（大于0为编辑）"`
	FormKey     string `json:"formKey"     v:"required#表单标识不能为空" dc:"表单标识"`
	Name        string `json:"name"        v:"required#表单名称不能为空" dc:"表单名称"`
	Category    string `json:"category"    dc:"分类"`
	Description string `json:"description" dc:"描述"`
	SchemaJson  string `json:"schemaJson"  dc:"表单 Schema JSON"`
	Status      int    `json:"status"      dc:"状态"`
	Sort        int    `json:"sort"        dc:"排序"`
}

type FormStatusInp struct {
	Id     int64 `json:"id"     v:"required#ID不能为空" dc:"ID"`
	Status int   `json:"status" v:"required#状态不能为空" dc:"状态"`
}

type FormDeleteInp struct {
	Id int64 `json:"id" v:"required#ID不能为空" dc:"ID"`
}

type FormCopyInp struct {
	Id      int64  `json:"id"      v:"required#ID不能为空" dc:"源表单ID"`
	FormKey string `json:"formKey" dc:"新表单标识（可空自动生成）"`
	Name    string `json:"name"    dc:"新表单名称"`
}

type FormOptionsModel struct {
	List []*FormListModel `json:"list" dc:"表单模板选项"`
}

type FormExportModel struct {
	FormKey     string `json:"formKey"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	SchemaJson  string `json:"schemaJson"`
}

type FormImportInp struct {
	Data string `json:"data" v:"required#导入数据不能为空" dc:"导出 JSON 数据"`
}

// ==================== 流程设计 2.0 ====================

type FlowSaveInp struct {
	Id             int64              `json:"id"             dc:"ID（大于0为编辑）"`
	FlowKey        string             `json:"flowKey"        dc:"流程标识"`
	Name           string             `json:"name"           dc:"流程名称"`
	Category       string             `json:"category"       dc:"分类"`
	Description    string             `json:"description"    dc:"描述"`
	Icon           string             `json:"icon"           dc:"模板图标"`
	FormId         int64              `json:"formId"         dc:"关联表单模板ID"`
	FormSchemaJson string             `json:"formSchemaJson" dc:"表单 Schema JSON"`
	TreeJson       string             `json:"treeJson"       dc:"树形流程 JSON"`
	AdvancedJson   string             `json:"advancedJson"   dc:"流程高级设置 JSON"`
	Nodes          []*engine.NodeSpec `json:"nodes"          dc:"审批环节（1.0 兼容）"`
	Sort           int                `json:"sort"           dc:"排序"`
	Status         int                `json:"status"         dc:"状态"`
}

type FlowVersionsInp struct {
	FlowKey  string `json:"flowKey" v:"required#流程标识不能为空"`
	Page     int    `json:"page"`
	PerPage  int    `json:"perPage"`
	PageSize int    `json:"pageSize"`
}

type FlowVersionModel struct {
	Id        string      `json:"id"        dc:"流程定义ID"`
	FlowKey   string      `json:"flowKey"   dc:"流程标识"`
	Name      string      `json:"name"      dc:"流程名称"`
	Version   int32       `json:"version"   dc:"版本"`
	Status    string      `json:"status"    dc:"状态"`
	CreatedAt *gtime.Time `json:"createdAt" dc:"创建时间"`
	Icon      string      `json:"icon"      dc:"图标"`
}

type FlowVersionsModel struct {
	List       []*FlowVersionModel `json:"list"`
	TotalCount int64               `json:"totalCount"`
}

type FlowCopyInp struct {
	Id      int64  `json:"id"      v:"required#ID不能为空"`
	FlowKey string `json:"flowKey" dc:"新流程标识（可空自动生成）"`
	Name    string `json:"name"    dc:"新流程名称"`
}

type FlowExportModel struct {
	FlowKey        string `json:"flowKey"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	FormKey        string `json:"formKey"`
	FormSchemaJson string `json:"formSchemaJson"`
	TreeJson       string `json:"treeJson"`
	AdvancedJson   string `json:"advancedJson"`
	NodesJson      string `json:"nodesJson"`
	DslJson        string `json:"dslJson"`
}

type FlowImportInp struct {
	Data string `json:"data" v:"required#导入数据不能为空"`
}

// ==================== 发起申请 ====================

type ApplyTemplatesInp struct {
	Category string `json:"category" dc:"分类筛选"`
	Keyword  string `json:"keyword"  dc:"关键字"`
}

type ApplyTemplateModel struct {
	Id             int64  `json:"id"`
	FlowKey        string `json:"flowKey"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	FormId         int64  `json:"formId"`
	FormKey        string `json:"formKey"`
	FormSchemaJson string `json:"formSchemaJson"`
	TreeJson       string `json:"treeJson"`
}

type ApplyTemplateGroup struct {
	Category  string                `json:"category"`
	Label     string                `json:"label"`
	Templates []*ApplyTemplateModel `json:"templates"`
}

type ApplyTemplatesModel struct {
	Groups []*ApplyTemplateGroup `json:"groups"`
	List   []*ApplyTemplateModel `json:"list"`
}

type ApplyPreviewInp struct {
	FlowKey   string                 `json:"flowKey"   v:"required#流程标识不能为空"`
	Variables map[string]interface{} `json:"variables" dc:"表单变量"`
}

type ApplyPreviewModel struct {
	FlowKey  string                `json:"flowKey"`
	FlowName string                `json:"flowName"`
	Nodes    []*engine.PreviewNode `json:"nodes"`
}

type ApplySaveDraftInp struct {
	InstanceId string                 `json:"instanceId" dc:"已有草稿实例ID（更新草稿）"`
	FlowKey    string                 `json:"flowKey"    dc:"流程标识"`
	Variables  map[string]interface{} `json:"variables"  dc:"表单变量"`
}

type ApplySaveDraftModel struct {
	InstanceId string `json:"instanceId"`
	Status     string `json:"status"`
}

type ApplySubmitInp struct {
	InstanceId string                 `json:"instanceId" dc:"已有草稿实例ID（激活草稿）"`
	FlowKey    string                 `json:"flowKey"    dc:"流程标识"`
	Variables  map[string]interface{} `json:"variables"  dc:"表单变量"`
}

type ApplySubmitModel struct {
	InstanceId  string `json:"instanceId"`
	Status      string `json:"status"`
	CurrentNode string `json:"currentNode"`
}

// ==================== 收件箱工作台 ====================

type InboxInp struct {
	form.PageReq
	Tab           string `json:"tab"           dc:"todo|done|my|cc"`
	Bucket        string `json:"bucket"        dc:"状态桶"`
	Keyword       string `json:"keyword"       dc:"关键字"`
	ClaimableOnly bool   `json:"claimableOnly" dc:"仅看待签收"`
	OverdueOnly   bool   `json:"overdueOnly"   dc:"仅看超48h滞留"`
}

type InboxItemModel struct {
	InstanceId     string                 `json:"instanceId"`
	Title          string                 `json:"title"`
	BizType        string                 `json:"bizType"`
	BizId          int64                  `json:"bizId"`
	BizTitle       string                 `json:"bizTitle"`
	Summary        string                 `json:"summary"`
	FlowKey        string                 `json:"flowKey"`
	FlowName       string                 `json:"flowName"`
	InstanceStatus string                 `json:"instanceStatus" dc:"引擎原始状态"`
	Status         string                 `json:"status"         dc:"归一化状态"`
	EndReason      string                 `json:"endReason"`
	SubmitterId    int64                  `json:"submitterId"`
	SubmitterName  string                 `json:"submitterName"`
	CurrentNode    string                 `json:"currentNode"`
	TaskId         string                 `json:"taskId"`
	TaskName       string                 `json:"taskName"`
	TaskStatus     string                 `json:"taskStatus"`
	NeedsClaim     bool                   `json:"needsClaim"`
	Overdue        bool                   `json:"overdue"`
	JumpPath       string                 `json:"jumpPath"`
	FormData       map[string]interface{} `json:"formData"`
	CreatedAt      *gtime.Time            `json:"createdAt"`
	UpdatedAt      *gtime.Time            `json:"updatedAt"`
}

type BucketsModel struct {
	TodoCount          int64            `json:"todoCount"`
	ActiveCount        int64            `json:"activeCount"`
	DoneCount          int64            `json:"doneCount"`
	CcCount            int64            `json:"ccCount"`
	MyApplicationCount int64            `json:"myApplicationCount"`
	OverdueCount       int64            `json:"overdueCount"`
	ClaimableCount     int64            `json:"claimableCount"`
	MyBuckets          map[string]int64 `json:"myBuckets"`
	DoneBuckets        map[string]int64 `json:"doneBuckets"`
}

type TaskClaimInp struct {
	TaskId string `json:"taskId" v:"required#任务ID不能为空"`
}

type TaskDelegateInp struct {
	TaskId   string `json:"taskId"   v:"required#任务ID不能为空"`
	ToUserId int64  `json:"toUserId" v:"required#目标成员不能为空"`
	Reason   string `json:"reason"`
}

type TaskResolveInp struct {
	TaskId string `json:"taskId" v:"required#任务ID不能为空"`
}

type TaskReturnInp struct {
	TaskId           string `json:"taskId"           v:"required#任务ID不能为空"`
	TargetActivityId string `json:"targetActivityId" v:"required#目标节点不能为空"`
	Reason           string `json:"reason"`
}

type TaskAddSignInp struct {
	TaskId  string  `json:"taskId"  v:"required#任务ID不能为空"`
	UserIds []int64 `json:"userIds" v:"required#加签成员不能为空"`
	Reason  string  `json:"reason"`
}

type TaskReduceSignInp struct {
	TaskId  string  `json:"taskId"  v:"required#任务ID不能为空"`
	UserIds []int64 `json:"userIds" v:"required#减签成员不能为空"`
	Reason  string  `json:"reason"`
}

type TaskBatchInp struct {
	TaskIds []string `json:"taskIds" v:"required#任务ID不能为空"`
	Comment string   `json:"comment"`
}

type TaskBatchFailed struct {
	TaskId string `json:"taskId"`
	Error  string `json:"error"`
}

type TaskBatchResultModel struct {
	SuccessCount int                `json:"successCount"`
	FailedCount  int                `json:"failedCount"`
	Failed       []*TaskBatchFailed `json:"failed"`
}

type TaskCommentModel struct {
	Id        string      `json:"id"`
	TaskId    string      `json:"taskId"`
	UserId    string      `json:"userId"`
	UserName  string      `json:"userName"`
	Content   string      `json:"content"`
	CreatedAt *gtime.Time `json:"createdAt"`
}

type TaskCommentListInp struct {
	TaskId string `json:"taskId" v:"required#任务ID不能为空"`
}

type TaskCommentAddInp struct {
	TaskId  string `json:"taskId"  v:"required#任务ID不能为空"`
	Content string `json:"content" v:"required#评论内容不能为空"`
}

// ==================== 实例动作 ====================

type InstanceRecallInp struct {
	InstanceId string `json:"instanceId" v:"required#实例ID不能为空"`
	Reason     string `json:"reason"`
}

type InstanceUrgeInp struct {
	InstanceId string `json:"instanceId" v:"required#实例ID不能为空"`
	Message    string `json:"message"`
}

// ==================== 审批统计 ====================

type StatsOverviewInp struct {
	Range     string `json:"range"     dc:"today|week|month|quarter|year|custom"`
	StartDate string `json:"startDate" dc:"yyyy-MM-dd"`
	EndDate   string `json:"endDate"   dc:"yyyy-MM-dd"`
}

type StatsOverviewModel struct {
	Range              string                   `json:"range"`
	StartDate          string                   `json:"startDate"`
	EndDate            string                   `json:"endDate"`
	TodoCount          int64                    `json:"todoCount"`
	DoneCount          int64                    `json:"doneCount"`
	CcCount            int64                    `json:"ccCount"`
	MyApplicationCount int64                    `json:"myApplicationCount"`
	TotalCount         int64                    `json:"totalCount"`
	ApplicationInRange int64                    `json:"applicationInRange"`
	FilteredCount      int64                    `json:"filteredCount"`
	TodayCompleted     int64                    `json:"todayCompleted"`
	WeekCompleted      int64                    `json:"weekCompleted"`
	MonthCompleted     int64                    `json:"monthCompleted"`
	TrendData          []map[string]interface{} `json:"trendData"`
	TypeDistribution   []map[string]interface{} `json:"typeDistribution"`
	AvgDuration        int64                    `json:"avgDuration"`
	MinDuration        int64                    `json:"minDuration"`
	MaxDuration        int64                    `json:"maxDuration"`
	OvertimeCount      int64                    `json:"overtimeCount"`
	OvertimeRate       float64                  `json:"overtimeRate"`
	RejectedCount      int64                    `json:"rejectedCount"`
	RejectionRate      float64                  `json:"rejectionRate"`
}

type StatsExportModel struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

// ==================== 离岗代审 ====================

type DelegateListInp struct {
	form.PageReq
	Status   int    `json:"status"`
	Keyword  string `json:"keyword"`
	OnlyMine bool   `json:"onlyMine"`
}

type DelegateListModel struct {
	Id               int64       `json:"id"`
	DelegatorId      int64       `json:"delegatorId"`
	DelegatorName    string      `json:"delegatorName"`
	DelegateeId      int64       `json:"delegateeId"`
	DelegateeName    string      `json:"delegateeName"`
	StartTime        *gtime.Time `json:"startTime"`
	EndTime          *gtime.Time `json:"endTime"`
	TransferExisting bool        `json:"transferExisting"`
	Source           string      `json:"source"`
	Status           int         `json:"status"`
	Remark           string      `json:"remark"`
	CreatedAt        *gtime.Time `json:"createdAt"`
	UpdatedAt        *gtime.Time `json:"updatedAt"`
}

type DelegateEditInp struct {
	Id               int64       `json:"id"`
	DelegatorId      int64       `json:"delegatorId"`
	DelegateeId      int64       `json:"delegateeId" v:"required#代理人不能为空"`
	StartTime        *gtime.Time `json:"startTime"`
	EndTime          *gtime.Time `json:"endTime"`
	TransferExisting bool        `json:"transferExisting"`
	Remark           string      `json:"remark"`
}

type DelegateActionInp struct {
	Id int64 `json:"id" v:"required#规则ID不能为空"`
}

type DelegateTransferResult struct {
	Transferred int `json:"transferred"`
}

// ==================== 流程监控 ====================

type MonitorInstanceListInp struct {
	form.PageReq
	InstanceId string `json:"instanceId"`
	Keyword    string `json:"keyword"`
	FlowKey    string `json:"flowKey"`
	ProcessId  string `json:"processId"`
	Status     string `json:"status"`
}

type MonitorInstanceModel struct {
	InstanceId      string      `json:"instanceId"`
	ProcessId       string      `json:"processId"`
	FlowKey         string      `json:"flowKey"`
	FlowName        string      `json:"flowName"`
	Name            string      `json:"name"`
	BusinessKey     string      `json:"businessKey"`
	Status          string      `json:"status"`
	EndReason       string      `json:"endReason"`
	StartUserId     string      `json:"startUserId"`
	StartUserName   string      `json:"startUserName"`
	CurrentActivity string      `json:"currentActivity"`
	TenantId        string      `json:"tenantId"`
	CreatedAt       *gtime.Time `json:"createdAt"`
	UpdatedAt       *gtime.Time `json:"updatedAt"`
}

type MonitorActionInp struct {
	InstanceId string `json:"instanceId" v:"required#实例ID不能为空"`
	Reason     string `json:"reason"`
}

type MonitorVariablesInp struct {
	InstanceId string                 `json:"instanceId" v:"required#实例ID不能为空"`
	Variables  map[string]interface{} `json:"variables"`
}

type MonitorVariablesModel struct {
	InstanceId string                 `json:"instanceId"`
	Variables  map[string]interface{} `json:"variables"`
}

type MonitorTaskListInp struct {
	form.PageReq
	Tab     string `json:"tab"     dc:"all|overdue|unassigned"`
	Keyword string `json:"keyword"`
	FlowKey string `json:"flowKey"`
}

type MonitorTaskModel struct {
	TaskId       string      `json:"taskId"`
	InstanceId   string      `json:"instanceId"`
	FlowKey      string      `json:"flowKey"`
	FlowName     string      `json:"flowName"`
	NodeKey      string      `json:"nodeKey"`
	NodeName     string      `json:"nodeName"`
	TaskType     string      `json:"taskType"`
	TaskStatus   string      `json:"taskStatus"`
	Assignee     string      `json:"assignee"`
	AssigneeName string      `json:"assigneeName"`
	ClaimedAt    *gtime.Time `json:"claimedAt"`
	DueDate      *gtime.Time `json:"dueDate"`
	Overdue      bool        `json:"overdue"`
	CreatedAt    *gtime.Time `json:"createdAt"`
}

type MonitorReassignInp struct {
	TaskId      string `json:"taskId"      v:"required#任务ID不能为空"`
	NewAssignee int64  `json:"newAssignee" v:"required#目标成员不能为空"`
	Reason      string `json:"reason"`
}

type MonitorAssignInp struct {
	TaskId   string `json:"taskId"   v:"required#任务ID不能为空"`
	Assignee int64  `json:"assignee" v:"required#目标成员不能为空"`
}

type MonitorProxyAuditInp struct {
	TaskId   string `json:"taskId"   v:"required#任务ID不能为空"`
	Approved bool   `json:"approved"`
	Reason   string `json:"reason"   v:"required#代审理由不能为空"`
}

type MonitorBacklogModel struct {
	List []*MonitorBacklogItem `json:"list"`
}

type MonitorBacklogItem struct {
	ProcessDefId string `json:"processDefId"`
	ProcessName  string `json:"processName"`
	ActiveCount  int64  `json:"activeCount"`
}
