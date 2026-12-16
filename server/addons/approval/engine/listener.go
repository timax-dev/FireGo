package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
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

// UpdateBizRecordByInstance 按租户和实例ID更新审批业务台账（用于同步终态补写）。
func UpdateBizRecordByInstance(ctx context.Context, tenantId int64, instanceId string, data g.Map) error {
	if tenantId <= 0 || strings.TrimSpace(instanceId) == "" || len(data) == 0 {
		return nil
	}
	_, err := handler.Model(g.DB().Model(consts.TableBizRecord).Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("instance_id", instanceId).Data(data).Update()
	return err
}

// NewCCTaskCreatedListener 创建抄送任务创建监听器：写入租户站内通知（hg_admin_notice 私信）。
func NewCCTaskCreatedListener() gflowservice.CCTaskCreatedListener {
	return func(ctx context.Context, evt gflowservice.CCEvent) {
		if evt.TenantID == "" || evt.AssigneeUserID == "" {
			return
		}
		tid, err := strconv.ParseInt(evt.TenantID, 10, 64)
		if err != nil || tid <= 0 {
			return
		}
		uid, err := strconv.ParseInt(evt.AssigneeUserID, 10, 64)
		if err != nil || uid <= 0 {
			return
		}
		sysCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tid, "gflow-cc-listener"))
		title := "审批抄送通知"
		content := fmt.Sprintf("您收到一条审批抄送：%s（实例 %s）", evt.TaskName, evt.ProcessInstanceID)
		if rec, _ := findRecordByInstance(sysCtx, tid, evt.ProcessInstanceID); rec != nil && rec.BizTitle != "" {
			content = fmt.Sprintf("您收到一条审批抄送：%s（流程：%s，实例 %s）", rec.BizTitle, rec.FlowName, rec.InstanceId)
		}
		if err := notifyUsers(sysCtx, tid, []int64{uid}, title, content, "approval_cc"); err != nil {
			g.Log().Warningf(sysCtx, "写入抄送站内通知失败 instance=%s err=%v", evt.ProcessInstanceID, err)
		}
	}
}

// notifyUsers 向指定租户成员写入站内私信通知（hg_admin_notice type=3 私信）。
func notifyUsers(ctx context.Context, tenantId int64, userIds []int64, title, content, remark string) error {
	if tenantId <= 0 || len(userIds) == 0 {
		return nil
	}
	now := gtime.Now()
	for _, uid := range userIds {
		if uid <= 0 {
			continue
		}
		receiver, _ := json.Marshal([]int64{uid})
		if _, err := g.DB().Model("hg_admin_notice").Ctx(ctx).Data(g.Map{
			"title":      title,
			"type":       3,
			"tag":        0,
			"content":    content,
			"receiver":   string(receiver),
			"remark":     remark,
			"sort":       0,
			"status":     1,
			"created_by": 0,
			"updated_by": 0,
			"created_at": now,
			"updated_at": now,
			"tenant_id":  tenantId,
		}).Insert(); err != nil {
			g.Log().Warningf(ctx, "写入站内通知失败 tenant=%d uid=%d err=%v", tenantId, uid, err)
		}
	}
	return nil
}

// NotifyUsers 对业务层暴露站内通知写入能力。
func NotifyUsers(ctx context.Context, tenantId int64, userIds []int64, title, content, remark string) error {
	return notifyUsers(ctx, tenantId, userIds, title, content, remark)
}

// DelegateTarget 查找当前生效的离岗代审规则目标；无规则返回 0。
func DelegateTarget(ctx context.Context, tenantId, delegatorId int64) int64 {
	if tenantId <= 0 || delegatorId <= 0 {
		return 0
	}
	var row struct {
		DelegateeId int64 `orm:"delegatee_id"`
	}
	now := time.Now()
	err := g.DB().Model(consts.TableDelegate).Ctx(ctx).
		Fields("delegatee_id").
		Where("tenant_id", tenantId).
		Where("delegator_id", delegatorId).
		Where("status", consts.DelegateStatusActive).
		WhereNull("deleted_at").
		Where("start_time <= ?", now).
		Where("(end_time IS NULL OR end_time > ?)", now).
		OrderDesc("id").
		Limit(1).
		Scan(&row)
	if err != nil || row.DelegateeId <= 0 || row.DelegateeId == delegatorId {
		return 0
	}
	return row.DelegateeId
}

