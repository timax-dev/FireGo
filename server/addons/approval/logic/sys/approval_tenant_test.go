package sys_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"

	_ "hotgo/addons/approval"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/model"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

func approvalTenantVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("审批租户隔离测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func approvalTenantCtx(tenantId, memberId int64, username, realName, roleKey string) context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: &model.Identity{
			Id:       memberId,
			App:      consts.AppTenant,
			TenantId: tenantId,
			DeptType: consts.DeptTypeTenant,
			RoleKey:  roleKey,
			Username: username,
			RealName: realName,
		},
	})
}

func approvalTenantCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func approvalWaitPendingTask(t *testing.T, ctx context.Context, instanceId string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		status, err := isc.BizApproval().GetBizApprovalStatus(ctx, &mainsysin.BizApprovalStatusInp{InstanceId: instanceId})
		if err == nil && status != nil {
			for _, item := range status.History {
				if item.Action == "pending" && item.TaskId != "" {
					return item.TaskId
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待待办任务超时 instance=%s err=%v", instanceId, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func TestApprovalTenantIsolationAndToggle(t *testing.T) {
	approvalTenantVerifyDB(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantAdminCtx := approvalTenantCtx(8, 8, "ameng", "阿萌", "tenant")
	submitterCtx := approvalTenantCtx(8, 11, "abai", "刘芳", "merchant")
	transferTargetCtx := approvalTenantCtx(8, 12, "asong", "李明", "user")
	tenantBCtx := approvalTenantCtx(99, 800, "tenantb", "租户B管理员", "tenant")

	bizId := time.Now().UnixNano()
	submitted, err := isc.BizApproval().SubmitApproval(submitterCtx, &mainsysin.BizApprovalSubmitInp{
		BizType:  "approval_tenant_test",
		BizId:    bizId,
		BizTitle: "审批租户隔离单-" + suffix,
		FlowKey:  "gov_single_publish",
		Summary:  "隔离测试",
		JumpPath: "/test/jump",
	})
	if err != nil {
		t.Fatalf("提交审批失败: %v", err)
	}
	t.Cleanup(func() {
		_ = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: "approval_tenant_test", BizId: bizId, InstanceId: submitted.InstanceId, Reason: "测试清理",
		})
	})
	taskId := approvalWaitPendingTask(t, tenantAdminCtx, submitted.InstanceId, 5*time.Second)

	// 跨租户查看/待办/审批全部被拒绝
	if _, err = isc.BizApproval().GetBizApprovalStatus(tenantBCtx, &mainsysin.BizApprovalStatusInp{InstanceId: submitted.InstanceId}); err == nil {
		t.Error("跨租户查询审批状态应被拒绝")
	} else {
		t.Logf("  [PASS] %-52s %s", "跨租户查询审批状态被拒", err.Error())
	}
	todosB, _, terr := isc.BizApproval().ListTodoTasks(tenantBCtx, &mainsysin.BizApprovalTaskQuery{Page: 1, PerPage: 50})
	hasLeak := false
	if terr == nil {
		for _, item := range todosB {
			if item.InstanceId == submitted.InstanceId {
				hasLeak = true
			}
		}
	}
	approvalTenantCheck(t, "跨租户待办不含租户8实例", !hasLeak && terr == nil, fmt.Sprintf("err=%v", terr))

	if aerr := isc.BizApproval().ApproveTask(tenantBCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "越权通过"}); aerr == nil {
		t.Error("跨租户审批应被拒绝")
	} else {
		t.Logf("  [PASS] %-52s %s", "跨租户审批被拒", aerr.Error())
	}
	if rerr := isc.BizApproval().RejectTask(tenantBCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "越权驳回"}); rerr == nil {
		t.Error("跨租户驳回应被拒绝")
	} else {
		t.Logf("  [PASS] %-52s %s", "跨租户驳回被拒", rerr.Error())
	}

	// 转办越权：目标成员不属于当前租户（平台管理员 member 1）必须被拒绝
	if terr = isc.BizApproval().TransferTask(tenantAdminCtx, &mainsysin.BizApprovalTransferInp{
		TaskId: taskId, ToUserId: 1, Reason: "越权转办",
	}); terr == nil {
		t.Error("转办给其他租户成员应被拒绝")
	} else {
		approvalTenantCheck(t, "转办其他租户成员被拒", strings.Contains(terr.Error(), "不属于当前租户"), terr.Error())
	}
	// 同租户成员转办成功，随后可由目标成员在待办看到
	if terr = isc.BizApproval().TransferTask(tenantAdminCtx, &mainsysin.BizApprovalTransferInp{
		TaskId: taskId, ToUserId: 12, Reason: "同租户转办",
	}); terr != nil {
		t.Fatalf("转办给同租户成员失败: %v", terr)
	}
	deadline := time.Now().Add(3 * time.Second)
	transferredSeen := false
	for !transferredSeen && time.Now().Before(deadline) {
		list, _, lerr := isc.BizApproval().ListTodoTasks(transferTargetCtx, &mainsysin.BizApprovalTaskQuery{Page: 1, PerPage: 50})
		if lerr == nil {
			for _, item := range list {
				if item.InstanceId == submitted.InstanceId && item.Assignee == "12" {
					transferredSeen = true
				}
			}
		}
		if !transferredSeen {
			time.Sleep(80 * time.Millisecond)
		}
	}
	approvalTenantCheck(t, "同租户转办后目标成员待办可见", transferredSeen, "assignee=12")

	// 模块停用熔断
	mod := addons.GetModule("approval")
	if err = addons.SetRuntimeStatus(tenantAdminCtx, mod, consts.AddonsInstallStatusUn); err != nil {
		t.Fatalf("停用审批模块失败: %v", err)
	}
	addons.InvalidateModuleEnabledCache(tenantAdminCtx, "approval")
	t.Cleanup(func() {
		_ = addons.SetRuntimeStatus(tenantAdminCtx, mod, consts.AddonsInstallStatusOk)
		addons.InvalidateModuleEnabledCache(tenantAdminCtx, "approval")
	})
	approvalTenantCheck(t, "停用后 IsAvailable=false", !isc.BizApproval().IsAvailable(tenantAdminCtx), "module disabled")
	if _, lerr := isc.BizApproval().ListEnabledFlows(tenantAdminCtx, ""); lerr == nil {
		t.Error("停用后 ListEnabledFlows 应返回错误")
	} else {
		t.Logf("  [PASS] %-52s %s", "停用后审批契约返回明确错误", lerr.Error())
	}
	if aerr := isc.BizApproval().ApproveTask(tenantAdminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "停用审批"}); aerr == nil {
		t.Error("停用后 ApproveTask 应返回错误")
	} else {
		t.Logf("  [PASS] %-52s %s", "停用后审批动作被拦截", aerr.Error())
	}
	// 恢复启用，清理撤回
	if err = addons.SetRuntimeStatus(tenantAdminCtx, mod, consts.AddonsInstallStatusOk); err != nil {
		t.Fatalf("恢复审批模块失败: %v", err)
	}
	addons.InvalidateModuleEnabledCache(tenantAdminCtx, "approval")
	approvalTenantCheck(t, "恢复启用后 IsAvailable=true", isc.BizApproval().IsAvailable(tenantAdminCtx), "module enabled")
	if err = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
		BizType: "approval_tenant_test", BizId: bizId, InstanceId: submitted.InstanceId, Reason: "测试完成撤回",
	}); err != nil {
		t.Fatalf("撤回测试实例失败: %v", err)
	}
}
