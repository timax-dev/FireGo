package sys

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	mainconsts "hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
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
		page = mainconsts.DefaultPage
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = mainconsts.DefaultPageSize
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
	tenantId, _, err := requireTenantIdentity(ctx)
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
	history, _, herr := buildInstanceHistory(ctx, tenantId, instanceId, actor)
	if herr != nil {
		return nil, herr
	}
	res = &sysin.InstanceDetailModel{
		InstanceListModel: *toInstanceModel(rec),
		History:           history,
		Nodes:             make([]*sysin.InstanceNodeProgress, 0),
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
	return res, nil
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
