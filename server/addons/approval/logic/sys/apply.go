package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/contexts"
)

type sSysApply struct{}

func NewSysApply() *sSysApply { return &sSysApply{} }

func init() {
	service.RegisterSysApply(NewSysApply())
}

func categoryLabel(category string) string {
	for _, opt := range consts.ApprovalCategoryOptions {
		if fmt.Sprintf("%v", opt.Key) == category {
			return opt.Label
		}
	}
	if category == "" {
		return "其他"
	}
	return category
}

func flowFormInfo(ctx context.Context, def *FlowDefRow) (formKey, schema string) {
	if def == nil {
		return "", "[]"
	}
	schema = strings.TrimSpace(def.FormSchemaJson)
	if def.FormId > 0 {
		if form, err := loadFormDefByID(ctx, def.FormId); err == nil && form != nil {
			formKey = form.FormKey
			if schema == "" || schema == "[]" {
				schema = form.SchemaJson
			}
		}
	}
	if schema == "" {
		schema = "[]"
	}
	return formKey, schema
}

func parseFormFields(schemaJSON string) []map[string]interface{} {
	trimmed := strings.TrimSpace(schemaJSON)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return nil
	}
	var fields []map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &fields); err != nil {
		return nil
	}
	return fields
}

func validateFormRequired(schemaJSON string, variables map[string]interface{}) error {
	fields := parseFormFields(schemaJSON)
	if len(fields) == 0 {
		return nil
	}
	missing := make([]string, 0)
	for _, f := range fields {
		required, _ := f["required"].(bool)
		if !required {
			continue
		}
		name := strings.TrimSpace(fmt.Sprintf("%v", f["name"]))
		label := strings.TrimSpace(fmt.Sprintf("%v", f["label"]))
		if label == "" || label == "<nil>" {
			label = name
		}
		if name == "" || name == "<nil>" {
			continue
		}
		v, ok := variables[name]
		if !ok || isEmptyValue(v) {
			missing = append(missing, label)
		}
	}
	if len(missing) > 0 {
		return gerror.Newf("请填写必填项：%s", strings.Join(missing, "、"))
	}
	return nil
}

func isEmptyValue(v interface{}) bool {
	if v == nil {
		return true
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) == ""
	case []interface{}:
		return len(x) == 0
	case []string:
		return len(x) == 0
	}
	return false
}

func matchStarterScope(ctx context.Context, e *engine.Engine, tenantId, userId int64, def *FlowDefRow) bool {
	if def == nil {
		return false
	}
	proc := &gflowmodel.WfProcess{DefinitionJSON: def.DslJson}
	chain, err := proc.ToRuleChain()
	if err != nil || chain == nil {
		return true
	}
	scope := gflowservice.ParseStarterScope(chain)
	if scope.Type == gflowservice.ScopeTypeAll {
		return true
	}
	roles := []string{}
	if scope.Type == gflowservice.ScopeTypeRole && e != nil {
		roles, _ = e.WF.GetIdentityService().GetRoleIDsByUserID(ctx, strconv.FormatInt(tenantId, 10), strconv.FormatInt(userId, 10))
	}
	return gflowservice.MatchStarterScope(scope, strconv.FormatInt(userId, 10), roles)
}

func flowStartNodeName(def *FlowDefRow) string {
	if def == nil {
		return ""
	}
	if name := engine.TreeFirstApproverNodeName(def.TreeJson); name != "" {
		return name
	}
	if nodes, err := engine.ParseNodes(def.NodesJson); err == nil && len(nodes) > 0 {
		return nodes[0].Name
	}
	return ""
}

