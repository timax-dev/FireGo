package sys

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	mainsysin "hotgo/internal/model/input/sysin"
)

func strPtr(v string) *string { return &v }

func TestBuildInstanceRuntimeStatesHardening(t *testing.T) {
	ctx := context.Background()
	treeJSON := `{"nodes":[
		{"id":"node_1","type":"approver","name":"一审"},
		{"id":"branch_grp","type":"conditionGroup","name":"金额条件","branches":[
			{"key":"br_low","name":"小额","nodes":[{"id":"node_cc","type":"cc","name":"抄送财务"}]},
			{"key":"br_def","name":"默认","isDefault":true,"nodes":[{"id":"node_big","type":"approver","name":"大额审批"}]}
		],"nodes":[{"id":"node_merge","type":"approver","name":"汇合终审"}]}
	]}`

	t.Run("userTask计算真实停留分钟数与ccTask标记completed和汇合节点初始化", func(t *testing.T) {
		fifteenMinAgo := time.Now().Add(-15 * time.Minute)
		tasks := []*gflowmodel.WfTask{
			{
				ID:         "t_cc_1",
				TaskDefKey: "node_cc",
				TaskType:   constants.TaskTypeCCTask,
				Assignee:   strPtr("u_liufang"),
				Status:     string(enums.TaskStatusCompleted),
				CreatedAt:  fifteenMinAgo.Add(-5 * time.Minute),
			},
			{
				ID:         "t_merge_1",
				TaskDefKey: "node_merge",
				TaskType:   constants.TaskTypeUserTask,
				Assignee:   strPtr("u_liming"),
				Status:     string(enums.TaskStatusPending),
				CreatedAt:  fifteenMinAgo,
			},
		}
		states, matched := buildNodeRuntimeStates(ctx, 8, treeJSON, tasks, nil, nil, nil)
		if states["node_merge"] == nil {
			t.Fatalf("汇合后节点 node_merge 未初始化")
		}
		if states["node_merge"].Status != "current" {
			t.Fatalf("node_merge 应为 current，实际 %+v", states["node_merge"])
		}
		if states["node_merge"].StayMinutes < 14 {
			t.Fatalf("node_merge StayMinutes 应 >= 14，实际 %d", states["node_merge"].StayMinutes)
		}
		if states["node_cc"] == nil || states["node_cc"].Status != "completed" {
			t.Fatalf("抄送节点 node_cc 应为 completed，实际 %+v", states["node_cc"])
		}
		if len(matched) == 0 || matched[0] != "br_low" {
			t.Fatalf("抄送分支 br_low 应被识别为已命中分支，实际 %v", matched)
		}
		if states["node_big"] == nil || states["node_big"].Status != "pending" {
			t.Fatalf("未走分支节点 node_big 应为 pending，实际 %+v", states["node_big"])
		}
	})

	t.Run("驳回后重提并通过时按时间顺序解析为completed而非卡死rejected", func(t *testing.T) {
		simpleTree := `{"nodes":[{"id":"node_review","type":"approver","name":"审核"}]}`
		executions := []dto.ExecutionInfo{
			{
				TaskID:     "t_round1",
				TaskDefKey: "node_review",
				TaskType:   constants.TaskTypeUserTask,
				Assignee:   strPtr("u_liufang"),
				Status:     string(enums.TaskStatusReturned),
				Comment:    strPtr("首次驳回"),
				EndedAt:    "2026-12-17 10:00:00",
			},
			{
				TaskID:     "t_round2",
				TaskDefKey: "node_review",
				TaskType:   constants.TaskTypeUserTask,
				Assignee:   strPtr("u_liufang"),
				Status:     string(enums.TaskStatusCompleted),
				Comment:    strPtr("重提通过"),
				EndedAt:    "2026-12-17 10:15:00",
			},
		}
		states, _ := buildNodeRuntimeStates(ctx, 8, simpleTree, nil, nil, executions, nil)
		st := states["node_review"]
		if st == nil || st.Status != "completed" {
			t.Fatalf("驳回后重提并通过应为 completed，实际 %+v", st)
		}
		if len(st.Records) != 2 || st.Records[0].Action != "rejected" || st.Records[1].Action != "approved" {
			t.Fatalf("记录应按时间排序保留两轮轨迹，实际 %+v", st.Records)
		}
	})

	t.Run("history兜底回填StayMinutes", func(t *testing.T) {
		simpleTree := `{"nodes":[{"id":"node_hist","type":"approver","name":"兜底审批"}]}`
		twentyMinAgo := gtime.NewFromTime(time.Now().Add(-20 * time.Minute))
		history := []*mainsysin.BizApprovalHistoryItem{
			{
				TaskId:       "t_h1",
				NodeKey:      "node_hist",
				Assignee:     "u_liming",
				AssigneeName: "李明",
				Action:       "pending",
				CreatedAt:    twentyMinAgo,
			},
		}
		states, _ := buildNodeRuntimeStates(ctx, 8, simpleTree, nil, history, nil, nil)
		st := states["node_hist"]
		if st == nil || st.Status != "current" || st.StayMinutes < 19 {
			t.Fatalf("history 兜底路径应计算 StayMinutes >= 19，实际 %+v", st)
		}
	})
}
