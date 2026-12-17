package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	mainsysin "hotgo/internal/model/input/sysin"
)

// runtimeTreeJSONFromDef 解析详情页只读流程图所需的树形 JSON。
// 优先使用 flow_def.tree_json（流程停用后仍可读取）；历史 1.0 线性流程兜底由 nodes_json 转换。
func runtimeTreeJSONFromDef(def *FlowDefRow) string {
	if def == nil {
		return ""
	}
	raw := strings.TrimSpace(def.TreeJson)
	if raw != "" && raw != "{}" && raw != "[]" {
		return raw
	}
	specs, err := engine.ParseNodes(def.NodesJson)
	if err != nil || len(specs) == 0 {
		return raw
	}
	int64Strings := func(ids []int64) []string {
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			out = append(out, strconv.FormatInt(id, 10))
		}
		return out
	}
	nodes := make([]*engine.TreeNode, 0, len(specs))
	for i, sp := range specs {
		if sp == nil {
			continue
		}
		id := strings.TrimSpace(sp.NodeKey)
		if id == "" {
			id = fmt.Sprintf("node_%d", i+1)
		}
		name := strings.TrimSpace(sp.Name)
		if name == "" {
			name = id
		}
		ac := &engine.ApproverNodeConfig{Type: strings.TrimSpace(sp.ApproverType)}
		if ac.Type == "" {
			ac.Type = consts.ApproverTypeUser
		}
		if ac.Type == consts.ApproverTypeRole {
			ac.RoleIds = int64Strings(sp.RoleIds)
		} else {
			ac.UserIds = int64Strings(sp.UserIds)
		}
		if sp.SignMode == consts.ApprovalSignModeAll {
			ac.ApproveMode = consts.ApproveModeAll
		} else {
			ac.ApproveMode = consts.ApproveModeSingle
		}
		nodes = append(nodes, &engine.TreeNode{Id: id, Type: "approver", Name: name, Approver: ac})
	}
	if len(nodes) == 0 {
		return raw
	}
	encoded, merr := json.Marshal(&engine.FlowTree{Nodes: nodes})
	if merr != nil {
		return raw
	}
	return string(encoded)
}

type runtimeTreeMeta struct {
	nodeIDs       []string
	branchKeys    []string
	branchNodeIDs map[string][]string
}

func collectRuntimeTreeMeta(treeJSON string) *runtimeTreeMeta {
	meta := &runtimeTreeMeta{
		nodeIDs:       make([]string, 0),
		branchKeys:    make([]string, 0),
		branchNodeIDs: map[string][]string{},
	}
	tree, err := engine.ParseTree(treeJSON)
	if err != nil || tree == nil {
		return meta
	}
	seenNodes := map[string]bool{}
	seenBranches := map[string]bool{}
	var collectIDs func(nodes []*engine.TreeNode, out *[]string)
	collectIDs = func(nodes []*engine.TreeNode, out *[]string) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if id := strings.TrimSpace(n.Id); id != "" {
				*out = append(*out, id)
			}
			if n.Type == "conditionGroup" {
				for _, br := range n.Branches {
					if br != nil {
						collectIDs(br.Nodes, out)
					}
				}
				collectIDs(n.Nodes, out)
				continue
			}
			collectIDs(n.Nodes, out)
		}
	}
	var walk func(nodes []*engine.TreeNode)
	walk = func(nodes []*engine.TreeNode) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if id := strings.TrimSpace(n.Id); id != "" && !seenNodes[id] {
				seenNodes[id] = true
				meta.nodeIDs = append(meta.nodeIDs, id)
			}
			if n.Type == "conditionGroup" {
				for _, br := range n.Branches {
					if br == nil {
						continue
					}
					key := strings.TrimSpace(br.Key)
					if key == "" {
						continue
					}
					if !seenBranches[key] {
						seenBranches[key] = true
						meta.branchKeys = append(meta.branchKeys, key)
						ids := make([]string, 0)
						collectIDs(br.Nodes, &ids)
						meta.branchNodeIDs[key] = ids
					}
					walk(br.Nodes)
				}
				walk(n.Nodes)
				continue
			}
			walk(n.Nodes)
		}
	}
	walk(tree.Nodes)
	return meta
}

