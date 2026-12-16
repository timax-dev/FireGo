package engine

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type testCollector struct {
	mu     sync.Mutex
	events []*sysin.BizApprovalEvent
}

func (c *testCollector) OnApprovalEvent(ctx context.Context, evt *sysin.BizApprovalEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, evt)
	return nil
}

func (c *testCollector) has(instanceId, eventType string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.events {
		if e.InstanceId == instanceId && e.EventType == eventType {
			return true
		}
	}
	return false
}

func (c *testCollector) count(instanceId, eventType string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, e := range c.events {
		if e.InstanceId == instanceId && e.EventType == eventType {
			n++
		}
	}
	return n
}

func requireVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("审批引擎测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func sysTenantCtx(tenantId int64) context.Context {
	return contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tenantId, "approval-engine-test"))
}

func insertRecord(t *testing.T, tenantId int64, instanceId, bizType string, bizId int64) int64 {
	t.Helper()
	id, err := bizRecordModel(sysTenantCtx(tenantId)).Data(g.Map{
		"tenant_id":      tenantId,
		"instance_id":    instanceId,
		"flow_key":       "test",
		"flow_name":      "test",
		"biz_type":       bizType,
		"biz_id":         bizId,
		"biz_title":      "测试单据",
		"summary":        "测试摘要",
		"submitter_id":   11,
		"current_node":   "发起",
		"status":         "active",
		"created_at":     gtime.Now(),
		"updated_at":     gtime.Now(),
		"submitter_name": "刘芳",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("插入审批台账失败: %v", err)
	}
	return id
}

func waitTask(t *testing.T, ts gflowservice.TaskService, tenantId, assignee, instanceId string, timeout time.Duration) *struct {
	ID   string
	Name string
} {
	t.Helper()
	deadline := time.Now().Add(timeout)
	actor := gflowservice.Actor{UserID: assignee, TenantID: tenantId}
	for {
		tasks, _, err := ts.GetTaskList(context.Background(), actor, &dto.TaskQuery{
			Assignee:   assignee,
			InstanceID: &instanceId,
			PageRequest: dto.PageRequest{
				Page:     1,
				PageSize: 50,
				Status:   []string{"pending", "active", "created", "assigned"},
			},
		})
		if err == nil {
			for _, task := range tasks {
				if task.TaskType == "userTask" {
					return &struct {
						ID   string
						Name string
					}{ID: task.ID, Name: task.Name}
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待租户 %s 成员 %s 在实例 %s 的待办超时（err=%v）", tenantId, assignee, instanceId, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func waitEvent(t *testing.T, c *testCollector, instanceId, eventType string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if c.has(instanceId, eventType) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待回调事件 %s（实例 %s）超时", eventType, instanceId)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func waitRecordStatus(t *testing.T, tenantId int64, instanceId, want string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		rec, err := findRecordByInstance(sysTenantCtx(tenantId), tenantId, instanceId)
		if err == nil && rec != nil && rec.Status == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待台账状态变为 %s 超时，当前 rec=%+v err=%v", want, rec, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func deployTestFlow(t *testing.T, e *Engine, flowKey, name string, nodes []*NodeSpec) {
	t.Helper()
	dsl, _, err := CompileNodes(flowKey, name, "engine test flow", nodes)
	if err != nil {
		t.Fatalf("编译 DSL 失败: %v", err)
	}
	if err = ValidateDSL(dsl); err != nil {
		t.Fatalf("校验 DSL 失败: %v", err)
	}
	actor := gflowservice.Actor{UserID: "8", UserName: "ameng", TenantID: "8", WorkflowAdmin: true}
	category := "test"
	description := "engine test flow"
	proc := &model.WfProcess{
		ProcessKey:     flowKey,
		Name:           name,
		Category:       &category,
		Description:    &description,
		DefinitionJSON: dsl,
		Status:         string(enums.ProcessStatusActive),
		TenantID:       "8",
		CreatedBy:      "8",
	}
	if _, err = e.WF.GetProcessService().Deploy(context.Background(), actor, proc, true); err != nil {
		t.Fatalf("部署流程失败: %v", err)
	}
}

func TestApprovalEngine(t *testing.T) {
	requireVerifyDB(t)
	ctx := context.Background()
	e, err := EnsureEngine(ctx)
	if err != nil {
		t.Fatalf("初始化 gflow-engine 失败: %v", err)
	}
	ts := e.WF.GetTaskService()
	rs := e.WF.GetRuntimeService()

	bizType := fmt.Sprintf("engine_test_%d", time.Now().UnixNano())
	collector := &testCollector{}
	isc.RegisterBizApprovalCallback(bizType, collector)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	t.Run("DSL 编译与校验", func(t *testing.T) {
		nodes := []*NodeSpec{{NodeKey: "n1", Name: "单级审核", SignMode: 1, ApproverType: "user", UserIds: []int64{8}}}
		dsl, normalized, err := CompileNodes("dsl_check", "DSL 检查", "desc", nodes)
		if err != nil {
			t.Fatalf("编译失败: %v", err)
		}
		if len(normalized) != 1 || normalized[0].NodeKey != "n1" {
			t.Fatalf("规范化节点异常: %+v", normalized)
		}
		if err = ValidateDSL(dsl); err != nil {
			t.Fatalf("校验失败: %v", err)
		}
		if _, _, err = CompileNodes("dsl_check", "DSL 检查", "desc", nil); err == nil {
			t.Fatal("空节点应编译失败")
		}
	})

	t.Run("单级审批通过闭环与事件回调", func(t *testing.T) {
		flowKey := "eng_single_" + suffix
		deployTestFlow(t, e, flowKey, "单级审批测试", []*NodeSpec{
			{NodeKey: "node_review", Name: "审核", SignMode: 1, ApproverType: "user", UserIds: []int64{8}},
		})
		starter := gflowservice.Actor{UserID: "11", UserName: "abai", TenantID: "8"}
		instanceID, err := rs.StartProcessInstanceByKey(context.Background(), starter, flowKey, "eng_single_bk_"+suffix,
			map[string]interface{}{"title": "测试"})
		if err != nil {
			t.Fatalf("发起流程失败: %v", err)
		}
		insertRecord(t, 8, instanceID, bizType, 1001)
		task := waitTask(t, ts, "8", "8", instanceID, 10*time.Second)
		if err = ts.Approve(context.Background(), gflowservice.Actor{UserID: "8", TenantID: "8"}, task.ID, "同意", nil); err != nil {
			t.Fatalf("审批通过失败: %v", err)
		}
		waitEvent(t, collector, instanceID, "approved", 10*time.Second)
		waitRecordStatus(t, 8, instanceID, "approved", 10*time.Second)
		if n := collector.count(instanceID, "approved"); n != 1 {
			t.Fatalf("approved 事件应只派发一次，实际 %d", n)
		}
	})

	t.Run("双级复审闭环与节点推进事件", func(t *testing.T) {
		flowKey := "eng_two_" + suffix
		deployTestFlow(t, e, flowKey, "双级审批测试", []*NodeSpec{
			{NodeKey: "node_first", Name: "初审", SignMode: 1, ApproverType: "user", UserIds: []int64{8}},
			{NodeKey: "node_final", Name: "终审", SignMode: 1, ApproverType: "user", UserIds: []int64{11}},
		})
		starter := gflowservice.Actor{UserID: "12", UserName: "asong", TenantID: "8"}
		instanceID, err := rs.StartProcessInstanceByKey(context.Background(), starter, flowKey, "eng_two_bk_"+suffix,
			map[string]interface{}{"title": "双级"})
		if err != nil {
			t.Fatalf("发起双级流程失败: %v", err)
		}
		insertRecord(t, 8, instanceID, bizType, 1002)
		firstTask := waitTask(t, ts, "8", "8", instanceID, 10*time.Second)
		if err = ts.Approve(context.Background(), gflowservice.Actor{UserID: "8", TenantID: "8"}, firstTask.ID, "初审通过", nil); err != nil {
			t.Fatalf("初审通过失败: %v", err)
		}
		secondTask := waitTask(t, ts, "8", "11", instanceID, 10*time.Second)
		// 初审通过后实例仍为运行中，终审任务已生成
		rec, rerr := findRecordByInstance(sysTenantCtx(8), 8, instanceID)
		if rerr != nil || rec == nil || rec.Status != "active" {
			t.Fatalf("初审后台账应为 active，实际 rec=%+v err=%v", rec, rerr)
		}
		if err = ts.Approve(context.Background(), gflowservice.Actor{UserID: "11", TenantID: "8"}, secondTask.ID, "终审通过", nil); err != nil {
			t.Fatalf("终审通过失败: %v", err)
		}
		waitEvent(t, collector, instanceID, "approved", 10*time.Second)
		waitRecordStatus(t, 8, instanceID, "approved", 10*time.Second)
	})

	t.Run("驳回事件与台账落库", func(t *testing.T) {
		flowKey := "eng_reject_" + suffix
		deployTestFlow(t, e, flowKey, "驳回测试", []*NodeSpec{
			{NodeKey: "node_review", Name: "审核", SignMode: 1, ApproverType: "user", UserIds: []int64{8}},
		})
		starter := gflowservice.Actor{UserID: "11", UserName: "abai", TenantID: "8"}
		instanceID, err := rs.StartProcessInstanceByKey(context.Background(), starter, flowKey, "eng_reject_bk_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起驳回测试流程失败: %v", err)
		}
		insertRecord(t, 8, instanceID, bizType, 1003)
		task := waitTask(t, ts, "8", "8", instanceID, 10*time.Second)
		if err = ts.Reject(context.Background(), gflowservice.Actor{UserID: "8", TenantID: "8"}, task.ID, "内容不合规", nil); err != nil {
			t.Fatalf("驳回失败: %v", err)
		}
		waitEvent(t, collector, instanceID, "rejected", 10*time.Second)
		waitRecordStatus(t, 8, instanceID, "rejected", 10*time.Second)
		rec, _ := findRecordByInstance(sysTenantCtx(8), 8, instanceID)
		if rec == nil || !strings.Contains(rec.LastComment, "内容不合规") {
			t.Fatalf("驳回意见未落库: %+v", rec)
		}
	})

	t.Run("撤回事件与台账取消", func(t *testing.T) {
		flowKey := "eng_withdraw_" + suffix
		deployTestFlow(t, e, flowKey, "撤回测试", []*NodeSpec{
			{NodeKey: "node_review", Name: "审核", SignMode: 1, ApproverType: "user", UserIds: []int64{8}},
		})
		starter := gflowservice.Actor{UserID: "11", UserName: "abai", TenantID: "8"}
		instanceID, err := rs.StartProcessInstanceByKey(context.Background(), starter, flowKey, "eng_withdraw_bk_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起撤回测试流程失败: %v", err)
		}
		insertRecord(t, 8, instanceID, bizType, 1004)
		_ = waitTask(t, ts, "8", "8", instanceID, 10*time.Second)
		if err = ts.WithdrawByInstance(context.Background(), starter, instanceID, "发起人撤回"); err != nil {
			t.Fatalf("撤回失败: %v", err)
		}
		waitEvent(t, collector, instanceID, "canceled", 10*time.Second)
		waitRecordStatus(t, 8, instanceID, "canceled", 10*time.Second)
	})

	t.Run("跨租户 Actor.TenantID 隔离 fail-closed", func(t *testing.T) {
		flowKey := "eng_tenant_" + suffix
		deployTestFlow(t, e, flowKey, "隔离测试", []*NodeSpec{
			{NodeKey: "node_review", Name: "审核", SignMode: 1, ApproverType: "user", UserIds: []int64{8}},
		})
		starter := gflowservice.Actor{UserID: "11", UserName: "abai", TenantID: "8"}
		instanceID, err := rs.StartProcessInstanceByKey(context.Background(), starter, flowKey, "eng_tenant_bk_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起隔离测试流程失败: %v", err)
		}
		insertRecord(t, 8, instanceID, bizType, 1005)
		task := waitTask(t, ts, "8", "8", instanceID, 10*time.Second)

		// 其他租户上下文尝试查看/审批租户 8 的实例与任务，必须被拒绝
		otherActor := gflowservice.Actor{UserID: "8", TenantID: "99"}
		if _, err = rs.GetProcessInstance(context.Background(), otherActor, instanceID); err == nil {
			t.Fatal("跨租户查询实例应被拒绝")
		}
		if _, err = ts.GetTask(context.Background(), otherActor, task.ID); err == nil {
			t.Fatal("跨租户查询任务应被拒绝")
		}
		if err = ts.Approve(context.Background(), otherActor, task.ID, "越权审批", nil); err == nil {
			t.Fatal("跨租户审批应被拒绝")
		}
		if err = ts.Reject(context.Background(), otherActor, task.ID, "越权驳回", nil); err == nil {
			t.Fatal("跨租户驳回应被拒绝")
		}
		// 身份服务按租户隔离
		identity := NewFireGoIdentityService()
		members, err := identity.GetUserIDsByRoleID(context.Background(), "99", "200")
		if err != nil {
			t.Fatalf("跨租户查询角色成员失败: %v", err)
		}
		if len(members) != 0 {
			t.Fatalf("租户 99 不应查到成员，实际 %v", members)
		}
		ok, err := identity.IsUserInTenant(context.Background(), "8", "8")
		if err != nil || !ok {
			t.Fatalf("成员 8 应属于租户 8: ok=%v err=%v", ok, err)
		}
		ok, err = identity.IsUserInTenant(context.Background(), "99", "8")
		if err != nil || ok {
			t.Fatalf("成员 8 不应属于租户 99: ok=%v err=%v", ok, err)
		}
		if _, err = identity.GetUserIDsByRoleID(context.Background(), "invalid", "200"); err == nil {
			t.Fatal("非法租户标识应报错")
		}
	})
}

func deployTreeFlow(t *testing.T, e *Engine, flowKey, name, treeJSON, advancedJSON string) {
	t.Helper()
	dsl, err := CompileTree(flowKey, name, "engine v2 test flow", treeJSON, advancedJSON, "[]", "")
	if err != nil {
		t.Fatalf("编译树形 DSL 失败: %v", err)
	}
	if err = ValidateDSL(dsl); err != nil {
		t.Fatalf("校验树形 DSL 失败: %v", err)
	}
	actor := gflowservice.Actor{UserID: "8", UserName: "ameng", TenantID: "8", WorkflowAdmin: true}
	category := "test"
	description := "engine v2 test flow"
	proc := &model.WfProcess{
		ProcessKey: flowKey, Name: name, Category: &category, Description: &description,
		DefinitionJSON: dsl, Status: string(enums.ProcessStatusActive), TenantID: "8", CreatedBy: "8",
	}
	if _, err = e.WF.GetProcessService().Deploy(context.Background(), actor, proc, true); err != nil {
		t.Fatalf("部署树形流程失败: %v", err)
	}
}

func TestApprovalEngineV2(t *testing.T) {
	requireVerifyDB(t)
	ctx := context.Background()
	e, err := EnsureEngine(ctx)
	if err != nil {
		t.Fatalf("初始化 gflow-engine 失败: %v", err)
	}
	ts := e.WF.GetTaskService()
	rs := e.WF.GetRuntimeService()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	advanced := `{"starterScope":{"type":"all"},"actionPermissions":{"withdraw":true,"suspend":true,"urge":true,"terminate":true,"resubmit":true,"recall":true,"recallWindowDays":7,"proxyAudit":true}}`

	t.Run("条件分支与抄送节点", func(t *testing.T) {
		flowKey := "eng_v2_branch_" + suffix
		tree := `{"nodes":[{"id":"route_amount","type":"conditionGroup","name":"金额分支","branches":[` +
			`{"key":"low","name":"低额","expression":"msg.amount < 1000","nodes":[` +
			`{"id":"node_low","type":"approver","name":"低额审核","approver":{"type":"user","userIds":["8"],"approveMode":"single"},"nodes":[` +
			`{"id":"node_cc","type":"cc","name":"抄送通知","cc":{"userIds":["11"]}}]}]},` +
			`{"key":"high","name":"高额","isDefault":true,"nodes":[` +
			`{"id":"node_high","type":"approver","name":"高额审核","approver":{"type":"user","userIds":["11"],"approveMode":"single"}}]}]}]}`
		deployTreeFlow(t, e, flowKey, "V2条件分支", tree, advanced)

		instLow, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", UserName: "asong", TenantID: "8"}, flowKey, "v2_low_"+suffix, map[string]interface{}{"amount": 500})
		if err != nil {
			t.Fatalf("发起低额分支失败: %v", err)
		}
		lowTask := waitTask(t, ts, "8", "8", instLow, 10*time.Second)
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, lowTask.ID, "低额通过", nil); err != nil {
			t.Fatalf("低额审批失败: %v", err)
		}
		// 等待抄送任务可见（ccTask 创建即完成，进入 Cc 收件箱）
		deadline := time.Now().Add(5 * time.Second)
		ccSeen := false
		for !ccSeen && time.Now().Before(deadline) {
			list, _, cerr := rs.GetCcProcessInstanceList(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, 1, 50, "", nil, "created_at", true)
			if cerr == nil {
				for _, inst := range list {
					if inst != nil && inst.ID == instLow {
						ccSeen = true
					}
				}
			}
			if !ccSeen {
				time.Sleep(80 * time.Millisecond)
			}
		}
		if !ccSeen {
			t.Fatal("低额抄送节点未在抄送人 Cc 收件箱出现")
		}

		instHigh, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", UserName: "asong", TenantID: "8"}, flowKey, "v2_high_"+suffix, map[string]interface{}{"amount": 1500})
		if err != nil {
			t.Fatalf("发起高额分支失败: %v", err)
		}
		highTask := waitTask(t, ts, "8", "11", instHigh, 10*time.Second)
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, highTask.ID, "高额通过", nil); err != nil {
			t.Fatalf("高额审批失败: %v", err)
		}
	})

	t.Run("票签按阈值通过", func(t *testing.T) {
		flowKey := "eng_v2_vote_" + suffix
		tree := `{"nodes":[{"id":"vote_node","type":"approver","name":"票签审核","approver":{"type":"user","userIds":["8","11","12"],"approveMode":"vote","voteRule":{"type":"count","value":2}}}]}`
		deployTreeFlow(t, e, flowKey, "V2票签", tree, advanced)
		inst, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", TenantID: "8"}, flowKey, "v2_vote_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起票签流程失败: %v", err)
		}
		task8 := waitTask(t, ts, "8", "8", inst, 10*time.Second)
		task11 := waitTask(t, ts, "8", "11", inst, 10*time.Second)
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, task8.ID, "票1", nil); err != nil {
			t.Fatalf("第一票失败: %v", err)
		}
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, task11.ID, "票2", nil); err != nil {
			t.Fatalf("第二票失败: %v", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		completed := false
		for !completed && time.Now().Before(deadline) {
			instRow, gerr := rs.GetProcessInstance(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, inst)
			if gerr == nil && instRow != nil && instRow.Status == string(enums.InstanceStatusCompleted) {
				completed = true
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
		if !completed {
			t.Fatal("票签达到阈值后流程未完成")
		}
	})

	t.Run("自审策略跳过发起人", func(t *testing.T) {
		flowKey := "eng_v2_self_" + suffix
		tree := `{"nodes":[{"id":"self_node","type":"approver","name":"自审节点","approver":{"type":"user","userIds":["13"],"approveMode":"single","selfApproval":"skip","emptyApproverPolicy":"tenant_admin"}}]}`
		deployTreeFlow(t, e, flowKey, "V2自审", tree, advanced)
		inst, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", TenantID: "8"}, flowKey, "v2_self_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起自审流程失败: %v", err)
		}
		// skip 移除发起人后按空审批人策略转交租户管理员（成员 8）
		taskAdmin := waitTask(t, ts, "8", "8", inst, 10*time.Second)
		selfTasks, _, lerr := ts.GetTaskList(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, &dto.TaskQuery{
			InstanceID: &inst, Assignee: "13", PageRequest: dto.PageRequest{Page: 1, PageSize: 20},
		})
		if lerr != nil || len(selfTasks) > 0 {
			t.Fatalf("自审跳过发起人失败：仍为发起人生成任务 len=%d err=%v", len(selfTasks), lerr)
		}
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, taskAdmin.ID, "管理员兜底通过", nil); err != nil {
			t.Fatalf("管理员兜底审批失败: %v", err)
		}
	})

	t.Run("回退与收回", func(t *testing.T) {
		flowKey := "eng_v2_return_recall_" + suffix
		tree := `{"nodes":[{"id":"first_node","type":"approver","name":"初审","approver":{"type":"user","userIds":["8"],"approveMode":"single"},"nodes":[{"id":"final_node","type":"approver","name":"终审","approver":{"type":"user","userIds":["11"],"approveMode":"single"}}]}]}`
		deployTreeFlow(t, e, flowKey, "V2回退收回", tree, advanced)
		inst, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", TenantID: "8"}, flowKey, "v2_rr_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起回退收回流程失败: %v", err)
		}
		t1 := waitTask(t, ts, "8", "8", inst, 10*time.Second)
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, t1.ID, "初审通过", nil); err != nil {
			t.Fatalf("初审失败: %v", err)
		}
		t2 := waitTask(t, ts, "8", "11", inst, 10*time.Second)
		if err = ts.Return(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, t2.ID, "first_node", "退回初审"); err != nil {
			t.Fatalf("回退失败: %v", err)
		}
		t1b := waitTask(t, ts, "8", "8", inst, 10*time.Second)
		if t1b.Name != "初审" {
			t.Fatalf("回退后节点异常: %s", t1b.Name)
		}
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, t1b.ID, "初审再次通过", nil); err != nil {
			t.Fatalf("回退后初审失败: %v", err)
		}
		t2b := waitTask(t, ts, "8", "11", inst, 10*time.Second)
		// 在途收回：初审审批人收回自己最近投票
		if err = ts.Recall(ctx, gflowservice.Actor{UserID: "8", TenantID: "8"}, inst, "收回初审"); err != nil {
			t.Fatalf("在途收回失败: %v", err)
		}
		_ = t2b
		reCalled := waitTask(t, ts, "8", "8", inst, 10*time.Second)
		if reCalled.Name != "初审" {
			t.Fatalf("收回后节点异常: %s", reCalled.Name)
		}
	})

	t.Run("终态窗口期收回", func(t *testing.T) {
		flowKey := "eng_v2_terminal_recall_" + suffix
		tree := `{"nodes":[{"id":"only_node","type":"approver","name":"终审","approver":{"type":"user","userIds":["11"],"approveMode":"single"}}]}`
		deployTreeFlow(t, e, flowKey, "V2终态收回", tree, advanced)
		inst, err := rs.StartProcessInstanceByKey(ctx, gflowservice.Actor{UserID: "13", TenantID: "8"}, flowKey, "v2_term_"+suffix, nil)
		if err != nil {
			t.Fatalf("发起终态收回流程失败: %v", err)
		}
		t1 := waitTask(t, ts, "8", "11", inst, 10*time.Second)
		if err = ts.Approve(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, t1.ID, "同意办结", nil); err != nil {
			t.Fatalf("终审失败: %v", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		completed := false
		for !completed && time.Now().Before(deadline) {
			instRow, gerr := rs.GetProcessInstance(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, inst)
			if gerr == nil && instRow != nil && instRow.Status == string(enums.InstanceStatusCompleted) {
				completed = true
				break
			}
			time.Sleep(80 * time.Millisecond)
		}
		if !completed {
			t.Fatal("单级流程审批后未完成")
		}
		if err = ts.Recall(ctx, gflowservice.Actor{UserID: "11", TenantID: "8"}, inst, "终态收回"); err != nil {
			t.Fatalf("终态收回失败: %v", err)
		}
		reItem := waitTask(t, ts, "8", "11", inst, 10*time.Second)
		if reItem.Name != "终审" {
			t.Fatalf("终态收回重开节点异常: %s", reItem.Name)
		}
	})

	t.Run("条件分支后汇聚节点与复合括号表达式预览", func(t *testing.T) {
		tree := `{
			"nodes": [
				{
					"id": "route_merge",
					"type": "conditionGroup",
					"name": "复合条件分支",
					"branches": [
						{
							"key": "branch_match",
							"name": "差旅小额",
							"expression": "(msg.amount < 1000) && (msg.expenseType == 'travel')",
							"isDefault": false,
							"nodes": [{"id": "n_low", "type": "approver", "name": "部门主管", "approver": {"type": "user", "userIds": ["8"], "approveMode": "single"}}]
						},
						{
							"key": "branch_def",
							"name": "默认",
							"expression": "",
							"isDefault": true,
							"nodes": [{"id": "n_high", "type": "approver", "name": "财务审核", "approver": {"type": "user", "userIds": ["11"], "approveMode": "single"}}]
						}
					],
					"nodes": [{"id": "n_merge_cc", "type": "cc", "name": "汇聚抄送", "cc": {"userIds": ["12"]}}]
				}
			]
		}`
		dsl, cerr := CompileTree("eng_v2_merge_"+suffix, "条件汇聚验证", "条件汇聚", tree, advanced, "[]", "")
		if cerr != nil {
			t.Fatalf("编译带汇聚节点的条件树失败: %v", cerr)
		}
		if err := ValidateDSL(dsl); err != nil {
			t.Fatalf("校验带汇聚节点的条件树失败: %v", err)
		}
		// 两条分支末端都必须连向汇聚节点 n_merge_cc，而非直接跳过连向 end。
		if !strings.Contains(dsl, `"fromId":"n_low","toId":"n_merge_cc"`) || !strings.Contains(dsl, `"fromId":"n_high","toId":"n_merge_cc"`) {
			t.Fatalf("条件分支未汇聚到后续节点 n_merge_cc，dsl=%s", dsl)
		}
		// 复合括号表达式预览必须正确求值。
		preview, perr := PreviewFlowPath(tree, map[string]interface{}{"amount": float64(500), "expenseType": "travel"})
		if perr != nil {
			t.Fatalf("复合括号表达式预览失败: %v", perr)
		}
		matchedBranch := ""
		hasMerge := false
		for _, pn := range preview {
			if pn.NodeId == "route_merge" {
				matchedBranch = pn.BranchKey
			}
			if pn.NodeId == "n_merge_cc" {
				hasMerge = true
			}
		}
		if matchedBranch != "branch_match" || !hasMerge {
			t.Fatalf("复合括号表达式预览结果异常: matchedBranch=%s hasMerge=%v", matchedBranch, hasMerge)
		}
	})
}
