// Package service 审批中心插件内接口声明与注册。
package service

import (
	"context"

	"hotgo/addons/approval/model/input/sysin"
)

type (
	ISysFlow interface {
		List(ctx context.Context, in *sysin.FlowListInp) (list []*sysin.FlowListModel, totalCount int, err error)
		View(ctx context.Context, in *sysin.FlowViewInp) (res *sysin.FlowViewModel, err error)
		Edit(ctx context.Context, in *sysin.FlowEditInp) (err error)
		Status(ctx context.Context, in *sysin.FlowStatusInp) (err error)
		Delete(ctx context.Context, in *sysin.FlowDeleteInp) (err error)
		Options(ctx context.Context, in *sysin.FlowOptionsInp) (res *sysin.FlowOptionsModel, err error)
		ApproverOptions(ctx context.Context) (res *sysin.ApproverOptionsModel, err error)
		SaveDraft(ctx context.Context, in *sysin.FlowSaveInp) (res *sysin.FlowListModel, err error)
		Publish(ctx context.Context, in *sysin.FlowSaveInp) (res *sysin.FlowListModel, err error)
		Versions(ctx context.Context, in *sysin.FlowVersionsInp) (res *sysin.FlowVersionsModel, err error)
		Copy(ctx context.Context, in *sysin.FlowCopyInp) (res *sysin.FlowListModel, err error)
		Export(ctx context.Context, in *sysin.FlowViewInp) (res *sysin.FlowExportModel, err error)
		Import(ctx context.Context, in *sysin.FlowImportInp) (res *sysin.FlowListModel, err error)
		Categories(ctx context.Context) (res *sysin.FlowCategoryListModel, err error)
		CategoryEdit(ctx context.Context, in *sysin.FlowCategoryEditInp) (err error)
		CategoryDelete(ctx context.Context, in *sysin.FlowCategoryDeleteInp) (err error)
	}
	ISysForm interface {
		List(ctx context.Context, in *sysin.FormListInp) (list []*sysin.FormListModel, totalCount int, err error)
		View(ctx context.Context, in *sysin.FormViewInp) (res *sysin.FormListModel, err error)
		Edit(ctx context.Context, in *sysin.FormEditInp) (err error)
		Status(ctx context.Context, in *sysin.FormStatusInp) (err error)
		Delete(ctx context.Context, in *sysin.FormDeleteInp) (err error)
		Copy(ctx context.Context, in *sysin.FormCopyInp) (res *sysin.FormListModel, err error)
		Options(ctx context.Context) (res *sysin.FormOptionsModel, err error)
		Export(ctx context.Context, in *sysin.FormViewInp) (res *sysin.FormExportModel, err error)
		Import(ctx context.Context, in *sysin.FormImportInp) (res *sysin.FormListModel, err error)
		DataSources(ctx context.Context) (res *sysin.FormDataSourceListModel, err error)
		QueryDataSource(ctx context.Context, in *sysin.FormDataSourceQueryInp) (res *sysin.FormDataSourceQueryModel, err error)
	}
	ISysApply interface {
		Templates(ctx context.Context, in *sysin.ApplyTemplatesInp) (res *sysin.ApplyTemplatesModel, err error)
		Preview(ctx context.Context, in *sysin.ApplyPreviewInp) (res *sysin.ApplyPreviewModel, err error)
		SaveDraft(ctx context.Context, in *sysin.ApplySaveDraftInp) (res *sysin.ApplySaveDraftModel, err error)
		Submit(ctx context.Context, in *sysin.ApplySubmitInp) (res *sysin.ApplySubmitModel, err error)
		Resubmit(ctx context.Context, in *sysin.ApplyResubmitInp) (res *sysin.ApplyResubmitModel, err error)
	}
	ISysTask interface {
		Todo(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error)
		Done(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error)
		Inbox(ctx context.Context, in *sysin.InboxInp) (list []*sysin.InboxItemModel, totalCount int, err error)
		Buckets(ctx context.Context, keyword string) (res *sysin.BucketsModel, err error)
		Approve(ctx context.Context, in *sysin.TaskApproveInp) (err error)
		Reject(ctx context.Context, in *sysin.TaskRejectInp) (err error)
		Claim(ctx context.Context, in *sysin.TaskClaimInp) (err error)
		Unclaim(ctx context.Context, in *sysin.TaskClaimInp) (err error)
		BatchApprove(ctx context.Context, in *sysin.TaskBatchInp) (res *sysin.TaskBatchResultModel, err error)
		BatchReject(ctx context.Context, in *sysin.TaskBatchInp) (res *sysin.TaskBatchResultModel, err error)
		Transfer(ctx context.Context, in *sysin.TaskTransferInp) (err error)
		TransferOptions(ctx context.Context) (res *sysin.TransferOptionsModel, err error)
		Delegate(ctx context.Context, in *sysin.TaskDelegateInp) (err error)
		Resolve(ctx context.Context, in *sysin.TaskResolveInp) (err error)
		Return(ctx context.Context, in *sysin.TaskReturnInp) (err error)
		AddSign(ctx context.Context, in *sysin.TaskAddSignInp) (err error)
		ReduceSign(ctx context.Context, in *sysin.TaskReduceSignInp) (err error)
		Comments(ctx context.Context, in *sysin.TaskCommentListInp) (list []*sysin.TaskCommentModel, err error)
		AddComment(ctx context.Context, in *sysin.TaskCommentAddInp) (id string, err error)
	}
	ISysInstance interface {
		My(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error)
		List(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error)
		Detail(ctx context.Context, in *sysin.InstanceDetailInp) (res *sysin.InstanceDetailModel, err error)
		Cancel(ctx context.Context, in *sysin.InstanceCancelInp) (err error)
		Recall(ctx context.Context, in *sysin.InstanceRecallInp) (err error)
		Urge(ctx context.Context, in *sysin.InstanceUrgeInp) (err error)
	}
	ISysStats interface {
		Overview(ctx context.Context, in *sysin.StatsOverviewInp) (res *sysin.StatsOverviewModel, err error)
		Export(ctx context.Context, in *sysin.StatsOverviewInp) (res *sysin.StatsExportModel, err error)
	}
	ISysDelegate interface {
		List(ctx context.Context, in *sysin.DelegateListInp) (list []*sysin.DelegateListModel, totalCount int, err error)
		Edit(ctx context.Context, in *sysin.DelegateEditInp) (id int64, err error)
		TransferExisting(ctx context.Context, in *sysin.DelegateActionInp) (res *sysin.DelegateTransferResult, err error)
		Finish(ctx context.Context, in *sysin.DelegateActionInp) (err error)
		Delete(ctx context.Context, in *sysin.DelegateActionInp) (err error)
	}
	ISysMonitor interface {
		Backlog(ctx context.Context) (res *sysin.MonitorBacklogModel, err error)
		Instances(ctx context.Context, in *sysin.MonitorInstanceListInp) (list []*sysin.MonitorInstanceModel, totalCount int, err error)
		Suspend(ctx context.Context, in *sysin.MonitorActionInp) (err error)
		Activate(ctx context.Context, in *sysin.MonitorActionInp) (err error)
		Terminate(ctx context.Context, in *sysin.MonitorActionInp) (err error)
		Delete(ctx context.Context, in *sysin.MonitorActionInp) (err error)
		Variables(ctx context.Context, in *sysin.MonitorVariablesInp) (res *sysin.MonitorVariablesModel, err error)
		SetVariables(ctx context.Context, in *sysin.MonitorVariablesInp) (err error)
		Stuck(ctx context.Context) (list []*sysin.MonitorInstanceModel, err error)
		Redrive(ctx context.Context, in *sysin.MonitorActionInp) (err error)
		Tasks(ctx context.Context, in *sysin.MonitorTaskListInp) (list []*sysin.MonitorTaskModel, totalCount int, err error)
		Reassign(ctx context.Context, in *sysin.MonitorReassignInp) (err error)
		Assign(ctx context.Context, in *sysin.MonitorAssignInp) (err error)
		ProxyAudit(ctx context.Context, in *sysin.MonitorProxyAuditInp) (err error)
		DeleteLogs(ctx context.Context, in *sysin.MonitorDeleteLogListInp) (list []*sysin.MonitorDeleteLogModel, totalCount int, err error)
	}
)

