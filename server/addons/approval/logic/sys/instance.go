package sys

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type sSysInstance struct{}

func NewSysInstance() *sSysInstance { return &sSysInstance{} }

func init() {
	service.RegisterSysInstance(NewSysInstance())
}

func approvalRecordModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableBizRecord).Ctx(ctx), &handler.Option{FilterAuth: false})
}

func toInstanceModel(rec *engine.BizRecord) *sysin.InstanceListModel {
	if rec == nil {
		return nil
	}
	return &sysin.InstanceListModel{
		Id:            rec.Id,
		InstanceId:    rec.InstanceId,
		FlowKey:       rec.FlowKey,
		FlowName:      rec.FlowName,
		BizType:       rec.BizType,
		BizId:         rec.BizId,
		BizTitle:      rec.BizTitle,
		Summary:       rec.Summary,
		JumpPath:      rec.JumpPath,
		SubmitterId:   rec.SubmitterId,
		SubmitterName: rec.SubmitterName,
		CurrentNode:   rec.CurrentNode,
		Status:        rec.Status,
		LastComment:   rec.LastComment,
		FinishedAt:    rec.FinishedAt,
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
	}
}

func (s *sSysInstance) listByFilter(ctx context.Context, in *sysin.InstanceListInp, onlyMine bool) (list []*sysin.InstanceListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.InstanceListInp{}
	}
	mod := approvalRecordModel(ctx)
	if onlyMine {
		mod = mod.Where("submitter_id", userId)
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("(biz_title LIKE ? OR flow_name LIKE ? OR instance_id LIKE ?)", like, like, like)
	}
	if in.Status != "" {
		mod = mod.Where("status", in.Status)
	}
	if in.BizType != "" {
		mod = mod.Where("biz_type", in.BizType)
	}
	if in.FlowKey != "" {
		mod = mod.Where("flow_key", in.FlowKey)
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	var rows []*engine.BizRecord
	if err = mod.Page(page, perPage).OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "查询审批台账失败")
		return
	}
	list = make([]*sysin.InstanceListModel, 0, len(rows))
	for _, row := range rows {
		list = append(list, toInstanceModel(row))
	}
	return
}

func (s *sSysInstance) My(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error) {
	return s.listByFilter(ctx, in, true)
}

func (s *sSysInstance) List(ctx context.Context, in *sysin.InstanceListInp) (list []*sysin.InstanceListModel, totalCount int, err error) {
	return s.listByFilter(ctx, in, false)
}

