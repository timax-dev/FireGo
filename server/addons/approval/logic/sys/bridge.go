package sys

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	approvalsysin "hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

// sBizApproval 实现主模块 IBizApproval 契约，供 CMS 等业务插件零耦合调用。
type sBizApproval struct{}

func NewBizApproval() *sBizApproval { return &sBizApproval{} }

func init() {
	isc.RegisterBizApproval(NewBizApproval())
}

var _ isc.IBizApproval = (*sBizApproval)(nil)

func (s *sBizApproval) IsAvailable(ctx context.Context) bool {
	if !addons.IsModuleEnabled(ctx, "approval") {
		return false
	}
	return isc.HasBizApproval()
}

func (s *sBizApproval) ListEnabledFlows(ctx context.Context, category string) ([]*mainsysin.BizApprovalFlowOption, error) {
	if err := requireApprovalModule(ctx); err != nil {
		return nil, err
	}
	if _, _, err := requireTenantIdentity(ctx); err != nil {
		return nil, err
	}
	mod := flowDefModel(ctx).Where("status", consts.FlowStatusEnabled).WhereNot("publish_status", consts.PublishStatusDraft)
	if strings.TrimSpace(category) != "" {
		mod = mod.Where("category", category)
	}
	var rows []*FlowDefRow
	if err := mod.OrderAsc("sort").OrderDesc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取审批流列表失败")
	}
	out := make([]*mainsysin.BizApprovalFlowOption, 0, len(rows))
	for _, row := range rows {
		schema := strings.TrimSpace(row.FormSchemaJson)
		hasForm := row.FormId > 0 || (schema != "" && schema != "[]" && schema != "{}")
		out = append(out, &mainsysin.BizApprovalFlowOption{
			FlowKey:     row.FlowKey,
			Name:        row.Name,
			Category:    row.Category,
			BizType:     extractFlowBizType(row),
			HasForm:     hasForm,
			Description: row.Description,
		})
	}
	return out, nil
}