func runtimeExecutionAction(status string, endReason *string) string {
	end := ""
	if endReason != nil {
		end = strings.ToLower(strings.TrimSpace(*endReason))
	}
	switch end {
	case "approved":
		return "approved"
	case "rejected", "returned":
		return "rejected"
	case "canceled", "terminated", "withdrawn", "withdrawn_by_starter":
		return "canceled"
	}
	if end != "" {
		if strings.Contains(end, "驳回") || strings.Contains(end, "reject") || strings.Contains(end, "return") {
			return "rejected"
		}
		if strings.Contains(end, "通过") || strings.Contains(end, "approve") {
			return "approved"
		}
		if strings.Contains(end, "撤回") || strings.Contains(end, "withdraw") || strings.Contains(end, "terminat") {
			return "canceled"
		}
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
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

func runtimeTaskInFlight(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case string(enums.TaskStatusPending), string(enums.TaskStatusActive), string(enums.TaskStatusAssigned),
		string(enums.TaskStatusCreated), string(enums.TaskStatusSuspended), string(enums.TaskStatusDelegated),
		string(enums.TaskStatusWaiting):
		return true
	default:
		return false
	}
}

func parseRuntimeTime(raw string) *gtime.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return gtime.New(t)
		}
	}
	return nil
}

type runtimeNodeAccumulator struct {
	state          *sysin.InstanceNodeRuntimeState
	hasInFlight    bool
	hasRejected    bool
	hasCompleted   bool
	earliestActive time.Time
	assigneeSeen   map[string]bool
	recordTaskSeen map[string]bool
}