func (s *sSysApply) Templates(ctx context.Context, in *sysin.ApplyTemplatesInp) (res *sysin.ApplyTemplatesModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.ApplyTemplatesInp{}
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	var rows []*FlowDefRow
	mod := flowDefModel(ctx).Where("status", consts.FlowStatusEnabled).
		WhereNot("publish_status", consts.PublishStatusDraft)
	if strings.TrimSpace(in.Category) != "" {
		mod = mod.Where("category", strings.TrimSpace(in.Category))
	}
	if err = mod.OrderAsc("sort").OrderDesc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取可发起模板失败")
	}
	res = &sysin.ApplyTemplatesModel{Groups: make([]*sysin.ApplyTemplateGroup, 0), List: make([]*sysin.ApplyTemplateModel, 0)}
	groupMap := map[string]*sysin.ApplyTemplateGroup{}
	order := make([]string, 0)
	kw := strings.ToLower(strings.TrimSpace(in.Keyword))
	for _, row := range rows {
		// 已显式绑定外部业务模块的流程由对应业务模块发起（如 CMS 文章发布），不出现在独立「发起申请」页。
		if extractFlowBizType(row) != "" {
			continue
		}
		if !matchStarterScope(ctx, e, tenantId, userId, row) {
			continue
		}
		if kw != "" && !strings.Contains(strings.ToLower(row.Name), kw) && !strings.Contains(strings.ToLower(row.FlowKey), kw) {
			continue
		}
		formKey, schema := flowFormInfo(ctx, row)
		icon := row.Icon
		if icon == "" {
			icon = "AuditOutlined"
		}
		item := &sysin.ApplyTemplateModel{
			Id: row.Id, FlowKey: row.FlowKey, Name: row.Name, Category: row.Category,
			Description: row.Description, Icon: icon, FormId: row.FormId,
			FormKey: formKey, FormSchemaJson: schema, TreeJson: row.TreeJson,
		}
		res.List = append(res.List, item)
		cat := row.Category
		if cat == "" {
			cat = consts.CategoryOther
		}
		grp, ok := groupMap[cat]
		if !ok {
			grp = &sysin.ApplyTemplateGroup{Category: cat, Label: categoryLabel(cat), Templates: make([]*sysin.ApplyTemplateModel, 0)}
			groupMap[cat] = grp
			order = append(order, cat)
		}
		grp.Templates = append(grp.Templates, item)
	}
	for _, cat := range order {
		res.Groups = append(res.Groups, groupMap[cat])
	}
	return res, nil
}

func (s *sSysApply) Preview(ctx context.Context, in *sysin.ApplyPreviewInp) (res *sysin.ApplyPreviewModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.FlowKey) == "" {
		return nil, gerror.New("流程标识不能为空")
	}
	def, err := loadFlowDefByKey(ctx, strings.TrimSpace(in.FlowKey))
	if err != nil {
		return nil, err
	}
	if def == nil {
		return nil, gerror.Newf("审批流「%s」不存在", in.FlowKey)
	}
	res = &sysin.ApplyPreviewModel{FlowKey: def.FlowKey, FlowName: def.Name, Nodes: make([]*engine.PreviewNode, 0)}
	if strings.TrimSpace(def.TreeJson) != "" && strings.TrimSpace(def.TreeJson) != "{}" {
		nodes, perr := engine.PreviewFlowPath(def.TreeJson, in.Variables)
		if perr != nil {
			return nil, perr
		}
		res.Nodes = nodes
		return res, nil
	}
	if specs, perr := engine.ParseNodes(def.NodesJson); perr == nil {
		for _, sp := range specs {
			ids := make([]string, 0, len(sp.UserIds))
			for _, id := range sp.UserIds {
				ids = append(ids, strconv.FormatInt(id, 10))
			}
			mode := consts.ApproveModeAny
			if sp.SignMode == consts.ApprovalSignModeAll {
				mode = consts.ApproveModeAll
			}
			res.Nodes = append(res.Nodes, &engine.PreviewNode{
				NodeId: sp.NodeKey, NodeName: sp.Name, NodeType: "approver",
				ApproverType: sp.ApproverType, ApproveMode: mode, Approvers: ids,
			})
		}
	}
	return res, nil
}

func bizTitleFromVariables(flowName string, variables map[string]interface{}) string {
	if variables != nil {
		for _, key := range []string{"title", "bizTitle", "name"} {
			if v, ok := variables[key]; ok {
				if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "<nil>" {
					return s
				}
			}
		}
	}
	return flowName + "申请"
}

