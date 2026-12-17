// Package consts 审批中心插件常量与字典枚举。
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("approvalFlowStatus", "审批流状态选项", ApprovalFlowStatusOptions)
	dict.RegisterEnums("approvalInstanceStatus", "审批实例状态选项", ApprovalInstanceStatusOptions)
	dict.RegisterEnums("approvalSignMode", "审批方式选项", ApprovalApproveModeOptions)
	dict.RegisterEnums("approvalApproveMode", "审批方式选项", ApprovalApproveModeOptions)
	dict.RegisterEnums("approvalBizType", "审批业务类型选项", ApprovalBizTypeOptions)
	dict.RegisterEnums("approvalApproverType", "审批人类型选项", ApprovalApproverTypeOptions)
	dict.RegisterEnums("approvalTaskStatus", "审批任务状态选项", ApprovalTaskStatusOptions)
	dict.RegisterEnums("approvalNodeStatus", "审批节点状态选项", ApprovalNodeStatusOptions)
	dict.RegisterEnums("approvalSelfApproval", "自审策略选项", ApprovalSelfApprovalOptions)
	dict.RegisterEnums("approvalEmptyPolicy", "审批人为空兜底策略选项", ApprovalEmptyPolicyOptions)
	dict.RegisterEnums("approvalRejectStrategy", "驳回策略选项", ApprovalRejectStrategyOptions)
	dict.RegisterEnums("approvalCategory", "审批分类选项", ApprovalCategoryOptions)
	dict.RegisterEnums("approvalDelegateStatus", "离岗代审状态选项", ApprovalDelegateStatusOptions)
	dict.RegisterEnums("approvalFormStatus", "表单模板状态选项", ApprovalFlowStatusOptions)
	dict.RegisterEnums("approvalPublishStatus", "流程发布状态选项", ApprovalPublishStatusOptions)
	dict.RegisterEnums("approvalExpenseType", "报销类型选项", ApprovalExpenseTypeOptions)
}

// 流程定义状态
const (
	FlowStatusEnabled  = 1
	FlowStatusDisabled = 2
)

// ApprovalFlowStatusOptions 流程定义状态选项
var ApprovalFlowStatusOptions = []*model.Option{
	dict.GenSuccessOption(FlowStatusEnabled, "启用"),
	dict.GenWarningOption(FlowStatusDisabled, "停用"),
}

// 流程发布状态
const (
	PublishStatusDraft     = "draft"
	PublishStatusPublished = "published"
)

// ApprovalPublishStatusOptions 流程发布状态选项
var ApprovalPublishStatusOptions = []*model.Option{
	dict.GenInfoOption(PublishStatusDraft, "草稿"),
	dict.GenSuccessOption(PublishStatusPublished, "已发布"),
}

// 审批实例/业务记录状态
const (
	InstanceStatusActive   = "active"
	InstanceStatusApproved = "approved"
	InstanceStatusRejected = "rejected"
	InstanceStatusCanceled = "canceled"
)

// ApprovalInstanceStatusOptions 审批实例状态选项
var ApprovalInstanceStatusOptions = []*model.Option{
	dict.GenPrimaryOption(InstanceStatusActive, "审批中"),
	dict.GenSuccessOption(InstanceStatusApproved, "已通过"),
	dict.GenErrorOption(InstanceStatusRejected, "已驳回"),
	dict.GenInfoOption(InstanceStatusCanceled, "已撤回"),
}

// 审批方式（1.0 兼容常量：1 或签 2 会签）
const (
	ApprovalSignModeAny = 1 // 或签
	ApprovalSignModeAll = 2 // 会签
)

// 审批方式（2.0 字符串口径，与 gflow-engine approveMode 一致）
const (
	ApproveModeSingle     = "single"
	ApproveModeAny        = "any"
	ApproveModeAll        = "all"
	ApproveModeSequential = "sequential"
	ApproveModeVote       = "vote"
)