func buildNodeRuntimeStates(
	ctx context.Context,
	tenantId int64,
	treeJSON string,
	tasks []*gflowmodel.WfTask,
	history []*mainsysin.BizApprovalHistoryItem,
	executions []dto.ExecutionInfo,
	upcoming []dto.UpcomingNode,
) (map[string]*sysin.InstanceNodeRuntimeState, []string) {
	meta := collectRuntimeTreeMeta(treeJSON)
	members := loadMemberMap(ctx, tenantId, runtimeAssigneeIDs(tasks, executions))
	historyNames := map[string]string{}
	for _, item := range history {
		if item != nil && strings.TrimSpace(item.Assignee) != "" && strings.TrimSpace(item.AssigneeName) != "" {
			historyNames[strings.TrimSpace(item.Assignee)] = item.AssigneeName
		}
	}
	historyComments := map[string]string{}
	for _, item := range history {
		if item != nil && strings.TrimSpace(item.TaskId) != "" && strings.TrimSpace(item.Comment) != "" {
			historyComments[strings.TrimSpace(item.TaskId)] = item.Comment
		}
	}
	nameOf := func(uid string) string {
		uid = strings.TrimSpace(uid)
		if uid == "" {
			return ""
		}
		if n := historyNames[uid]; n != "" {
			return n
		}
		if m := members[uid]; m != nil {
			return m.displayName()
		}
		return ""
	}

	accs := map[string]*runtimeNodeAccumulator{}
	getAcc := func(nodeKey string) *runtimeNodeAccumulator {
		key := strings.TrimSpace(nodeKey)
		if acc, ok := accs[key]; ok {
			return acc
		}
		acc := &runtimeNodeAccumulator{
			state: &sysin.InstanceNodeRuntimeState{
				Status:    "pending",
				Assignees: make([]string, 0),
				Records:   make([]*sysin.InstanceNodeRuntimeRecord, 0),
			},
			assigneeSeen:   map[string]bool{},
			recordTaskSeen: map[string]bool{},
		}
		accs[key] = acc
		return acc
	}
	// 先为树上的全部节点建立 pending 基线，保证未到达节点也有明确状态。
	for _, id := range meta.nodeIDs {
		getAcc(id)
	}

	addAssignee := func(acc *runtimeNodeAccumulator, uid string) {
		name := nameOf(uid)
		if name == "" || acc.assigneeSeen[name] {
			return
		}
		acc.assigneeSeen[name] = true
		acc.state.Assignees = append(acc.state.Assignees, name)
	}
	markAction := func(acc *runtimeNodeAccumulator, action string) {
		switch action {
		case "approved":
			acc.hasCompleted = true
		case "rejected":
			acc.hasRejected = true
		}
	}

	sortedTasks := make([]*gflowmodel.WfTask, 0, len(tasks))
	for _, t := range tasks {
		if t != nil {
			sortedTasks = append(sortedTasks, t)
		}
	}
	sort.SliceStable(sortedTasks, func(i, j int) bool {
		if !sortedTasks[i].CreatedAt.Equal(sortedTasks[j].CreatedAt) {
			return sortedTasks[i].CreatedAt.Before(sortedTasks[j].CreatedAt)
		}
		return sortedTasks[i].ID < sortedTasks[j].ID
	})
	for _, t := range sortedTasks {
		if t.TaskType != "" && t.TaskType != constants.TaskTypeUserTask && t.TaskType != constants.TaskTypeCCTask {
			continue
		}
		key := strings.TrimSpace(t.TaskDefKey)
		if key == "" {
			key = strings.TrimSpace(t.Name)
		}
		if key == "" {
			continue
		}
		acc := getAcc(key)
		assignee := ""
		if t.Assignee != nil {
			assignee = strings.TrimSpace(*t.Assignee)
		}
		comment := ""
		if t.Comment != nil {
			comment = strings.TrimSpace(*t.Comment)
		}
		if comment == "" {
			comment = historyComments[strings.TrimSpace(t.ID)]
		}
		action := taskAction(t)
		if t.TaskType == constants.TaskTypeCCTask && !runtimeTaskInFlight(t.Status) {
			action = "approved"
		}
		tm := gtime.New(t.CreatedAt)
		if t.EndedAt != nil {
			tm = gtime.New(t.EndedAt)
		}
		if strings.TrimSpace(t.ID) != "" {
			acc.recordTaskSeen[strings.TrimSpace(t.ID)] = true
		}
		acc.state.Records = append(acc.state.Records, &sysin.InstanceNodeRuntimeRecord{
			TaskId: t.ID, UserId: assignee, UserName: nameOf(assignee), Action: action, Time: tm, Comment: comment,
		})
		if runtimeTaskInFlight(t.Status) {
			acc.hasInFlight = true
			addAssignee(acc, assignee)
			if acc.earliestActive.IsZero() || t.CreatedAt.Before(acc.earliestActive) {
				acc.earliestActive = t.CreatedAt
			}
		} else {
			markAction(acc, action)
		}
	}

	// 历史条目兜底（任务列表缺失时仍能补齐节点状态与办理记录）。
	for _, item := range history {
		if item == nil {
			continue
		}
		key := strings.TrimSpace(item.NodeKey)
		if key == "" {
			continue
		}
		acc := getAcc(key)
		if item.TaskId != "" && acc.recordTaskSeen[strings.TrimSpace(item.TaskId)] {
			continue
		}
		if item.TaskId != "" {
			acc.recordTaskSeen[strings.TrimSpace(item.TaskId)] = true
		}
		action := strings.ToLower(strings.TrimSpace(item.Action))
		if action == "" {
			action = "pending"
		}
		tm := item.EndedAt
		if tm == nil {
			tm = item.CreatedAt
		}
		acc.state.Records = append(acc.state.Records, &sysin.InstanceNodeRuntimeRecord{
			TaskId: item.TaskId, UserId: item.Assignee, UserName: item.AssigneeName, Action: action, Time: tm, Comment: item.Comment,
		})
		if action == "pending" {
			acc.hasInFlight = true
			addAssignee(acc, item.Assignee)
			if item.CreatedAt != nil && !item.CreatedAt.Time.IsZero() {
				if acc.earliestActive.IsZero() || item.CreatedAt.Time.Before(acc.earliestActive) {
					acc.earliestActive = item.CreatedAt.Time
				}
			}
		} else {
			markAction(acc, action)
		}
	}

	// 引擎 executions 兜底（加签子任务/抄送节点/轨迹任务补充）。
	var walkExec func(list []dto.ExecutionInfo)
	walkExec = func(list []dto.ExecutionInfo) {
		for _, ex := range list {
			key := strings.TrimSpace(ex.TaskDefKey)
			isSupportedType := ex.TaskType == "" || ex.TaskType == constants.TaskTypeUserTask || ex.TaskType == constants.TaskTypeCCTask
			if key != "" && isSupportedType {
				acc := getAcc(key)
				if ex.TaskID == "" || !acc.recordTaskSeen[strings.TrimSpace(ex.TaskID)] {
					if ex.TaskID != "" {
						acc.recordTaskSeen[strings.TrimSpace(ex.TaskID)] = true
					}
					assignee := ""
					if ex.Assignee != nil {
						assignee = strings.TrimSpace(*ex.Assignee)
					}
					comment := ""
					if ex.Comment != nil {
						comment = strings.TrimSpace(*ex.Comment)
					}
					action := runtimeExecutionAction(ex.Status, ex.EndReason)
					if ex.TaskType == constants.TaskTypeCCTask && !runtimeTaskInFlight(ex.Status) {
						action = "approved"
					}
					tm := parseRuntimeTime(ex.EndedAt)
					if tm == nil {
						tm = parseRuntimeTime(ex.ClaimedAt)
					}
					acc.state.Records = append(acc.state.Records, &sysin.InstanceNodeRuntimeRecord{
						TaskId: ex.TaskID, UserId: assignee, UserName: nameOf(assignee), Action: action, Time: tm, Comment: comment,
					})
					if runtimeTaskInFlight(ex.Status) {
						acc.hasInFlight = true
						addAssignee(acc, assignee)
						if acc.earliestActive.IsZero() {
							if parsed := parseRuntimeTime(ex.ClaimedAt); parsed != nil && !parsed.Time.IsZero() {
								acc.earliestActive = parsed.Time
							}
						}
					} else {
						markAction(acc, action)
					}
				}
			}
			if len(ex.SubExecutions) > 0 {
				walkExec(ex.SubExecutions)
			}
		}
	}
	walkExec(executions)

	// 未到达的后续节点（upcoming）确保存在待到达条目。
	for _, u := range upcoming {
		if key := strings.TrimSpace(u.NodeID); key != "" {
			getAcc(key)
		}
	}

	now := time.Now()
	states := make(map[string]*sysin.InstanceNodeRuntimeState, len(accs))
	matched := make([]string, 0, len(meta.branchKeys))
	visited := map[string]bool{}
	for key, acc := range accs {
		sort.SliceStable(acc.state.Records, func(i, j int) bool {
			a, b := acc.state.Records[i], acc.state.Records[j]
			if a == nil || b == nil {
				return a != nil
			}
			if a.Time == nil || b.Time == nil {
				return a.Time != nil
			}
			if !a.Time.Time.Equal(b.Time.Time) {
				return a.Time.Time.Before(b.Time.Time)
			}
			return a.TaskId < b.TaskId
		})
		// 状态按当前在途优先，否则取该节点按时间排序后的最新一轮结果，避免驳回重提通过后仍误标 rejected。
		if acc.hasInFlight {
			acc.state.Status = "current"
		} else {
			latestOutcome := ""
			for i := len(acc.state.Records) - 1; i >= 0; i-- {
				r := acc.state.Records[i]
				if r == nil {
					continue
				}
				if r.Action == "approved" || r.Action == "rejected" {
					latestOutcome = r.Action
					break
				}
			}
			switch latestOutcome {
			case "approved":
				acc.state.Status = "completed"
			case "rejected":
				acc.state.Status = "rejected"
			default:
				if acc.hasCompleted {
					acc.state.Status = "completed"
				} else if acc.hasRejected {
					acc.state.Status = "rejected"
				} else {
					acc.state.Status = "pending"
				}
			}
		}
		if acc.state.Status == "current" && !acc.earliestActive.IsZero() {
			minutes := int64(now.Sub(acc.earliestActive).Minutes())
			if minutes < 0 {
				minutes = 0
			}
			acc.state.StayMinutes = minutes
		}
		if acc.state.Assignees == nil {
			acc.state.Assignees = make([]string, 0)
		}
		if acc.state.Records == nil {
			acc.state.Records = make([]*sysin.InstanceNodeRuntimeRecord, 0)
		}
		if len(acc.state.Records) > 0 || acc.state.Status != "pending" {
			visited[key] = true
		}
		states[key] = acc.state
	}
	for _, branchKey := range meta.branchKeys {
		for _, nodeID := range meta.branchNodeIDs[branchKey] {
			if visited[nodeID] {
				matched = append(matched, branchKey)
				break
			}
		}
	}
	return states, matched
}

func runtimeAssigneeIDs(tasks []*gflowmodel.WfTask, executions []dto.ExecutionInfo) []string {
	ids := make([]string, 0)
	seen := map[string]bool{}
	add := func(raw string) {
		v := strings.TrimSpace(raw)
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		ids = append(ids, v)
	}
	for _, t := range tasks {
		if t != nil && t.Assignee != nil {
			add(*t.Assignee)
		}
	}
	var walk func(list []dto.ExecutionInfo)
	walk = func(list []dto.ExecutionInfo) {
		for _, ex := range list {
			if ex.Assignee != nil {
				add(*ex.Assignee)
			}
			if len(ex.SubExecutions) > 0 {
				walk(ex.SubExecutions)
			}
		}
	}
	walk(executions)
	return ids
}