var (
	localSysFlow     ISysFlow
	localSysForm     ISysForm
	localSysApply    ISysApply
	localSysTask     ISysTask
	localSysInstance ISysInstance
	localSysStats    ISysStats
	localSysDelegate ISysDelegate
	localSysMonitor  ISysMonitor
)

func SysFlow() ISysFlow {
	if localSysFlow == nil {
		panic("implement not found for interface ISysFlow, forgot register?")
	}
	return localSysFlow
}
func RegisterSysFlow(i ISysFlow) { localSysFlow = i }

func SysForm() ISysForm {
	if localSysForm == nil {
		panic("implement not found for interface ISysForm, forgot register?")
	}
	return localSysForm
}
func RegisterSysForm(i ISysForm) { localSysForm = i }

func SysApply() ISysApply {
	if localSysApply == nil {
		panic("implement not found for interface ISysApply, forgot register?")
	}
	return localSysApply
}
func RegisterSysApply(i ISysApply) { localSysApply = i }

func SysTask() ISysTask {
	if localSysTask == nil {
		panic("implement not found for interface ISysTask, forgot register?")
	}
	return localSysTask
}
func RegisterSysTask(i ISysTask) { localSysTask = i }

func SysInstance() ISysInstance {
	if localSysInstance == nil {
		panic("implement not found for interface ISysInstance, forgot register?")
	}
	return localSysInstance
}
func RegisterSysInstance(i ISysInstance) { localSysInstance = i }

func SysStats() ISysStats {
	if localSysStats == nil {
		panic("implement not found for interface ISysStats, forgot register?")
	}
	return localSysStats
}
func RegisterSysStats(i ISysStats) { localSysStats = i }

func SysDelegate() ISysDelegate {
	if localSysDelegate == nil {
		panic("implement not found for interface ISysDelegate, forgot register?")
	}
	return localSysDelegate
}
func RegisterSysDelegate(i ISysDelegate) { localSysDelegate = i }

func SysMonitor() ISysMonitor {
	if localSysMonitor == nil {
		panic("implement not found for interface ISysMonitor, forgot register?")
	}
	return localSysMonitor
}
func RegisterSysMonitor(i ISysMonitor) { localSysMonitor = i }
