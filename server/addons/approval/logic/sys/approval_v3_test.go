package sys_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	gflowservice "github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/crons"
	"hotgo/addons/approval/engine"
	approvalin "hotgo/addons/approval/model/input/sysin"
	approvalservice "hotgo/addons/approval/service"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

func v3WaitUntil(t *testing.T, timeout time.Duration, desc string, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		if fn() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待超时：%s", desc)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func v3DeployFlowWithSchema(t *testing.T, adminCtx context.Context, prefix, tree, schema string) string {
	t.Helper()
	flowKey := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	_, err := approvalservice.SysFlow().Publish(adminCtx, &approvalin.FlowSaveInp{
		FlowKey: flowKey, Name: "V3测试流程-" + prefix, Category: consts.CategoryFinance,
		Description: "V3 test flow", TreeJson: tree, FormSchemaJson: schema,
		AdvancedJson: v2FlowAdvanced(), Status: 1, Sort: 100,
	})
	if err != nil {
		t.Fatalf("部署测试流程 %s 失败: %v", flowKey, err)
	}
	return flowKey
}

func v3NoticeCount(tenantId int64, kind, instanceId string) int {
	cnt, err := g.DB().Model("hg_admin_notice").
		Where("tenant_id", tenantId).
		WhereLike("remark", `%"kind":"`+kind+`"%`).
		WhereLike("content", "%"+instanceId+"%").
		Count()
	if err != nil {
		return 0
	}
	return cnt
}

func v3SetTaskDueDate(t *testing.T, ctx context.Context, actorUserID, tenantStr, taskId string, due time.Time) {
	t.Helper()
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		t.Fatalf("获取审批引擎失败: %v", err)
	}
	actor := gflowservice.Actor{UserID: actorUserID, UserName: "审批人", TenantID: tenantStr, WorkflowAdmin: actorUserID == "system"}
	if err := e.WF.GetTaskService().SetDueDate(ctx, actor, taskId, due); err != nil {
		t.Fatalf("设置任务到期时间失败 task=%s: %v", taskId, err)
	}
}

