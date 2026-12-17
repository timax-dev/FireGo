package sys_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/consts"
	approvalin "hotgo/addons/approval/model/input/sysin"
	approvalservice "hotgo/addons/approval/service"
	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

func v4FindFlowModel(t *testing.T, ctx context.Context, keyword string, status int) *approvalin.FlowListModel {
	t.Helper()
	list, _, err := approvalservice.SysFlow().List(ctx, &approvalin.FlowListInp{
		PageReq: form.PageReq{Page: 1, PerPage: 100},
		Keyword: keyword,
		Status:  status,
	})
	if err != nil {
		t.Fatalf("查询流程列表失败 %s: %v", keyword, err)
	}
	for _, m := range list {
		if m != nil && m.FlowKey == keyword {
			return m
		}
	}
	return nil
}

func v4FlowID(t *testing.T, ctx context.Context, flowKey string) int64 {
	t.Helper()
	m := v4FindFlowModel(t, ctx, flowKey, 0)
	if m == nil || m.Id <= 0 {
		t.Fatalf("未找到测试流程 %s", flowKey)
	}
	return m.Id
}

type v4CallbackStub struct {
	events []*mainsysin.BizApprovalEvent
}

func (s *v4CallbackStub) OnApprovalEvent(_ context.Context, ev *mainsysin.BizApprovalEvent) error {
	s.events = append(s.events, ev)
	return nil
}

func v4Contains(list []string, want string) bool {
	for _, item := range list {
		if strings.TrimSpace(item) == want {
			return true
		}
	}
	return false
}