// ApprovalApproveModeOptions 审批方式选项（完整 5 种）
var ApprovalApproveModeOptions = []*model.Option{
	dict.GenPrimaryOption(ApproveModeSingle, "单人审批"),
	dict.GenPrimaryOption(ApproveModeAny, "或签"),
	dict.GenInfoOption(ApproveModeAll, "会签"),
	dict.GenInfoOption(ApproveModeSequential, "顺序审批"),
	dict.GenWarningOption(ApproveModeVote, "票签"),
}

// ApprovalSignModeOptions 审批方式选项（旧名保留，口径同步 2.0）
var ApprovalSignModeOptions = ApprovalApproveModeOptions

// 审批业务类型
const (
	BizTypeCmsArticle   = "cms_article"
	BizTypeApprovalForm = "approval_form"
)

// ApprovalBizTypeOptions 审批业务类型选项
var ApprovalBizTypeOptions = []*model.Option{
	dict.GenPrimaryOption(BizTypeCmsArticle, "政务文章发布"),
	dict.GenInfoOption(BizTypeApprovalForm, "独立表单申请"),
}

// 表名与字段常量（避免业务代码散落硬编码字段名）。
const (
	TableFlowDef           = "hg_approval_flow_def"
	TableBizRecord         = "hg_approval_biz_record"
	TableFormDef           = "hg_approval_form_def"
	TableCategory          = "hg_approval_category"
	TableDelegate          = "hg_approval_delegate_rule"
	TableUrgeLog           = "hg_approval_urge_log"
	TableTaskAttachment    = "hg_approval_task_attachment"
	TableFormSnapshot      = "hg_approval_form_snapshot"
	TableTimeoutLog        = "hg_approval_timeout_log"
	TableInstanceDeleteLog = "hg_approval_instance_delete_log"
)

// 审批实例/任务事件键
const (
	EventApproved   = "approved"
	EventRejected   = "rejected"
	EventCanceled   = "canceled"
	EventNodePassed = "node_passed"
)

// 审批人类型（完整 7 种，与 gflow-engine candidateType 一致）
const (
	ApproverTypeUser              = "user"
	ApproverTypeRole              = "role"
	ApproverTypeDept              = "dept"
	ApproverTypeManager           = "manager"
	ApproverTypeMultiLevelManager = "multiLevelManager"
	ApproverTypeInitiatorSelect   = "initiatorSelect"
	ApproverTypeInitiatorSelf     = "initiatorSelf"
)

// ApprovalApproverTypeOptions 审批人类型选项
var ApprovalApproverTypeOptions = []*model.Option{
	dict.GenPrimaryOption(ApproverTypeUser, "指定成员"),
	dict.GenInfoOption(ApproverTypeRole, "指定角色"),
	dict.GenInfoOption(ApproverTypeDept, "指定部门"),
	dict.GenPrimaryOption(ApproverTypeManager, "直接主管"),
	dict.GenInfoOption(ApproverTypeMultiLevelManager, "多级主管"),
	dict.GenWarningOption(ApproverTypeInitiatorSelect, "发起人自选"),
	dict.GenDefaultOption(ApproverTypeInitiatorSelf, "发起人自己"),
}

// 自审策略
const (
	SelfApprovalNone                  = "none"
	SelfApprovalSkip                  = "skip"
	SelfApprovalAutoApprove           = "autoApprove"
	SelfApprovalDelegateToManager     = "delegateToManager"
	SelfApprovalDelegateToDeptManager = "delegateToDeptManager"
)

// ApprovalSelfApprovalOptions 自审策略选项
var ApprovalSelfApprovalOptions = []*model.Option{
	dict.GenDefaultOption(SelfApprovalNone, "不做自审过滤"),
	dict.GenInfoOption(SelfApprovalSkip, "跳过发起人"),
	dict.GenSuccessOption(SelfApprovalAutoApprove, "自动通过"),
	dict.GenPrimaryOption(SelfApprovalDelegateToManager, "转交直接主管"),
	dict.GenPrimaryOption(SelfApprovalDelegateToDeptManager, "转交部门负责人"),
}