// autoRouteDelegate 任务分配到离岗成员时自动转交给代理人（防循环转交）。
func autoRouteDelegate(sysCtx context.Context, tid int64, evt gflowservice.TaskEvent) {
	if len(evt.ToUsers) == 0 || evt.TaskID == "" {
		return
	}
	assignee := strings.TrimSpace(evt.ToUsers[0])
	if assignee == "" {
		return
	}
	uid, err := strconv.ParseInt(assignee, 10, 64)
	if err != nil || uid <= 0 {
		return
	}
	delegateeId := DelegateTarget(sysCtx, tid, uid)
	if delegateeId <= 0 {
		return
	}
	engineMu.Lock()
	inst := engineInst
	engineMu.Unlock()
	if inst == nil || inst.WF == nil {
		return
	}
	ts := inst.WF.GetTaskService()
	actor := gflowservice.Actor{
		UserID: assignee, UserName: "system", TenantID: strconv.FormatInt(tid, 10), WorkflowAdmin: true,
	}
	task, terr := ts.GetTask(sysCtx, actor, evt.TaskID)
	if terr != nil || task == nil {
		return
	}
	if task.TaskType != constants.TaskTypeUserTask {
		return
	}
	if task.Assignee == nil || strings.TrimSpace(*task.Assignee) != assignee {
		return
	}
	if task.Status != string(enums.TaskStatusActive) {
		return
	}
	// 已由代审转交过的任务不再重复转交（防循环）。
	if task.Variables != nil && strings.Contains(*task.Variables, "[离岗代审]") {
		return
	}
	// 代理人同期不能再有生效委托规则时，跳过串联转交（防 A→B→C 串联）。
	if DelegateTarget(sysCtx, tid, delegateeId) > 0 {
		return
	}
	reason := "[离岗代审] 委托人离岗自动转交"
	if err := ts.Transfer(sysCtx, actor, evt.TaskID, strconv.FormatInt(delegateeId, 10), reason); err != nil {
		if _, rerr := ts.Reassign(sysCtx, actor, evt.TaskID, strconv.FormatInt(delegateeId, 10), reason); rerr != nil {
			g.Log().Warningf(sysCtx, "离岗代审自动转交失败 task=%s assignee=%s delegatee=%d transferErr=%v reassignErr=%v",
				evt.TaskID, assignee, delegateeId, err, rerr)
			return
		}
	}
	_ = notifyUsers(sysCtx, tid, []int64{delegateeId}, "离岗代审转交通知",
		fmt.Sprintf("您有新的离岗代审待办任务（任务 %s）", evt.TaskName), "approval_delegate")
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
	// 离岗代审自动路由不依赖业务台账是否已落库（任务分配到人即触发）。
	if evt.Type == gflowservice.TaskEventAssigned {
		autoRouteDelegate(sysCtx, tid, evt)
	}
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
		gflowservice.TaskEventClaimed, gflowservice.TaskEventForwarded, gflowservice.TaskEventAddSign,
		gflowservice.TaskEventReduceSign, gflowservice.TaskEventResolved:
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

	case gflowservice.TaskEventRecalled:
		// 收回（含终态 7 天内收回重开）：台账恢复 active 并清空完成时间。
		data := g.Map{"status": consts.InstanceStatusActive, "finished_at": nil}
		if evt.TaskName != "" {
			data["current_node"] = evt.TaskName
		}
		if evt.Reason != "" {
			data["last_comment"] = evt.Reason
		}
		if uerr := updateBizRecord(sysCtx, rec.Id, data); uerr != nil {
			g.Log().Warningf(sysCtx, "审批事件同步收回台账失败 instance=%s err=%v", evt.InstanceID, uerr)
		}

	case gflowservice.TaskEventReturned:
		data := g.Map{}
		if evt.TaskName != "" {
			data["current_node"] = evt.TaskName
		}
		if evt.Reason != "" {
			data["last_comment"] = evt.Reason
		}
		if rec.Status != consts.InstanceStatusActive {
			data["status"] = consts.InstanceStatusActive
			data["finished_at"] = nil
		}
		if len(data) > 0 {
			if uerr := updateBizRecord(sysCtx, rec.Id, data); uerr != nil {
				g.Log().Warningf(sysCtx, "审批事件同步退回台账失败 instance=%s err=%v", evt.InstanceID, uerr)
			}
		}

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
