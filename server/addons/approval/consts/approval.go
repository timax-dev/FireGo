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