// 审批人为空兜底策略
const (
	EmptyPolicyTenantAdmin = "tenant_admin"
	EmptyPolicyAutoApprove = "auto_approve"
	EmptyPolicyPark        = "park"
)

// ApprovalEmptyPolicyOptions 审批人为空兜底策略选项
var ApprovalEmptyPolicyOptions = []*model.Option{
	dict.GenPrimaryOption(EmptyPolicyTenantAdmin, "转交租户管理员"),
	dict.GenSuccessOption(EmptyPolicyAutoApprove, "自动通过"),
	dict.GenWarningOption(EmptyPolicyPark, "挂起待指派"),
}

// 驳回策略
const (
	RejectStrategyTerminate = "terminate"
	RejectStrategyToStarter = "toStarter"
	RejectStrategyToPrev    = "toPrev"
	RejectStrategyToNode    = "toNode"
)

// ApprovalRejectStrategyOptions 驳回策略选项
var ApprovalRejectStrategyOptions = []*model.Option{
	dict.GenErrorOption(RejectStrategyTerminate, "终止流程"),
	dict.GenWarningOption(RejectStrategyToStarter, "退回发起人"),
	dict.GenInfoOption(RejectStrategyToPrev, "退回上一节点"),
	dict.GenInfoOption(RejectStrategyToNode, "退回指定节点"),
}

// 审批分类
const (
	CategoryGov     = "gov"
	CategoryAdmin   = "admin"
	CategoryHR      = "hr"
	CategoryFinance = "finance"
	CategoryOther   = "other"
)

// ApprovalCategoryOptions 审批分类选项
var ApprovalCategoryOptions = []*model.Option{
	dict.GenPrimaryOption(CategoryGov, "政务审批"),
	dict.GenInfoOption(CategoryAdmin, "行政审批"),
	dict.GenPrimaryOption(CategoryHR, "人事审批"),
	dict.GenWarningOption(CategoryFinance, "财务审批"),
	dict.GenDefaultOption(CategoryOther, "其他"),
}

// 离岗代审状态
const (
	DelegateStatusActive = 1
	DelegateStatusEnded  = 2
)

// ApprovalDelegateStatusOptions 离岗代审状态选项
var ApprovalDelegateStatusOptions = []*model.Option{
	dict.GenSuccessOption(DelegateStatusActive, "启用中"),
	dict.GenInfoOption(DelegateStatusEnded, "已结束"),
}

// ApprovalTaskStatusOptions 审批任务状态/动作选项
var ApprovalTaskStatusOptions = []*model.Option{
	dict.GenWarningOption("pending", "待处理"),
	dict.GenPrimaryOption("active", "处理中"),
	dict.GenInfoOption("created", "已创建"),
	dict.GenPrimaryOption("assigned", "已分配"),
	dict.GenSuccessOption("completed", "已通过"),
	dict.GenSuccessOption("approved", "同意"),
	dict.GenErrorOption("returned", "已驳回"),
	dict.GenErrorOption("rejected", "驳回"),
	dict.GenInfoOption("withdrawn", "已撤回"),
	dict.GenInfoOption("terminated", "已终止"),
	dict.GenInfoOption("canceled", "已撤回"),
	dict.GenWarningOption("delegated", "已委派"),
	dict.GenWarningOption("suspended", "已挂起"),
	dict.GenInfoOption("recalled", "已收回"),
}

// ApprovalNodeStatusOptions 审批节点进度状态选项
var ApprovalNodeStatusOptions = []*model.Option{
	dict.GenDefaultOption("pending", "未开始"),
	dict.GenPrimaryOption("current", "审批中"),
	dict.GenSuccessOption("approved", "已通过"),
	dict.GenErrorOption("rejected", "已驳回"),
}

// ApprovalExpenseTypeOptions 费用报销类型字典（开箱表单模板绑定）
var ApprovalExpenseTypeOptions = []*model.Option{
	dict.GenPrimaryOption("travel", "差旅费"),
	dict.GenInfoOption("office", "办公费"),
	dict.GenWarningOption("reception", "招待费"),
	dict.GenDefaultOption("other", "其他"),
}
