package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/monitor"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

var Monitor = cMonitor{}

type cMonitor struct{}

func (c *cMonitor) Backlog(ctx context.Context, req *monitor.BacklogReq) (res *monitor.BacklogRes, err error) {
	data, err := service.SysMonitor().Backlog(ctx)
	if err != nil {
		return
	}
	res = new(monitor.BacklogRes)
	res.MonitorBacklogModel = data
	return
}

func (c *cMonitor) Instances(ctx context.Context, req *monitor.InstancesReq) (res *monitor.InstancesRes, err error) {
	list, totalCount, err := service.SysMonitor().Instances(ctx, &req.MonitorInstanceListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MonitorInstanceModel{}
	}
	res = new(monitor.InstancesRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cMonitor) InstanceSuspend(ctx context.Context, req *monitor.InstanceSuspendReq) (res *monitor.InstanceSuspendRes, err error) {
	err = service.SysMonitor().Suspend(ctx, &req.MonitorActionInp)
	return
}

func (c *cMonitor) InstanceActivate(ctx context.Context, req *monitor.InstanceActivateReq) (res *monitor.InstanceActivateRes, err error) {
	err = service.SysMonitor().Activate(ctx, &req.MonitorActionInp)
	return
}

func (c *cMonitor) InstanceTerminate(ctx context.Context, req *monitor.InstanceTerminateReq) (res *monitor.InstanceTerminateRes, err error) {
	err = service.SysMonitor().Terminate(ctx, &req.MonitorActionInp)
	return
}

func (c *cMonitor) InstanceDelete(ctx context.Context, req *monitor.InstanceDeleteReq) (res *monitor.InstanceDeleteRes, err error) {
	err = service.SysMonitor().Delete(ctx, &req.MonitorActionInp)
	return
}

func (c *cMonitor) InstanceVariables(ctx context.Context, req *monitor.InstanceVariablesReq) (res *monitor.InstanceVariablesRes, err error) {
	data, err := service.SysMonitor().Variables(ctx, &req.MonitorVariablesInp)
	if err != nil {
		return
	}
	res = new(monitor.InstanceVariablesRes)
	res.MonitorVariablesModel = data
	return
}

func (c *cMonitor) InstanceVariablesSave(ctx context.Context, req *monitor.InstanceVariablesSaveReq) (res *monitor.InstanceVariablesSaveRes, err error) {
	err = service.SysMonitor().SetVariables(ctx, &req.MonitorVariablesInp)
	return
}

func (c *cMonitor) InstanceStuck(ctx context.Context, req *monitor.InstanceStuckReq) (res *monitor.InstanceStuckRes, err error) {
	list, err := service.SysMonitor().Stuck(ctx)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MonitorInstanceModel{}
	}
	res = &monitor.InstanceStuckRes{List: list}
	return
}

func (c *cMonitor) InstanceRedrive(ctx context.Context, req *monitor.InstanceRedriveReq) (res *monitor.InstanceRedriveRes, err error) {
	err = service.SysMonitor().Redrive(ctx, &req.MonitorActionInp)
	return
}

func (c *cMonitor) Tasks(ctx context.Context, req *monitor.TasksReq) (res *monitor.TasksRes, err error) {
	list, totalCount, err := service.SysMonitor().Tasks(ctx, &req.MonitorTaskListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MonitorTaskModel{}
	}
	res = new(monitor.TasksRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *cMonitor) TaskReassign(ctx context.Context, req *monitor.TaskReassignReq) (res *monitor.TaskReassignRes, err error) {
	err = service.SysMonitor().Reassign(ctx, &req.MonitorReassignInp)
	return
}

func (c *cMonitor) TaskAssign(ctx context.Context, req *monitor.TaskAssignReq) (res *monitor.TaskAssignRes, err error) {
	err = service.SysMonitor().Assign(ctx, &req.MonitorAssignInp)
	return
}

func (c *cMonitor) TaskProxyAudit(ctx context.Context, req *monitor.TaskProxyAuditReq) (res *monitor.TaskProxyAuditRes, err error) {
	err = service.SysMonitor().ProxyAudit(ctx, &req.MonitorProxyAuditInp)
	return
}

func (c *cMonitor) DeleteLogs(ctx context.Context, req *monitor.DeleteLogsReq) (res *monitor.DeleteLogsRes, err error) {
	list, totalCount, err := service.SysMonitor().DeleteLogs(ctx, &req.MonitorDeleteLogListInp)
	if err != nil {
		return
	}
	if list == nil {
		list = []*sysin.MonitorDeleteLogModel{}
	}
	res = new(monitor.DeleteLogsRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}
