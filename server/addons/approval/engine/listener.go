package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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

// NewCCTaskCreatedListener 创建抄送任务创建监听器：写入租户结构化站内通知（hg_admin_notice 私信）。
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
		bizTitle := evt.TaskName
		flowName := ""
		if rec, _ := findRecordByInstance(sysCtx, tid, evt.ProcessInstanceID); rec != nil {
			if rec.BizTitle != "" {
				bizTitle = rec.BizTitle
			}
			flowName = rec.FlowName
		}
		title, content, remark := BuildStructuredNotice("cc", bizTitle, evt.TaskName, "", flowName, evt.ProcessInstanceID)
		if err := notifyUsers(sysCtx, tid, []int64{uid}, title, content, remark); err != nil {
			g.Log().Warningf(sysCtx, "写入抄送站内通知失败 instance=%s err=%v", evt.ProcessInstanceID, err)
		}
	}
}

// BuildStructuredNotice 统一构造全生命周期结构化站内通知。
// kind: todo/approved/rejected/transfer/delegate/cc/urge/timeout_remind
// 返回标题、正文（末尾带可读查看路径）与 remark JSON 元数据（含 kind/instanceId/jumpPath）。
func BuildStructuredNotice(kind, bizTitle, nodeName, actorName, comment, instanceId string) (title, content, remark string) {
	kind = strings.TrimSpace(kind)
	bizTitle = strings.TrimSpace(bizTitle)
	if bizTitle == "" {
		bizTitle = "审批单"
	}
	nodeName = strings.TrimSpace(nodeName)
	actorName = strings.TrimSpace(actorName)
	comment = strings.TrimSpace(comment)
	instanceId = strings.TrimSpace(instanceId)
	jumpPath := ""
	if instanceId != "" {
		jumpPath = "/approval/task?instanceId=" + url.QueryEscape(instanceId)
	}
	switch kind {
	case "todo":
		title = fmt.Sprintf("待您审批：『%s』— %s", bizTitle, nodeName)
		content = fmt.Sprintf("您有一条待审批任务『%s』", bizTitle)
		if nodeName != "" {
			content += "（节点：" + nodeName + "）"
		}
		if actorName != "" {
			content += "，发起/分派：" + actorName
		}
	case "approved":
		title = fmt.Sprintf("审批已通过：『%s』", bizTitle)
		content = fmt.Sprintf("您的审批单『%s』已审批通过", bizTitle)
		if nodeName != "" {
			content += "（节点：" + nodeName + "）"
		}
		if actorName != "" {
			content += "，审批人：" + actorName
		}
		if comment != "" {
			content += "，审批意见：" + comment
		}
	case "rejected":
		title = fmt.Sprintf("审批已驳回：『%s』", bizTitle)
		content = fmt.Sprintf("您的审批单『%s』已被驳回", bizTitle)
		if nodeName != "" {
			content += "，驳回节点：" + nodeName
		}
		if actorName != "" {
			content += "，审批人：" + actorName
		}
		if comment != "" {
			content += "，审批意见：" + comment
		}
	case "transfer":
		title = fmt.Sprintf("收到转办审批：『%s』— %s", bizTitle, nodeName)
		content = fmt.Sprintf("您收到一条转办审批任务『%s』", bizTitle)
		if nodeName != "" {
			content += "（节点：" + nodeName + "）"
		}
		if actorName != "" {
			content += "，转办人：" + actorName
		}
		if comment != "" {
			content += "，说明：" + comment
		}
	case "delegate":
		title = fmt.Sprintf("收到委派审批：『%s』— %s", bizTitle, nodeName)
		content = fmt.Sprintf("您收到一条委派审批任务『%s』", bizTitle)
		if nodeName != "" {
			content += "（节点：" + nodeName + "）"
		}
		if actorName != "" {
			content += "，委派人：" + actorName
		}
		if comment != "" {
			content += "，说明：" + comment
		}
	case "cc":
		title = fmt.Sprintf("收到抄送：『%s』", bizTitle)
		content = fmt.Sprintf("您收到一条审批抄送『%s』", bizTitle)
		if nodeName != "" {
			content += "（节点：" + nodeName + "）"
		}
		if comment != "" {
			content += "，说明：" + comment
		}
	case "urge":
		title = fmt.Sprintf("审批催办：『%s』", bizTitle)
		content = fmt.Sprintf("您有审批单据待处理『%s』", bizTitle)
		if actorName != "" {
			content += "，催办人：" + actorName
		}
		if comment != "" {
			content += "，催办留言：" + comment
		}
	case "timeout_remind":
		title = fmt.Sprintf("审批超时提醒：『%s』— %s", bizTitle, nodeName)
		content = fmt.Sprintf("审批单『%s』在节点「%s」已超时，请尽快处理", bizTitle, nodeName)
	default:
		title = fmt.Sprintf("审批通知：『%s』", bizTitle)
		content = fmt.Sprintf("审批单『%s』状态更新", bizTitle)
		if comment != "" {
			content += "：" + comment
		}
	}
	if jumpPath != "" {
		content += "；查看：" + jumpPath
	}
	meta := map[string]interface{}{
		"kind":       kind,
		"instanceId": instanceId,
		"jumpPath":   jumpPath,
	}
	if raw, err := json.Marshal(meta); err == nil {
		remark = string(raw)
	}
	return
}

