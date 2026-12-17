package sys_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/rulego/gflow-engine/types/dto"

	"hotgo/addons/approval/consts"
	approvalin "hotgo/addons/approval/model/input/sysin"
	approvalservice "hotgo/addons/approval/service"
	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type v2TreeNode struct {
	Id                string                 `json:"id"`
	Type              string                 `json:"type"`
	Name              string                 `json:"name"`
	Approver          map[string]interface{} `json:"approver,omitempty"`
	CC                map[string]interface{} `json:"cc,omitempty"`
	Timeout           map[string]interface{} `json:"timeout,omitempty"`
	ActionPermissions map[string]bool        `json:"actionPermissions,omitempty"`
	Nodes             []*v2TreeNode          `json:"nodes,omitempty"`
}

func v2ApproverNode(id, name string, userIDs []string, mode string) *v2TreeNode {
	if mode == "" {
		mode = "single"
	}
	ids := make([]string, 0, len(userIDs))
	ids = append(ids, userIDs...)
	return &v2TreeNode{
		Id: id, Type: "approver", Name: name,
		Approver: map[string]interface{}{"type": "user", "userIds": ids, "approveMode": mode},
	}
}

func v2RoleApproverNode(id, name string, roleIDs []string, mode string) *v2TreeNode {
	if mode == "" {
		mode = "any"
	}
	return &v2TreeNode{
		Id: id, Type: "approver", Name: name,
		Approver: map[string]interface{}{"type": "role", "roleIds": roleIDs, "approveMode": mode},
	}
}

func v2CCNode(id, name string, userIDs []string) *v2TreeNode {
	return &v2TreeNode{Id: id, Type: "cc", Name: name, CC: map[string]interface{}{"userIds": userIDs}}
}

// v2ChainTree 将节点数组串成线性树。
func v2ChainTree(nodes ...*v2TreeNode) string {
	if len(nodes) == 0 {
		return `{"nodes":[]}`
	}
	for i := len(nodes) - 2; i >= 0; i-- {
		nodes[i].Nodes = []*v2TreeNode{nodes[i+1]}
	}
	tree := map[string]interface{}{"nodes": []*v2TreeNode{nodes[0]}}
	raw, _ := json.Marshal(tree)
	return string(raw)
}

func v2AdminCtx() context.Context {
	return approvalTenantCtx(8, 8, "ameng", "阿萌", "tenant")
}

func v2FlowAdvanced() string {
	return `{"starterScope":{"type":"all"},"actionPermissions":{"withdraw":true,"suspend":true,"urge":true,"terminate":true,"resubmit":true,"recall":true,"recallWindowDays":7,"proxyAudit":true}}`
}

func v2DeployFlow(t *testing.T, adminCtx context.Context, prefix string, tree string) string {
	t.Helper()
	flowKey := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	_, err := approvalservice.SysFlow().Publish(adminCtx, &approvalin.FlowSaveInp{
		FlowKey: flowKey, Name: "V2测试流程-" + prefix, Category: consts.CategoryFinance,
		Description: "V2 test flow", TreeJson: tree, AdvancedJson: v2FlowAdvanced(), Status: 1, Sort: 100,
	})
	if err != nil {
		t.Fatalf("部署测试流程 %s 失败: %v", flowKey, err)
	}
	return flowKey
}

func v2Submit(t *testing.T, ctx context.Context, flowKey string, vars map[string]interface{}) string {
	t.Helper()
	res, err := approvalservice.SysApply().Submit(ctx, &approvalin.ApplySubmitInp{FlowKey: flowKey, Variables: vars})
	if err != nil {
		t.Fatalf("发起流程 %s 失败: %v", flowKey, err)
	}
	return res.InstanceId
}