func (s *sSysApply) SaveDraft(ctx context.Context, in *sysin.ApplySaveDraftInp) (res *sysin.ApplySaveDraftModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return nil, gerror.New("参数不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	actor := actorFromCtx(ctx, false)
	rs := e.WF.GetRuntimeService()
	if strings.TrimSpace(in.InstanceId) != "" {
		instanceId := strings.TrimSpace(in.InstanceId)
		rec, rerr := engine.FindBizRecordByInstance(systemTenantCtx(tenantId, "approval-draft"), tenantId, instanceId)
		if rerr != nil {
			return nil, gerror.Wrap(rerr, "读取草稿失败")
		}
		if rec == nil || rec.SubmitterId != userId {
			return nil, gerror.New("草稿不存在或无权访问")
		}
		inst, ierr := rs.GetProcessInstance(ctx, actor, instanceId)
		if ierr != nil || inst == nil {
			return nil, gerror.New("草稿实例不存在")
		}
		if inst.Status != string(enums.InstanceStatusDraft) {
			return nil, gerror.New("仅草稿状态可更新暂存内容")
		}
		vars := in.Variables
		if vars == nil {
			vars = map[string]interface{}{}
		}
		if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, vars); serr != nil {
			return nil, gerror.Wrap(serr, "更新草稿变量失败")
		}
		title := bizTitleFromVariables(rec.FlowName, vars)
		_, _ = approvalRecordModel(systemTenantCtx(tenantId, "approval-draft")).Where("id", rec.Id).Data(g.Map{
			"biz_title": title, "updated_at": gtime.Now(),
		}).Update()
		return &sysin.ApplySaveDraftModel{InstanceId: instanceId, Status: "draft"}, nil
	}
	if strings.TrimSpace(in.FlowKey) == "" {
		return nil, gerror.New("流程标识不能为空")
	}
	def, derr := loadFlowDefByKey(ctx, strings.TrimSpace(in.FlowKey))
	if derr != nil {
		return nil, derr
	}
	if def == nil {
		return nil, gerror.Newf("审批流「%s」不存在", in.FlowKey)
	}
	if def.Status != consts.FlowStatusEnabled {
		return nil, gerror.Newf("审批流「%s」已停用", in.FlowKey)
	}
	if derr = ensureFlowDeployed(ctx, def); derr != nil {
		return nil, derr
	}
	variables := map[string]interface{}{}
	for k, v := range in.Variables {
		variables[k] = v
	}
	variables["bizType"] = consts.BizTypeApprovalForm
	variables["flowName"] = def.Name
	instanceId, serr := rs.StartProcessInstanceByKey(ctx, actor, def.FlowKey, "", variables, gflowservice.WithDraft())
	if serr != nil {
		return nil, gerror.Wrap(serr, "创建草稿失败")
	}
	submitterName := ""
	if u := contexts.GetUser(ctx); u != nil {
		submitterName = u.RealName
		if submitterName == "" {
			submitterName = u.Username
		}
	}
	title := bizTitleFromVariables(def.Name, variables)
	rec := &engine.BizRecord{
		TenantId: tenantId, InstanceId: instanceId, FlowKey: def.FlowKey, FlowName: def.Name,
		BizType: consts.BizTypeApprovalForm, BizId: 0, BizTitle: title,
		Summary: stringFromVars(variables, "summary"), SubmitterId: userId, SubmitterName: submitterName,
		CurrentNode: flowStartNodeName(def), Status: "draft",
	}
	if _, ierr := engine.InsertBizRecord(systemTenantCtx(tenantId, "approval-draft-record"), rec); ierr != nil {
		return nil, gerror.Wrap(ierr, "写入草稿台账失败")
	}
	return &sysin.ApplySaveDraftModel{InstanceId: instanceId, Status: "draft"}, nil
}