func notifyStructuredUsers(ctx context.Context, tenantId int64, userIds []int64, kind, bizTitle, nodeName, actorName, comment, instanceId string) {
	if tenantId <= 0 || len(userIds) == 0 {
		return
	}
	title, content, remark := BuildStructuredNotice(kind, bizTitle, nodeName, actorName, comment, instanceId)
	_ = notifyUsers(ctx, tenantId, userIds, title, content, remark)
}

func parseNoticeUserIDs(raws []string) []int64 {
	out := make([]int64, 0, len(raws))
	seen := map[int64]bool{}
	for _, raw := range raws {
		uid, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		out = append(out, uid)
	}
	return out
}

// ParseNodeTimeout 从流程定义 DSL 中解析指定节点的超时策略。
func ParseNodeTimeout(definitionJSON, taskDefKey string) (int, string) {
	if strings.TrimSpace(definitionJSON) == "" || strings.TrimSpace(taskDefKey) == "" {
		return 0, ""
	}
	var doc struct {
		Metadata struct {
			Nodes []struct {
				ID            string `json:"id"`
				Configuration struct {
					Timeout *struct {
						DueInMinutes int    `json:"dueInMinutes"`
						Action       string `json:"action"`
					} `json:"timeout"`
				} `json:"configuration"`
			} `json:"nodes"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(definitionJSON), &doc); err != nil {
		return 0, ""
	}
	for _, node := range doc.Metadata.Nodes {
		if node.ID == taskDefKey && node.Configuration.Timeout != nil {
			action := strings.TrimSpace(node.Configuration.Timeout.Action)
			if action == "" {
				action = "remind"
			}
			return node.Configuration.Timeout.DueInMinutes, action
		}
	}
	return 0, ""
}

// LookupNodeTimeout 读取流程定义节点的超时分钟数与动作。
func LookupNodeTimeout(ctx context.Context, e *Engine, processID, taskDefKey string) (int, string) {
	if e == nil || e.WF == nil || strings.TrimSpace(processID) == "" || strings.TrimSpace(taskDefKey) == "" {
		return 0, ""
	}
	procDef, err := e.WF.GetProcessService().Get(ctx, processID)
	if err != nil || procDef == nil {
		return 0, ""
	}
	return ParseNodeTimeout(procDef.DefinitionJSON, taskDefKey)
}

func parseNodeRejectStrategy(definitionJSON, taskDefKey string) string {
	if strings.TrimSpace(definitionJSON) == "" || strings.TrimSpace(taskDefKey) == "" {
		return ""
	}
	var doc struct {
		Metadata struct {
			Nodes []struct {
				ID            string `json:"id"`
				Configuration struct {
					Reject *struct {
						Strategy string `json:"strategy"`
					} `json:"reject"`
				} `json:"configuration"`
			} `json:"nodes"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(definitionJSON), &doc); err != nil {
		return ""
	}
	for _, node := range doc.Metadata.Nodes {
		if node.ID == taskDefKey && node.Configuration.Reject != nil {
			action := strings.TrimSpace(node.Configuration.Reject.Strategy)
			if action == "" {
				action = consts.RejectStrategyTerminate
			}
			return action
		}
	}
	return ""
}

func lookupNodeRejectStrategy(ctx context.Context, processID, taskDefKey string) string {
	if strings.TrimSpace(processID) == "" || strings.TrimSpace(taskDefKey) == "" {
		return ""
	}
	engineMu.Lock()
	inst := engineInst
	engineMu.Unlock()
	if inst == nil || inst.WF == nil {
		return ""
	}
	procDef, err := inst.WF.GetProcessService().Get(ctx, processID)
	if err != nil || procDef == nil {
		return ""
	}
	return parseNodeRejectStrategy(procDef.DefinitionJSON, taskDefKey)
}

// ensureDueDateFallback 任务创建事件兜底补齐 due_date：若引擎未自动写入且节点配置了 timeout.dueInMinutes，则调用 SetDueDate 补齐。
func ensureDueDateFallback(sysCtx context.Context, tid int64, evt gflowservice.TaskEvent) {
	if evt.TaskID == "" || evt.ProcessID == "" || evt.TaskDefKey == "" || tid <= 0 {
		return
	}
	engineMu.Lock()
	e := engineInst
	engineMu.Unlock()
	if e == nil || e.WF == nil {
		return
	}
	ts := e.WF.GetTaskService()
	lookupActor := gflowservice.Actor{
		UserID: "system", UserName: "system", TenantID: strconv.FormatInt(tid, 10), WorkflowAdmin: true,
	}
	task, err := ts.GetTask(sysCtx, lookupActor, evt.TaskID)
	if err != nil || task == nil || task.DueDate != nil {
		return
	}
	dueInMinutes, _ := LookupNodeTimeout(sysCtx, e, evt.ProcessID, evt.TaskDefKey)
	if dueInMinutes <= 0 {
		return
	}
	due := time.Now().Add(time.Duration(dueInMinutes) * time.Minute)
	if serr := ts.SetDueDate(sysCtx, lookupActor, evt.TaskID, due); serr != nil {
		g.Log().Warningf(sysCtx, "兜底写入任务到期时间失败 task=%s err=%v", evt.TaskID, serr)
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
		// 仅 Reassign 兜底分支补发结构化通知；Transfer 成功时引擎会触发 TaskEventForwarded 统一发送，避免重复。
		bizTitle := evt.TaskName
		if rec, rerr := findRecordByInstance(sysCtx, tid, evt.InstanceID); rerr == nil && rec != nil && strings.TrimSpace(rec.BizTitle) != "" {
			bizTitle = rec.BizTitle
		}
		title, content, remark := BuildStructuredNotice("transfer", bizTitle, evt.TaskName, "系统", reason, evt.InstanceID)
		_ = notifyUsers(sysCtx, tid, []int64{delegateeId}, title, content, remark)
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
	if evt.Type == gflowservice.TaskEventAssigned || evt.Type == gflowservice.TaskEventCandidateCreated {
		ensureDueDateFallback(sysCtx, tid, evt)
	}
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
		// 首次任务分配事件可能早于业务台账写入：仍向办理人发送结构化待审通知（实例ID可直达）。
		if evt.Type == gflowservice.TaskEventAssigned || evt.Type == gflowservice.TaskEventCandidateCreated {
			notifyTodoArrival(sysCtx, tid, evt, evt.ProcessName, evt.FromUser)
		}
		return
	}
	if evt.Type == gflowservice.TaskEventAssigned || evt.Type == gflowservice.TaskEventCandidateCreated {
		notifyTodoArrival(sysCtx, tid, evt, rec.BizTitle, evt.FromUser)
	}
	if evt.Type == gflowservice.TaskEventForwarded {
		kind := "transfer"
		engineMu.Lock()
		e := engineInst
		engineMu.Unlock()
		if e != nil && e.WF != nil {
			lookupActor := gflowservice.Actor{
				UserID: "system", UserName: "system", TenantID: strconv.FormatInt(tid, 10), WorkflowAdmin: true,
			}
			if t, terr := e.WF.GetTaskService().GetTask(sysCtx, lookupActor, evt.TaskID); terr == nil && t != nil && ((t.Owner != nil && strings.TrimSpace(*t.Owner) != "") || (t.DelegateFrom != nil && strings.TrimSpace(*t.DelegateFrom) != "")) {
				kind = "delegate"
			}
		}
		notifyStructuredUsers(sysCtx, tid, parseNoticeUserIDs(evt.ToUsers), kind, rec.BizTitle, evt.TaskName,
			lookupMemberName(sysCtx, tid, evt.FromUser), evt.Reason, rec.InstanceId)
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
		// 非终止类驳回策略（toStarter/toPrev/toNode）实例仍保持运行中，不能落终态驳回；
		// 仅终止类驳回（terminate/默认）立即落驳回终态。
		strategy := lookupNodeRejectStrategy(sysCtx, evt.ProcessID, evt.TaskDefKey)
		if strategy != "" && strategy != consts.RejectStrategyTerminate {
			data := g.Map{"status": consts.InstanceStatusActive, "finished_at": nil}
			if comment != "" {
				data["last_comment"] = comment
			}
			if evt.TaskName != "" {
				data["current_node"] = evt.TaskName
			}
			_ = updateBizRecord(sysCtx, rec.Id, data)
			return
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
func notifyTodoArrival(sysCtx context.Context, tid int64, evt gflowservice.TaskEvent, bizTitle, fromUser string) {
	userIds := parseNoticeUserIDs(evt.ToUsers)
	if len(userIds) == 0 {
		return
	}
	if strings.TrimSpace(bizTitle) == "" {
		bizTitle = evt.ProcessName
	}
	if strings.TrimSpace(bizTitle) == "" {
		bizTitle = "审批单"
	}
	notifyStructuredUsers(sysCtx, tid, userIds, "todo", bizTitle, evt.TaskName,
		lookupMemberName(sysCtx, tid, fromUser), "", evt.InstanceID)
}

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
	// 流程终态通过/驳回：通知发起人（结构化站内通知，remark 含 jumpPath）。
	if rec.SubmitterId > 0 {
		kind := ""
		switch status {
		case consts.InstanceStatusApproved:
			kind = "approved"
		case consts.InstanceStatusRejected:
			kind = "rejected"
		}
		if kind != "" {
			nodeName := evt.TaskName
			if nodeName == "" {
				nodeName = rec.CurrentNode
			}
			notifyStructuredUsers(ctx, rec.TenantId, []int64{rec.SubmitterId}, kind, rec.BizTitle, nodeName,
				lookupMemberName(ctx, rec.TenantId, evt.FromUser), comment, rec.InstanceId)
		}
	}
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
