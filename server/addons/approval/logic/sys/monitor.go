package sys

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/hgorm/handler"
)

type sSysMonitor struct{}

func NewSysMonitor() *sSysMonitor { return &sSysMonitor{} }

func init() {
	service.RegisterSysMonitor(NewSysMonitor())
}

func requireMonitorScope(ctx context.Context) (int64, int64, error) {
	if err := requireApprovalModule(ctx); err != nil {
		return 0, 0, err
	}
	return requireTenantAdmin(ctx)
}

func (s *sSysMonitor) Backlog(ctx context.Context) (res *sysin.MonitorBacklogModel, err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	items, berr := e.WF.GetTaskService().GetBacklogByProcess(ctx, actorFromCtx(ctx, true))
	if berr != nil {
		return nil, gerror.Wrap(berr, "查询流程积压失败")
	}
	res = &sysin.MonitorBacklogModel{List: make([]*sysin.MonitorBacklogItem, 0, len(items))}
	for _, it := range items {
		if it == nil {
			continue
		}
		res.List = append(res.List, &sysin.MonitorBacklogItem{
			ProcessDefId: it.ProcessDefID, ProcessName: it.ProcessName, ActiveCount: it.ActiveCount,
		})
	}
	return res, nil
}

func mapMonitorStatus(status string) []string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "":
		return nil
	case "active":
		return []string{string(enums.InstanceStatusActive)}
	case "suspended":
		return []string{string(enums.InstanceStatusSuspended)}
	case "draft":
		return []string{string(enums.InstanceStatusDraft)}
	case "approved", "completed":
		return []string{string(enums.InstanceStatusCompleted)}
	case "rejected", "terminated":
		return []string{string(enums.InstanceStatusTerminated)}
	case "canceled", "cancelled", "withdrawn":
		return []string{string(enums.InstanceStatusCancelled)}
	default:
		return []string{strings.TrimSpace(status)}
	}
}

func (s *sSysMonitor) toMonitorInstances(ctx context.Context, tenantId int64, list []*gflowmodelWfInstance) []*sysin.MonitorInstanceModel {
	ids := make([]string, 0, len(list))
	userIds := make([]string, 0, len(list))
	for _, inst := range list {
		if inst == nil {
			continue
		}
		ids = append(ids, inst.ID)
		if inst.StartUserID != "" {
			userIds = append(userIds, inst.StartUserID)
		}
	}
	sysCtx := systemTenantCtx(tenantId, "approval-monitor")
	records, _ := engine.FindBizRecordsByInstances(sysCtx, tenantId, ids)
	recMap := make(map[string]*engine.BizRecord, len(records))
	for _, r := range records {
		recMap[r.InstanceId] = r
	}
	members := loadMemberMap(ctx, tenantId, userIds)
	out := make([]*sysin.MonitorInstanceModel, 0, len(list))
	for _, inst := range list {
		if inst == nil {
			continue
		}
		item := &sysin.MonitorInstanceModel{
			InstanceId: inst.ID, ProcessId: inst.ProcessID, Name: inst.Name,
			Status: inst.Status, StartUserId: inst.StartUserID, TenantId: inst.TenantID,
		}
		if inst.BusinessKey != nil {
			item.BusinessKey = *inst.BusinessKey
		}
		if inst.EndReason != nil {
			item.EndReason = *inst.EndReason
		}
		if inst.CurrentActivity != nil {
			item.CurrentActivity = *inst.CurrentActivity
		}
		if inst.CurrentActivityName != "" {
			item.CurrentActivity = inst.CurrentActivityName
		}
		if !inst.CreatedAt.IsZero() {
			item.CreatedAt = gtime.New(inst.CreatedAt)
		}
		if inst.UpdatedAt != nil {
			item.UpdatedAt = gtime.New(*inst.UpdatedAt)
		}
		if rec := recMap[inst.ID]; rec != nil {
			item.FlowKey = rec.FlowKey
			item.FlowName = rec.FlowName
			item.StartUserName = rec.SubmitterName
		}
		if item.StartUserName == "" {
			if m, ok := members[inst.StartUserID]; ok {
				item.StartUserName = m.displayName()
			}
		}
		out = append(out, item)
	}
	return out
}