func TestApprovalCenterV3(t *testing.T) {
	approvalTenantVerifyDB(t)
	adminCtx := v2AdminCtx()
	user11Ctx := approvalTenantCtx(8, 11, "abai", "刘芳", "merchant")
	user12Ctx := approvalTenantCtx(8, 12, "asong", "李明", "user")
	user13Ctx := approvalTenantCtx(8, 13, "user123", "成员十三", "user")
	tenantBCtx := approvalTenantCtx(99, 800, "tenantb", "租户B管理员", "tenant")

	t.Run("V3-00 迁移与菜单权限长度", func(t *testing.T) {
		rows, err := g.DB().GetAll(adminCtx, `SELECT name, CHAR_LENGTH(permissions) AS plen, permissions FROM hg_admin_menu WHERE name IN ('approval_apply','approval_form','approval_flow','approval_task')`)
		if err != nil {
			t.Fatalf("读取菜单权限失败: %v", err)
		}
		maxLen := 0
		permsByMenu := map[string]string{}
		for _, row := range rows {
			name := row["name"].String()
			plen := row["plen"].Int()
			permsByMenu[name] = row["permissions"].String()
			if plen > maxLen {
				maxLen = plen
			}
		}
		approvalTenantCheck(t, "全部审批菜单 permissions <= 512 字符", maxLen <= 512 && maxLen > 0, fmt.Sprintf("max=%d", maxLen))
		approvalTenantCheck(t, "approval_apply 追加 resubmit 与 dataSourceQuery 权限",
			strings.Contains(permsByMenu["approval_apply"], "/approval/apply/resubmit") &&
				strings.Contains(permsByMenu["approval_apply"], "/approval/form/dataSourceQuery"),
			fmt.Sprintf("len=%d", len(permsByMenu["approval_apply"])))
		approvalTenantCheck(t, "approval_form/approval_flow 追加 dataSources 与 dataSourceQuery 权限",
			strings.Contains(permsByMenu["approval_form"], "/approval/form/dataSources") &&
				strings.Contains(permsByMenu["approval_form"], "/approval/form/dataSourceQuery") &&
				strings.Contains(permsByMenu["approval_flow"], "/approval/form/dataSources") &&
				strings.Contains(permsByMenu["approval_flow"], "/approval/form/dataSourceQuery"),
			fmt.Sprintf("form=%d flow=%d", len(permsByMenu["approval_form"]), len(permsByMenu["approval_flow"])))
		approvalTenantCheck(t, "approval_task 权限串未被追加", len(permsByMenu["approval_task"]) <= 512 && !strings.Contains(permsByMenu["approval_task"], "resubmit"), fmt.Sprintf("len=%d", len(permsByMenu["approval_task"])))

		cronCnt, cerr := g.DB().Model("hg_sys_cron").Where("name", "approval_overdue_sweep").Where("status", 1).Count()
		approvalTenantCheck(t, "超时巡检定时任务种子存在且启用", cerr == nil && cronCnt == 1, fmt.Sprintf("cnt=%d err=%v", cronCnt, cerr))
		var tableCnt int
		tv, terr := g.DB().GetValue(adminCtx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema IN ('biz','public') AND table_name IN ('hg_approval_task_attachment','hg_approval_form_snapshot','hg_approval_timeout_log')`)
		if terr == nil {
			tableCnt = tv.Int()
		}
		approvalTenantCheck(t, "三张加固表已创建", tableCnt == 3, fmt.Sprintf("tables=%d err=%v", tableCnt, terr))
	})

	t.Run("V3-01 审批意见附件权限拦截/落库/时间线回显", func(t *testing.T) {
		blockedNode := v2ApproverNode("att_blocked", "禁止附件审核", []string{"11"}, "single")
		blockedNode.ActionPermissions = map[string]bool{"uploadAttachment": false}
		blockedFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_att_blocked", v2ChainTree(blockedNode), "[]")
		blockedInst := v2Submit(t, user13Ctx, blockedFlow, map[string]interface{}{"title": "附件禁用测试"})
		blockedItem := v2WaitInboxNodes(t, user11Ctx, "todo", blockedInst, "禁止附件审核", 5*time.Second)
		blockedErr := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{
			TaskId: blockedItem.TaskId, Comment: "尝试带附件",
			Attachments: []approvalin.TaskAttachmentInp{{FileName: "a.pdf", FileUrl: "/upload/a.pdf", FileSize: 100}},
		})
		approvalTenantCheck(t, "uploadAttachment=false 服务端强拦截",
			blockedErr != nil && strings.Contains(blockedErr.Error(), "当前节点未开启审批意见附件上传"), fmt.Sprintf("%v", blockedErr))

		allowNode := v2ApproverNode("att_allow", "允许附件审核", []string{"11"}, "single")
		allowNode.ActionPermissions = map[string]bool{"uploadAttachment": true}
		allowFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_att_allow", v2ChainTree(allowNode), "[]")
		allowInst := v2Submit(t, user13Ctx, allowFlow, map[string]interface{}{"title": "附件允许测试"})
		allowItem := v2WaitInboxNodes(t, user11Ctx, "todo", allowInst, "允许附件审核", 5*time.Second)
		dangerErr := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{
			TaskId: allowItem.TaskId, Comment: "危险协议测试",
			Attachments: []approvalin.TaskAttachmentInp{{FileName: "x.pdf", FileUrl: "javascript:alert(1)", FileSize: 10}},
		})
		approvalTenantCheck(t, "危险协议附件地址被拒绝",
			dangerErr != nil && strings.Contains(dangerErr.Error(), "不合法"), fmt.Sprintf("%v", dangerErr))

		atts := []approvalin.TaskAttachmentInp{
			{FileName: "审批凭证.pdf", FileUrl: "/upload/voucher.pdf", FileSize: 1024, MimeType: "application/pdf"},
			{FileName: "现场截图.png", FileUrl: "https://example.com/a.png", FileSize: 2048, MimeType: "image/png"},
		}
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{
			TaskId: allowItem.TaskId, Comment: "同意并上传凭证", Attachments: atts,
		}); err != nil {
			t.Fatalf("带附件审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, allowInst, consts.InstanceStatusApproved, 5*time.Second)
		detail, derr := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: allowInst})
		if derr != nil {
			t.Fatalf("读取详情失败: %v", derr)
		}
		foundTimelineAtt := false
		for _, item := range detail.History {
			if item != nil && item.TaskId == allowItem.TaskId && len(item.Attachments) == 2 {
				foundTimelineAtt = true
			}
		}
		approvalTenantCheck(t, "uploadAttachment=true 附件落库并在详情时间线按 task_id 回显",
			len(detail.Attachments) == 2 && foundTimelineAtt &&
				detail.Attachments[0].FileName == "审批凭证.pdf" && detail.Attachments[0].Action == "approve",
			fmt.Sprintf("top=%d timeline=%v", len(detail.Attachments), foundTimelineAtt))
	})

	t.Run("V3-02 超时巡检 RunOverdueSweep 真闭环（remind/autoPass/autoReject）", func(t *testing.T) {
		// remind：写结构化通知且 60 分钟内幂等不刷屏
		remindNode := v2ApproverNode("to_remind", "超时提醒审核", []string{"11"}, "single")
		remindNode.Timeout = map[string]interface{}{"dueInMinutes": 1, "action": "remind"}
		remindFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_timeout_remind", v2ChainTree(remindNode), "[]")
		remindInst := v2Submit(t, user13Ctx, remindFlow, map[string]interface{}{"title": "超时提醒单"})
		remindItem := v2WaitInboxNodes(t, user11Ctx, "todo", remindInst, "超时提醒审核", 5*time.Second)
		v3SetTaskDueDate(t, user11Ctx, "11", "8", remindItem.TaskId, time.Now().Add(-2*time.Minute))
		if _, err := crons.RunOverdueSweep(adminCtx); err != nil {
			t.Fatalf("超时巡检执行失败: %v", err)
		}
		approvalTenantCheck(t, "remind 写入结构化超时提醒通知",
			v3NoticeCount(8, "timeout_remind", remindInst) >= 1, fmt.Sprintf("notices=%d", v3NoticeCount(8, "timeout_remind", remindInst)))
		remindLogs1, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", remindItem.TaskId).
			Where("action", "remind").Where("status", "success").Count()
		approvalTenantCheck(t, "remind 落 hg_approval_timeout_log", remindLogs1 == 1, fmt.Sprintf("logs=%d", remindLogs1))
		if _, err := crons.RunOverdueSweep(adminCtx); err != nil {
			t.Fatalf("第二次超时巡检执行失败: %v", err)
		}
		remindLogs2, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", remindItem.TaskId).
			Where("action", "remind").Where("status", "success").Count()
		approvalTenantCheck(t, "60 分钟内二次巡检幂等不重复提醒",
			remindLogs2 == 1 && v3NoticeCount(8, "timeout_remind", remindInst) == 1,
			fmt.Sprintf("logs=%d notices=%d", remindLogs2, v3NoticeCount(8, "timeout_remind", remindInst)))

		// autoPass：自动推进流程完成
		passNode := v2ApproverNode("to_autopass", "超时自动通过审核", []string{"11"}, "single")
		passNode.Timeout = map[string]interface{}{"dueInMinutes": 1, "action": "autoPass"}
		passFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_timeout_pass", v2ChainTree(passNode), "[]")
		passInst := v2Submit(t, user13Ctx, passFlow, map[string]interface{}{"title": "超时自动通过单"})
		passItem := v2WaitInboxNodes(t, user11Ctx, "todo", passInst, "超时自动通过审核", 5*time.Second)
		v3SetTaskDueDate(t, user11Ctx, "11", "8", passItem.TaskId, time.Now().Add(-2*time.Minute))
		if _, err := crons.RunOverdueSweep(adminCtx); err != nil {
			t.Fatalf("autoPass 巡检失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, passInst, consts.InstanceStatusApproved, 5*time.Second)
		passLogs1, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", passItem.TaskId).
			Where("action", "autoPass").Where("status", "success").Count()
		approvalTenantCheck(t, "autoPass 自动推进流程并写日志", passLogs1 == 1, fmt.Sprintf("logs=%d", passLogs1))
		_, _ = crons.RunOverdueSweep(adminCtx)
		passLogs2, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", passItem.TaskId).
			Where("action", "autoPass").Where("status", "success").Count()
		approvalTenantCheck(t, "autoPass 二次巡检幂等", passLogs2 == 1, fmt.Sprintf("logs=%d", passLogs2))

		// autoReject：自动推进流程驳回
		rejectNode := v2ApproverNode("to_autoreject", "超时自动驳回审核", []string{"11"}, "single")
		rejectNode.Timeout = map[string]interface{}{"dueInMinutes": 1, "action": "autoReject"}
		rejectFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_timeout_reject", v2ChainTree(rejectNode), "[]")
		rejectInst := v2Submit(t, user13Ctx, rejectFlow, map[string]interface{}{"title": "超时自动驳回单"})
		rejectItem := v2WaitInboxNodes(t, user11Ctx, "todo", rejectInst, "超时自动驳回审核", 5*time.Second)
		v3SetTaskDueDate(t, user11Ctx, "11", "8", rejectItem.TaskId, time.Now().Add(-2*time.Minute))
		if _, err := crons.RunOverdueSweep(adminCtx); err != nil {
			t.Fatalf("autoReject 巡检失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, rejectInst, consts.InstanceStatusRejected, 5*time.Second)
		rejectLogs1, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", rejectItem.TaskId).
			Where("action", "autoReject").Where("status", "success").Count()
		approvalTenantCheck(t, "autoReject 自动推进驳回并写日志", rejectLogs1 == 1, fmt.Sprintf("logs=%d", rejectLogs1))
		_, _ = crons.RunOverdueSweep(adminCtx)
		rejectLogs2, _ := g.DB().Model(consts.TableTimeoutLog).Where("tenant_id", 8).Where("task_id", rejectItem.TaskId).
			Where("action", "autoReject").Where("status", "success").Count()
		approvalTenantCheck(t, "autoReject 二次巡检幂等", rejectLogs2 == 1, fmt.Sprintf("logs=%d", rejectLogs2))
	})

	t.Run("V3-03 全生命周期结构化通知", func(t *testing.T) {
		flowKey := v2DeployFlow(t, adminCtx, "v3_notice", v2ChainTree(v2ApproverNode("notice_approver", "通知审核", []string{"11"}, "single")))
		// 待审通知（给办理人 11）
		instA := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "通知-通过单"})
		v3WaitUntil(t, 5*time.Second, "待审通知落库", func() bool {
			return v3NoticeCount(8, "todo", instA) >= 1
		})
		receiver, _ := g.DB().Model("hg_admin_notice").Where("tenant_id", 8).
			WhereLike("remark", `%"kind":"todo"%`).WhereLike("content", "%"+instA+"%").
			Value("receiver")
		approvalTenantCheck(t, "待审通知发送给当前办理人", strings.Contains(receiver.String(), "11"), receiver.String())

		itemA := v2WaitInboxNodes(t, user11Ctx, "todo", instA, "通知审核", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemA.TaskId, Comment: "通知通过"}); err != nil {
			t.Fatalf("通知通过审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, instA, consts.InstanceStatusApproved, 5*time.Second)
		v3WaitUntil(t, 5*time.Second, "终态通过通知落库", func() bool {
			return v3NoticeCount(8, "approved", instA) >= 1
		})
		remarkRaw, _ := g.DB().Model("hg_admin_notice").Where("tenant_id", 8).
			WhereLike("remark", `%"kind":"approved"%`).WhereLike("content", "%"+instA+"%").
			Value("remark")
		var remarkMeta map[string]interface{}
		_ = json.Unmarshal([]byte(remarkRaw.String()), &remarkMeta)
		jumpPath, _ := remarkMeta["jumpPath"].(string)
		approvalTenantCheck(t, "通过通知 remark 含结构化 jumpPath",
			strings.Contains(jumpPath, "/approval/task?instanceId="+instA), remarkRaw.String())

		// 终态驳回通知（含节点/意见摘录）
		instB := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "通知-驳回单"})
		itemB := v2WaitInboxNodes(t, user11Ctx, "todo", instB, "通知审核", 5*time.Second)
		if err := approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: itemB.TaskId, Comment: "材料不齐驳回"}); err != nil {
			t.Fatalf("通知驳回审批失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, instB, consts.InstanceStatusRejected, 5*time.Second)
		v3WaitUntil(t, 5*time.Second, "终态驳回通知落库", func() bool {
			return v3NoticeCount(8, "rejected", instB) >= 1
		})
		rejectContent, _ := g.DB().Model("hg_admin_notice").Where("tenant_id", 8).
			WhereLike("remark", `%"kind":"rejected"%`).WhereLike("content", "%"+instB+"%").
			Value("content")
		approvalTenantCheck(t, "驳回通知摘录节点与审批意见",
			strings.Contains(rejectContent.String(), "材料不齐驳回") && strings.Contains(rejectContent.String(), "通知审核"),
			rejectContent.String())
	})

	t.Run("V3-04 审批卡片动态摘要", func(t *testing.T) {
		schema := `[{"name":"expenseType","label":"报销类型","type":"select","options":[{"label":"差旅费","value":"travel"}]},{"name":"amount","label":"报销金额","type":"money"},{"name":"reason","label":"费用事由","type":"input"}]`
		flowKey := v3DeployFlowWithSchema(t, adminCtx, "v3_summary", v2ChainTree(v2ApproverNode("sum_approver", "摘要审核", []string{"11"}, "single")), schema)
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{
			"title": "摘要自动生成", "expenseType": "travel", "amount": float64(860), "reason": "客户现场联调",
		})
		detail, err := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		if err != nil {
			t.Fatalf("读取摘要详情失败: %v", err)
		}
		approvalTenantCheck(t, "未传 summary 自动生成金额+选项标签+文本摘要",
			detail.Summary == "¥860.00 · 差旅费 · 客户现场联调", detail.Summary)

		instExplicit := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{
			"title": "显式摘要", "summary": "外部业务自定义摘要", "expenseType": "travel", "amount": float64(100), "reason": "不覆盖",
		})
		detailExplicit, err := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: instExplicit})
		if err != nil {
			t.Fatalf("读取显式摘要详情失败: %v", err)
		}
		approvalTenantCheck(t, "显式 summary 保持原值", detailExplicit.Summary == "外部业务自定义摘要", detailExplicit.Summary)
	})

	t.Run("V3-05 表单快照与 Diff（terminate 重提 + toStarter 兼容）", func(t *testing.T) {
		schema := `[{"name":"expenseType","label":"报销类型","type":"select","options":[{"label":"差旅费","value":"travel"},{"label":"办公费","value":"office"}]},{"name":"amount","label":"报销金额","type":"money"},{"name":"reason","label":"费用事由","type":"input"}]`
		termFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_snapshot_term", v2ChainTree(v2ApproverNode("snap_approver", "快照审核", []string{"11"}, "single")), schema)
		inst := v2Submit(t, user13Ctx, termFlow, map[string]interface{}{
			"title": "报销重提单", "expenseType": "travel", "amount": float64(800), "reason": "初版",
		})
		detail1, err := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		if err != nil {
			t.Fatalf("读取初版快照详情失败: %v", err)
		}
		approvalTenantCheck(t, "首次提交落 v1 快照",
			len(detail1.FormSnapshots) == 1 && detail1.FormSnapshots[0].VersionNo == 1 && detail1.FormSnapshots[0].SubmitType == "initial",
			fmt.Sprintf("snapshots=%d", len(detail1.FormSnapshots)))
		item := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "快照审核", 5*time.Second)
		if err := approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: item.TaskId, Comment: "请修改后重提"}); err != nil {
			t.Fatalf("驳回失败: %v", err)
		}
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusRejected, 5*time.Second)
		rejDetail, _ := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		approvalTenantCheck(t, "驳回终态返回 canResubmit=true", rejDetail != nil && rejDetail.CanResubmit, "canResubmit")

		resub, rerr := approvalservice.SysApply().Resubmit(user13Ctx, &approvalin.ApplyResubmitInp{
			InstanceId: inst,
			Variables: map[string]interface{}{
				"title": "报销重提单", "expenseType": "travel", "amount": float64(1200), "reason": "二版",
			},
			Comment: "调整金额与事由",
		})
		if rerr != nil {
			t.Fatalf("驳回后重新提交失败: %v", rerr)
		}
		approvalTenantCheck(t, "驳回终态重提生成新实例并保留快照链",
			resub != nil && resub.InstanceId != "" && resub.InstanceId != inst && resub.VersionNo == 2,
			fmt.Sprintf("new=%s ver=%d", resub.InstanceId, resub.VersionNo))
		detail2, derr := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: resub.InstanceId})
		if derr != nil {
			t.Fatalf("读取重提详情失败: %v", derr)
		}
		approvalTenantCheck(t, "重提详情返回 2 版快照倒序", len(detail2.FormSnapshots) == 2 &&
			detail2.FormSnapshots[0].VersionNo == 2 && detail2.FormSnapshots[1].VersionNo == 1,
			fmt.Sprintf("len=%d", len(detail2.FormSnapshots)))
		diffMap := map[string]*approvalin.FormSnapshotDiff{}
		if len(detail2.FormSnapshots) > 0 {
			for _, d := range detail2.FormSnapshots[0].Diff {
				if d != nil {
					diffMap[d.Field] = d
				}
			}
		}
		amountDiff := diffMap["amount"]
		reasonDiff := diffMap["reason"]
		approvalTenantCheck(t, "Diff 精准标出 amount 与 reason 且忽略系统字段",
			amountDiff != nil && fmt.Sprintf("%v", amountDiff.Before) == "800" && fmt.Sprintf("%v", amountDiff.After) == "1200" &&
				reasonDiff != nil && reasonDiff.BeforeLabel == "初版" && reasonDiff.AfterLabel == "二版" &&
				diffMap["summary"] == nil && diffMap["bizType"] == nil && diffMap["flowName"] == nil && diffMap["bizTitle"] == nil,
			fmt.Sprintf("diff=%v", detail2.FormSnapshots[0].Diff))
		approvalTenantCheck(t, "跨租户读取表单快照被隔离", func() bool {
			_, terr := approvalservice.SysInstance().Detail(tenantBCtx, &approvalin.InstanceDetailInp{InstanceId: resub.InstanceId})
			return terr != nil
		}(), "tenantB detail denied")

		// toStarter 场景：实例仍 active，更新变量并保留快照链
		startNode := v2ApproverNode("start_reject_approver", "退回发起人审核", []string{"11"}, "single")
		startNode.Approver["rejectStrategy"] = consts.RejectStrategyToStarter
		startSchema := `[{"name":"reason","label":"事由","type":"input"}]`
		startFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_snapshot_start", v2ChainTree(startNode), startSchema)
		startInst := v2Submit(t, user13Ctx, startFlow, map[string]interface{}{"title": "退回重提单", "reason": "初版"})
		startItem := v2WaitInboxNodes(t, user11Ctx, "todo", startInst, "退回发起人审核", 5*time.Second)
		if err := approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: startItem.TaskId, Comment: "退回修改"}); err != nil {
			t.Fatalf("toStarter 驳回失败: %v", err)
		}
		v3WaitUntil(t, 5*time.Second, "toStarter 后单据保持可重提", func() bool {
			d, derr := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: startInst})
			return derr == nil && d != nil && d.Status == consts.InstanceStatusActive && d.CanResubmit
		})
		resubStart, serr := approvalservice.SysApply().Resubmit(user13Ctx, &approvalin.ApplyResubmitInp{
			InstanceId: startInst, Variables: map[string]interface{}{"title": "退回重提单", "reason": "二版"}, Comment: "重新提交",
		})
		if serr != nil {
			t.Fatalf("toStarter 重提失败: %v", serr)
		}
		startDetail, _ := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: startInst})
		approvalTenantCheck(t, "toStarter 场景原实例更新变量并生成 v2 Diff",
			resubStart != nil && resubStart.InstanceId == startInst && resubStart.VersionNo == 2 &&
				startDetail != nil && fmt.Sprintf("%v", startDetail.Variables["reason"]) == "二版" &&
				len(startDetail.FormSnapshots) == 2 && len(startDetail.FormSnapshots[0].Diff) == 1 &&
				startDetail.FormSnapshots[0].Diff[0].Field == "reason",
			fmt.Sprintf("ver=%d reason=%v", resubStart.VersionNo, startDetail.Variables["reason"]))
	})

	t.Run("V3-06 发起页多条件分支预览", func(t *testing.T) {
		tree := `{"nodes":[{"id":"route_amount","type":"conditionGroup","name":"按金额分支","branches":[{"key":"branch_low","name":"金额小于1000","expression":"msg.amount < 1000","isDefault":false,"nodes":[{"id":"low_approver","type":"approver","name":"低额审批","approver":{"type":"user","userIds":["11"],"approveMode":"single"}}]},{"key":"branch_high","name":"金额大于等于1000","expression":"","isDefault":true,"nodes":[{"id":"high_approver","type":"approver","name":"高额审批","approver":{"type":"user","userIds":["12"],"approveMode":"single"}}]}]}]}`
		flowKey := v3DeployFlowWithSchema(t, adminCtx, "v3_branch_preview", tree, "[]")
		prevLow, err := approvalservice.SysApply().Preview(user13Ctx, &approvalin.ApplyPreviewInp{
			FlowKey: flowKey, Variables: map[string]interface{}{"amount": float64(500)},
		})
		if err != nil {
			t.Fatalf("低额分支预览失败: %v", err)
		}
		lowMatched := false
		for _, br := range prevLow.Branches {
			if br.Key == "branch_low" && br.Matched && len(br.Nodes) == 1 && br.Nodes[0].NodeName == "低额审批" {
				lowMatched = true
			}
		}
		approvalTenantCheck(t, "低额预览返回全部分支并命中 branch_low",
			len(prevLow.Branches) == 2 && lowMatched && prevLow.Branches[1].Key == "branch_high" && !prevLow.Branches[1].Matched,
			fmt.Sprintf("branches=%d matched=%v", len(prevLow.Branches), lowMatched))

		prevHigh, err := approvalservice.SysApply().Preview(user13Ctx, &approvalin.ApplyPreviewInp{
			FlowKey: flowKey, Variables: map[string]interface{}{"amount": float64(1500)},
		})
		if err != nil {
			t.Fatalf("高额分支预览失败: %v", err)
		}
		highMatched := false
		for _, br := range prevHigh.Branches {
			if br.Key == "branch_high" && br.Matched && br.IsDefault && len(br.Nodes) == 1 && br.Nodes[0].NodeName == "高额审批" {
				highMatched = true
			}
		}
		approvalTenantCheck(t, "高额预览命中默认 branch_high 且链路节点正确", highMatched && len(prevHigh.Branches) == 2, fmt.Sprintf("highMatched=%v", highMatched))
	})

	t.Run("V3-07 受控数据源注册中心与租户隔离", func(t *testing.T) {
		dsKey := fmt.Sprintf("v3_custom_ds_%d", time.Now().UnixNano())
		var capturedTenant int64
		isc.RegisterFormDataSource(&mainsysin.FormDataSourceMeta{
			Key: dsKey, Label: "自定义测试数据源", Description: "bridge test",
		}, func(ctx context.Context, tenantId int64, keyword string, params map[string]interface{}) ([]*mainsysin.FormDataSourceOption, error) {
			capturedTenant = tenantId
			return []*mainsysin.FormDataSourceOption{
				{Label: "自定义-" + keyword, Value: "custom_1", Extra: map[string]interface{}{"tenantId": tenantId}},
			}, nil
		})
		t.Cleanup(func() { isc.UnregisterFormDataSource(dsKey) })

		listRes, err := approvalservice.SysForm().DataSources(adminCtx)
		if err != nil {
			t.Fatalf("读取受控数据源列表失败: %v", err)
		}
		keys := map[string]bool{}
		for _, meta := range listRes.List {
			if meta != nil {
				keys[meta.Key] = true
			}
		}
		approvalTenantCheck(t, "内置 tenant_depts / tenant_members 与自定义数据源已注册",
			keys["tenant_depts"] && keys["tenant_members"] && keys[dsKey], fmt.Sprintf("keys=%v", keys))

		qRes, qerr := approvalservice.SysForm().QueryDataSource(adminCtx, &approvalin.FormDataSourceQueryInp{
			Key: dsKey, Keyword: "abc", Params: map[string]interface{}{"tenantId": 99},
		})
		approvalTenantCheck(t, "自定义数据源强制使用服务端 tenantId（忽略伪造参数）",
			qerr == nil && capturedTenant == 8 && len(qRes.List) == 1 && qRes.List[0].Label == "自定义-abc",
			fmt.Sprintf("tenant=%d err=%v", capturedTenant, qerr))

		_, unknownErr := approvalservice.SysForm().QueryDataSource(adminCtx, &approvalin.FormDataSourceQueryInp{Key: "not_exists_ds"})
		approvalTenantCheck(t, "未注册数据源查询被拒绝", unknownErr != nil, fmt.Sprintf("%v", unknownErr))

		memberRes8, merr8 := approvalservice.SysForm().QueryDataSource(adminCtx, &approvalin.FormDataSourceQueryInp{
			Key: "tenant_members", Keyword: "刘",
		})
		if merr8 != nil {
			t.Fatalf("查询租户8成员数据源失败: %v", merr8)
		}
		hasUser11 := false
		for _, opt := range memberRes8.List {
			if opt != nil && fmt.Sprintf("%v", opt.Value) == "11" {
				hasUser11 = true
			}
		}
		memberResB, merrB := approvalservice.SysForm().QueryDataSource(tenantBCtx, &approvalin.FormDataSourceQueryInp{
			Key: "tenant_members", Keyword: "刘",
		})
		if merrB != nil {
			t.Fatalf("查询租户B成员数据源失败: %v", merrB)
		}
		leaked := false
		for _, opt := range memberResB.List {
			if opt != nil && fmt.Sprintf("%v", opt.Value) == "11" {
				leaked = true
			}
		}
		approvalTenantCheck(t, "tenant_members 数据源严格按租户隔离", hasUser11 && !leaked, fmt.Sprintf("t8=%d tB=%d", len(memberRes8.List), len(memberResB.List)))

		deptRes8, derr8 := approvalservice.SysForm().QueryDataSource(adminCtx, &approvalin.FormDataSourceQueryInp{Key: "tenant_depts"})
		if derr8 != nil {
			t.Fatalf("查询租户8部门数据源失败: %v", derr8)
		}
		approvalTenantCheck(t, "tenant_depts 返回本租户树形选项", deptRes8 != nil, fmt.Sprintf("items=%d", len(deptRes8.List)))
	})

	t.Run("V3-08 监控台空原因拒绝与空审批人兜底留痕", func(t *testing.T) {
		roleFlow := v2DeployFlow(t, adminCtx, "v3_monitor_reason", v2ChainTree(v2RoleApproverNode("monitor_role_node", "候选审核", []string{"209"}, "any")))
		roleInst := v2Submit(t, user13Ctx, roleFlow, map[string]interface{}{"title": "监控原因测试"})
		cand := v2WaitInboxNodes(t, user11Ctx, "todo", roleInst, "", 5*time.Second)
		reassignErr := approvalservice.SysMonitor().Reassign(adminCtx, &approvalin.MonitorReassignInp{
			TaskId: cand.TaskId, NewAssignee: 12,
		})
		assignErr := approvalservice.SysMonitor().Assign(adminCtx, &approvalin.MonitorAssignInp{
			TaskId: cand.TaskId, Assignee: 12,
		})
		approvalTenantCheck(t, "Reassign / Assign 空原因均被拒绝",
			reassignErr != nil && strings.Contains(reassignErr.Error(), "改派原因不能为空") &&
				assignErr != nil && strings.Contains(assignErr.Error(), "指派原因不能为空"),
			fmt.Sprintf("reassign=%v assign=%v", reassignErr, assignErr))

		if err := approvalservice.SysMonitor().Assign(adminCtx, &approvalin.MonitorAssignInp{
			TaskId: cand.TaskId, Assignee: 12, Reason: "管理员指派测试",
		}); err != nil {
			t.Fatalf("带原因指派失败: %v", err)
		}
		item12 := v2WaitInboxNodes(t, user12Ctx, "todo", roleInst, "", 5*time.Second)
		approvalTenantCheck(t, "带原因指派后任务进入新办理人待办", item12.TaskId == cand.TaskId, item12.TaskId)

		// 空审批人兜底（角色不存在）-> 转交租户管理员并返回 fallbackNotice
		emptyNode := v2RoleApproverNode("empty_role_node", "空审批人节点", []string{"999999"}, "any")
		emptyFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_fallback_notice", v2ChainTree(emptyNode), "[]")
		emptyInst := v2Submit(t, user13Ctx, emptyFlow, map[string]interface{}{"title": "空审批人兜底测试"})
		var notice string
		v3WaitUntil(t, 5*time.Second, "详情返回 fallbackNotice", func() bool {
			d, derr := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: emptyInst})
			if derr == nil && d != nil && d.FallbackNotice != "" {
				notice = d.FallbackNotice
				return true
			}
			return false
		})
		approvalTenantCheck(t, "空审批人按 tenant_admin 兜底并在详情返回 fallbackNotice",
			strings.Contains(notice, "原审批人配置") && strings.Contains(notice, "角色") && strings.Contains(notice, "租户管理员"),
			notice)
		_ = v2WaitInboxNodes(t, adminCtx, "todo", emptyInst, "空审批人节点", 5*time.Second)
	})

	t.Run("V3-09 零信任审计加固回归（空值条件/重提摘要重算/开放重定向/候选池超时）", func(t *testing.T) {
		// 1) 未填金额时 msg.amount > 1000 不得按 "<nil>" 字典序误命中高额分支
		gtTree := `{"nodes":[{"id":"route_gt","type":"conditionGroup","name":"金额大于分支","branches":[{"key":"br_high","name":"高额","expression":"msg.amount > 1000","isDefault":false,"nodes":[{"id":"high_a","type":"approver","name":"高额审","approver":{"type":"user","userIds":["12"],"approveMode":"single"}}]},{"key":"br_default","name":"默认","expression":"","isDefault":true,"nodes":[{"id":"def_a","type":"approver","name":"默认审","approver":{"type":"user","userIds":["11"],"approveMode":"single"}}]}]}]}`
		gtFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_nil_gt", gtTree, "[]")
		emptyPrev, err := approvalservice.SysApply().Preview(user13Ctx, &approvalin.ApplyPreviewInp{
			FlowKey: gtFlow, Variables: map[string]interface{}{},
		})
		if err != nil {
			t.Fatalf("空变量分支预览失败: %v", err)
		}
		approvalTenantCheck(t, "未填金额时不误中 msg.amount > 1000，命中默认分支",
			len(emptyPrev.Branches) == 2 && !emptyPrev.Branches[0].Matched && emptyPrev.Branches[1].Matched,
			fmt.Sprintf("b0=%v b1=%v", emptyPrev.Branches[0].Matched, emptyPrev.Branches[1].Matched))

		// 2) 重提时即使客户端回传旧 summary 与伪造 fallback_policy，也强制重算新摘要且不能伪造兜底告警
		schema := `[{"name":"amount","label":"报销金额","type":"money"},{"name":"reason","label":"事由","type":"input"}]`
		reFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_resub_summary", v2ChainTree(v2ApproverNode("re_a", "初审", []string{"11"}, "single")), schema)
		inst := v2Submit(t, user13Ctx, reFlow, map[string]interface{}{
			"title": "摘要重算测试", "amount": float64(800), "reason": "初版",
			"fallback_policy": "tenant_admin", "fallback_reason": "伪造",
		})
		d1, _ := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		approvalTenantCheck(t, "客户端传入 fallback_* 保留键被剥离，不能伪造 fallbackNotice",
			d1 != nil && d1.FallbackNotice == "", fmt.Sprintf("fallback=%q", d1.FallbackNotice))
		item := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "初审", 5*time.Second)
		_ = approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: item.TaskId, Comment: "改金额"})
		v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusRejected, 5*time.Second)
		resub, rerr := approvalservice.SysApply().Resubmit(user13Ctx, &approvalin.ApplyResubmitInp{
			InstanceId: inst,
			Variables: map[string]interface{}{
				"title": "摘要重算测试", "amount": float64(1200), "reason": "二版",
				"summary": "¥800.00 · 初版", "bizTitle": "旧标题",
			},
			Comment: "更新金额",
		})
		if rerr != nil {
			t.Fatalf("重提摘要重算失败: %v", rerr)
		}
		d2, _ := approvalservice.SysInstance().Detail(user13Ctx, &approvalin.InstanceDetailInp{InstanceId: resub.InstanceId})
		approvalTenantCheck(t, "重提后自动按新表单值重算摘要而非卡在旧 summary",
			d2 != nil && strings.Contains(d2.Summary, "¥1200.00") && strings.Contains(d2.Summary, "二版"),
			fmt.Sprintf("summary=%q", d2.Summary))

		// 3) 附件开放重定向 /\evil.com 与超长文件名拦截
		item2 := v2WaitInboxNodes(t, user11Ctx, "todo", resub.InstanceId, "初审", 5*time.Second)
		backslashErr := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{
			TaskId: item2.TaskId, Comment: "ok",
			Attachments: []approvalin.TaskAttachmentInp{{FileName: "bad.pdf", FileUrl: `/\evil.com/phish`}},
		})
		longNameErr := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{
			TaskId: item2.TaskId, Comment: "ok",
			Attachments: []approvalin.TaskAttachmentInp{{FileName: strings.Repeat("长", 260), FileUrl: "/attachment/a.pdf"}},
		})
		approvalTenantCheck(t, "附件 /\\evil.com 开放重定向与超长文件名均被前置拦截",
			backslashErr != nil && longNameErr != nil,
			fmt.Sprintf("backslash=%v longName=%v", backslashErr, longNameErr))

		// 4) 候选池未签收任务超时 autoPass 自动指派后正常推进
		candNode := v2RoleApproverNode("cand_timeout", "候选超时节点", []string{"209"}, "any")
		candNode.Approver["timeout"] = map[string]interface{}{"dueInMinutes": 5, "action": "autoPass"}
		candFlow := v3DeployFlowWithSchema(t, adminCtx, "v3_cand_timeout", v2ChainTree(candNode), "[]")
		candInst := v2Submit(t, user13Ctx, candFlow, map[string]interface{}{"title": "候选池超时测试"})
		candTask := v2WaitInboxNodes(t, user11Ctx, "todo", candInst, "候选超时节点", 5*time.Second)
		v3SetTaskDueDate(t, adminCtx, "system", "8", candTask.TaskId, time.Now().Add(-15*time.Minute))
		if _, serr := crons.RunOverdueSweep(adminCtx); serr != nil {
			t.Fatalf("候选池超时巡检失败: %v", serr)
		}
		v2WaitDetailStatus(t, user13Ctx, candInst, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "候选池未签收任务超时 autoPass 正常自动通过", true, candInst)
	})
}
