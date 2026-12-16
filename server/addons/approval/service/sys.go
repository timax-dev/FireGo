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
	}
	ISysTask interface {
		Todo(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error)
		Done(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error)
		Approve(ctx context.Context, in *sysin.TaskApproveInp) (err error)
		Reject(ctx context.Context, in *sysin.TaskRejectInp) (err error)
		Transfer(ctx context.Context, in *sysin.TaskTransferInp) (err error)
		TransferOptions(ctx context.Context) (res *sysin.TransferOptionsModel, err error)
	}
	ISysInstance interface {
		My(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error)
		List(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error)
		Detail(ctx context.Context, in *sysin.InstanceDetailInp) (res *sysin.InstanceDetailModel, err error)
		Cancel(ctx context.Context, in *sysin.InstanceCancelInp) (err error)
	}
)

var (
	localSysFlow     ISysFlow
	localSysTask     ISysTask
	localSysInstance ISysInstance
)

func SysFlow() ISysFlow {
	if localSysFlow == nil {
		panic("implement not found for interface ISysFlow, forgot register?")
	}
	return localSysFlow
}

func RegisterSysFlow(i ISysFlow) { localSysFlow = i }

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