func (s *sBizApproval) SubmitApproval(ctx context.Context, in *mainsysin.BizApprovalSubmitInp) (*mainsysin.BizApprovalSubmitModel, error) {
	if err := requireApprovalModule(ctx); err != nil {
		return nil, err
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if in == nil {
		return nil, gerror.New("审批入参不能为空")
	}
	if strings.TrimSpace(in.BizType) == "" {
		return nil, gerror.New("业务类型不能为空")
	}
	if in.BizId <= 0 {
		return nil, gerror.New("业务ID不能为空")
	}
	if strings.TrimSpace(in.BizTitle) == "" {
		return nil, gerror.New("单据标题不能为空")
	}
	flowKey := strings.TrimSpace(in.FlowKey)
	if flowKey == "" {
		return nil, gerror.New("审批流标识不能为空")
	}
	def, err := loadFlowDefByKey(ctx, flowKey)
	if err != nil {
		return nil, err
	}
	if def == nil {
		return nil, gerror.Newf("审批流「%s」不存在", flowKey)
	}
	if def.Status != consts.FlowStatusEnabled {
		return nil, gerror.Newf("审批流「%s」已停用", flowKey)
	}
	if strings.EqualFold(def.PublishStatus, consts.PublishStatusDraft) {
		return nil, gerror.Newf("审批流「%s」处于草稿状态，请先发布后再发起", flowKey)
	}
	if err = ensureFlowDeployed(ctx, def); err != nil {
		return nil, err
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return nil, err
	}
	actor := actorFromCtx(ctx, false)
	if actor.UserID == "" {
		actor.UserID = strconv.FormatInt(userId, 10)
	}
	if actor.TenantID == "" {
		actor.TenantID = strconv.FormatInt(tenantId, 10)
	}
	variables := map[string]interface{}{
		"bizType":  in.BizType,
		"bizId":    in.BizId,
		"bizTitle": in.BizTitle,
		"summary":  in.Summary,
		"jumpPath": in.JumpPath,
	}
	for k, v := range in.Variables {
		variables[k] = v
	}
	instanceId, err := e.WF.GetRuntimeService().StartProcessInstanceByKey(ctx, actor, flowKey, "", variables)
	if err != nil {
		return nil, gerror.Wrap(err, "发起审批失败")
	}
	submitterName := ""
	if user := contexts.GetUser(ctx); user != nil {
		submitterName = user.RealName
		if submitterName == "" {
			submitterName = user.Username
		}
	}
	currentNode := ""
	if nodes, perr := engine.ParseNodes(def.NodesJson); perr == nil && len(nodes) > 0 {
		currentNode = nodes[0].Name
	}
	rec := &engine.BizRecord{
		TenantId:      tenantId,
		InstanceId:    instanceId,
		FlowKey:       def.FlowKey,
		FlowName:      def.Name,
		BizType:       in.BizType,
		BizId:         in.BizId,
		BizTitle:      in.BizTitle,
		Summary:       in.Summary,
		JumpPath:      in.JumpPath,
		SubmitterId:   userId,
		SubmitterName: submitterName,
		CurrentNode:   currentNode,
		Status:        consts.InstanceStatusActive,
	}
	if _, err = engine.InsertBizRecord(systemTenantCtx(tenantId, "approval-submit-record"), rec); err != nil {
		return nil, gerror.Wrap(err, "写入审批台账失败")
	}
	finalStatus := consts.InstanceStatusActive
	if inst, gerr := e.WF.GetRuntimeService().GetProcessInstance(ctx, actor, instanceId); gerr == nil && inst != nil {
		mapped := mapEngineStatusToBiz(inst.Status)
		if mapped != "" && mapped != consts.InstanceStatusActive {
			finalStatus = mapped
			now := gtime.Now()
			_ = engine.UpdateBizRecordByInstance(systemTenantCtx(tenantId, "approval-submit-sync"), tenantId, instanceId, g.Map{
				"status":      finalStatus,
				"finished_at": now,
				"updated_at":  now,
			})
		}
	}
	return &mainsysin.BizApprovalSubmitModel{
		InstanceId:  instanceId,
		CurrentNode: currentNode,
		Status:      finalStatus,
	}, nil
}

func (s *sBizApproval) CancelApproval(ctx context.Context, in *mainsysin.BizApprovalCancelInp) error {
	if err := requireApprovalModule(ctx); err != nil {
		return err
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return err
	}
	if in == nil {
		return gerror.New("撤回归参不能为空")
	}
	sysCtx := systemTenantCtx(tenantId, "approval-cancel")
	var rec *engine.BizRecord
	if strings.TrimSpace(in.InstanceId) != "" {
		rec, err = engine.FindBizRecordByInstance(sysCtx, tenantId, strings.TrimSpace(in.InstanceId))
	} else {
		if strings.TrimSpace(in.BizType) == "" || in.BizId <= 0 {
			return gerror.New("实例ID或业务类型+业务ID不能为空")
		}
		rec, err = engine.FindBizRecordByBiz(sysCtx, tenantId, in.BizType, in.BizId)
	}
	if err != nil {
		return gerror.Wrap(err, "读取审批台账失败")
	}
	if rec == nil {
		return gerror.New("审批记录不存在")
	}
	if rec.Status != consts.InstanceStatusActive {
		return gerror.New("审批已结束，无法撤回")
	}
	if rec.SubmitterId != userId && !isTenantAdmin(ctx) {
		return gerror.New("仅发起人或租户管理员可以撤回审批")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "发起人撤回"
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return err
	}
	if rec.SubmitterId == userId {
		actor := actorFromCtx(ctx, false)
		if actor.UserID == "" {
			actor.UserID = strconv.FormatInt(userId, 10)
		}
		if err = e.WF.GetTaskService().WithdrawByInstance(ctx, actor, rec.InstanceId, reason); err != nil {
			return gerror.Wrap(err, "撤回审批失败")
		}
		return nil
	}
	actor := actorFromCtx(ctx, true)
	if err = e.WF.GetRuntimeService().TerminateProcessInstance(ctx, actor, rec.InstanceId, reason); err != nil {
		return gerror.Wrap(err, "管理员撤回审批失败")
	}
	return nil
}

func (s *sBizApproval) GetBizApprovalStatus(ctx context.Context, in *mainsysin.BizApprovalStatusInp) (*mainsysin.BizApprovalStatusModel, error) {
	if err := requireApprovalModule(ctx); err != nil {
		return nil, err
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return nil, err
	}
	if in == nil {
		return nil, gerror.New("查询入参不能为空")
	}
	sysCtx := systemTenantCtx(tenantId, "approval-status")
	var rec *engine.BizRecord
	if strings.TrimSpace(in.InstanceId) != "" {
		rec, err = engine.FindBizRecordByInstance(sysCtx, tenantId, strings.TrimSpace(in.InstanceId))
	} else {
		if strings.TrimSpace(in.BizType) == "" || in.BizId <= 0 {
			return nil, gerror.New("实例ID或业务类型+业务ID不能为空")
		}
		rec, err = engine.FindBizRecordByBiz(sysCtx, tenantId, in.BizType, in.BizId)
	}
	if err != nil {
		return nil, gerror.Wrap(err, "读取审批台账失败")
	}
	if rec == nil {
		return nil, gerror.New("审批记录不存在")
	}
	actor := actorFromCtx(ctx, false)
	history, _, herr := buildInstanceHistory(ctx, tenantId, rec.InstanceId, actor)
	if herr != nil {
		return nil, herr
	}
	return &mainsysin.BizApprovalStatusModel{
		InstanceId:  rec.InstanceId,
		BizType:     rec.BizType,
		BizId:       rec.BizId,
		BizTitle:    rec.BizTitle,
		FlowKey:     rec.FlowKey,
		FlowName:    rec.FlowName,
		Status:      rec.Status,
		CurrentNode: rec.CurrentNode,
		JumpPath:    rec.JumpPath,
		History:     history,
	}, nil
}

// ListTodoTasks 查询当前用户审批待办。
func (s *sBizApproval) ListTodoTasks(ctx context.Context, in *mainsysin.BizApprovalTaskQuery) ([]*mainsysin.BizApprovalTaskItem, int, error) {
	if err := requireApprovalModule(ctx); err != nil {
		return nil, 0, err
	}
	q := &approvalsysin.TaskListInp{}
	if in != nil {
		q.PageReq = form.PageReq{Page: in.Page, PerPage: in.PerPage}
		q.Keyword = in.Keyword
	}
	list, total, err := NewSysTask().Todo(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*mainsysin.BizApprovalTaskItem, 0, len(list))
	for _, item := range list {
		out = append(out, &mainsysin.BizApprovalTaskItem{
			TaskId:     item.TaskId,
			InstanceId: item.InstanceId,
			NodeKey:    item.NodeKey,
			NodeName:   item.NodeName,
			BizType:    item.BizType,
			BizId:      item.BizId,
			BizTitle:   item.BizTitle,
			FlowKey:    item.FlowKey,
			FlowName:   item.FlowName,
			Assignee:   item.Assignee,
			Status:     item.TaskStatus,
			Comment:    item.Comment,
		})
	}
	return out, total, nil
}

// ApproveTask 同意审批任务。
func (s *sBizApproval) ApproveTask(ctx context.Context, in *mainsysin.BizApprovalTaskActionInp) error {
	if in == nil {
		return gerror.New("审批入参不能为空")
	}
	return NewSysTask().Approve(ctx, &approvalsysin.TaskApproveInp{TaskId: in.TaskId, Comment: in.Comment})
}

// RejectTask 驳回审批任务。
func (s *sBizApproval) RejectTask(ctx context.Context, in *mainsysin.BizApprovalTaskActionInp) error {
	if in == nil {
		return gerror.New("审批入参不能为空")
	}
	return NewSysTask().Reject(ctx, &approvalsysin.TaskRejectInp{TaskId: in.TaskId, Comment: in.Comment})
}

// TransferTask 转办审批任务。
func (s *sBizApproval) TransferTask(ctx context.Context, in *mainsysin.BizApprovalTransferInp) error {
	if in == nil {
		return gerror.New("转办入参不能为空")
	}
	return NewSysTask().Transfer(ctx, &approvalsysin.TaskTransferInp{TaskId: in.TaskId, ToUserId: in.ToUserId, Reason: in.Reason})
}
