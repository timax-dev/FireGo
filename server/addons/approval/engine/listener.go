package engine

import (
	"context"
	"strconv"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowservice "github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

// listenerMu 串行化事件处理，保证 approved/completed、rejected/terminated 等组合事件的
// 台账状态更新与回调派发幂等、有序。
var listenerMu sync.Mutex

// NewTaskEventListener 创建 gflow-engine 任务事件监听器。
func NewTaskEventListener() gflowservice.TaskEventListener {
	return func(ctx context.Context, evt gflowservice.TaskEvent) {
		handleTaskEvent(ctx, evt)
	}
}

func handleTaskEvent(ctx context.Context, evt gflowservice.TaskEvent) {
	if evt.TenantID == "" || evt.InstanceID == "" {
		return
	}
	tid, err := strconv.ParseInt(evt.TenantID, 10, 64)
	if err != nil || tid <= 0 {
		return
	}

	listenerMu.Lock()
	defer listenerMu.Unlock()

	sysCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tid, "gflow-task-listener"))
	rec, err := findRecordByInstance(sysCtx, tid, evt.InstanceID)
	if err != nil {
		g.Log().Warningf(sysCtx, "审批事件读取业务台账失败 instance=%s err=%v", evt.InstanceID, err)
		return
	}
	if rec == nil {
		return
	}

	switch evt.Type {
	case gflowservice.TaskEventAssigned, gflowservice.TaskEventCandidateCreated,
		gflowservice.TaskEventClaimed, gflowservice.TaskEventForwarded, gflowservice.TaskEventAddSign:
		if rec.Status == consts.InstanceStatusActive && evt.TaskName != "" && rec.CurrentNode != evt.TaskName {
			if err = updateBizRecord(sysCtx, rec.Id, g.Map{"current_node": evt.TaskName}); err != nil {
				g.Log().Warningf(sysCtx, "审批事件更新当前节点失败 instance=%s err=%v", evt.InstanceID, err)
			}
		}

	case gflowservice.TaskEventApproved:
		if rec.Status != consts.InstanceStatusActive {
			return
		}
		data := g.Map{}
		if evt.Reason != "" {
			data["last_comment"] = evt.Reason
		}
		if evt.InstanceStatusAfter == "completed" {
			finalizeRecord(sysCtx, rec, consts.InstanceStatusApproved, evt.Reason, evt, consts.EventApproved)
			return
		}
		if len(data) > 0 {
			_ = updateBizRecord(sysCtx, rec.Id, data)
		}
		dispatchBizCallback(sysCtx, rec, consts.EventNodePassed, evt, "", "")

	case gflowservice.TaskEventCompleted:
		comment := evt.Reason
		if comment == "" {
			comment = lookupLatestTaskComment(rec.TenantId, evt.TaskID, rec.InstanceId, true)
		}
		finalizeRecord(sysCtx, rec, consts.InstanceStatusApproved, comment, evt, consts.EventApproved)

	case gflowservice.TaskEventRejected:
		comment := lookupLatestTaskComment(rec.TenantId, evt.TaskID, rec.InstanceId, true)
		if comment == "" {
			comment = evt.Reason
		}
		finalizeRecord(sysCtx, rec, consts.InstanceStatusRejected, comment, evt, consts.EventRejected)

	case gflowservice.TaskEventWithdrawn:
		finalizeRecord(sysCtx, rec, consts.InstanceStatusCanceled, evt.Reason, evt, consts.EventCanceled)

	case gflowservice.TaskEventTerminated:
		switch evt.Source {
		case gflowservice.EventSourceWithdraw:
			finalizeRecord(sysCtx, rec, consts.InstanceStatusCanceled, evt.Reason, evt, consts.EventCanceled)
		case gflowservice.EventSourceReject:
			finalizeRecord(sysCtx, rec, consts.InstanceStatusRejected, evt.Reason, evt, consts.EventRejected)
		default:
			if rec.Status == consts.InstanceStatusActive {
				finalizeRecord(sysCtx, rec, consts.InstanceStatusCanceled, evt.Reason, evt, consts.EventCanceled)
			}
		}
	}
}

