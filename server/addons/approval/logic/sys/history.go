package sys

import (
	"context"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	mainsysin "hotgo/internal/model/input/sysin"
)

// buildInstanceHistory 汇总实例的运行中任务与归档任务，生成审批历史时间线。
func buildInstanceHistory(ctx context.Context, tenantId int64, instanceId string, actor gflowservice.Actor) ([]*mainsysin.BizApprovalHistoryItem, []*gflowmodel.WfTask, error) {
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return nil, nil, err
	}
	ts := e.WF.GetTaskService()
	taskMap := map[string]*gflowmodel.WfTask{}
	histCtx := gflowservice.SetUserToCtx(ctx, &actor)
	if hist, herr := ts.GetHistoryTasksByProcessInstanceID(histCtx, instanceId); herr == nil {
		for _, t := range hist {
			if t != nil && t.TaskType == constants.TaskTypeUserTask {
				taskMap[t.ID] = t
			}
		}
	}
	active, _, aerr := ts.GetTaskList(ctx, actor, &dto.TaskQuery{
		InstanceID:  &instanceId,
		TaskTypes:   []string{constants.TaskTypeUserTask},
		PageRequest: dto.PageRequest{Page: 1, PageSize: 200},
	})
	if aerr == nil {
		for _, t := range active {
			if t != nil && t.TaskType == constants.TaskTypeUserTask {
				taskMap[t.ID] = t
			}
		}
	}

	tasks := make([]*gflowmodel.WfTask, 0, len(taskMap))
	assigneeIds := make([]string, 0, len(taskMap))
	for _, t := range taskMap {
		tasks = append(tasks, t)
		if t.Assignee != nil && *t.Assignee != "" {
			assigneeIds = append(assigneeIds, *t.Assignee)
		}
	}
	sort.SliceStable(tasks, func(i, j int) bool {
		if !tasks[i].CreatedAt.Equal(tasks[j].CreatedAt) {
			return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
		}
		return tasks[i].ID < tasks[j].ID
	})
	members := loadMemberMap(ctx, tenantId, assigneeIds)

	items := make([]*mainsysin.BizApprovalHistoryItem, 0, len(tasks))
	for _, t := range tasks {
		assignee := ""
		if t.Assignee != nil {
			assignee = *t.Assignee
		}
		assigneeName, avatar := "", ""
		if m, ok := members[assignee]; ok {
			assigneeName = m.displayName()
			avatar = m.Avatar
		}
		comment := ""
		if t.Comment != nil {
			comment = *t.Comment
		}
		if comment == "" {
			comment = engine.LookupTaskComment(tenantId, t.ID)
		}
		var endedAt *gtime.Time
		if t.EndedAt != nil {
			gt := gtime.New(t.EndedAt)
			endedAt = gt
		}
		createdAt := gtime.New(t.CreatedAt)
		items = append(items, &mainsysin.BizApprovalHistoryItem{
			TaskId:       t.ID,
			NodeKey:      t.TaskDefKey,
			NodeName:     t.Name,
			Assignee:     assignee,
			AssigneeName: assigneeName,
			Avatar:       avatar,
			Action:       taskAction(t),
			Comment:      comment,
			Status:       t.Status,
			CreatedAt:    createdAt,
			EndedAt:      endedAt,
		})
	}
	return items, tasks, nil
}

func taskAction(t *gflowmodel.WfTask) string {
	endReason := ""
	if t.EndReason != nil {
		endReason = strings.TrimSpace(*t.EndReason)
	}
	switch strings.ToLower(endReason) {
	case "approved":
		return "approved"
	case "rejected":
		return "rejected"
	case "canceled", "terminated", "withdrawn":
		return "canceled"
	}
	lower := strings.ToLower(endReason)
	if lower != "" {
		if strings.Contains(lower, "驳回") || strings.Contains(lower, "reject") {
			return "rejected"
		}
		if strings.Contains(lower, "通过") || strings.Contains(lower, "approved") {
			return "approved"
		}
		if strings.Contains(lower, "撤回") || strings.Contains(lower, "withdraw") {
			return "canceled"
		}
	}
	switch t.Status {
	case string(enums.TaskStatusCompleted):
		return "approved"
	case string(enums.TaskStatusReturned):
		return "rejected"
	case string(enums.TaskStatusWithdrawn), string(enums.TaskStatusTerminated):
		return "canceled"
	default:
		return "pending"
	}
}

// buildNodeProgress 基于流程定义节点与审批历史构建节点进度。
func buildNodeProgress(ctx context.Context, flowKey string, history []*mainsysin.BizApprovalHistoryItem) []*sysin.InstanceNodeProgress {
	steps := make([]*sysin.InstanceNodeProgress, 0)
	def, _ := loadFlowDefByKey(ctx, flowKey)
	if def != nil {
		if nodes, err := engine.ParseNodes(def.NodesJson); err == nil {
			for _, n := range nodes {
				steps = append(steps, &sysin.InstanceNodeProgress{
					NodeKey:  n.NodeKey,
					NodeName: n.Name,
					SignMode: n.SignMode,
					Status:   "pending",
				})
			}
		}
	}
	if len(steps) == 0 {
		seen := map[string]bool{}
		for _, item := range history {
			if seen[item.NodeKey] {
				continue
			}
			seen[item.NodeKey] = true
			steps = append(steps, &sysin.InstanceNodeProgress{NodeKey: item.NodeKey, NodeName: item.NodeName, Status: "pending"})
		}
	}
	for _, step := range steps {
		hasPending := false
		hasApproved := false
		hasRejected := false
		for _, item := range history {
			if !strings.EqualFold(item.NodeKey, step.NodeKey) {
				continue
			}
			switch item.Action {
			case "approved":
				hasApproved = true
			case "rejected":
				hasRejected = true
			case "pending":
				hasPending = true
			}
		}
		switch {
		case hasRejected:
			step.Status = "rejected"
		case hasPending:
			// 会签场景下即使部分审批人已同意，只要仍有未决任务，节点仍处于 current 审批中。
			step.Status = "current"
		case hasApproved:
			step.Status = "approved"
		default:
			step.Status = "pending"
		}
	}
	return steps
}