func stringFromVars(vars map[string]interface{}, key string) string {
	if vars == nil {
		return ""
	}
	if v, ok := vars[key]; ok && v != nil {
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
	return ""
}

func (s *sSysApply) Submit(ctx context.Context, in *sysin.ApplySubmitInp) (res *sysin.ApplySubmitModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return nil, gerror.New("参数不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	actor := actorFromCtx(ctx, false)
	rs := e.WF.GetRuntimeService()
	sysCtx := systemTenantCtx(tenantId, "approval-submit")
	submitterName := ""
	if u := contexts.GetUser(ctx); u != nil {
		submitterName = u.RealName
		if submitterName == "" {
			submitterName = u.Username
		}
	}
	// 激活草稿
	if strings.TrimSpace(in.InstanceId) != "" {
		instanceId := strings.TrimSpace(in.InstanceId)
		rec, rerr := engine.FindBizRecordByInstance(sysCtx, tenantId, instanceId)
		if rerr != nil {
			return nil, gerror.Wrap(rerr, "读取草稿失败")
		}
		if rec == nil || rec.SubmitterId != userId {
			return nil, gerror.New("草稿不存在或无权访问")
		}
		inst, ierr := rs.GetProcessInstance(ctx, actor, instanceId)
		if ierr != nil || inst == nil {
			return nil, gerror.New("草稿实例不存在")
		}
		if inst.Status != string(enums.InstanceStatusDraft) {
			return nil, gerror.New("仅草稿状态可提交发起")
		}
		def, derr := loadFlowDefByKey(ctx, rec.FlowKey)
		if derr != nil {
			return nil, derr
		}
		if def == nil {
			return nil, gerror.New("关联审批流不存在")
		}
		_, schema := flowFormInfo(ctx, def)
		vars := in.Variables
		if vars == nil {
			vars = map[string]interface{}{}
			if inst.Variables != nil && *inst.Variables != "" {
				_ = json.Unmarshal([]byte(*inst.Variables), &vars)
			}
		}
		if verr := validateFormRequired(schema, vars); verr != nil {
			return nil, verr
		}
		if in.Variables != nil {
			if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, in.Variables); serr != nil {
				return nil, gerror.Wrap(serr, "保存表单数据失败")
			}
		}
		if aerr := rs.ActivateProcessInstance(ctx, actor, instanceId); aerr != nil {
			return nil, gerror.Wrap(aerr, "激活草稿失败")
		}
		title := bizTitleFromVariables(def.Name, vars)
		currentNode := flowStartNodeName(def)
		_, _ = approvalRecordModel(sysCtx).Where("id", rec.Id).Data(g.Map{
			"biz_title": title, "summary": stringFromVars(vars, "summary"),
			"current_node": currentNode, "status": consts.InstanceStatusActive, "updated_at": gtime.Now(),
		}).Update()
		return &sysin.ApplySubmitModel{InstanceId: instanceId, Status: consts.InstanceStatusActive, CurrentNode: currentNode}, nil
	}
	if strings.TrimSpace(in.FlowKey) == "" {
		return nil, gerror.New("流程标识不能为空")
	}
	def, derr := loadFlowDefByKey(ctx, strings.TrimSpace(in.FlowKey))
	if derr != nil {
		return nil, derr
	}
	if def == nil {
		return nil, gerror.Newf("审批流「%s」不存在", in.FlowKey)
	}
	if def.Status != consts.FlowStatusEnabled {
		return nil, gerror.Newf("审批流「%s」已停用", def.FlowKey)
	}
	if strings.EqualFold(def.PublishStatus, consts.PublishStatusDraft) {
		return nil, gerror.Newf("审批流「%s」处于草稿状态，请先发布后再发起", def.FlowKey)
	}
	_, schema := flowFormInfo(ctx, def)
	if verr := validateFormRequired(schema, in.Variables); verr != nil {
		return nil, verr
	}
	if derr = ensureFlowDeployed(ctx, def); derr != nil {
		return nil, derr
	}
	variables := map[string]interface{}{}
	for k, v := range in.Variables {
		variables[k] = v
	}
	title := bizTitleFromVariables(def.Name, variables)
	variables["bizType"] = consts.BizTypeApprovalForm
	variables["bizTitle"] = title
	variables["flowName"] = def.Name
	instanceId, serr := rs.StartProcessInstanceByKey(ctx, actor, def.FlowKey, "", variables)
	if serr != nil {
		return nil, gerror.Wrap(serr, "发起申请失败")
	}
	currentNode := flowStartNodeName(def)
	rec := &engine.BizRecord{
		TenantId: tenantId, InstanceId: instanceId, FlowKey: def.FlowKey, FlowName: def.Name,
		BizType: consts.BizTypeApprovalForm, BizId: 0, BizTitle: title,
		Summary: stringFromVars(variables, "summary"), SubmitterId: userId, SubmitterName: submitterName,
		CurrentNode: currentNode, Status: consts.InstanceStatusActive,
	}
	if _, ierr := engine.InsertBizRecord(systemTenantCtx(tenantId, "approval-submit-record"), rec); ierr != nil {
		return nil, gerror.Wrap(ierr, "写入审批台账失败")
	}
	finalStatus := consts.InstanceStatusActive
	if inst, gerr := rs.GetProcessInstance(ctx, actor, instanceId); gerr == nil && inst != nil {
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
	return &sysin.ApplySubmitModel{InstanceId: instanceId, Status: finalStatus, CurrentNode: currentNode}, nil
}

// unused import guard
var _ = dto.PageRequest{}