func TestApprovalCenterV4(t *testing.T) {
	approvalTenantVerifyDB(t)
	adminCtx := v2AdminCtx()
	user11Ctx := approvalTenantCtx(8, 11, "abai", "刘芳", "merchant")
	user12Ctx := approvalTenantCtx(8, 12, "asong", "李明", "user")
	user13Ctx := approvalTenantCtx(8, 13, "user123", "成员十三", "user")
	tenantBCtx := approvalTenantCtx(99, 800, "tenantb", "租户B管理员", "tenant")

	t.Run("V4-01 迁移建表与菜单权限长度红线", func(t *testing.T) {
		var tableCnt int
		tv, terr := g.DB().GetValue(adminCtx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema IN ('biz','public') AND table_name = 'hg_approval_instance_delete_log'`)
		if terr == nil {
			tableCnt = tv.Int()
		}
		approvalTenantCheck(t, "hg_approval_instance_delete_log 表已创建", tableCnt == 1, fmt.Sprintf("cnt=%d err=%v", tableCnt, terr))

		colRows, cerr := g.DB().GetAll(adminCtx, `SELECT column_name FROM information_schema.columns WHERE table_schema IN ('biz','public') AND table_name = 'hg_approval_instance_delete_log'`)
		cols := map[string]bool{}
		for _, row := range colRows {
			cols[strings.ToLower(row["column_name"].String())] = true
		}
		requiredCols := []string{
			"id", "tenant_id", "instance_id", "flow_key", "flow_name", "biz_type", "biz_id", "biz_title",
			"submitter_id", "submitter_name", "status_before", "current_node", "reason",
			"operator_id", "operator_name", "snapshot_json", "deleted_at",
		}
		missing := make([]string, 0)
		for _, c := range requiredCols {
			if !cols[c] {
				missing = append(missing, c)
			}
		}
		approvalTenantCheck(t, "删除留痕表字段齐全", cerr == nil && len(missing) == 0, fmt.Sprintf("missing=%v err=%v", missing, cerr))

		idxRows, ierr := g.DB().GetAll(adminCtx, `SELECT indexname FROM pg_indexes WHERE schemaname IN ('biz','public') AND tablename = 'hg_approval_instance_delete_log'`)
		idxNames := map[string]bool{}
		for _, row := range idxRows {
			idxNames[row["indexname"].String()] = true
		}
		approvalTenantCheck(t, "删除留痕表双索引已创建",
			ierr == nil && idxNames["idx_hg_approval_del_log_tenant_flow"] && idxNames["idx_hg_approval_del_log_tenant_inst"],
			fmt.Sprintf("indexes=%v err=%v", idxNames, ierr))

		rows, err := g.DB().GetAll(adminCtx, `SELECT name, CHAR_LENGTH(permissions) AS plen, permissions FROM hg_admin_menu WHERE name LIKE 'approval_%' OR name = 'addon_approval'`)
		if err != nil {
			t.Fatalf("读取审批菜单权限失败: %v", err)
		}
		maxLen := 0
		permsByMenu := map[string]string{}
		lenByMenu := map[string]int{}
		for _, row := range rows {
			name := row["name"].String()
			plen := row["plen"].Int()
			permsByMenu[name] = row["permissions"].String()
			lenByMenu[name] = plen
			if plen > maxLen {
				maxLen = plen
			}
		}
		approvalTenantCheck(t, "全部审批菜单 permissions <= 512 字符", len(rows) > 0 && maxLen <= 512, fmt.Sprintf("menus=%d max=%d", len(rows), maxLen))
		approvalTenantCheck(t, "approval_monitor 追加 deleteLogs 且 <= 512",
			strings.Contains(permsByMenu["approval_monitor"], "/approval/monitor/deleteLogs") &&
				lenByMenu["approval_monitor"] <= 512 && lenByMenu["approval_monitor"] > 0,
			fmt.Sprintf("len=%d", lenByMenu["approval_monitor"]))
		approvalTenantCheck(t, "approval_task 与 approval_flow 未被追加 deleteLogs",
			!strings.Contains(permsByMenu["approval_task"], "/approval/monitor/deleteLogs") &&
				!strings.Contains(permsByMenu["approval_flow"], "/approval/monitor/deleteLogs") &&
				lenByMenu["approval_task"] <= 512 && lenByMenu["approval_flow"] <= 512,
			fmt.Sprintf("task=%d flow=%d", lenByMenu["approval_task"], lenByMenu["approval_flow"]))

		_, thisFile, _, _ := runtime.Caller(0)
		serverRoot := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))))
		pgsqlPath := filepath.Join(serverRoot, "storage/data/migrate/biz_approval_006_audit_guard_pgsql.sql")
		mysqlPath := filepath.Join(serverRoot, "storage/data/migrate/biz_approval_006_audit_guard_mysql.sql")
		seedPath := filepath.Join(serverRoot, "storage/data/hotgo-pg.sql")
		pgRaw, pgErr := os.ReadFile(pgsqlPath)
		myRaw, myErr := os.ReadFile(mysqlPath)
		seedRaw, seedErr := os.ReadFile(seedPath)
		approvalTenantCheck(t, "双端迁移文件与 hotgo-pg.sql 同步存在",
			pgErr == nil && strings.Contains(string(pgRaw), "hg_approval_instance_delete_log") &&
				myErr == nil && strings.Contains(string(myRaw), "hg_approval_instance_delete_log") &&
				seedErr == nil && strings.Contains(string(seedRaw), "biz_approval_006_audit_guard_pgsql.sql") &&
				strings.Contains(string(seedRaw), "hg_approval_instance_delete_log"),
			fmt.Sprintf("pg=%v mysql=%v seed=%v", pgErr, myErr, seedErr))
	})

	t.Run("V4-02 流程防误删守卫、统计聚合与状态筛选", func(t *testing.T) {
		emptyKey := v3DeployFlowWithSchema(t, adminCtx, "v4_del_empty", v2ChainTree(v2ApproverNode("v4_empty_node", "空流程审核", []string{"11"}, "single")), "[]")
		emptyId := v4FlowID(t, adminCtx, emptyKey)
		if err := approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: emptyId}); err != nil {
			t.Fatalf("空流程应允许删除: %v", err)
		}
		approvalTenantCheck(t, "空流程允许删除并在列表消失", v4FindFlowModel(t, adminCtx, emptyKey, 0) == nil, emptyKey)

		// 在途流程
		activeKey := v3DeployFlowWithSchema(t, adminCtx, "v4_del_active", v2ChainTree(v2ApproverNode("v4_act_node", "在途审核", []string{"11"}, "single")), "[]")
		activeInst := v2Submit(t, user13Ctx, activeKey, map[string]interface{}{"title": "在途防删单"})
		_ = v2WaitInboxNodes(t, user11Ctx, "todo", activeInst, "在途审核", 5*time.Second)
		activeId := v4FlowID(t, adminCtx, activeKey)

		// 已通过流程
		approvedKey := v3DeployFlowWithSchema(t, adminCtx, "v4_del_approved", v2ChainTree(v2ApproverNode("v4_appr_node", "通过审核", []string{"11"}, "single")), "[]")
		approvedInst := v2Submit(t, user13Ctx, approvedKey, map[string]interface{}{"title": "已通过防删单"})
		apprItem := v2WaitInboxNodes(t, user11Ctx, "todo", approvedInst, "通过审核", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: apprItem.TaskId, Comment: "同意"}); err != nil {
			t.Fatalf("通过审批失败: %v", err)
		}
		_ = v2WaitDetailStatus(t, user13Ctx, approvedInst, consts.InstanceStatusApproved, 5*time.Second)
		approvedId := v4FlowID(t, adminCtx, approvedKey)

		// 已驳回流程
		rejectedKey := v3DeployFlowWithSchema(t, adminCtx, "v4_del_rejected", v2ChainTree(v2ApproverNode("v4_rej_node", "驳回审核", []string{"11"}, "single")), "[]")
		rejectedInst := v2Submit(t, user13Ctx, rejectedKey, map[string]interface{}{"title": "已驳回防删单"})
		rejItem := v2WaitInboxNodes(t, user11Ctx, "todo", rejectedInst, "驳回审核", 5*time.Second)
		if err := approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: rejItem.TaskId, Comment: "不同意"}); err != nil {
			t.Fatalf("驳回审批失败: %v", err)
		}
		_ = v2WaitDetailStatus(t, user13Ctx, rejectedInst, consts.InstanceStatusRejected, 5*time.Second)
		rejectedId := v4FlowID(t, adminCtx, rejectedKey)

		for _, tc := range []struct {
			name string
			id   int64
		}{
			{"在途", activeId},
			{"已通过", approvedId},
			{"已驳回", rejectedId},
		} {
			err := approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: tc.id})
			approvalTenantCheck(t, tc.name+"流程有审批记录时禁止删除",
				err != nil && strings.Contains(err.Error(), "该流程已产生") && strings.Contains(err.Error(), "停用"),
				fmt.Sprintf("%v", err))
		}

		activeModel := v4FindFlowModel(t, adminCtx, activeKey, 1)
		approvalTenantCheck(t, "流程列表聚合 instanceCount/activeCount",
			activeModel != nil && activeModel.InstanceCount == 1 && activeModel.ActiveCount == 1,
			fmt.Sprintf("%+v", activeModel))
		approvedModel := v4FindFlowModel(t, adminCtx, approvedKey, 1)
		approvalTenantCheck(t, "已通过流程 instanceCount=1 activeCount=0",
			approvedModel != nil && approvedModel.InstanceCount == 1 && approvedModel.ActiveCount == 0,
			fmt.Sprintf("%+v", approvedModel))

		if err := approvalservice.SysFlow().Status(adminCtx, &approvalin.FlowStatusInp{Id: approvedId, Status: consts.FlowStatusDisabled}); err != nil {
			t.Fatalf("停用流程失败: %v", err)
		}
		approvalTenantCheck(t, "status=1 筛选仅返回启用中流程", v4FindFlowModel(t, adminCtx, approvedKey, 1) == nil, approvedKey)
		disabledModel := v4FindFlowModel(t, adminCtx, approvedKey, 2)
		approvalTenantCheck(t, "status=2 筛选返回已停用流程", disabledModel != nil && disabledModel.Status == consts.FlowStatusDisabled, fmt.Sprintf("%+v", disabledModel))

		// 停用不影响已有在途/历史记录存在性
		approvalTenantCheck(t, "停用已通过流程不删除历史审批台账", disabledModel != nil && disabledModel.InstanceCount == 1, approvedInst)
	})

	t.Run("V4-03 停用流程存量单据保真与在途审批完结", func(t *testing.T) {
		flowKey := v3DeployFlowWithSchema(t, adminCtx, "v4_disabled_preserve", v2ChainTree(
			v2ApproverNode("v4_lv1", "停用保真一审", []string{"11"}, "single"),
			v2ApproverNode("v4_lv2", "停用保真二审", []string{"12"}, "single"),
		), `[{"name":"reason","label":"事由","type":"input"}]`)
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "停用保真单", "reason": "初始事由"})
		item1 := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "停用保真一审", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: item1.TaskId, Comment: "一审通过"}); err != nil {
			t.Fatalf("一审通过失败: %v", err)
		}
		item2 := v2WaitInboxNodes(t, user12Ctx, "todo", inst, "停用保真二审", 5*time.Second)

		flowId := v4FlowID(t, adminCtx, flowKey)
		if err := approvalservice.SysFlow().Status(adminCtx, &approvalin.FlowStatusInp{Id: flowId, Status: consts.FlowStatusDisabled}); err != nil {
			t.Fatalf("停用流程失败: %v", err)
		}

		_, submitErr := approvalservice.SysApply().Submit(user13Ctx, &approvalin.ApplySubmitInp{
			FlowKey: flowKey, Variables: map[string]interface{}{"title": "停用后新发起", "reason": "应被拒绝"},
		})
		approvalTenantCheck(t, "停用流程阻止新发起", submitErr != nil && strings.Contains(submitErr.Error(), "已停用"), fmt.Sprintf("%v", submitErr))

		inFlight, derr := approvalservice.SysInstance().Detail(user12Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		if derr != nil {
			t.Fatalf("停用后在途单据详情读取失败: %v", derr)
		}
		lv1State := inFlight.NodeRuntimeStates["v4_lv1"]
		lv2State := inFlight.NodeRuntimeStates["v4_lv2"]
		approvalTenantCheck(t, "停用后在途单据返回 flowStatus=2 与 treeJson",
			inFlight.FlowStatus == consts.FlowStatusDisabled &&
				strings.Contains(inFlight.TreeJson, "v4_lv1") && strings.Contains(inFlight.TreeJson, "v4_lv2"),
			fmt.Sprintf("flowStatus=%d treeLen=%d", inFlight.FlowStatus, len(inFlight.TreeJson)))
		approvalTenantCheck(t, "停用后在途单据表单与变量完整可读",
			strings.Contains(inFlight.FormSchemaJson, `"reason"`) && fmt.Sprintf("%v", inFlight.Variables["reason"]) == "初始事由",
			fmt.Sprintf("schemaLen=%d reason=%v", len(inFlight.FormSchemaJson), inFlight.Variables["reason"]))
		approvalTenantCheck(t, "停用后在途单据节点运行态正确",
			lv1State != nil && lv1State.Status == "completed" &&
				lv2State != nil && lv2State.Status == "current" && v4Contains(lv2State.Assignees, "李明") && lv2State.StayMinutes >= 0,
			fmt.Sprintf("lv1=%+v lv2=%+v", lv1State, lv2State))

		if err := approvalservice.SysTask().Approve(user12Ctx, &approvalin.TaskApproveInp{TaskId: item2.TaskId, Comment: "停用后仍可审批"}); err != nil {
			t.Fatalf("停用流程在途审批失败: %v", err)
		}
		finished := v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusApproved, 5*time.Second)
		approvalTenantCheck(t, "停用流程在途单据可正常审批完结",
			finished.FlowStatus == consts.FlowStatusDisabled &&
				finished.TreeJson != "" &&
				strings.Contains(finished.FormSchemaJson, `"reason"`) &&
				fmt.Sprintf("%v", finished.Variables["reason"]) == "初始事由" &&
				finished.NodeRuntimeStates["v4_lv2"] != nil && finished.NodeRuntimeStates["v4_lv2"].Status == "completed",
			fmt.Sprintf("status=%s flowStatus=%d lv2=%+v", finished.Status, finished.FlowStatus, finished.NodeRuntimeStates["v4_lv2"]))
	})

	t.Run("V4-04 实例删除守卫与删除留痕审计", func(t *testing.T) {
		// 已通过实例禁删
		approvedKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_approved", v2ChainTree(v2ApproverNode("v4_g_appr", "守卫通过节点", []string{"11"}, "single")), "[]")
		approvedInst := v2Submit(t, user13Ctx, approvedKey, map[string]interface{}{"title": "守卫已通过单"})
		apprItem := v2WaitInboxNodes(t, user11Ctx, "todo", approvedInst, "守卫通过节点", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: apprItem.TaskId, Comment: "通过"}); err != nil {
			t.Fatalf("通过失败: %v", err)
		}
		_ = v2WaitDetailStatus(t, user13Ctx, approvedInst, consts.InstanceStatusApproved, 5*time.Second)

		// 已驳回实例禁删
		rejectedKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_rejected", v2ChainTree(v2ApproverNode("v4_g_rej", "守卫驳回节点", []string{"11"}, "single")), "[]")
		rejectedInst := v2Submit(t, user13Ctx, rejectedKey, map[string]interface{}{"title": "守卫已驳回单"})
		rejItem := v2WaitInboxNodes(t, user11Ctx, "todo", rejectedInst, "守卫驳回节点", 5*time.Second)
		if err := approvalservice.SysTask().Reject(user11Ctx, &approvalin.TaskRejectInp{TaskId: rejItem.TaskId, Comment: "驳回"}); err != nil {
			t.Fatalf("驳回失败: %v", err)
		}
		_ = v2WaitDetailStatus(t, user13Ctx, rejectedInst, consts.InstanceStatusRejected, 5*time.Second)

		// 已取消实例禁删
		cancelKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_cancel", v2ChainTree(v2ApproverNode("v4_g_cancel", "守卫撤回节点", []string{"11"}, "single")), "[]")
		cancelInst := v2Submit(t, user13Ctx, cancelKey, map[string]interface{}{"title": "守卫已撤回单"})
		_ = v2WaitInboxNodes(t, user11Ctx, "todo", cancelInst, "守卫撤回节点", 5*time.Second)
		if err := approvalservice.SysInstance().Cancel(user13Ctx, &approvalin.InstanceCancelInp{InstanceId: cancelInst, Reason: "发起人撤回"}); err != nil {
			t.Fatalf("撤回失败: %v", err)
		}
		_ = v2WaitDetailStatus(t, user13Ctx, cancelInst, consts.InstanceStatusCanceled, 5*time.Second)

		for _, tc := range []struct {
			name string
			id   string
		}{
			{"已通过", approvedInst},
			{"已驳回", rejectedInst},
			{"已取消", cancelInst},
		} {
			err := approvalservice.SysMonitor().Delete(adminCtx, &approvalin.MonitorActionInp{InstanceId: tc.id, Reason: "尝试删除"})
			approvalTenantCheck(t, tc.name+"实例调用 Delete 被强拒绝",
				err != nil && strings.Contains(err.Error(), "已完结审批单不可在系统界面删除"),
				fmt.Sprintf("%v", err))
		}

		// 在途实例带原因删除成功并落审计留痕
		inflightKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_inflight", v2ChainTree(v2ApproverNode("v4_g_inflight", "守卫在途节点", []string{"11"}, "single")), "[]")
		inflightInst := v2Submit(t, user13Ctx, inflightKey, map[string]interface{}{"title": "待清理在途单", "amount": float64(99)})
		_ = v2WaitInboxNodes(t, user11Ctx, "todo", inflightInst, "守卫在途节点", 5*time.Second)
		if err := approvalservice.SysMonitor().Delete(adminCtx, &approvalin.MonitorActionInp{
			InstanceId: inflightInst, Reason: "重复发起清理",
		}); err != nil {
			t.Fatalf("在途实例带原因删除失败: %v", err)
		}

		var logRow *approvalin.MonitorDeleteLogModel
		if err := g.DB().Model(consts.TableInstanceDeleteLog).Ctx(adminCtx).Unscoped().
			Where("tenant_id", 8).Where("instance_id", inflightInst).Scan(&logRow); err != nil {
			t.Fatalf("查询删除留痕失败: %v", err)
		}
		snapshotVars := map[string]interface{}{}
		snapshotHasRecord := false
		if logRow != nil && strings.TrimSpace(logRow.SnapshotJson) != "" {
			var snapshot map[string]interface{}
			if jerr := json.Unmarshal([]byte(logRow.SnapshotJson), &snapshot); jerr == nil {
				if m, ok := snapshot["variables"].(map[string]interface{}); ok {
					snapshotVars = m
				}
				snapshotHasRecord = snapshot["record"] != nil
			}
		}
		approvalTenantCheck(t, "在途删除强制落库 hg_approval_instance_delete_log 完整字段",
			logRow != nil && logRow.FlowKey == inflightKey && logRow.BizTitle == "待清理在途单" &&
				logRow.StatusBefore != "" && logRow.Reason == "重复发起清理" &&
				logRow.OperatorId == 8 && logRow.OperatorName == "阿萌" &&
				logRow.CurrentNode != "" && logRow.DeletedAt != nil &&
				snapshotHasRecord && fmt.Sprintf("%v", snapshotVars["title"]) == "待清理在途单",
			fmt.Sprintf("log=%+v snapshotHasRecord=%v vars=%v", logRow, snapshotHasRecord, snapshotVars))

		logs, total, lerr := approvalservice.SysMonitor().DeleteLogs(adminCtx, &approvalin.MonitorDeleteLogListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 20},
			FlowKey: inflightKey,
			Keyword: "重复发起清理",
		})
		found := false
		for _, row := range logs {
			if row != nil && row.InstanceId == inflightInst && row.FlowKey == inflightKey {
				found = true
			}
		}
		approvalTenantCheck(t, "DeleteLogs 支持 flowKey/keyword 分页查询",
			lerr == nil && total >= 1 && found, fmt.Sprintf("total=%d found=%v err=%v", total, found, lerr))

		logsByOperator, totalByOperator, operr := approvalservice.SysMonitor().DeleteLogs(adminCtx, &approvalin.MonitorDeleteLogListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 20},
			FlowKey: inflightKey,
			Keyword: "阿萌",
		})
		approvalTenantCheck(t, "DeleteLogs keyword 匹配操作人",
			operr == nil && totalByOperator >= 1 && len(logsByOperator) > 0,
			fmt.Sprintf("total=%d err=%v", totalByOperator, operr))

		logsB, totalB, berr := approvalservice.SysMonitor().DeleteLogs(tenantBCtx, &approvalin.MonitorDeleteLogListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 20},
		})
		leaked := false
		for _, row := range logsB {
			if row != nil && row.InstanceId == inflightInst {
				leaked = true
			}
		}
		approvalTenantCheck(t, "DeleteLogs 严格租户隔离",
			berr == nil && totalB == 0 && len(logsB) == 0 && !leaked,
			fmt.Sprintf("totalB=%d len=%d leaked=%v err=%v", totalB, len(logsB), leaked, berr))

		// 重复删除已删除实例必须 fail-closed 且不重复写审计日志
		dupErr := approvalservice.SysMonitor().Delete(adminCtx, &approvalin.MonitorActionInp{
			InstanceId: inflightInst, Reason: "重复删除尝试",
		})
		dupLogCount, _ := g.DB().Model(consts.TableInstanceDeleteLog).Ctx(adminCtx).Unscoped().
			Where("tenant_id", 8).Where("instance_id", inflightInst).Count()
		approvalTenantCheck(t, "已删除实例再次调用 Delete 被 fail-closed 拒绝且不产生重复留痕",
			dupErr != nil && dupLogCount == 1, fmt.Sprintf("err=%v count=%d", dupErr, dupLogCount))

		// 外部业务在途单删除必须触发 BizApprovalEventCanceled 回调，防止外部业务状态卡死
		cbStub := &v4CallbackStub{}
		const extBizType = "v4_ext_delete_cb_test"
		isc.RegisterBizApprovalCallback(extBizType, cbStub)
		extKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_ext_cb", v2ChainTree(v2ApproverNode("v4_g_ext", "外部业务在途节点", []string{"11"}, "single")), "[]")
		extRes, extErr := isc.BizApproval().SubmitApproval(user13Ctx, &mainsysin.BizApprovalSubmitInp{
			FlowKey:  extKey,
			BizType:  extBizType,
			BizId:    90001,
			BizTitle: "外部业务在途单",
		})
		if extErr != nil || extRes == nil || extRes.InstanceId == "" {
			t.Fatalf("外部业务发起审批失败: res=%+v err=%v", extRes, extErr)
		}
		_ = v2WaitInboxNodes(t, user11Ctx, "todo", extRes.InstanceId, "外部业务在途节点", 5*time.Second)
		if err := approvalservice.SysMonitor().Delete(adminCtx, &approvalin.MonitorActionInp{
			InstanceId: extRes.InstanceId, Reason: "清理异常在途外部业务单",
		}); err != nil {
			t.Fatalf("删除外部业务在途单失败: %v", err)
		}
		var canceledEvent *mainsysin.BizApprovalEvent
		for _, ev := range cbStub.events {
			if ev != nil && ev.EventType == mainsysin.BizApprovalEventCanceled {
				canceledEvent = ev
			}
		}
		approvalTenantCheck(t, "删除外部业务在途单触发 BizApprovalEventCanceled 回调",
			canceledEvent != nil &&
				canceledEvent.BizType == extBizType &&
				canceledEvent.BizId == 90001 &&
				canceledEvent.InstanceId == extRes.InstanceId,
			fmt.Sprintf("events=%+v", cbStub.events))

		// 跨租户删除在途单被拒绝
		crossKey := v3DeployFlowWithSchema(t, adminCtx, "v4_guard_cross", v2ChainTree(v2ApproverNode("v4_g_cross", "跨租户节点", []string{"11"}, "single")), "[]")
		crossInst := v2Submit(t, user13Ctx, crossKey, map[string]interface{}{"title": "跨租户在途单"})
		crossErr := approvalservice.SysMonitor().Delete(tenantBCtx, &approvalin.MonitorActionInp{InstanceId: crossInst, Reason: "越权删除"})
		approvalTenantCheck(t, "跨租户删除在途单被拒绝", crossErr != nil, fmt.Sprintf("%v", crossErr))
	})

	t.Run("V4-05 nodeRuntimeStates 多级审批状态与驳回状态准确性", func(t *testing.T) {
		flowKey := v3DeployFlowWithSchema(t, adminCtx, "v4_runtime_states", v2ChainTree(
			v2ApproverNode("v4_node_a", "运行态一审节点", []string{"11"}, "single"),
			v2ApproverNode("v4_node_b", "运行态二审节点", []string{"12"}, "single"),
			v2ApproverNode("v4_node_c", "运行态三审节点", []string{"11"}, "single"),
		), `[{"name":"reason","label":"事由","type":"input"}]`)
		inst := v2Submit(t, user13Ctx, flowKey, map[string]interface{}{"title": "运行态测试单", "reason": "测试事由"})
		itemA := v2WaitInboxNodes(t, user11Ctx, "todo", inst, "运行态一审节点", 5*time.Second)
		if err := approvalservice.SysTask().Approve(user11Ctx, &approvalin.TaskApproveInp{TaskId: itemA.TaskId, Comment: "一审通过"}); err != nil {
			t.Fatalf("一审通过失败: %v", err)
		}
		itemB := v2WaitInboxNodes(t, user12Ctx, "todo", inst, "运行态二审节点", 5*time.Second)

		detail, err := approvalservice.SysInstance().Detail(user12Ctx, &approvalin.InstanceDetailInp{InstanceId: inst})
		if err != nil {
			t.Fatalf("读取运行态详情失败: %v", err)
		}
		stateA := detail.NodeRuntimeStates["v4_node_a"]
		stateB := detail.NodeRuntimeStates["v4_node_b"]
		stateC := detail.NodeRuntimeStates["v4_node_c"]
		aRecordOk := false
		if stateA != nil {
			for _, rec := range stateA.Records {
				if rec != nil && rec.Action == "approved" && rec.UserName == "刘芳" && rec.Comment == "一审通过" {
					aRecordOk = true
				}
			}
		}
		approvalTenantCheck(t, "一审节点 completed（含办理人/意见记录）",
			stateA != nil && stateA.Status == "completed" && aRecordOk,
			fmt.Sprintf("stateA=%+v", stateA))
		approvalTenantCheck(t, "二审节点 current（当前待办人姓名 + stayMinutes >= 0）",
			stateB != nil && stateB.Status == "current" && v4Contains(stateB.Assignees, "李明") &&
				stateB.StayMinutes >= 0 && len(stateB.Records) > 0,
			fmt.Sprintf("stateB=%+v", stateB))
		approvalTenantCheck(t, "未到达节点 pending",
			stateC != nil && stateC.Status == "pending",
			fmt.Sprintf("stateC=%+v", stateC))

		if err := approvalservice.SysTask().Reject(user12Ctx, &approvalin.TaskRejectInp{TaskId: itemB.TaskId, Comment: "材料不全"}); err != nil {
			t.Fatalf("二审驳回失败: %v", err)
		}
		rejected := v2WaitDetailStatus(t, user13Ctx, inst, consts.InstanceStatusRejected, 5*time.Second)
		rejA := rejected.NodeRuntimeStates["v4_node_a"]
		rejB := rejected.NodeRuntimeStates["v4_node_b"]
		rejC := rejected.NodeRuntimeStates["v4_node_c"]
		bRejectOk := false
		if rejB != nil {
			for _, rec := range rejB.Records {
				if rec != nil && rec.Action == "rejected" && rec.UserName == "李明" && rec.Comment == "材料不全" {
					bRejectOk = true
				}
			}
		}
		approvalTenantCheck(t, "驳回后二阶节点 rejected 且保留驳回人/意见，其余节点状态准确",
			rejA != nil && rejA.Status == "completed" &&
				rejB != nil && rejB.Status == "rejected" && bRejectOk &&
				rejC != nil && rejC.Status == "pending",
			fmt.Sprintf("A=%+v B=%+v C=%+v", rejA, rejB, rejC))
	})
}

// 保持与既有测试一致的主模块引用，确保审批中心调用桥接契约可编译使用。
var _ = isc.BizApproval
var _ = mainsysin.BizApprovalSubmitInp{}