func (s *sSysInstance) Detail(ctx context.Context, in *sysin.InstanceDetailInp) (res *sysin.InstanceDetailModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return nil, gerror.New("实例ID不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	rec, err := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-instance-detail"), tenantId, instanceId)
	if err != nil {
		return nil, gerror.Wrap(err, "读取审批台账失败")
	}
	if rec == nil {
		return nil, gerror.New("审批实例不存在")
	}
	actor := actorFromCtx(ctx, false)
	history, tasks, herr := buildInstanceHistory(ctx, tenantId, instanceId, actor)
	if herr != nil {
		return nil, herr
	}
	actionableTaskId := ""
	if rec.Status == consts.InstanceStatusActive {
		// 1. 优先匹配直接指派给当前用户的活跃任务（兼容多人会签/多人或签）。
		for _, t := range tasks {
			if t == nil || t.Assignee == nil || strings.TrimSpace(*t.Assignee) != actor.UserID {
				continue
			}
			switch t.Status {
			case string(enums.TaskStatusPending), string(enums.TaskStatusActive), string(enums.TaskStatusCreated), string(enums.TaskStatusAssigned):
				actionableTaskId = t.ID
			}
			if actionableTaskId != "" {
				break
			}
		}
		// 2. 若未直接指派，检查当前用户是否命中该实例的角色/部门/个人候选池待办。
		if actionableTaskId == "" {
			if e, eerr := engine.EnsureEngine(ctx); eerr == nil {
				tenantStr := strconv.FormatInt(tenantId, 10)
				roleIds, _ := e.WF.GetIdentityService().GetRoleIDsByUserID(ctx, tenantStr, actor.UserID)
				deptIds, _ := e.WF.GetIdentityService().GetDepartmentIDsByUserID(ctx, tenantStr, actor.UserID)
				candTasks, _, cerr := e.WF.GetTaskService().GetTaskList(ctx, actor, &dto.TaskQuery{
					PageRequest: dto.PageRequest{
						Page:     1,
						PageSize: 10,
						Status:   []string{string(enums.TaskStatusPending)},
					},
					InstanceID:       &instanceId,
					CandidateUser:    actor.UserID,
					CandidateRoleIDs: roleIds,
					CandidateDeptIDs: deptIds,
					TaskTypes:        []string{constants.TaskTypeUserTask},
				})
				if cerr == nil && len(candTasks) > 0 && candTasks[0] != nil {
					actionableTaskId = candTasks[0].ID
				}
			}
		}
	}
	bizTypeLabel := ""
	var bizModuleMeta *mainsysin.BizApprovalModuleMeta
	if rec.BizType != "" {
		bizModuleMeta = isc.GetBizApprovalModule(rec.BizType)
		if bizModuleMeta != nil {
			bizTypeLabel = bizModuleMeta.ModuleLabel
		}
	}
	res = &sysin.InstanceDetailModel{
		InstanceListModel: *toInstanceModel(rec),
		BizTypeLabel:      bizTypeLabel,
		ActionableTaskId:  actionableTaskId,
		History:           history,
		Nodes:             make([]*sysin.InstanceNodeProgress, 0),
	}
	attachments, aerr := loadInstanceAttachments(ctx, tenantId, instanceId)
	if aerr != nil {
		return nil, aerr
	}
	res.Attachments = attachments
	if len(attachments) > 0 {
		byTask := make(map[string][]*sysin.TaskAttachmentModel)
		for _, att := range attachments {
			if att == nil || att.TaskId == "" {
				continue
			}
			byTask[att.TaskId] = append(byTask[att.TaskId], att)
		}
		for _, item := range res.History {
			if item == nil || item.TaskId == "" {
				continue
			}
			if list := byTask[item.TaskId]; len(list) > 0 {
				item.Attachments = toBridgeAttachments(list)
			}
		}
	}
	if bizModuleMeta != nil && len(bizModuleMeta.Fields) > 0 {
		if rawSchema, merr := json.Marshal(bizModuleMeta.Fields); merr == nil {
			res.FormSchemaJson = string(rawSchema)
		}
	}
	steps := buildNodeProgress(ctx, rec.FlowKey, history)
	for _, step := range steps {
		res.Nodes = append(res.Nodes, &sysin.InstanceNodeProgress{
			NodeKey:  step.NodeKey,
			NodeName: step.NodeName,
			SignMode: step.SignMode,
			Status:   step.Status,
		})
	}
	// 加载流程定义只读快照：即使流程已停用（status=2）仍可读取 tree_json 与状态，绝不影响存量单据查看与在途办理。
	var flowDef *FlowDefRow
	if d, lerr := loadFlowDefByKey(ctx, rec.FlowKey); lerr == nil && d != nil {
		flowDef = d
		res.FlowStatus = d.Status
		res.TreeJson = runtimeTreeJSONFromDef(d)
	}
	var runtimeExecs []dto.ExecutionInfo
	var runtimeUpcoming []dto.UpcomingNode
	// 整合 gflow-engine 原生实例详情（executions/upcoming/actionPermissions/returnableNodes/formPermissions/comments）
	// 严格 fail-closed：非参与人且非租户管理员不得借台账绕过引擎可见性校验，租户管理员开启 WorkflowAdmin 以支持监控详情查看。
	if e, eerr := engine.EnsureEngine(ctx); eerr == nil && e.WF != nil {
		actor := actorFromCtx(ctx, isTenantAdmin(ctx))
		detail, derr := e.WF.GetRuntimeService().GetProcessInstanceDetail(ctx, actor, instanceId)
		if derr != nil {
			return nil, gerror.Wrap(derr, "无权查看该审批实例或实例不存在")
		}
		if detail != nil {
			res.EngineDetail = detail
			res.ActionPermissions = detail.ActionPermissions
			if res.ActionPermissions == nil {
				res.ActionPermissions = map[string]interface{}{}
			}
			res.ReturnableNodes = detail.ReturnableNodes
			res.CurrentUserActivityTask = detail.CurrentUserActivityTask
			// gflow-engine v1.4.1 详情接口在运行任务与历史任务并存时会因内部切片别名排序丢失当前激活任务，
			// 导致审批人详情 actionPermissions 为空；用本模块已查询到的完整用户任务列表补齐当前任务与权限。
			if strings.TrimSpace(detail.CurrentUserActivityTask.TaskID) == "" && actionableTaskId != "" {
				var actionable *gflowmodel.WfTask
				for _, t := range tasks {
					if t != nil && t.ID == actionableTaskId {
						actionable = t
						break
					}
				}
				if actionable == nil {
					if tk, terr := e.WF.GetTaskService().GetTask(ctx, actor, actionableTaskId); terr == nil && tk != nil {
						actionable = tk
					}
				}
				if actionable != nil {
					def, _ := loadFlowDefByKey(ctx, rec.FlowKey)
					nodeAP, nodeFP := map[string]interface{}{}, map[string]string{}
					if def != nil {
						nodeAP, nodeFP = nodePermissionsFromTree(def.TreeJson, actionable.TaskDefKey)
					}
					for k, v := range fallbackTaskActionPermissions(actionable, nodeAP, rec.Status == consts.InstanceStatusActive) {
						res.ActionPermissions[k] = v
					}
					fallbackTask := dto.CurrentUserActivityTask{
						TaskID:          actionable.ID,
						TaskDefKey:      actionable.TaskDefKey,
						TaskName:        actionable.Name,
						FormPermissions: nodeFP,
						Variables:       parseTaskVariablesSnapshot(actionable.Variables),
					}
					res.CurrentUserActivityTask = fallbackTask
					detail.CurrentUserActivityTask = fallbackTask
				}
			}
			// 管理员代审兜底：任务切片别名问题同样可能漏掉 proxyAudit 按钮位。
			if isTenantAdmin(ctx) && rec.Status == consts.InstanceStatusActive {
				if _, ok := res.ActionPermissions["proxyAudit"]; !ok {
					def, _ := loadFlowDefByKey(ctx, rec.FlowKey)
					if flowProxyAuditEnabled(def) {
						for _, t := range tasks {
							if t == nil || t.TaskType != constants.TaskTypeUserTask || t.Status != string(enums.TaskStatusActive) {
								continue
							}
							if t.Assignee != nil && strings.TrimSpace(*t.Assignee) != "" && (t.Owner == nil || strings.TrimSpace(*t.Owner) == "") {
								res.ActionPermissions["proxyAudit"] = true
								break
							}
						}
					}
				}
			}
			res.Upcoming = detail.Upcoming
			runtimeExecs = detail.Executions
			runtimeUpcoming = detail.Upcoming
			if strings.TrimSpace(detail.FormSchemaJSON) != "" && detail.FormSchemaJSON != "{}" {
				res.FormSchemaJson = detail.FormSchemaJSON
			}
			if detail.Variables != nil {
				res.Variables = detail.Variables
			}
			// 引擎 GetProcessInstanceDetail 的 Variables 取自某个任务快照（多任务/重提后可能是旧版）；
			// 以流程实例行上的 variables 为准，保证重提后详情表单数据与摘要/快照一致。
			if instRow, ierr := e.WF.GetRuntimeService().GetProcessInstance(ctx, actor, instanceId); ierr == nil && instRow != nil && instRow.Variables != nil && strings.TrimSpace(*instRow.Variables) != "" {
				var instVars map[string]interface{}
				if uerr := json.Unmarshal([]byte(*instRow.Variables), &instVars); uerr == nil && len(instVars) > 0 {
					res.Variables = instVars
				}
			}
			// 离岗代审来源提示
			if detail.CurrentUserActivityTask.Variables != nil {
				if reason, ok := detail.CurrentUserActivityTask.Variables[constants.VarsTransferReason].(string); ok && strings.Contains(reason, "[离岗代审]") {
					res.DelegateSource = reason
				}
				if notice := buildFallbackNotice(ctx, tenantId, detail.CurrentUserActivityTask.Variables); notice != "" {
					res.FallbackNotice = notice
				}
			}
			// 未覆盖 res.Variables 时保留引擎详情变量中的兜底留痕（fallback_* 写在任务变量快照上）。
			if res.FallbackNotice == "" && detail.Variables != nil {
				if notice := buildFallbackNotice(ctx, tenantId, detail.Variables); notice != "" {
					res.FallbackNotice = notice
				}
			}
			// 收集实例任务及加签子任务评论
			taskIDs := make([]string, 0)
			seenTask := map[string]bool{}
			addTaskID := func(id string) {
				if id != "" && !seenTask[id] {
					seenTask[id] = true
					taskIDs = append(taskIDs, id)
				}
			}
			for _, ex := range detail.Executions {
				addTaskID(ex.TaskID)
				for _, sub := range ex.SubExecutions {
					addTaskID(sub.TaskID)
				}
			}
			ts := e.WF.GetTaskService()
			type commentAgg struct {
				item *sysin.TaskCommentModel
				ts   time.Time
			}
			agg := make([]commentAgg, 0)
			for _, taskId := range taskIDs {
				rows, cerr := ts.GetTaskComments(ctx, actor, taskId)
				if cerr != nil {
					continue
				}
				for _, row := range rows {
					if row == nil {
						continue
					}
					item := &sysin.TaskCommentModel{
						Id: row.ID, TaskId: row.TaskID, UserId: row.UserID,
						UserName: row.UserName, Content: row.Content,
					}
					if !row.CreatedAt.IsZero() {
						item.CreatedAt = gtime.New(row.CreatedAt)
					}
					agg = append(agg, commentAgg{item: item, ts: row.CreatedAt})
				}
			}
			sort.SliceStable(agg, func(i, j int) bool { return agg[i].ts.Before(agg[j].ts) })
			res.Comments = make([]*sysin.TaskCommentModel, 0, len(agg))
			for _, a := range agg {
				res.Comments = append(res.Comments, a.item)
			}
		}
	}
	if res.ActionPermissions == nil {
		res.ActionPermissions = map[string]interface{}{}
	}
	if strings.TrimSpace(res.FormSchemaJson) == "" || res.FormSchemaJson == "{}" {
		if def, lerr := loadFlowDefByKey(ctx, rec.FlowKey); lerr == nil && def != nil {
			_, schema := flowFormInfo(ctx, def)
			res.FormSchemaJson = schema
		}
	}
	if res.Variables == nil {
		res.Variables = map[string]interface{}{}
	}
	if res.FallbackNotice == "" {
		res.FallbackNotice = buildFallbackNotice(ctx, tenantId, res.Variables)
	}
	// 流程图运行态：聚合任务/历史/执行轨迹/后续节点，精准标注当前节点、待办人、停留时长与已走分支。
	if res.TreeJson != "" {
		res.NodeRuntimeStates, res.MatchedBranchKeys = buildNodeRuntimeStates(
			ctx, tenantId, res.TreeJson, tasks, history, runtimeExecs, runtimeUpcoming,
		)
	} else {
		res.NodeRuntimeStates = map[string]*sysin.InstanceNodeRuntimeState{}
		res.MatchedBranchKeys = make([]string, 0)
	}
	if res.TreeJson == "" && flowDef != nil {
		res.FlowStatus = flowDef.Status
	}
	snapshots, serr := loadFormSnapshots(ctx, tenantId, instanceId)
	if serr != nil {
		return nil, serr
	}
	res.FormSnapshots = snapshots
	if userId > 0 && rec.SubmitterId == userId {
		canResubmit := false
		if def, lerr := loadFlowDefByKey(ctx, rec.FlowKey); lerr == nil && def != nil && flowAllowsResubmit(def) {
			if rec.Status == consts.InstanceStatusRejected {
				canResubmit = true
			} else if rec.Status == consts.InstanceStatusActive {
				eng, _ := engine.EnsureEngine(ctx)
				if isActiveInstanceReturnedToStarter(ctx, eng, tenantId, actor, instanceId, def, res.History, snapshots) {
					canResubmit = true
				}
			}
		}
		res.CanResubmit = canResubmit
	}
	return res, nil
}