// local alias to avoid importing gflowmodel in many signatures
type gflowmodelWfInstance = struct {
	ID                  string
	ProcessID           string
	BusinessKey         *string
	Name                string
	StartUserID         string
	Status              string
	Variables           *string
	CurrentActivity     *string
	Priority            int32
	ParentID            *string
	TenantID            string
	CreatedBy           string
	CreatedAt           time.Time
	UpdatedBy           *string
	UpdatedAt           *time.Time
	EndReason           *string
	Duration            *int64
	EndedAt             *time.Time
	CurrentActivityName string
}

func (s *sSysMonitor) Instances(ctx context.Context, in *sysin.MonitorInstanceListInp) (list []*sysin.MonitorInstanceModel, totalCount int, err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.MonitorInstanceListInp{}
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, 0, eerr
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	q := &dto.ProcessInstanceQueryDTO{
		PageRequest: dto.PageRequest{
			Page: page, PageSize: perPage, Keyword: strings.TrimSpace(in.Keyword),
			Status: mapMonitorStatus(in.Status), OrderBy: "created_at", OrderDesc: true,
		},
		InstanceID: strings.TrimSpace(in.InstanceId),
		ProcessKey: strings.TrimSpace(in.FlowKey),
		ProcessID:  strings.TrimSpace(in.ProcessId),
	}
	rows, total, qerr := e.WF.GetRuntimeService().GetProcessInstanceUnionList(ctx, actorFromCtx(ctx, true), q)
	if qerr != nil {
		return nil, 0, gerror.Wrap(qerr, "查询流程实例失败")
	}
	// 转为本地 alias 结构（直接转换字段）
	converted := make([]*gflowmodelWfInstance, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		converted = append(converted, &gflowmodelWfInstance{
			ID: r.ID, ProcessID: r.ProcessID, BusinessKey: r.BusinessKey, Name: r.Name,
			StartUserID: r.StartUserID, Status: r.Status, Variables: r.Variables,
			CurrentActivity: r.CurrentActivity, Priority: r.Priority, ParentID: r.ParentID,
			TenantID: r.TenantID, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt,
			UpdatedBy: r.UpdatedBy, UpdatedAt: r.UpdatedAt, EndReason: r.EndReason,
			Duration: r.Duration, EndedAt: r.EndedAt, CurrentActivityName: r.CurrentActivityName,
		})
	}
	return s.toMonitorInstances(ctx, tenantId, converted), int(total), nil
}

func (s *sSysMonitor) Suspend(ctx context.Context, in *sysin.MonitorActionInp) (err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().SuspendProcessInstance(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.InstanceId)); err != nil {
		return gerror.Wrap(err, "挂起流程实例失败")
	}
	return nil
}

func (s *sSysMonitor) Activate(ctx context.Context, in *sysin.MonitorActionInp) (err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().ActivateProcessInstance(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.InstanceId)); err != nil {
		return gerror.Wrap(err, "恢复流程实例失败")
	}
	return nil
}

func (s *sSysMonitor) Terminate(ctx context.Context, in *sysin.MonitorActionInp) (err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return gerror.New("强制终止原因不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().TerminateProcessInstance(ctx, actorFromCtx(ctx, true), instanceId, reason); err != nil {
		return gerror.Wrap(err, "强制终止流程实例失败")
	}
	if rec, rerr := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-monitor"), tenantId, instanceId); rerr == nil && rec != nil {
		_, _ = approvalRecordModel(systemTenantCtx(tenantId, "approval-monitor")).Where("id", rec.Id).Data(g.Map{
			"status": consts.InstanceStatusCanceled, "finished_at": gtime.Now(), "last_comment": reason, "updated_at": gtime.Now(),
		}).Update()
	}
	return nil
}

func (s *sSysMonitor) Delete(ctx context.Context, in *sysin.MonitorActionInp) (err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return gerror.New("删除原因不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().DeleteProcessInstance(ctx, actorFromCtx(ctx, true), instanceId, reason); err != nil {
		return gerror.Wrap(err, "删除流程实例失败")
	}
	if rec, rerr := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-monitor"), tenantId, instanceId); rerr == nil && rec != nil {
		_, _ = approvalRecordModel(systemTenantCtx(tenantId, "approval-monitor")).Where("id", rec.Id).Data(g.Map{
			"status": consts.InstanceStatusCanceled, "finished_at": gtime.Now(), "last_comment": reason, "updated_at": gtime.Now(),
		}).Update()
	}
	return nil
}