// finalizeRecord 幂等落终态并派发业务回调（同一实例同终态只派发一次）。
func finalizeRecord(ctx context.Context, rec *BizRecord, status, comment string, evt gflowservice.TaskEvent, eventType string) {
	if rec == nil {
		return
	}
	if rec.Status != consts.InstanceStatusActive {
		if rec.Status == status {
			return
		}
		return
	}
	data := g.Map{
		"status":      status,
		"finished_at": gtime.Now(),
	}
	if comment != "" {
		data["last_comment"] = comment
	}
	if evt.TaskName != "" {
		data["current_node"] = evt.TaskName
	}
	if err := updateBizRecord(ctx, rec.Id, data); err != nil {
		g.Log().Warningf(ctx, "审批事件落终态失败 instance=%s status=%s err=%v", rec.InstanceId, status, err)
		return
	}
	rec.Status = status
	if comment != "" {
		rec.LastComment = comment
	}
	if evt.TaskName != "" {
		rec.CurrentNode = evt.TaskName
	}
	dispatchBizCallback(ctx, rec, eventType, evt, status, comment)
}

func dispatchBizCallback(ctx context.Context, rec *BizRecord, eventType string, evt gflowservice.TaskEvent, status, comment string) {
	cb := isc.GetBizApprovalCallback(rec.BizType)
	if cb == nil {
		return
	}
	operatorId, _ := strconv.ParseInt(evt.FromUser, 10, 64)
	operatorName := lookupMemberName(ctx, rec.TenantId, evt.FromUser)
	payload := &sysin.BizApprovalEvent{
		TenantId:   rec.TenantId,
		BizType:    rec.BizType,
		BizId:      rec.BizId,
		InstanceId: rec.InstanceId,
		FlowKey:    rec.FlowKey,
		FlowName:   rec.FlowName,
		EventType:  eventType,
		NodeKey:    evt.TaskDefKey,
		NodeName:   evt.TaskName,
		OperatorId: operatorId,
		Operator:   operatorName,
		Comment:    comment,
		Status:     status,
		OccurredAt: gtime.Now(),
	}
	cbCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(rec.TenantId, "approval-callback"))
	if err := cb.OnApprovalEvent(cbCtx, payload); err != nil {
		g.Log().Warningf(cbCtx, "审批业务回调执行失败 bizType=%s bizId=%d instanceId=%s event=%s err=%v",
			rec.BizType, rec.BizId, rec.InstanceId, eventType, err)
	}
}

// lookupLatestTaskComment 从 gflow 评论表按租户读取审批意见：
// fallbackToInstance=false 时严格限定 task_id，防止上一节点的意见串显到下一节点待办任务；
// fallbackToInstance=true 仅用于实例终态事件补全兜底。
func lookupLatestTaskComment(tenantId int64, taskId, instanceId string, fallbackToInstance bool) string {
	engineMu.Lock()
	inst := engineInst
	engineMu.Unlock()
	if inst == nil || inst.WF == nil || inst.WF.GetDB() == nil {
		return ""
	}
	type commentRow struct {
		Content string `gorm:"column:content"`
	}
	db := inst.WF.GetDB()
	tenantStr := ""
	if tenantId > 0 {
		tenantStr = strconv.FormatInt(tenantId, 10)
	}
	queries := []struct {
		where string
		arg   string
	}{
		{"task_id = ?", taskId},
	}
	if fallbackToInstance {
		queries = append(queries, struct {
			where string
			arg   string
		}{"process_instance_id = ?", instanceId})
	}
	for _, q := range queries {
		if q.arg == "" {
			continue
		}
		var found commentRow
		tx := db.Table("wf_task_comment").Select("content").Where(q.where, q.arg)
		if tenantStr != "" {
			tx = tx.Where("tenant_id = ?", tenantStr)
		}
		if err := tx.Order("created_at DESC").Limit(1).Scan(&found).Error; err == nil && found.Content != "" {
			return found.Content
		}
	}
	return ""
}