// Recall 收回自己最近一次通过的审批（含终态窗口期内整单重开）。
func (s *sSysInstance) Recall(ctx context.Context, in *sysin.InstanceRecallInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	rec, rerr := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-instance-recall"), tenantId, instanceId)
	if rerr != nil {
		return gerror.Wrap(rerr, "读取审批台账失败")
	}
	if rec == nil {
		return gerror.New("审批实例不存在")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "审批人收回"
	}
	if err = e.WF.GetTaskService().Recall(ctx, actorFromCtx(ctx, false), instanceId, reason); err != nil {
		return gerror.Wrap(err, "收回审批失败")
	}
	// 同步台账（监听器异步补全，这里保证调用返回后立即可见）
	_, _ = approvalRecordModel(systemTenantCtx(tenantId, "approval-instance-recall")).Where("id", rec.Id).Data(g.Map{
		"status": consts.InstanceStatusActive, "finished_at": nil, "last_comment": reason, "updated_at": gtime.Now(),
	}).Update()
	return nil
}

// Urge 发起人催办：校验动作权限 + 同实例 10 分钟限流 + 写入催办记录与站内通知。
func (s *sSysInstance) Urge(ctx context.Context, in *sysin.InstanceUrgeInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	sysCtx := systemTenantCtx(tenantId, "approval-instance-urge")
	rec, rerr := engine.FindBizRecordByInstance(sysCtx, tenantId, instanceId)
	if rerr != nil {
		return gerror.Wrap(rerr, "读取审批台账失败")
	}
	if rec == nil {
		return gerror.New("审批实例不存在")
	}
	if rec.Status != consts.InstanceStatusActive {
		return gerror.New("审批已结束，无法催办")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	actor := actorFromCtx(ctx, false)
	detail, derr := e.WF.GetRuntimeService().GetProcessInstanceDetail(ctx, actor, instanceId)
	if derr != nil || detail == nil {
		return gerror.New("无权催办该审批")
	}
	if allowed, ok := detail.ActionPermissions["urge"].(bool); !ok || !allowed {
		return gerror.New("当前流程未开启催办或您无权催办")
	}
	// 10 分钟限流
	cnt, cerr := g.DB().Model(consts.TableUrgeLog).Ctx(sysCtx).
		Where("tenant_id", tenantId).Where("instance_id", instanceId).
		Where("created_at > ?", time.Now().Add(-10*time.Minute)).Count()
	if cerr != nil {
		return gerror.Wrap(cerr, "校验催办频率失败")
	}
	if cnt > 0 {
		return gerror.New("催办过于频繁，同一审批单 10 分钟内仅可催办一次")
	}
	tasks, _, terr := e.WF.GetTaskService().GetTaskList(ctx, actor, &dto.TaskQuery{
		InstanceID: &instanceId,
		TaskTypes:  []string{constants.TaskTypeUserTask},
		PageRequest: dto.PageRequest{
			Page: 1, PageSize: 100,
			Status: []string{string(enums.TaskStatusPending), string(enums.TaskStatusActive), string(enums.TaskStatusAssigned), string(enums.TaskStatusCreated)},
		},
	})
	if terr != nil {
		return gerror.Wrap(terr, "查询当前审批人失败")
	}
	targetIds := make([]int64, 0)
	seen := map[int64]bool{}
	addUid := func(raw string) {
		uid, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if perr == nil && uid > 0 && !seen[uid] {
			seen[uid] = true
			targetIds = append(targetIds, uid)
		}
	}
	tenantStr := strconv.FormatInt(tenantId, 10)
	idSvc := e.WF.GetIdentityService()
	ts := e.WF.GetTaskService()
	for _, t := range tasks {
		if t == nil {
			continue
		}
		if t.Assignee != nil && strings.TrimSpace(*t.Assignee) != "" {
			addUid(*t.Assignee)
			continue
		}
		// 兼容未认领候选池任务：通过引擎 GetTaskCandidates 展开待催办成员
		cands, cerr := ts.GetTaskCandidates(ctx, actor, instanceId, t.TaskDefKey)
		if cerr != nil {
			continue
		}
		for _, c := range cands {
			if c == nil || strings.TrimSpace(c.EntityID) == "" {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(c.EntityType)) {
			case "person", "user":
				addUid(c.EntityID)
			case "role":
				if uids, rerr := idSvc.GetUserIDsByRoleID(ctx, tenantStr, strings.TrimSpace(c.EntityID)); rerr == nil {
					for _, u := range uids {
						addUid(u)
					}
				}
			case "department", "dept":
				if uids, derr2 := idSvc.GetUserIDsByDepartmentID(ctx, tenantStr, strings.TrimSpace(c.EntityID)); derr2 == nil {
					for _, u := range uids {
						addUid(u)
					}
				}
			}
		}
	}
	if len(targetIds) == 0 {
		return gerror.New("当前没有可催办的审批人")
	}
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		msg = "请尽快处理审批单据"
	}
	rawTargets, _ := json.Marshal(targetIds)
	if _, ierr := g.DB().Model(consts.TableUrgeLog).Ctx(sysCtx).Data(g.Map{
		"tenant_id": tenantId, "instance_id": instanceId, "urged_by": userId,
		"target_user_ids": string(rawTargets), "message": msg, "created_at": gtime.Now(),
	}).Insert(); ierr != nil {
		return gerror.Wrap(ierr, "写入催办记录失败")
	}
	actorName := ""
	if u := contexts.GetUser(ctx); u != nil {
		actorName = u.RealName
		if actorName == "" {
			actorName = u.Username
		}
	}
	title, content, remark := engine.BuildStructuredNotice("urge", rec.BizTitle, rec.CurrentNode, actorName, msg, instanceId)
	_ = engine.NotifyUsers(sysCtx, tenantId, targetIds, title, content, remark)
	return nil
}