func (s *sSysMonitor) Variables(ctx context.Context, in *sysin.MonitorVariablesInp) (res *sysin.MonitorVariablesModel, err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return nil, gerror.New("实例ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	vars, gerr := e.WF.GetRuntimeService().GetProcessInstanceVariables(ctx, actorFromCtx(ctx, true), instanceId)
	if gerr != nil {
		return nil, gerror.Wrap(gerr, "读取流程变量失败")
	}
	if vars == nil {
		vars = map[string]interface{}{}
	}
	return &sysin.MonitorVariablesModel{InstanceId: instanceId, Variables: vars}, nil
}

func (s *sSysMonitor) SetVariables(ctx context.Context, in *sysin.MonitorVariablesInp) (err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	if in.Variables == nil {
		return gerror.New("流程变量不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().SetProcessInstanceVariables(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.InstanceId), in.Variables); err != nil {
		return gerror.Wrap(err, "修订流程变量失败")
	}
	return nil
}

func (s *sSysMonitor) Stuck(ctx context.Context) (list []*sysin.MonitorInstanceModel, err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	rows, serr := e.WF.GetRuntimeService().GetStuckProcessInstances(ctx, actorFromCtx(ctx, true))
	if serr != nil {
		return nil, gerror.Wrap(serr, "检测卡单实例失败")
	}
	converted := make([]*gflowmodelWfInstance, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		converted = append(converted, &gflowmodelWfInstance{
			ID: r.ID, ProcessID: r.ProcessID, BusinessKey: r.BusinessKey, Name: r.Name,
			StartUserID: r.StartUserID, Status: r.Status, Variables: r.Variables,
			CurrentActivity: r.CurrentActivity, Priority: r.Priority, ParentID: r.ParentID,
			TenantID: r.TenantID, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt,
			UpdatedBy: r.UpdatedBy, UpdatedAt: r.UpdatedAt, EndReason: r.EndReason,
			Duration: r.Duration, EndedAt: r.EndedAt, CurrentActivityName: r.CurrentActivityName,
		})
	}
	return s.toMonitorInstances(ctx, tenantId, converted), nil
}

func (s *sSysMonitor) Redrive(ctx context.Context, in *sysin.MonitorActionInp) (err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetRuntimeService().ReDriveProcessInstance(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.InstanceId)); err != nil {
		return gerror.Wrap(err, "重驱卡单实例失败")
	}
	return nil
}

func toMonitorTaskModels(ctx context.Context, tenantId int64, tasks []*gflowmodelWfTask) []*sysin.MonitorTaskModel {
	assigneeIds := make([]string, 0, len(tasks))
	instanceIds := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if t == nil {
			continue
		}
		if t.Assignee != nil && *t.Assignee != "" {
			assigneeIds = append(assigneeIds, *t.Assignee)
		}
		if t.ProcessInstanceID != nil && *t.ProcessInstanceID != "" {
			instanceIds = append(instanceIds, *t.ProcessInstanceID)
		}
	}
	members := loadMemberMap(ctx, tenantId, assigneeIds)
	bizMap := map[string]*engine.BizRecord{}
	if len(instanceIds) > 0 {
		var recs []*engine.BizRecord
		_ = handler.Model(g.DB().Model(consts.TableBizRecord).Ctx(ctx), &handler.Option{FilterAuth: false}).
			WhereIn("instance_id", instanceIds).Scan(&recs)
		for _, r := range recs {
			if r != nil {
				bizMap[r.InstanceId] = r
			}
		}
	}
	now := time.Now()
	out := make([]*sysin.MonitorTaskModel, 0, len(tasks))
	for _, t := range tasks {
		if t == nil {
			continue
		}
		item := &sysin.MonitorTaskModel{
			TaskId: t.ID, NodeKey: t.TaskDefKey, NodeName: t.Name,
			TaskType: t.TaskType, TaskStatus: t.Status,
		}
		if t.ProcessInstanceID != nil {
			item.InstanceId = *t.ProcessInstanceID
			if rec, ok := bizMap[item.InstanceId]; ok && rec != nil {
				item.FlowKey = rec.FlowKey
				item.FlowName = rec.FlowName
			}
		}
		if t.Assignee != nil {
			item.Assignee = *t.Assignee
			if m, ok := members[item.Assignee]; ok {
				item.AssigneeName = m.displayName()
			}
		}
		if t.ClaimedAt != nil {
			item.ClaimedAt = gtime.New(*t.ClaimedAt)
		}
		if t.DueDate != nil {
			item.DueDate = gtime.New(*t.DueDate)
			if t.DueDate.Before(now) {
				item.Overdue = true
			}
		}
		if !t.CreatedAt.IsZero() {
			item.CreatedAt = gtime.New(t.CreatedAt)
		}
		out = append(out, item)
	}
	return out
}

