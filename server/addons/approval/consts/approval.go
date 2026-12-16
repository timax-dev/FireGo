// Package consts 审批中心插件常量与字典枚举。
package consts

import (
	"hotgo/internal/library/dict"
	"hotgo/internal/model"
)

func init() {
	dict.RegisterEnums("approvalFlowStatus", "审批流状态选项", ApprovalFlowStatusOptions)
	dict.RegisterEnums("approvalInstanceStatus", "审批实例状态选项", ApprovalInstanceStatusOptions)
	dict.RegisterEnums("approvalSignMode", "审批方式选项", ApprovalSignModeOptions)
	dict.RegisterEnums("approvalBizType", "审批业务类型选项", ApprovalBizTypeOptions)
	dict.RegisterEnums("approvalApproverType", "审批人类型选项", ApprovalApproverTypeOptions)
	dict.RegisterEnums("approvalTaskStatus", "审批任务状态选项", ApprovalTaskStatusOptions)
	dict.RegisterEnums("approvalNodeStatus", "审批节点状态选项", ApprovalNodeStatusOptions)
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

// 审批方式
const (
	ApprovalSignModeAny = 1 // 或签
	ApprovalSignModeAll = 2 // 会签
)

// ApprovalSignModeOptions 审批方式选项
var ApprovalSignModeOptions = []*model.Option{
	dict.GenPrimaryOption(ApprovalSignModeAny, "或签"),
	dict.GenInfoOption(ApprovalSignModeAll, "会签"),
}

// 审批业务类型
const (
	BizTypeCmsArticle = "cms_article"
)

// ApprovalBizTypeOptions 审批业务类型选项
var ApprovalBizTypeOptions = []*model.Option{
	dict.GenPrimaryOption(BizTypeCmsArticle, "政务文章发布"),
}

// 表名与字段常量（避免业务代码散落硬编码字段名）。
const (
	TableFlowDef   = "hg_approval_flow_def"
	TableBizRecord = "hg_approval_biz_record"
)

// 审批实例/任务事件键
const (
	EventApproved   = "approved"
	EventRejected   = "rejected"
	EventCanceled   = "canceled"
	EventNodePassed = "node_passed"
)

// 审批人类型
const (
	ApproverTypeUser = "user"
	ApproverTypeRole = "role"
)

// ApprovalApproverTypeOptions 审批人类型选项
var ApprovalApproverTypeOptions = []*model.Option{
	dict.GenPrimaryOption(ApproverTypeUser, "指定成员"),
	dict.GenInfoOption(ApproverTypeRole, "指定角色"),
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
}

// ApprovalNodeStatusOptions 审批节点进度状态选项
var ApprovalNodeStatusOptions = []*model.Option{
	dict.GenDefaultOption("pending", "未开始"),
	dict.GenPrimaryOption("current", "审批中"),
	dict.GenSuccessOption("approved", "已通过"),
	dict.GenErrorOption("rejected", "已驳回"),
}