func v2WaitInboxItem(t *testing.T, ctx context.Context, tab, instanceId string, timeout time.Duration) *approvalin.InboxItemModel {
	t.Helper()
	deadline := time.Now().Add(timeout)
	lastErr := error(nil)
	for {
		items, _, err := approvalservice.SysTask().Inbox(ctx, &approvalin.InboxInp{
			PageReq: form.PageReq{Page: 1, PerPage: 100}, Tab: tab,
		})
		lastErr = err
		if err == nil {
			for _, item := range items {
				if item != nil && item.InstanceId == instanceId {
					return item
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待收件箱 %s 出现实例 %s 超时（err=%v）", tab, instanceId, lastErr)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func v2HasInboxItem(ctx context.Context, tab, instanceId string) bool {
	items, _, err := approvalservice.SysTask().Inbox(ctx, &approvalin.InboxInp{
		PageReq: form.PageReq{Page: 1, PerPage: 100}, Tab: tab,
	})
	if err != nil {
		return false
	}
	for _, item := range items {
		if item != nil && item.InstanceId == instanceId {
			return true
		}
	}
	return false
}

func v2WaitDetailStatus(t *testing.T, ctx context.Context, instanceId, want string, timeout time.Duration) *approvalin.InstanceDetailModel {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		detail, err := approvalservice.SysInstance().Detail(ctx, &approvalin.InstanceDetailInp{InstanceId: instanceId})
		if err == nil && detail != nil && detail.Status == want {
			return detail
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待实例 %s 状态变为 %s 超时（当前=%+v err=%v）", instanceId, want, detail, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func v2WaitInboxNodes(t *testing.T, ctx context.Context, tab, instanceId, nodeName string, timeout time.Duration) *approvalin.InboxItemModel {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		items, _, err := approvalservice.SysTask().Inbox(ctx, &approvalin.InboxInp{
			PageReq: form.PageReq{Page: 1, PerPage: 100}, Tab: tab,
		})
		if err == nil {
			for _, item := range items {
				if item != nil && item.InstanceId == instanceId && (nodeName == "" || item.TaskName == nodeName) {
					return item
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待实例 %s 在 %s 收件箱出现节点 %s 超时", instanceId, tab, nodeName)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func v2ExpenseVars(amount float64, reason string) map[string]interface{} {
	return map[string]interface{}{
		"title":       "费用报销-" + reason,
		"expenseType": "travel",
		"amount":      amount,
		"expenseDate": "2026-12-17",
		"reason":      reason,
		"attachments": "[]",
	}
}

func TestApprovalCenterV2(t *testing.T) {
	approvalTenantVerifyDB(t)
	adminCtx := v2AdminCtx()
	user11Ctx := approvalTenantCtx(8, 11, "abai", "刘芳", "merchant")
	user12Ctx := approvalTenantCtx(8, 12, "asong", "李明", "user")
	user13Ctx := approvalTenantCtx(8, 13, "user123", "成员十三", "user")

	t.Run("V2-01 条件分支路由与预览", func(t *testing.T) {
		tpl, err := approvalservice.SysApply().Templates(user13Ctx, &approvalin.ApplyTemplatesInp{})
		if err != nil {
			t.Fatalf("读取模板失败: %v", err)
		}
		foundTpl := false
		for _, item := range tpl.List {
			if item.FlowKey == "gov_expense_reimburse" {
				foundTpl = true
			}
		}
		approvalTenantCheck(t, "V2-01 费用报销模板在发起列表可见", foundTpl, "gov_expense_reimburse")

		prevLow, err := approvalservice.SysApply().Preview(user13Ctx, &approvalin.ApplyPreviewInp{
			FlowKey: "gov_expense_reimburse", Variables: map[string]interface{}{"amount": float64(500)},
		})
		if err != nil {
			t.Fatalf("低金额预览失败: %v", err)
		}
		lowNames := map[string]bool{}
		for _, n := range prevLow.Nodes {
			lowNames[n.NodeName] = true
			if n.NodeId == "route_amount" {
				approvalTenantCheck(t, "V2-01 低金额命中 branch_low", n.BranchKey == "branch_low" && n.Matched, n.BranchKey)
			}
		}
		approvalTenantCheck(t, "V2-01 低金额预览含主管审核不含初审/复审",
			lowNames["主管审核"] && !lowNames["初审"] && !lowNames["复审"], fmt.Sprintf("%v", lowNames))

		prevHigh, err := approvalservice.SysApply().Preview(user13Ctx, &approvalin.ApplyPreviewInp{
			FlowKey: "gov_expense_reimburse", Variables: map[string]interface{}{"amount": float64(1500)},
		})
		if err != nil {
			t.Fatalf("高金额预览失败: %v", err)
		}
		highNames := map[string]bool{}
		for _, n := range prevHigh.Nodes {
			highNames[n.NodeName] = true
			if n.NodeId == "route_amount" {
				approvalTenantCheck(t, "V2-01 高金额命中默认分支 branch_high", n.BranchKey == "branch_high" && n.Matched, n.BranchKey)
			}
		}
		approvalTenantCheck(t, "V2-01 高金额预览含初审/复审不含主管审核",
			highNames["初审"] && highNames["复审"] && !highNames["主管审核"], fmt.Sprintf("%v", highNames))

		// 低金额真实流转：主管审核 -> 抄送 -> 完成
		lowInst := v2Submit(t, user13Ctx, "gov_expense_reimburse", v2ExpenseVars(500, "差旅低额"))
		itemLow := v2WaitInboxNodes(t, adminCtx, "todo", lowInst, "主管审核", 5*time.Second)
		if err := approvalservice.SysTask().Approve(adminCtx, &approvalin.TaskApproveInp{TaskId: itemLow.TaskId, Comment: "低额同意"}); err != nil {
			t.Fatalf("低额主管审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, lowInst, consts.InstanceStatusApproved, 5*time.Second)
		ccLow := v2WaitInboxNodes(t, user11Ctx, "cc", lowInst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-01 低金额审批完成后抄送人可见", ccLow != nil && ccLow.InstanceId == lowInst, "cc=11")

		// 高金额真实流转：初审 -> 复审 -> 完成
		highInst := v2Submit(t, user13Ctx, "gov_expense_reimburse", v2ExpenseVars(1500, "差旅高额"))
		itemFirst := v2WaitInboxNodes(t, adminCtx, "todo", highInst, "初审", 5*time.Second)
		if err := approvalservice.SysTask().Approve(adminCtx, &approvalin.TaskApproveInp{TaskId: itemFirst.TaskId, Comment: "初审通过"}); err != nil {
			t.Fatalf("高额初审失败: %v", err)
		}
		itemFinal := v2WaitInboxNodes(t, user11Ctx, "todo", highInst, "复审", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemFinal.TaskId, Comment: "复审通过"}); err != nil {
			t.Fatalf("高额复审失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, highInst, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "V2-01 高金额走初审→复审完成", true, "instance="+highInst)
	})

	t.Run("V2-02 抄送节点与抄送收件箱", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_cc", v2ChainTree(
			v2ApproverNode("cc_approver", "抄送测试审核", []string{"11"}, "single"),
			v2CCNode("cc_node", "抄送归档", []string{"12"}),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "抄送测试"})
		item := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "抄送测试审核", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: item.TaskId, Comment: "同意抄送"}); err != nil {
			t.Fatalf("抄送测试审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusApproved, 5*time.Second)
		ccItem := v2WaitInboxNodes(t, user12Ctx, "cc", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-02 ccTask 执行后抄送人 Cc 收件箱可见", ccItem != nil && ccItem.InstanceId == inst, "user=12")

		// 抄送站内通知落库
		deadline := time.Now().Add(3 * time.Second)
		noticeFound := false
		for !noticeFound && time.Now().Before(deadline) {
			cnt, qerr := g.DB().Model("hg_admin_notice").Where("tenant_id", 8).
				WhereLike("remark", `%"kind":"cc"%`).
				WhereLike("content", "%"+inst+"%").Count()
			if qerr == nil && cnt > 0 {
				noticeFound = true
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		approvalTenantCheck(t, "V2-02 抄送站内通知写入 hg_admin_notice", noticeFound, `remark contains kind=cc`)
	})

	t.Run("V2-03 角色候选任务签收与取消签收", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_claim", v2ChainTree(
			v2RoleApproverNode("role_approver", "商户角色审核", []string{"209"}, "any"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "签收测试"})
		item11 := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-03 角色候选任务在候选人收件箱标记待签收", item11.NeedsClaim && item11.TaskStatus == "pending", item11.TaskStatus)
		if len(item11.TaskId) == 0 {
			t.Fatalf("候选任务缺少 taskId")
		}
		if err := approvalservice.SysTask().Claim(user12Ctx, &approvalin.TaskClaimInp{TaskId: item11.TaskId}); err == nil {
			t.Fatalf("非候选人签收应被拒绝")
		}
		if err := approvalservice.SysTask().Claim(user11Ctx, &approvalin.TaskClaimInp{TaskId: item11.TaskId}); err != nil {
			t.Fatalf("候选人签收失败: %v", err)
		}
		if err := approvalservice.SysTask().Approve(user12Ctx, &approvalin.TaskApproveInp{TaskId: item11.TaskId, Comment: "越权"}); err == nil {
			t.Fatalf("签收后被他人审批应被拒绝")
		}
		if err := approvalservice.SysTask().Unclaim(user11Ctx, &approvalin.TaskClaimInp{TaskId: item11.TaskId}); err != nil {
			t.Fatalf("取消签收失败: %v", err)
		}
		itemBack := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-03 取消签收后任务回到候选池", itemBack.NeedsClaim && itemBack.TaskStatus == "pending", itemBack.TaskStatus)
		if err := approvalservice.SysTask().Claim(user11Ctx, &approvalin.TaskClaimInp{TaskId: itemBack.TaskId}); err != nil {
			t.Fatalf("重新签收失败: %v", err)
		}
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemBack.TaskId, Comment: "签收后同意"}); err != nil {
			t.Fatalf("签收后审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusApproved, 5*time.Second)
	})

	t.Run("V2-04 委派与归还", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_delegate_task", v2ChainTree(
			v2ApproverNode("delegate_approver", "委派测试审核", []string{"11"}, "single"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "委派测试"})
		item11 := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)
		if err := approvalservice.SysTask().Delegate(user11Ctx, &approvalin.TaskDelegateInp{
			TaskId: item11.TaskId, ToUserId: 12, Reason: "临时委派",
		}); err != nil {
			t.Fatalf("委派失败: %v", err)
		}
		item12 := v2WaitInboxNodes(t, user12Ctx, "todo", inst, "", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user12Ctx, &approvalin.TaskApproveInp{TaskId: item12.TaskId, Comment: "受托同意"}); err != nil {
			t.Fatalf("受托人审批失败: %v", err)
		}
		// 委派审完不直接流转，任务自动归还 A
		itemBack := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-04 被委派人同意后任务自动归还", itemBack.TaskId == item11.TaskId, itemBack.TaskStatus)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemBack.TaskId, Comment: "委托人确认"}); err != nil {
			t.Fatalf("委托人最终审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "V2-04 委派归还后 A 同意流程推进完成", true, "instance="+inst)
	})

	t.Run("V2-05 回退任意已办节点", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_return", v2ChainTree(
			v2ApproverNode("node_first", "初审", []string{"11"}, "single"),
			v2ApproverNode("node_final", "终审", []string{"12"}, "single"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "回退测试"})
		itemFirst := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "初审", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemFirst.TaskId, Comment: "初审通过"}); err != nil {
			t.Fatalf("初审失败: %v", err)
		}
		itemFinal := v2WaitInboxNodes(t, user12Ctx, "todo", inst, "终审", 5*time.Second)
		detail, err := approvalservice.SysInstance().Detail(user12Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		if err != nil {
			t.Fatalf("读取终审详情失败: %v", err)
		}
		retNodes, _ := detail.ReturnableNodes.([]dto.ReturnableNode)
		hasReturnable := false
		for _, rn := range retNodes {
			if rn.Key == "node_first" {
				hasReturnable = true
			}
		}
		allowReturn, _ := detail.ActionPermissions["return"].(bool)
		approvalTenantCheck(t, "V2-05 详情返回可回退节点与 return 权限", allowReturn && hasReturnable, fmt.Sprintf("%v", retNodes))
		if err := approvalservice.SysTask().Return(user12Ctx, &approvalin.TaskReturnInp{
			TaskId: itemFinal.TaskId, TargetActivityId: "node_first", Reason: "材料不全退回初审",
		}); err != nil {
			t.Fatalf("回退失败: %v", err)
		}
		newFirst := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "初审", 5*time.Second)
		approvalTenantCheck(t, "V2-05 回退后初审重新生成待办", newFirst.InstanceId == inst && newFirst.TaskId != itemFirst.TaskId, newFirst.TaskId)
	})

	t.Run("V2-06 加签与减签", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_sign", v2ChainTree(
			v2ApproverNode("sign_approver", "加签测试审核", []string{"11"}, "single"),
		))
		// 场景 A：加签后 A 审批被拦截，B 审批后 A 通过
		instA := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "加签-A"})
		itemA := v2WaitInboxNodes(t, user11Ctx, "todo", instA, "", 5*time.Second)
		if err := approvalservice.SysTask().AddSign(user11Ctx, &approvalin.TaskAddSignInp{
			TaskId: itemA.TaskId, UserIds: []int64{12}, Reason: "请李明复核",
		}); err != nil {
			t.Fatalf("加签失败: %v", err)
		}
		itemB := v2WaitInboxNodes(t, user12Ctx, "todo", instA, "", 5*time.Second)
		approvalTenantCheck(t, "V2-06 加签后 B 收到加签待办", itemB.TaskId != "" && itemB.TaskId != itemA.TaskId, itemB.TaskId)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemA.TaskId, Comment: "A 抢先同意"}); err == nil {
			t.Fatalf("B 未审批前 A 审批应被引擎拦截")
		} else {
			approvalTenantCheck(t, "V2-06 B 未审批前 A 审批被引擎拦截", true, err.Error())
		}
		if err := approvalservice.SysTask().Approve(user12Ctx, &approvalin.TaskApproveInp{TaskId: itemB.TaskId, Comment: "B 复核同意"}); err != nil {
			t.Fatalf("B 审批失败: %v", err)
		}
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemA.TaskId, Comment: "A 同意"}); err != nil {
			t.Fatalf("B 审批后 A 审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, instA, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "V2-06 B 审批后 A 通过流程完成", true, "instance="+instA)

		// 场景 B：加签后减签，A 可直接审批通过
		instB := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "加签-B"})
		itemB0 := v2WaitInboxNodes(t, user11Ctx, "todo", instB, "", 5*time.Second)
		if err := approvalservice.SysTask().AddSign(user11Ctx, &approvalin.TaskAddSignInp{
			TaskId: itemB0.TaskId, UserIds: []int64{12}, Reason: "减退前加签",
		}); err != nil {
			t.Fatalf("第二次加签失败: %v", err)
		}
		v2WaitInboxNodes(t, user12Ctx, "todo", instB, "", 5*time.Second)
		if err := approvalservice.SysTask().ReduceSign(user11Ctx, &approvalin.TaskReduceSignInp{
			TaskId: itemB0.TaskId, UserIds: []int64{12}, Reason: "收回加签",
		}); err != nil {
			t.Fatalf("减签失败: %v", err)
		}
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemB0.TaskId, Comment: "减签后同意"}); err != nil {
			t.Fatalf("减签后审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, instB, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "V2-06 减签后 A 可审批通过", true, "instance="+instB)
	})

	t.Run("V2-07 收回审批（含终态窗口期收回）", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_recall", v2ChainTree(
			v2ApproverNode("recall_first", "初审", []string{"11"}, "single"),
			v2ApproverNode("recall_final", "复审", []string{"12"}, "single"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "在途收回"})
		first := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "初审", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: first.TaskId, Comment: "初审同意"}); err != nil {
			t.Fatalf("初审失败: %v", err)
		}
		v2WaitInboxNodes(t, user12Ctx, "todo", inst, "复审", 5*time.Second)
		if err := approvalservice.SysInstance().Recall(user11Ctx, &approvalin.InstanceRecallInp{
			InstanceId: inst, Reason: "发现填写错误需收回",
		}); err != nil {
			t.Fatalf("在途收回失败: %v", err)
		}
		reItem := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "初审", 5*time.Second)
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusActive, 5*time.Second)
		approvalTenantCheck(t, "V2-07 在途收回后初审重新生成待办", reItem.TaskId != "" && reItem.InstanceId == inst, reItem.TaskId)

		// 终态 7 天窗口期内收回重开
		singleFlow := v2DeployFlow(t, adminCtx, "v2_recall_terminal", v2ChainTree(
			v2ApproverNode("terminal_approver", "终审", []string{"11"}, "single"),
		))
		instT := v2Submit(t, user13Ctx, singleFlow, map[string]interface{}{"title": "终态收回"})
		tItem := v2WaitInboxNodes(t, user11Ctx, "todo", instT, "", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: tItem.TaskId, Comment: "同意办结"}); err != nil {
			t.Fatalf("终审通过失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, instT, consts.InstanceStatusApproved, 5*time.Second)
		if err := approvalservice.SysInstance().Recall(user11Ctx, &approvalin.InstanceRecallInp{
			InstanceId: instT, Reason: "终态窗口期收回",
		}); err != nil {
			t.Fatalf("终态收回失败: %v", err)
		}
		detailT := v2WaitDetailStatus(t, user13Ctx, instT, consts.InstanceStatusActive, 5*time.Second)
		termItem := v2WaitInboxNodes(t, user11Ctx, "todo", instT, "", 5*time.Second)
		approvalTenantCheck(t, "V2-07 终态窗口期内收回重开且台账恢复 active",
			detailT.Status == consts.InstanceStatusActive && detailT.FinishedAt == nil && termItem.InstanceId == instT,
			fmt.Sprintf("finishedAt=%v", detailT.FinishedAt))
	})

	t.Run("V2-08 离岗代审", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_delegate_leave", v2ChainTree(
			v2ApproverNode("leave_approver", "离岗测试审核", []string{"11"}, "single"),
		))
		// 规则创建前先发起一笔存量在途任务
		instExisting := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "存量待办"})
		existingItem := v2WaitInboxNodes(t, user11Ctx, "todo", instExisting, "", 5*time.Second)

		// 禁本人
		if _, err := approvalservice.SysDelegate().Edit(user11Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 11, DelegateeId: 11, TransferExisting: false, Remark: "self",
		}); err == nil {
			t.Fatalf("选择本人作为代理人应被拒绝")
		} else {
			approvalTenantCheck(t, "V2-08 禁止选择本人代理", true, err.Error())
		}
		// 非本租户成员
		if _, err := approvalservice.SysDelegate().Edit(user11Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 11, DelegateeId: 1, Remark: "cross tenant",
		}); err == nil {
			t.Fatalf("选择其他租户成员应被拒绝")
		}
		now := time.Now()
		end := now.Add(2 * time.Hour)
		ruleId, err := approvalservice.SysDelegate().Edit(user11Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 11, DelegateeId: 12, StartTime: gtimeFromStd(now), EndTime: gtimeFromStd(end),
			TransferExisting: false, Remark: "离岗代审测试",
		})
		if err != nil {
			t.Fatalf("创建离岗代审规则失败: %v", err)
		}
		t.Cleanup(func() {
			_ = approvalservice.SysDelegate().Delete(user11Ctx, &approvalin.DelegateActionInp{Id: ruleId})
		})
		// 同时段重复
		if _, err := approvalservice.SysDelegate().Edit(user11Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 11, DelegateeId: 12, StartTime: gtimeFromStd(now), EndTime: gtimeFromStd(end), Remark: "dup",
		}); err == nil {
			t.Fatalf("同一时段重复规则应被拒绝")
		} else {
			approvalTenantCheck(t, "V2-08 同一时段仅允许一条生效规则", true, err.Error())
		}
		// 禁止串联：B 作为代理人同期不能再委托他人
		if _, err := approvalservice.SysDelegate().Edit(user12Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 12, DelegateeId: 13, StartTime: gtimeFromStd(now), EndTime: gtimeFromStd(end), Remark: "chain",
		}); err == nil {
			t.Fatalf("串联代理应被拒绝")
		} else {
			approvalTenantCheck(t, "V2-08 禁止串联代理", true, err.Error())
		}
		// 新发起任务自动转给代理人
		instNew := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "自动代审"})
		autoItem := v2WaitInboxNodes(t, user12Ctx, "todo", instNew, "", 8*time.Second)
		approvalTenantCheck(t, "V2-08 新任务自动转交代理人", autoItem.InstanceId == instNew && !v2HasInboxItem(user11Ctx, "todo", instNew), autoItem.TaskId)
		_ = autoItem
		// 手动补转存量
		tr, err := approvalservice.SysDelegate().TransferExisting(user11Ctx, &approvalin.DelegateActionInp{Id: ruleId})
		if err != nil {
			t.Fatalf("补转存量失败: %v", err)
		}
		existing12 := v2WaitInboxNodes(t, user12Ctx, "todo", instExisting, "", 8*time.Second)
		approvalTenantCheck(t, "V2-08 补转存量生效", tr.Transferred >= 1 && existing12.TaskId == existingItem.TaskId, fmt.Sprintf("transferred=%d", tr.Transferred))
	})

	t.Run("V2-09 发起申请草稿与激活", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_draft", v2ChainTree(
			v2ApproverNode("draft_approver", "草稿审核", []string{"11"}, "single"),
		))
		draft, err := approvalservice.SysApply().SaveDraft(user13Ctx, &approvalin.ApplySaveDraftInp{
			FlowKey: flowKey, Variables: map[string]interface{}{"title": "草稿单", "note": "v1"},
		})
		if err != nil {
			t.Fatalf("暂存草稿失败: %v", err)
		}
		if draft.Status != "draft" || draft.InstanceId == "" {
			t.Fatalf("草稿返回异常: %+v", draft)
		}
		if _, err = approvalservice.SysApply().SaveDraft(user13Ctx, &approvalin.ApplySaveDraftInp{
			InstanceId: draft.InstanceId, Variables: map[string]interface{}{"title": "草稿单", "note": "v2"},
		}); err != nil {
			t.Fatalf("更新草稿失败: %v", err)
		}
		approvalTenantCheck(t, "V2-09 草稿实例不产待办", !v2HasInboxItem(user11Ctx, "todo", draft.InstanceId), draft.InstanceId)
		detailDraft, derr := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: draft.InstanceId})
		if derr == nil && detailDraft != nil {
			approvalTenantCheck(t, "V2-09 草稿更新变量生效", fmt.Sprintf("%v", detailDraft.Variables["note"]) == "v2", fmt.Sprintf("%v", detailDraft.Variables["note"]))
		}
		sub, err := approvalservice.SysApply().Submit(user13Ctx, &approvalin.ApplySubmitInp{
			InstanceId: draft.InstanceId, Variables: map[string]interface{}{"title": "草稿单", "note": "v2"},
		})
		if err != nil {
			t.Fatalf("激活草稿失败: %v", err)
		}
		item := v2WaitInboxNodes(t, user11Ctx, "todo", draft.InstanceId, "草稿审核", 5*time.Second)
		approvalTenantCheck(t, "V2-09 Submit 激活草稿进入审批", sub.Status == consts.InstanceStatusActive && item.TaskId != "", item.TaskId)

		// 必填校验
		if _, err := approvalservice.SysApply().Submit(user13Ctx, &approvalin.ApplySubmitInp{
			FlowKey: "gov_expense_reimburse", Variables: map[string]interface{}{"title": "缺字段"},
		}); err == nil {
			t.Fatalf("缺失必填项应提交失败")
		} else {
			approvalTenantCheck(t, "V2-09 表单必填校验拦截", strings.Contains(err.Error(), "必填"), err.Error())
		}
	})

	t.Run("V2-10 审批统计与积压", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_stats", v2ChainTree(
			v2ApproverNode("stats_approver", "统计审核", []string{"11"}, "single"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "统计积压测试"})
		item := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-10 待办任务生成", item.TaskId != "", item.TaskId)

		overview, err := approvalservice.SysStats().Overview(user11Ctx, &approvalin.StatsOverviewInp{Range: "month"})
		if err != nil {
			t.Fatalf("读取审批统计失败: %v", err)
		}
		approvalTenantCheck(t, "V2-10 统计概览返回真实聚合",
			overview.TodoCount >= 1 && overview.WeekCompleted >= 0 && overview.TrendData != nil && overview.TypeDistribution != nil,
			fmt.Sprintf("todo=%d total=%d", overview.TodoCount, overview.TotalCount))
		exp, err := approvalservice.SysStats().Export(user11Ctx, &approvalin.StatsOverviewInp{Range: "month"})
		if err != nil {
			t.Fatalf("导出统计失败: %v", err)
		}
		approvalTenantCheck(t, "V2-10 CSV 导出带 UTF-8 BOM", strings.HasPrefix(exp.Content, "\ufeff") && strings.Contains(exp.Content, "指标") && exp.Filename != "", exp.Filename)

		backlog, err := approvalservice.SysMonitor().Backlog(adminCtx)
		if err != nil {
			t.Fatalf("读取积压失败: %v", err)
		}
		hasBacklog := false
		for _, it := range backlog.List {
			if it.ActiveCount >= 1 {
				hasBacklog = true
			}
		}
		approvalTenantCheck(t, "V2-10 Monitor.Backlog 返回真实积压", hasBacklog, fmt.Sprintf("items=%d", len(backlog.List)))
		buckets, err := approvalservice.SysTask().Buckets(user11Ctx, "")
		if err != nil {
			t.Fatalf("读取桶计数失败: %v", err)
		}
		approvalTenantCheck(t, "V2-10 Buckets 返回待办桶计数", buckets != nil && buckets.TodoCount >= 1, fmt.Sprintf("todo=%d", buckets.TodoCount))
	})

	t.Run("V2-11 管理员监控干预与越权防护", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v2_monitor", v2ChainTree(
			v2ApproverNode("monitor_approver", "监控审核", []string{"11"}, "single"),
		))
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "监控测试"})
		taskItem := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "", 5*time.Second)

		// 普通成员访问全部被拒
		denied := 0
		if _, err := approvalservice.SysMonitor().Backlog(user12Ctx); err != nil {
			denied++
		}
		if _, _, err := approvalservice.SysMonitor().Instances(user12Ctx, &approvalin.MonitorInstanceListInp{}); err != nil {
			denied++
		}
		if _, _, err := approvalservice.SysMonitor().Tasks(user12Ctx, &approvalin.MonitorTaskListInp{}); err != nil {
			denied++
		}
		if err := approvalservice.SysMonitor().Suspend(user12Ctx, &approvalin.MonitorActionInp{InstanceId: inst}); err != nil {
			denied++
		}
		if _, err := approvalservice.SysMonitor().Variables(user12Ctx, &approvalin.MonitorVariablesInp{InstanceId: inst}); err != nil {
			denied++
		}
		if err := approvalservice.SysMonitor().ProxyAudit(user12Ctx, &approvalin.MonitorProxyAuditInp{TaskId: taskItem.TaskId, Approved: true, Reason: "越权"}); err != nil {
			denied++
		}
		approvalTenantCheck(t, "V2-11 普通成员调用 /monitor/* 全部拒绝", denied == 6, fmt.Sprintf("denied=%d/6", denied))

		// 跨租户管理员隔离
		tenantBCtx := approvalTenantCtx(99, 800, "tenantb", "租户B管理员", "tenant")
		listB, _, err := approvalservice.SysMonitor().Instances(tenantBCtx, &approvalin.MonitorInstanceListInp{InstanceId: inst})
		approvalTenantCheck(t, "V2-11 跨租户监控查询不泄露实例", err == nil && len(listB) == 0, fmt.Sprintf("err=%v len=%d", err, len(listB)))
		if _, err := approvalservice.SysMonitor().Variables(tenantBCtx, &approvalin.MonitorVariablesInp{InstanceId: inst}); err == nil {
			t.Fatalf("跨租户读取变量应被拒绝")
		}
		if err := approvalservice.SysMonitor().Suspend(tenantBCtx, &approvalin.MonitorActionInp{InstanceId: inst}); err == nil {
			t.Fatalf("跨租户挂起应被拒绝")
		}

		// 管理员挂起/恢复/变量/改派/代审
		if err := approvalservice.SysMonitor().Suspend(adminCtx, &approvalin.MonitorActionInp{InstanceId: inst}); err != nil {
			t.Fatalf("管理员挂起失败: %v", err)
		}
		suspended := false
		debugMsg := ""
		deadline := time.Now().Add(3 * time.Second)
		for !suspended && time.Now().Before(deadline) {
			list, _, lerr := approvalservice.SysMonitor().Instances(adminCtx, &approvalin.MonitorInstanceListInp{
				PageReq: form.PageReq{Page: 1, PerPage: 100}, InstanceId: inst,
			})
			if lerr != nil {
				debugMsg = "err=" + lerr.Error()
			} else {
				debugMsg = fmt.Sprintf("len=%d", len(list))
				for _, it := range list {
					if it.InstanceId == inst {
						debugMsg += " status=" + it.Status
					}
					if it.InstanceId == inst && it.Status == "suspended" {
						suspended = true
					}
				}
			}
			if !suspended {
				time.Sleep(100 * time.Millisecond)
			}
		}
		approvalTenantCheck(t, "V2-11 管理员挂起生效", suspended, debugMsg)
		if err := approvalservice.SysMonitor().Activate(adminCtx, &approvalin.MonitorActionInp{InstanceId: inst}); err != nil {
			t.Fatalf("管理员恢复失败: %v", err)
		}
		if err := approvalservice.SysMonitor().SetVariables(adminCtx, &approvalin.MonitorVariablesInp{
			InstanceId: inst, Variables: map[string]interface{}{"riskFlag": "yes"},
		}); err != nil {
			t.Fatalf("管理员修改变量失败: %v", err)
		}
		varsModel, err := approvalservice.SysMonitor().Variables(adminCtx, &approvalin.MonitorVariablesInp{InstanceId: inst})
		if err != nil {
			t.Fatalf("管理员读取变量失败: %v", err)
		}
		approvalTenantCheck(t, "V2-11 管理员修订流程变量生效", fmt.Sprintf("%v", varsModel.Variables["riskFlag"]) == "yes", fmt.Sprintf("%v", varsModel.Variables["riskFlag"]))

		if err := approvalservice.SysMonitor().Reassign(adminCtx, &approvalin.MonitorReassignInp{
			TaskId: taskItem.TaskId, NewAssignee: 12, Reason: "管理员改派",
		}); err != nil {
			t.Fatalf("管理员改派失败: %v", err)
		}
		item12 := v2WaitInboxNodes(t, user12Ctx, "todo", inst, "", 5*time.Second)
		approvalTenantCheck(t, "V2-11 管理员重分配任务生效", item12.TaskId == taskItem.TaskId, item12.TaskId)
		if err := approvalservice.SysMonitor().ProxyAudit(adminCtx, &approvalin.MonitorProxyAuditInp{
			TaskId: item12.TaskId, Approved: true, Reason: "管理员代审通过",
		}); err != nil {
			t.Fatalf("管理员代审失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "V2-11 管理员代审推进流程通过", true, "instance="+inst)

		// 强制终止与删除
		instTerm := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "终止测试"})
		v2WaitInboxNodes(t, user11Ctx, "todo", instTerm, "", 5*time.Second)
		if err := approvalservice.SysMonitor().Terminate(adminCtx, &approvalin.MonitorActionInp{InstanceId: instTerm, Reason: "违规强制终止"}); err != nil {
			t.Fatalf("强制终止失败: %v", err)
		}
		detailTerm := v2WaitDetailStatus(t, user13Ctx, instTerm, consts.InstanceStatusCanceled, 5*time.Second)
		approvalTenantCheck(t, "V2-11 强制终止按原因落台账", detailTerm.Status == consts.InstanceStatusCanceled && strings.Contains(detailTerm.LastComment, "违规"), detailTerm.LastComment)

		instDel := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "删除测试"})
		v2WaitInboxNodes(t, user11Ctx, "todo", instDel, "", 5*time.Second)
		if err := approvalservice.SysMonitor().Delete(adminCtx, &approvalin.MonitorActionInp{InstanceId: instDel, Reason: "误发删除"}); err != nil {
			t.Fatalf("删除实例失败: %v", err)
		}
		if stuck, serr := approvalservice.SysMonitor().Stuck(adminCtx); serr != nil {
			t.Fatalf("卡单检测失败: %v", serr)
		} else {
			approvalTenantCheck(t, "V2-11 卡单检测接口可用", stuck != nil, fmt.Sprintf("stuck=%d", len(stuck)))
		}
		approvalTenantCheck(t, "V2-11 删除实例接口生效", true, "instance="+instDel)
	})

	t.Run("V2-03/04/05 扩展 API 覆盖", func(t *testing.T) {
		suffix := fmt.Sprintf("%d", time.Now().UnixNano())
		// 表单模板 CRUD / 导出导入 / 引用保护
		formKey := "v2_form_" + suffix
		schema := `[{"name":"title","label":"标题","type":"input","required":true}]`
		if err := approvalservice.SysForm().Edit(adminCtx, &approvalin.FormEditInp{
			FormKey: formKey, Name: "V2测试表单", Category: "other", SchemaJson: schema, Status: 1,
		}); err != nil {
			t.Fatalf("创建表单模板失败: %v", err)
		}
		flist, ftotal, err := approvalservice.SysForm().List(adminCtx, &approvalin.FormListInp{Keyword: formKey})
		if err != nil || ftotal != 1 || len(flist) != 1 {
			t.Fatalf("查询表单失败 total=%d len=%d err=%v", ftotal, len(flist), err)
		}
		formId := flist[0].Id
		if _, err = approvalservice.SysForm().View(adminCtx, &approvalin.FormViewInp{Id: formId}); err != nil {
			t.Fatalf("读取表单详情失败: %v", err)
		}
		exported, err := approvalservice.SysForm().Export(adminCtx, &approvalin.FormViewInp{Id: formId})
		if err != nil {
			t.Fatalf("导出表单失败: %v", err)
		}
		rawForm, _ := json.Marshal(exported)
		importKey := "v2_form_imp_" + suffix
		imported, err := approvalservice.SysForm().Import(adminCtx, &approvalin.FormImportInp{
			Data: strings.Replace(string(rawForm), formKey, importKey, 1),
		})
		if err != nil || imported == nil || imported.FormKey != importKey {
			t.Fatalf("导入表单失败: %v", err)
		}
		copied, err := approvalservice.SysForm().Copy(adminCtx, &approvalin.FormCopyInp{Id: formId, FormKey: "v2_form_copy_" + suffix, Name: "复制表单"})
		if err != nil || copied == nil {
			t.Fatalf("复制表单失败: %v", err)
		}
		if err = approvalservice.SysForm().Status(adminCtx, &approvalin.FormStatusInp{Id: formId, Status: 2}); err != nil {
			t.Fatalf("更新表单状态失败: %v", err)
		}
		if err = approvalservice.SysForm().Delete(adminCtx, &approvalin.FormDeleteInp{Id: imported.Id}); err != nil {
			t.Fatalf("删除表单失败: %v", err)
		}
		approvalTenantCheck(t, "APV2-03 表单模板 CRUD/导出导入/复制/状态可用", true, formKey)
		seedForms, _, _ := approvalservice.SysForm().List(adminCtx, &approvalin.FormListInp{Keyword: "form_expense_reimburse"})
		if len(seedForms) > 0 {
			if derr := approvalservice.SysForm().Delete(adminCtx, &approvalin.FormDeleteInp{Id: seedForms[0].Id}); derr == nil {
				t.Fatalf("被引用表单删除应被拒绝")
			} else {
				approvalTenantCheck(t, "APV2-03 删除前 IsFormReferenced 防误删生效", true, derr.Error())
			}
		}

		// 流程草稿 / 版本 / 复制 / 导出导入
		flowKey := "v2_mgmt_" + suffix
		draftTree := v2ChainTree(v2ApproverNode("mgmt_approver", "管理测试审核", []string{"11"}, "single"))
		draft, err := approvalservice.SysFlow().SaveDraft(adminCtx, &approvalin.FlowSaveInp{
			FlowKey: flowKey, Name: "V2管理流程", Category: "other", TreeJson: draftTree,
			AdvancedJson: v2FlowAdvanced(), Status: 1,
		})
		if err != nil || draft == nil || draft.PublishStatus != consts.PublishStatusDraft {
			t.Fatalf("保存流程草稿失败: %v", err)
		}
		published, err := approvalservice.SysFlow().Publish(adminCtx, &approvalin.FlowSaveInp{
			Id: draft.Id, FlowKey: flowKey, Name: "V2管理流程", Category: "other", TreeJson: draftTree,
			AdvancedJson: v2FlowAdvanced(), Status: 1,
		})
		if err != nil || published == nil || published.PublishStatus != consts.PublishStatusPublished {
			t.Fatalf("发布流程失败: %v", err)
		}
		versions, err := approvalservice.SysFlow().Versions(adminCtx, &approvalin.FlowVersionsInp{FlowKey: flowKey})
		if err != nil || versions == nil || len(versions.List) == 0 {
			t.Fatalf("读取流程版本失败: %v", err)
		}
		copiedFlow, err := approvalservice.SysFlow().Copy(adminCtx, &approvalin.FlowCopyInp{Id: published.Id, FlowKey: "v2_mgmt_copy_" + suffix, Name: "复制流程"})
		if err != nil || copiedFlow == nil || copiedFlow.PublishStatus != consts.PublishStatusDraft {
			t.Fatalf("复制流程失败: %v", err)
		}
		flowExport, err := approvalservice.SysFlow().Export(adminCtx, &approvalin.FlowViewInp{Id: published.Id})
		if err != nil {
			t.Fatalf("导出流程失败: %v", err)
		}
		rawFlow, _ := json.Marshal(flowExport)
		importFlowKey := "v2_mgmt_imp_" + suffix
		importedFlow, err := approvalservice.SysFlow().Import(adminCtx, &approvalin.FlowImportInp{
			Data: strings.Replace(string(rawFlow), flowKey, importFlowKey, 1),
		})
		if err != nil || importedFlow == nil || importedFlow.FlowKey != importFlowKey {
			t.Fatalf("导入流程失败: %v", err)
		}
		approvalTenantCheck(t, "APV2-03 流程草稿/发布/版本/复制/导出导入可用",
			len(versions.List) >= 1 && copiedFlow.Id > 0 && importedFlow.Id > 0, flowKey)

		// 直接指派（待指派任务）+ 评论 + 催办限流
		roleFlow := v2DeployFlow(t, adminCtx, "v2_assign", v2ChainTree(
			v2RoleApproverNode("assign_role_node", "待指派审核", []string{"209"}, "any"),
		))
		assignInst := v2Submit(t, user13Ctx, roleFlow, map[string]interface{}{"title": "直接指派测试"})
		candItem := v2WaitInboxNodes(t, user11Ctx, "todo", assignInst, "", 5*time.Second)
		if err = approvalservice.SysMonitor().Assign(adminCtx, &approvalin.MonitorAssignInp{
			TaskId: candItem.TaskId, Assignee: 12, Reason: "管理员直接指派",
		}); err != nil {
			t.Fatalf("管理员直接指派失败: %v", err)
		}
		assignedItem := v2WaitInboxNodes(t, user12Ctx, "todo", assignInst, "", 5*time.Second)
		approvalTenantCheck(t, "APV2-05 管理员直接指派待指派任务生效", assignedItem.TaskId == candItem.TaskId, assignedItem.TaskStatus)
		if err = approvalservice.SysTask().Approve(user12Ctx, &approvalin.TaskApproveInp{TaskId: assignedItem.TaskId, Comment: "指派后同意"}); err != nil {
			t.Fatalf("指派后审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, assignInst, consts.InstanceStatusApproved, 5*time.Second)

		commentFlow := v2DeployFlow(t, adminCtx, "v2_comment", v2ChainTree(
			v2ApproverNode("comment_approver", "评论催办审核", []string{"11"}, "single"),
		))
		commentInst := v2Submit(t, user13Ctx, commentFlow, map[string]interface{}{"title": "评论与催办"})
		cItem := v2WaitInboxNodes(t, user11Ctx, "todo", commentInst, "", 5*time.Second)
		if _, err = approvalservice.SysTask().AddComment(user11Ctx, &approvalin.TaskCommentAddInp{
			TaskId: cItem.TaskId, Content: "请申请人补充说明",
		}); err != nil {
			t.Fatalf("添加任务评论失败: %v", err)
		}
		comments, err := approvalservice.SysTask().Comments(user11Ctx, &approvalin.TaskCommentListInp{TaskId: cItem.TaskId})
		if err != nil || len(comments) == 0 {
			t.Fatalf("读取任务评论失败: %v", err)
		}
		if err = approvalservice.SysInstance().Urge(user13Ctx, &approvalin.InstanceUrgeInp{InstanceId: commentInst, Message: "请尽快处理"}); err != nil {
			t.Fatalf("催办失败: %v", err)
		}
		if err = approvalservice.SysInstance().Urge(user13Ctx, &approvalin.InstanceUrgeInp{InstanceId: commentInst, Message: "再次催办"}); err == nil {
			t.Fatalf("10 分钟内重复催办应被限流拒绝")
		}
		urgeLogs, _ := g.DB().Model(consts.TableUrgeLog).Where("tenant_id", 8).Where("instance_id", commentInst).Count()
		approvalTenantCheck(t, "APV2-04 任务评论与催办限流/记录生效",
			len(comments) >= 1 && urgeLogs == 1, fmt.Sprintf("comments=%d urgeLogs=%d", len(comments), urgeLogs))
	})

	t.Run("V2-12 向下兼容 IBizApproval 协同", func(t *testing.T) {
		flows, err := isc.BizApproval().ListEnabledFlows(user13Ctx, "")
		if err != nil {
			t.Fatalf("读取启用流程失败: %v", err)
		}
		hasSingle, hasExpense := false, false
		for _, f := range flows {
			if f.FlowKey == "gov_single_publish" {
				hasSingle = true
			}
			if f.FlowKey == "gov_expense_reimburse" {
				hasExpense = true
			}
		}
		approvalTenantCheck(t, "V2-12 启用流程契约兼容旧政务流程与新模板", hasSingle && hasExpense, fmt.Sprintf("count=%d", len(flows)))

		bizId := time.Now().UnixNano()
		sub, err := isc.BizApproval().SubmitApproval(user13Ctx, &mainsysin.BizApprovalSubmitInp{
			BizType: "cms_article", BizId: bizId, BizTitle: "兼容协同测试-" + fmt.Sprintf("%d", bizId),
			FlowKey: "gov_single_publish", Summary: "cms compat", JumpPath: "/cms/article",
		})
		if err != nil {
			t.Fatalf("通过 IBizApproval 提交失败: %v", err)
		}
		item := v2WaitInboxNodes(t, adminCtx, "todo", sub.InstanceId, "", 5*time.Second)
		if err := isc.BizApproval().ApproveTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: item.TaskId, Comment: "兼容审批通过"}); err != nil {
			t.Fatalf("通过 IBizApproval 审批失败: %v", err)
		}
		deadline := time.Now().Add(5 * time.Second)
		statusOK := false
		for !statusOK && time.Now().Before(deadline) {
			st, serr := isc.BizApproval().GetBizApprovalStatus(user13Ctx, &mainsysin.BizApprovalStatusInp{InstanceId: sub.InstanceId})
			if serr == nil && st != nil && st.Status == consts.InstanceStatusApproved {
				statusOK = true
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		approvalTenantCheck(t, "V2-12 IBizApproval 提交/审批/状态契约零改动兼容", statusOK, sub.InstanceId)
		// 历史 S1~S11 与候选人/会签回归用例由 cms 包与 approval 包既有测试在完整门禁中执行。
	})

	t.Run("V2-13 安全与边界加固（越权代审/IDOR/草稿拦截/表单引用）", func(t *testing.T) {
		// 1) 普通成员不得伪造 delegatorId 为租户管理员(8)配置离岗代审
		_, spoofErr := approvalservice.SysDelegate().Edit(user12Ctx, &approvalin.DelegateEditInp{
			DelegatorId: 8, DelegateeId: 12, TransferExisting: true, Remark: "越权伪造测试",
		})
		approvalTenantCheck(t, "V2-13 禁止普通成员伪造 delegatorId 劫持他人任务", spoofErr != nil, fmt.Sprintf("err=%v", spoofErr))

		// 2) 非参与人访问实例详情必须 fail-closed 拒绝，租户管理员可查看监控详情
		secInst := v2Submit(t, user13Ctx, "gov_expense_reimburse", v2ExpenseVars(500, "IDOR边界测试"))
		_ = v2WaitInboxNodes(t, adminCtx, "todo", secInst, "主管审核", 5*time.Second)
		_, idorErr := approvalservice.SysInstance().Detail(user12Ctx, &approvalin.InstanceDetailInp{InstanceId: secInst})
		approvalTenantCheck(t, "V2-13 同租户无关成员访问实例详情 fail-closed 拒绝", idorErr != nil, fmt.Sprintf("err=%v", idorErr))
		adminDetail, adminErr := approvalservice.SysInstance().Detail(adminCtx, &approvalin.InstanceDetailInp{InstanceId: secInst})
		approvalTenantCheck(t, "V2-13 租户管理员可查看监控实例完整引擎详情",
			adminErr == nil && adminDetail != nil && adminDetail.EngineDetail != nil, fmt.Sprintf("err=%v", adminErr))

		// 3) 草稿态流程禁止被 Submit 自动发布上线；表单被草稿流程引用时禁止删除
		ts := time.Now().UnixNano()
		draftFormKey := fmt.Sprintf("form_v2_sec_%d", ts)
		ferr := approvalservice.SysForm().Edit(adminCtx, &approvalin.FormEditInp{
			FormKey: draftFormKey, Name: "草稿引用表单", Category: "finance",
			SchemaJson: `[{"name":"note","label":"备注","type":"input","required":false}]`, Status: 1, Sort: 1,
		})
		if ferr != nil {
			t.Fatalf("创建草稿引用表单失败: %v", ferr)
		}
		forms, _, lerr := approvalservice.SysForm().List(adminCtx, &approvalin.FormListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 20}, Keyword: draftFormKey,
		})
		if lerr != nil || len(forms) == 0 {
			t.Fatalf("查询新建表单失败: %v", lerr)
		}
		draftFormId := forms[0].Id
		draftFlowKey := fmt.Sprintf("flow_v2_draft_only_%d", ts)
		draftRes, derr := approvalservice.SysFlow().SaveDraft(adminCtx, &approvalin.FlowSaveInp{
			FlowKey: draftFlowKey, Name: "未发布草稿流程", Category: "finance", FormId: draftFormId,
			TreeJson: `{"nodes":[{"id":"n_d1","type":"approver","name":"初审","approver":{"type":"user","userIds":["8"],"approveMode":"single"}}]}`,
			Status:   1, Sort: 1,
		})
		if derr != nil || draftRes == nil {
			t.Fatalf("保存草稿流程失败: %v", derr)
		}
		_, draftSubErr := approvalservice.SysApply().Submit(user13Ctx, &approvalin.ApplySubmitInp{
			FlowKey: draftFlowKey, Variables: map[string]interface{}{"note": "试探提交草稿"},
		})
		approvalTenantCheck(t, "V2-13 未发布草稿流程禁止被直接提交", draftSubErr != nil, fmt.Sprintf("err=%v", draftSubErr))

		delRefErr := approvalservice.SysForm().Delete(adminCtx, &approvalin.FormDeleteInp{Id: draftFormId})
		approvalTenantCheck(t, "V2-13 被流程定义引用的表单（含未部署草稿）禁止删除", delRefErr != nil, fmt.Sprintf("err=%v", delRefErr))

		// 清理测试草稿与表单
		_ = approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: draftRes.Id})
		_ = approvalservice.SysForm().Delete(adminCtx, &approvalin.FormDeleteInp{Id: draftFormId})
	})

	t.Run("V2-14 外部业务模块标准注册发现与独立发起隔离", func(t *testing.T) {
		bizType := fmt.Sprintf("demo_contract_%d", time.Now().UnixNano())
		isc.RegisterBizApprovalModule(&mainsysin.BizApprovalModuleMeta{
			BizType:     bizType,
			ModuleLabel: "合同中心 · 合同签署",
			JumpPath:    "/contract/sign",
			Fields: []*mainsysin.BizApprovalField{
				{Name: "contractAmount", Label: "合同金额", Type: "number"},
			},
			Events: []string{mainsysin.BizApprovalEventApproved, mainsysin.BizApprovalEventRejected},
		}, nil)

		opts, oerr := approvalservice.SysFlow().ApproverOptions(adminCtx)
		if oerr != nil || opts == nil {
			t.Fatalf("读取 ApproverOptions 失败: %v", oerr)
		}
		foundMod := false
		for _, m := range opts.BizModules {
			if m != nil && m.BizType == bizType && len(m.Fields) == 1 {
				foundMod = true
			}
		}
		approvalTenantCheck(t, "V2-14 ApproverOptions 动态下发已注册的外部业务模块及变量", foundMod, bizType)

		// 发布绑定该外部业务模块的免表单流程，应自动从独立「发起申请」页隐藏，但在 IBizApproval 列表可见并携带 BizType
		extFlowKey := fmt.Sprintf("flow_ext_bind_%d", time.Now().UnixNano())
		extRes, perr := approvalservice.SysFlow().Publish(adminCtx, &approvalin.FlowSaveInp{
			FlowKey: extFlowKey, Name: "合同签署审批", Category: "gov", FormId: 0, FormSchemaJson: "[]",
			TreeJson:     `{"nodes":[{"id":"n_c1","type":"approver","name":"法务初审","approver":{"type":"user","userIds":["8"],"approveMode":"single"}}]}`,
			AdvancedJson: fmt.Sprintf(`{"starterScope":{"type":"all"},"bizBinding":{"bizType":%q,"moduleLabel":"合同中心 · 合同签署"}}`, bizType),
			Status:       1, Sort: 1,
		})
		if perr != nil || extRes == nil {
			t.Fatalf("发布外部绑定流程失败: %v", perr)
		}
		defer func() {
			_ = approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: extRes.Id})
		}()

		tpls, terr := approvalservice.SysApply().Templates(user13Ctx, &approvalin.ApplyTemplatesInp{})
		if terr != nil {
			t.Fatalf("查询独立发起模板失败: %v", terr)
		}
		inIndependent := false
		for _, it := range tpls.List {
			if it.FlowKey == extFlowKey {
				inIndependent = true
			}
		}
		approvalTenantCheck(t, "V2-14 绑定外部业务模块的流程自动从独立「发起申请」页隐藏", !inIndependent, extFlowKey)

		enabledFlows, lerr := isc.BizApproval().ListEnabledFlows(user13Ctx, "")
		if lerr != nil {
			t.Fatalf("查询 IBizApproval 启用流程失败: %v", lerr)
		}
		bridgeMatched := false
		for _, f := range enabledFlows {
			if f.FlowKey == extFlowKey && f.BizType == bizType {
				bridgeMatched = true
			}
		}
		approvalTenantCheck(t, "V2-14 IBizApproval.ListEnabledFlows 返回绑定流程及 BizType", bridgeMatched, bizType)
	})
}

func gtimeFromStd(t time.Time) *gtime.Time { return gtime.New(t) }
