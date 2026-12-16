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
