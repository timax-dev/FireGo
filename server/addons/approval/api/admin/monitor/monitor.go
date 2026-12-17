package monitor

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/model/input/form"
)

type BacklogReq struct {
	g.Meta `path:"/monitor/backlog" method:"get" tags:"流程监控" summary:"流程待办积压 Top10"`
}
type BacklogRes struct {
	*sysin.MonitorBacklogModel
}

type InstancesReq struct {
	g.Meta `path:"/monitor/instances" method:"get" tags:"流程监控" summary:"流程实例全量监控列表"`
	sysin.MonitorInstanceListInp
}
type InstancesRes struct {
	form.PageRes
	List []*sysin.MonitorInstanceModel `json:"list"`
}

type InstanceSuspendReq struct {
	g.Meta `path:"/monitor/instance/suspend" method:"post" tags:"流程监控" summary:"挂起流程实例"`
	sysin.MonitorActionInp
}
type InstanceSuspendRes struct{}

type InstanceActivateReq struct {
	g.Meta `path:"/monitor/instance/activate" method:"post" tags:"流程监控" summary:"恢复流程实例"`
	sysin.MonitorActionInp
}
type InstanceActivateRes struct{}

type InstanceTerminateReq struct {
	g.Meta `path:"/monitor/instance/terminate" method:"post" tags:"流程监控" summary:"强制终止流程实例"`
	sysin.MonitorActionInp
}
type InstanceTerminateRes struct{}

type InstanceDeleteReq struct {
	g.Meta `path:"/monitor/instance/delete" method:"post" tags:"流程监控" summary:"删除流程实例"`
	sysin.MonitorActionInp
}
type InstanceDeleteRes struct{}

type InstanceVariablesReq struct {
	g.Meta `path:"/monitor/instance/variables" method:"get" tags:"流程监控" summary:"查看流程变量"`
	sysin.MonitorVariablesInp
}
type InstanceVariablesRes struct {
	*sysin.MonitorVariablesModel
}

type InstanceVariablesSaveReq struct {
	g.Meta `path:"/monitor/instance/variables" method:"post" tags:"流程监控" summary:"修订流程变量"`
	sysin.MonitorVariablesInp
}
type InstanceVariablesSaveRes struct{}

type InstanceStuckReq struct {
	g.Meta `path:"/monitor/instance/stuck" method:"get" tags:"流程监控" summary:"检测卡单实例"`
}
type InstanceStuckRes struct {
	List []*sysin.MonitorInstanceModel `json:"list"`
}

type InstanceRedriveReq struct {
	g.Meta `path:"/monitor/instance/redrive" method:"post" tags:"流程监控" summary:"重驱卡单实例"`
	sysin.MonitorActionInp
}
type InstanceRedriveRes struct{}

type TasksReq struct {
	g.Meta `path:"/monitor/tasks" method:"get" tags:"流程监控" summary:"任务监控列表"`
	sysin.MonitorTaskListInp
}
type TasksRes struct {
	form.PageRes
	List []*sysin.MonitorTaskModel `json:"list"`
}

type TaskReassignReq struct {
	g.Meta `path:"/monitor/task/reassign" method:"post" tags:"流程监控" summary:"强制改派任务"`
	sysin.MonitorReassignInp
}
type TaskReassignRes struct{}

type TaskAssignReq struct {
	g.Meta `path:"/monitor/task/assign" method:"post" tags:"流程监控" summary:"直接指派任务"`
	sysin.MonitorAssignInp
}
type TaskAssignRes struct{}

type TaskProxyAuditReq struct {
	g.Meta `path:"/monitor/task/proxyAudit" method:"post" tags:"流程监控" summary:"管理员代审"`
	sysin.MonitorProxyAuditInp
}
type TaskProxyAuditRes struct{}

type DeleteLogsReq struct {
	g.Meta `path:"/monitor/deleteLogs" method:"get" tags:"流程监控" summary:"在途流程删除留痕列表"`
	sysin.MonitorDeleteLogListInp
}
type DeleteLogsRes struct {
	form.PageRes
	List []*sysin.MonitorDeleteLogModel `json:"list"`
}