func (s *sSysInstance) Cancel(ctx context.Context, in *sysin.InstanceCancelInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.InstanceId) == "" {
		return gerror.New("实例ID不能为空")
	}
	instanceId := strings.TrimSpace(in.InstanceId)
	rec, err := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-instance-cancel"), tenantId, instanceId)
	if err != nil {
		return gerror.Wrap(err, "读取审批台账失败")
	}
	if rec == nil {
		return gerror.New("审批实例不存在")
	}
	if rec.Status != consts.InstanceStatusActive {
		return gerror.New("审批已结束，无法撤回")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "发起人撤回"
	}
	if rec.SubmitterId != userId && !isTenantAdmin(ctx) {
		return gerror.New("仅发起人或租户管理员可以撤回审批")
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return err
	}
	if rec.SubmitterId == userId {
		actor := actorFromCtx(ctx, false)
		if actor.UserID == "" {
			actor.UserID = strconv.FormatInt(contexts.GetUserId(ctx), 10)
		}
		if err = e.WF.GetTaskService().WithdrawByInstance(ctx, actor, instanceId, reason); err != nil {
			return gerror.Wrap(err, "撤回审批失败")
		}
		return nil
	}
	actor := actorFromCtx(ctx, true)
	if err = e.WF.GetRuntimeService().TerminateProcessInstance(ctx, actor, instanceId, reason); err != nil {
		return gerror.Wrap(err, "管理员撤回审批失败")
	}
	return nil
}