type gflowmodelWfTask = struct {
	ID                string
	ProcessInstanceID *string
	ProcessID         string
	TaskType          string
	TaskDefKey        string
	Name              string
	Status            string
	Assignee          *string
	DueDate           *time.Time
	ClaimedAt         *time.Time
	CreatedAt         time.Time
}

func (s *sSysMonitor) Tasks(ctx context.Context, in *sysin.MonitorTaskListInp) (list []*sysin.MonitorTaskModel, totalCount int, err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.MonitorTaskListInp{}
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, 0, eerr
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	tab := strings.ToLower(strings.TrimSpace(in.Tab))
	if tab == "" {
		tab = "all"
	}
	ts := e.WF.GetTaskService()
	actor := actorFromCtx(ctx, true)
	if tab == "overdue" {
		rows, total, qerr := ts.GetOverdueTasks(ctx, actor, &dto.TaskQuery{
			PageRequest: dto.PageRequest{Page: page, PageSize: perPage, Keyword: strings.TrimSpace(in.Keyword)},
			TaskTypes:   []string{constants.TaskTypeUserTask},
		})
		if qerr != nil {
			return nil, 0, gerror.Wrap(qerr, "查询超时任务失败")
		}
		converted := make([]*gflowmodelWfTask, 0, len(rows))
		for _, r := range rows {
			if r == nil {
				continue
			}
			converted = append(converted, &gflowmodelWfTask{
				ID: r.ID, ProcessInstanceID: r.ProcessInstanceID, ProcessID: r.ProcessID,
				TaskType: r.TaskType, TaskDefKey: r.TaskDefKey, Name: r.Name, Status: r.Status,
				Assignee: r.Assignee, DueDate: r.DueDate, ClaimedAt: r.ClaimedAt, CreatedAt: r.CreatedAt,
			})
		}
		models := toMonitorTaskModels(ctx, tenantId, converted)
		if fk := strings.TrimSpace(in.FlowKey); fk != "" {
			matched := make([]*sysin.MonitorTaskModel, 0, len(models))
			for _, m := range models {
				if m != nil && m.FlowKey == fk {
					matched = append(matched, m)
				}
			}
			return matched, len(matched), nil
		}
		return models, int(total), nil
	}
	fk := strings.TrimSpace(in.FlowKey)
	statuses := []string(nil)
	if tab == "unassigned" {
		statuses = []string{string(enums.TaskStatusPending)}
	}
	// 当按 flowKey 或 unassigned 二次过滤时，批量拉取后在内存精确分页与统计总数。
	if tab == "unassigned" || fk != "" {
		all := make([]*gflowmodelWfTask, 0)
		for p := 1; p <= 20; p++ {
			rows, total, qerr := ts.GetTaskList(ctx, actor, &dto.TaskQuery{
				PageRequest: dto.PageRequest{
					Page: p, PageSize: 200, Keyword: strings.TrimSpace(in.Keyword),
					Status: statuses, OrderBy: "created_at", OrderDesc: true,
				},
				TaskTypes: []string{constants.TaskTypeUserTask},
			})
			if qerr != nil {
				return nil, 0, gerror.Wrap(qerr, "查询任务列表失败")
			}
			for _, r := range rows {
				if r == nil {
					continue
				}
				if tab == "unassigned" && ((r.Assignee != nil && strings.TrimSpace(*r.Assignee) != "") || r.Status != string(enums.TaskStatusPending)) {
					continue
				}
				all = append(all, &gflowmodelWfTask{
					ID: r.ID, ProcessInstanceID: r.ProcessInstanceID, ProcessID: r.ProcessID,
					TaskType: r.TaskType, TaskDefKey: r.TaskDefKey, Name: r.Name, Status: r.Status,
					Assignee: r.Assignee, DueDate: r.DueDate, ClaimedAt: r.ClaimedAt, CreatedAt: r.CreatedAt,
				})
			}
			if int64(p*200) >= total || len(rows) == 0 {
				break
			}
		}
		models := toMonitorTaskModels(ctx, tenantId, all)
		if fk != "" {
			matched := make([]*sysin.MonitorTaskModel, 0, len(models))
			for _, m := range models {
				if m != nil && m.FlowKey == fk {
					matched = append(matched, m)
				}
			}
			models = matched
		}
		totalFiltered := len(models)
		start := (page - 1) * perPage
		if start >= totalFiltered {
			return []*sysin.MonitorTaskModel{}, totalFiltered, nil
		}
		end := start + perPage
		if end > totalFiltered {
			end = totalFiltered
		}
		return models[start:end], totalFiltered, nil
	}
	rows, total, qerr := ts.GetTaskList(ctx, actor, &dto.TaskQuery{
		PageRequest: dto.PageRequest{
			Page: page, PageSize: perPage, Keyword: strings.TrimSpace(in.Keyword),
			Status: statuses, OrderBy: "created_at", OrderDesc: true,
		},
		TaskTypes: []string{constants.TaskTypeUserTask},
	})
	if qerr != nil {
		return nil, 0, gerror.Wrap(qerr, "查询任务列表失败")
	}
	converted := make([]*gflowmodelWfTask, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		converted = append(converted, &gflowmodelWfTask{
			ID: r.ID, ProcessInstanceID: r.ProcessInstanceID, ProcessID: r.ProcessID,
			TaskType: r.TaskType, TaskDefKey: r.TaskDefKey, Name: r.Name, Status: r.Status,
			Assignee: r.Assignee, DueDate: r.DueDate, ClaimedAt: r.ClaimedAt, CreatedAt: r.CreatedAt,
		})
	}
	return toMonitorTaskModels(ctx, tenantId, converted), int(total), nil
}

func (s *sSysMonitor) Reassign(ctx context.Context, in *sysin.MonitorReassignInp) (err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return gerror.New("改派原因不能为空")
	}
	if err = ensureMemberActiveInTenant(ctx, tenantId, in.NewAssignee); err != nil {
		return err
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if _, rerr := e.WF.GetTaskService().Reassign(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.TaskId), strconv.FormatInt(in.NewAssignee, 10), reason); rerr != nil {
		return gerror.Wrap(rerr, "强制改派任务失败")
	}
	return nil
}

func (s *sSysMonitor) Assign(ctx context.Context, in *sysin.MonitorAssignInp) (err error) {
	tenantId, _, err := requireMonitorScope(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return gerror.New("指派原因不能为空")
	}
	if err = ensureMemberActiveInTenant(ctx, tenantId, in.Assignee); err != nil {
		return err
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	adminActor := actorFromCtx(ctx, true)
	taskId := strings.TrimSpace(in.TaskId)
	if aerr := e.WF.GetTaskService().SetAssignee(ctx, adminActor, taskId, strconv.FormatInt(in.Assignee, 10)); aerr != nil {
		return gerror.Wrap(aerr, "直接指派任务失败")
	}
	// 将管理员填写的指派原因落盘留痕，确保与 Reassign / ProxyAudit 审计可追溯性一致。
	if _, cerr := e.WF.GetTaskService().AddTaskComment(ctx, adminActor, taskId, "[管理员直接指派] "+reason); cerr != nil {
		g.Log().Warningf(ctx, "直接指派审计留痕写入失败 task=%s err=%v", taskId, cerr)
	}
	return nil
}

func (s *sSysMonitor) ProxyAudit(ctx context.Context, in *sysin.MonitorProxyAuditInp) (err error) {
	if _, _, err = requireMonitorScope(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return gerror.New("代审理由不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if perr := e.WF.GetTaskService().ProxyAudit(ctx, actorFromCtx(ctx, true), strings.TrimSpace(in.TaskId), in.Approved, reason); perr != nil {
		return gerror.Wrap(perr, "管理员代审失败")
	}
	return nil
}
