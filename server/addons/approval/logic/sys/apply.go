package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	gflowconsts "github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	mainsysin "hotgo/internal/model/input/sysin"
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
		name := strings.TrimSpace(fmt.Sprintf("%v", f["name"]))
		label := strings.TrimSpace(fmt.Sprintf("%v", f["label"]))
		if label == "" || label == "<nil>" {
			label = name
		}
		if name == "" || name == "<nil>" {
			continue
		}
		fieldType := strings.TrimSpace(fmt.Sprintf("%v", f["type"]))
		required, _ := f["required"].(bool)
		v, ok := variables[name]
		if required && (!ok || isEmptyValue(v)) {
			missing = append(missing, label)
			continue
		}
		// 明细子表校验：存在明细行时，对标记 required=true 的子列逐行检查必填。
		if fieldType == "subtable" && ok && v != nil {
			rows, _ := v.([]interface{})
			rawCols, _ := f["columns"].([]interface{})
			if len(rows) > 0 && len(rawCols) > 0 {
				for rowIdx, rawRow := range rows {
					rowMap, _ := rawRow.(map[string]interface{})
					for _, rc := range rawCols {
						col, _ := rc.(map[string]interface{})
						if col == nil {
							continue
						}
						colReq, _ := col["required"].(bool)
						if !colReq {
							continue
						}
						colKey := strings.TrimSpace(fmt.Sprintf("%v", col["key"]))
						colLabel := strings.TrimSpace(fmt.Sprintf("%v", col["label"]))
						if colLabel == "" || colLabel == "<nil>" {
							colLabel = colKey
						}
						if colKey == "" || colKey == "<nil>" {
							continue
						}
						var cellVal interface{}
						if rowMap != nil {
							cellVal = rowMap[colKey]
						}
						if isEmptyValue(cellVal) {
							missing = append(missing, fmt.Sprintf("%s第%d行·%s", label, rowIdx+1, colLabel))
						}
					}
				}
			}
		}
	}
	if len(missing) > 0 {
		return gerror.Newf("请填写必填项：%s", strings.Join(missing, "、"))
	}
	return nil
}

// FormFieldOptionMeta 表单字段选项元数据（摘要/差异翻译用）。
type FormFieldOptionMeta struct {
	Label string      `json:"label"`
	Value interface{} `json:"value"`
}

// FormFieldMeta 表单字段元数据（摘要/Diff 生成用）。
type FormFieldMeta struct {
	Name     string                `json:"name"`
	Label    string                `json:"label"`
	Type     string                `json:"type"`
	DictType string                `json:"dictType"`
	Options  []FormFieldOptionMeta `json:"options"`
}

func parseSchemaMetas(schemaJSON string) []FormFieldMeta {
	trimmed := strings.TrimSpace(schemaJSON)
	if trimmed == "" || trimmed == "[]" || trimmed == "{}" {
		return nil
	}
	var fields []FormFieldMeta
	if err := json.Unmarshal([]byte(trimmed), &fields); err != nil {
		return nil
	}
	return fields
}

// buildAutoSummary 按表单 Schema 顺序生成审批卡片摘要：
// 第一个有效金额/数字字段 + 第一个有效短文本/下拉/单选字段（选项翻译为 label），以 " · " 拼接并截断 120 字符。
func buildAutoSummary(schema []FormFieldMeta, vars map[string]interface{}) string {
	if vars != nil {
		if explicit, ok := vars["summary"]; ok && explicit != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", explicit)); s != "" && s != "<nil>" {
				if runes := []rune(s); len(runes) > 120 {
					return string(runes[:120])
				}
				return s
			}
		}
	}
	numberText := ""
	selectText := ""
	inputText := ""
	for i := range schema {
		f := &schema[i]
		if numberText == "" && (f.Type == "money" || f.Type == "number") {
			raw, ok := vars[f.Name]
			if !ok || raw == nil {
				continue
			}
			str := strings.TrimSpace(fmt.Sprintf("%v", raw))
			if str == "" {
				continue
			}
			num, err := strconv.ParseFloat(str, 64)
			if err != nil || math.IsNaN(num) || math.IsInf(num, 0) {
				continue
			}
			if f.Type == "money" {
				numberText = fmt.Sprintf("¥%.2f", num)
			} else if math.Trunc(num) == num {
				numberText = strconv.FormatInt(int64(num), 10)
			} else {
				numberText = strconv.FormatFloat(num, 'f', -1, 64)
			}
			continue
		}
		if selectText == "" && (f.Type == "select" || f.Type == "radio") {
			raw, ok := vars[f.Name]
			if !ok || raw == nil {
				continue
			}
			if text := summarizeFieldValue(f, raw); text != "" {
				selectText = text
			}
			continue
		}
		if inputText == "" && (f.Type == "input" || f.Type == "textarea") {
			raw, ok := vars[f.Name]
			if !ok || raw == nil {
				continue
			}
			if text := summarizeFieldValue(f, raw); text != "" {
				inputText = text
			}
		}
	}
	parts := make([]string, 0, 3)
	if numberText != "" {
		parts = append(parts, numberText)
	}
	if selectText != "" {
		parts = append(parts, selectText)
	} else if inputText != "" {
		parts = append(parts, inputText)
		inputText = ""
	}
	if inputText != "" {
		parts = append(parts, inputText)
	}
	out := strings.Join(parts, " · ")
	if runes := []rune(out); len(runes) > 120 {
		out = string(runes[:120])
	}
	return out
}

func summarizeFieldValue(f *FormFieldMeta, raw interface{}) string {
	switch f.Type {
	case "select", "radio":
		if label := lookupOptionLabel(f.Options, raw); label != "" {
			return label
		}
	case "input", "textarea":
		switch v := raw.(type) {
		case string:
			return strings.TrimSpace(v)
		case map[string]interface{}, []interface{}:
			return ""
		default:
			s := strings.TrimSpace(fmt.Sprintf("%v", v))
			if s == "<nil>" {
				return ""
			}
			return s
		}
	}
	switch v := raw.(type) {
	case string:
		return strings.TrimSpace(v)
	case map[string]interface{}, []interface{}:
		rawJSON, err := json.Marshal(v)
		if err == nil {
			return strings.TrimSpace(string(rawJSON))
		}
		return ""
	default:
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

func lookupOptionLabel(options []FormFieldOptionMeta, raw interface{}) string {
	rawKey := canonicalFieldValue(raw)
	for _, opt := range options {
		if canonicalFieldValue(opt.Value) == rawKey {
			return strings.TrimSpace(opt.Label)
		}
	}
	return ""
}

func canonicalFieldValue(v interface{}) string {
	if v == nil {
		return "null"
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(raw)
}

// resolveApplySummary 显式传入非空 summary 时保留原值，否则按 Schema 自动生成。
func resolveApplySummary(schemaJSON string, vars map[string]interface{}) string {
	return buildAutoSummary(parseSchemaMetas(schemaJSON), vars)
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
	catNames, catSorts := loadCategoryMaps(ctx)
	externalCatCodes := loadExternalCategoryCodes(ctx)
	labelOf := func(cat string) string {
		if name := catNames[cat]; name != "" {
			return name
		}
		return categoryLabel(cat)
	}
	groupMap := map[string]*sysin.ApplyTemplateGroup{}
	order := make([]string, 0)
	kw := strings.ToLower(strings.TrimSpace(in.Keyword))
	for _, row := range rows {
		// 外部业务分类（含继承父分类）或显式绑定外部业务模块的流程由对应业务模块触发，不出现在独立「发起申请」页。
		if externalCatCodes[strings.TrimSpace(row.Category)] || extractFlowBizType(row) != "" {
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
		cat := row.Category
		if cat == "" {
			cat = consts.CategoryOther
		}
		item := &sysin.ApplyTemplateModel{
			Id: row.Id, FlowKey: row.FlowKey, Name: row.Name, Category: row.Category,
			CategoryLabel: labelOf(cat),
			Description:   row.Description, Icon: icon, FormId: row.FormId,
			FormKey: formKey, FormSchemaJson: schema, TreeJson: row.TreeJson,
		}
		res.List = append(res.List, item)
		grp, ok := groupMap[cat]
		if !ok {
			grp = &sysin.ApplyTemplateGroup{Category: cat, Label: labelOf(cat), Templates: make([]*sysin.ApplyTemplateModel, 0)}
			groupMap[cat] = grp
			order = append(order, cat)
		}
		grp.Templates = append(grp.Templates, item)
	}
	for _, cat := range order {
		res.Groups = append(res.Groups, groupMap[cat])
	}
	sort.SliceStable(res.Groups, func(i, j int) bool {
		si, ok := catSorts[res.Groups[i].Category]
		if !ok {
			si = 9999
		}
		sj, ok := catSorts[res.Groups[j].Category]
		if !ok {
			sj = 9999
		}
		return si < sj
	})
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
	res = &sysin.ApplyPreviewModel{
		FlowKey: def.FlowKey, FlowName: def.Name,
		Nodes: make([]*engine.PreviewNode, 0), Branches: make([]*sysin.PreviewBranchItem, 0),
	}
	if strings.TrimSpace(def.TreeJson) != "" && strings.TrimSpace(def.TreeJson) != "{}" {
		nodes, branches, perr := engine.PreviewFlowPathWithBranches(def.TreeJson, in.Variables)
		if perr != nil {
			return nil, perr
		}
		res.Nodes = nodes
		for _, br := range branches {
			if br == nil {
				continue
			}
			res.Branches = append(res.Branches, &sysin.PreviewBranchItem{
				Key: br.Key, Name: br.Name, Expression: br.Expression,
				IsDefault: br.IsDefault, Matched: br.Matched, Nodes: br.Nodes,
			})
		}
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
		vars := sanitizeClientVars(in.Variables, false)
		if in.Variables == nil {
			vars = map[string]interface{}{}
		}
		if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, vars); serr != nil {
			return nil, gerror.Wrap(serr, "更新草稿变量失败")
		}
		title := bizTitleFromVariables(rec.FlowName, vars)
		summary := ""
		if def, derr := loadFlowDefByKey(ctx, rec.FlowKey); derr == nil && def != nil {
			_, schema := flowFormInfo(ctx, def)
			summary = resolveApplySummary(schema, vars)
		} else {
			summary = stringFromVars(vars, "summary")
		}
		_, _ = approvalRecordModel(systemTenantCtx(tenantId, "approval-draft")).Where("id", rec.Id).Data(g.Map{
			"biz_title": title, "summary": summary, "updated_at": gtime.Now(),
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
	variables := sanitizeClientVars(in.Variables, false)
	variables["bizType"] = consts.BizTypeApprovalForm
	variables["flowName"] = def.Name
	_, schema := flowFormInfo(ctx, def)
	summary := resolveApplySummary(schema, variables)
	if strings.TrimSpace(stringFromVars(variables, "summary")) == "" && summary != "" {
		variables["summary"] = summary
	}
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
		Summary: summary, SubmitterId: userId, SubmitterName: submitterName,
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
		vars := sanitizeClientVars(in.Variables, false)
		if in.Variables == nil {
			vars = map[string]interface{}{}
			if inst.Variables != nil && *inst.Variables != "" {
				_ = json.Unmarshal([]byte(*inst.Variables), &vars)
				vars = stripEngineReservedVars(vars)
			}
		}
		if verr := validateFormRequired(schema, vars); verr != nil {
			return nil, verr
		}
		if in.Variables != nil {
			if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, vars); serr != nil {
				return nil, gerror.Wrap(serr, "保存表单数据失败")
			}
		}
		title := bizTitleFromVariables(def.Name, vars)
		summary := resolveApplySummary(schema, vars)
		if strings.TrimSpace(stringFromVars(vars, "summary")) == "" && summary != "" {
			vars["summary"] = summary
			if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, vars); serr != nil {
				return nil, gerror.Wrap(serr, "保存表单数据失败")
			}
		}
		if aerr := rs.ActivateProcessInstance(ctx, actor, instanceId); aerr != nil {
			return nil, gerror.Wrap(aerr, "激活草稿失败")
		}
		currentNode := flowStartNodeName(def)
		_, _ = approvalRecordModel(sysCtx).Where("id", rec.Id).Data(g.Map{
			"biz_title": title, "summary": summary,
			"current_node": currentNode, "status": consts.InstanceStatusActive, "updated_at": gtime.Now(),
		}).Update()
		if _, serr := recordFormSnapshot(ctx, tenantId, instanceId, "draft_activate", schema, vars, ""); serr != nil {
			return nil, serr
		}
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
	variables := sanitizeClientVars(in.Variables, false)
	title := bizTitleFromVariables(def.Name, variables)
	summary := resolveApplySummary(schema, variables)
	variables["bizType"] = consts.BizTypeApprovalForm
	variables["bizTitle"] = title
	variables["flowName"] = def.Name
	if strings.TrimSpace(stringFromVars(variables, "summary")) == "" && summary != "" {
		variables["summary"] = summary
	}
	instanceId, serr := rs.StartProcessInstanceByKey(ctx, actor, def.FlowKey, "", variables)
	if serr != nil {
		return nil, gerror.Wrap(serr, "发起申请失败")
	}
	currentNode := flowStartNodeName(def)
	rec := &engine.BizRecord{
		TenantId: tenantId, InstanceId: instanceId, FlowKey: def.FlowKey, FlowName: def.Name,
		BizType: consts.BizTypeApprovalForm, BizId: 0, BizTitle: title,
		Summary: summary, SubmitterId: userId, SubmitterName: submitterName,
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
	if _, serr := recordFormSnapshot(ctx, tenantId, instanceId, "initial", schema, variables, ""); serr != nil {
		return nil, serr
	}
	return &sysin.ApplySubmitModel{InstanceId: instanceId, Status: finalStatus, CurrentNode: currentNode}, nil
}

// ==================== 表单历史快照 / Diff / 退回重提 ====================

type formSnapshotRow struct {
	Id             int64       `json:"id"               orm:"id"`
	TenantId       int64       `json:"tenant_id"        orm:"tenant_id"`
	InstanceId     string      `json:"instance_id"      orm:"instance_id"`
	VersionNo      int         `json:"version_no"       orm:"version_no"`
	SubmitType     string      `json:"submit_type"      orm:"submit_type"`
	SubmitterId    int64       `json:"submitter_id"     orm:"submitter_id"`
	SubmitterName  string      `json:"submitter_name"   orm:"submitter_name"`
	FormSchemaJson string      `json:"form_schema_json" orm:"form_schema_json"`
	FormDataJson   string      `json:"form_data_json"   orm:"form_data_json"`
	DiffJson       string      `json:"diff_json"        orm:"diff_json"`
	Comment        string      `json:"comment"          orm:"comment"`
	CreatedAt      *gtime.Time `json:"created_at"       orm:"created_at"`
}

func formSnapshotModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableFormSnapshot).Ctx(ctx), &handler.Option{FilterAuth: false})
}

var formInternalFields = map[string]bool{
	"bizType": true, "bizId": true, "bizTitle": true, "flowName": true,
	"summary": true, "jumpPath": true, "flowKey": true, "instanceId": true,
}

func isEngineReservedVarKey(key string) bool {
	k := strings.TrimSpace(key)
	if k == "" {
		return true
	}
	if k == "_sequentialAssignees" || strings.HasPrefix(k, "_gflow_") {
		return true
	}
	for _, prefix := range []string{"fallback_", "proxy_", "reassign_", "transfer_", "sign_"} {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

// stripEngineReservedVars 去除 gflow-engine 保留键，避免 SetTaskVariables 拒绝或客户端伪造留痕。
func stripEngineReservedVars(in map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		if isEngineReservedVarKey(k) {
			continue
		}
		out[k] = v
	}
	return out
}

// sanitizeClientVars 过滤客户端提交变量中的引擎保留键与内部元数据键（stripSummary=true 时连同 summary 一并剥离以触发重算）。
func sanitizeClientVars(in map[string]interface{}, stripSummary bool) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		if isEngineReservedVarKey(k) {
			continue
		}
		if k == "summary" {
			if stripSummary {
				continue
			}
		} else if formInternalFields[k] {
			continue
		}
		out[k] = v
	}
	return out
}

func snapshotValueLabel(field *FormFieldMeta, value interface{}) string {
	if value == nil {
		return ""
	}
	if field != nil {
		if label := lookupOptionLabel(field.Options, value); label != "" {
			return label
		}
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case map[string]interface{}, []interface{}:
		if raw, err := json.Marshal(v); err == nil {
			return string(raw)
		}
		return ""
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
}

// computeFormDiff 按表单 Schema 逐字段比对前后版本，排除系统字段，仅保留变化项。
func computeFormDiff(schemaJSON string, prev, cur map[string]interface{}) []*sysin.FormSnapshotDiff {
	out := make([]*sysin.FormSnapshotDiff, 0)
	metas := parseSchemaMetas(schemaJSON)
	seen := map[string]bool{}
	addDiff := func(name, label string, field *FormFieldMeta) {
		name = strings.TrimSpace(name)
		if name == "" || formInternalFields[name] || seen[name] {
			return
		}
		if field != nil && (field.Type == "divider" || field.Type == "alert") {
			return
		}
		seen[name] = true
		var before, after interface{}
		if prev != nil {
			before = prev[name]
		}
		if cur != nil {
			after = cur[name]
		}
		if canonicalFieldValue(before) == canonicalFieldValue(after) {
			return
		}
		if strings.TrimSpace(label) == "" {
			label = name
		}
		out = append(out, &sysin.FormSnapshotDiff{
			Field: name, Label: label,
			Before: before, After: after,
			BeforeLabel: snapshotValueLabel(field, before),
			AfterLabel:  snapshotValueLabel(field, after),
		})
	}
	if len(metas) > 0 {
		for i := range metas {
			m := &metas[i]
			addDiff(m.Name, m.Label, m)
		}
		return out
	}
	keys := make([]string, 0)
	keySeen := map[string]bool{}
	for k := range prev {
		if !keySeen[k] {
			keySeen[k] = true
			keys = append(keys, k)
		}
	}
	for k := range cur {
		if !keySeen[k] {
			keySeen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		addDiff(k, k, nil)
	}
	return out
}

// recordFormSnapshot 写入单据表单历史快照：自动递增版本号，v>1 时与上一版逐字段生成 Diff；
// 遇并发唯一键冲突自动重试（最多 3 次）重新基于最新上一版计算版本号与 Diff。
func recordFormSnapshot(ctx context.Context, tenantId int64, instanceId, submitType, schemaJSON string, vars map[string]interface{}, comment string) (version int, err error) {
	if tenantId <= 0 || strings.TrimSpace(instanceId) == "" {
		return 0, gerror.New("实例标识缺失，无法记录表单快照")
	}
	sysCtx := systemTenantCtx(tenantId, "approval-form-snapshot")
	trimmedSchema := strings.TrimSpace(schemaJSON)
	if trimmedSchema == "" || trimmedSchema == "{}" {
		trimmedSchema = "[]"
	}
	if vars == nil {
		vars = map[string]interface{}{}
	}
	dataRaw, merr := json.Marshal(vars)
	if merr != nil {
		return 0, gerror.Wrap(merr, "序列化表单数据失败")
	}
	if strings.TrimSpace(submitType) == "" {
		submitType = "initial"
	}
	submitterId, submitterName := int64(0), ""
	if u := contexts.GetUser(ctx); u != nil {
		submitterId = u.Id
		submitterName = u.RealName
		if submitterName == "" {
			submitterName = u.Username
		}
	}
	comment = strings.TrimSpace(comment)
	if runes := []rune(comment); len(runes) > 500 {
		comment = string(runes[:500])
	}
	for attempt := 0; attempt < 3; attempt++ {
		var prev *formSnapshotRow
		if qerr := formSnapshotModel(sysCtx).Where("tenant_id", tenantId).Where("instance_id", instanceId).
			OrderDesc("version_no").Limit(1).Scan(&prev); qerr != nil {
			return 0, gerror.Wrap(qerr, "读取上一版表单快照失败")
		}
		version = 1
		if prev != nil && prev.VersionNo > 0 {
			version = prev.VersionNo + 1
		}
		diff := make([]*sysin.FormSnapshotDiff, 0)
		if version > 1 && prev != nil && strings.TrimSpace(prev.FormDataJson) != "" {
			prevVars := map[string]interface{}{}
			if uerr := json.Unmarshal([]byte(prev.FormDataJson), &prevVars); uerr == nil {
				diff = computeFormDiff(trimmedSchema, prevVars, vars)
			}
		}
		diffRaw, derr := json.Marshal(diff)
		if derr != nil {
			return 0, gerror.Wrap(derr, "序列化表单修改 Diff 失败")
		}
		_, ierr := formSnapshotModel(sysCtx).Data(g.Map{
			"tenant_id":        tenantId,
			"instance_id":      instanceId,
			"version_no":       version,
			"submit_type":      submitType,
			"submitter_id":     submitterId,
			"submitter_name":   submitterName,
			"form_schema_json": trimmedSchema,
			"form_data_json":   string(dataRaw),
			"diff_json":        string(diffRaw),
			"comment":          comment,
			"created_at":       gtime.Now(),
		}).Insert()
		if ierr == nil {
			return version, nil
		}
		lower := strings.ToLower(ierr.Error())
		if attempt < 2 && (strings.Contains(lower, "duplicate") || strings.Contains(lower, "unique")) {
			continue
		}
		return 0, gerror.Wrap(ierr, "写入表单历史快照失败")
	}
	return 0, gerror.New("写入表单历史快照失败：并发冲突重试超限")
}

// copyInstanceSnapshots 将旧实例的快照链复制到新实例，保持原版本号与 Diff 关联。
func copyInstanceSnapshots(ctx context.Context, tenantId int64, fromInstanceId, toInstanceId string) error {
	if tenantId <= 0 || strings.TrimSpace(fromInstanceId) == "" || strings.TrimSpace(toInstanceId) == "" || fromInstanceId == toInstanceId {
		return nil
	}
	sysCtx := systemTenantCtx(tenantId, "approval-form-snapshot-copy")
	var rows []*formSnapshotRow
	if err := formSnapshotModel(sysCtx).Where("tenant_id", tenantId).Where("instance_id", fromInstanceId).
		OrderAsc("version_no").Scan(&rows); err != nil {
		return gerror.Wrap(err, "读取原单据表单快照失败")
	}
	if len(rows) == 0 {
		return nil
	}
	data := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		createdAt := row.CreatedAt
		if createdAt == nil {
			createdAt = gtime.Now()
		}
		data = append(data, g.Map{
			"tenant_id":        tenantId,
			"instance_id":      toInstanceId,
			"version_no":       row.VersionNo,
			"submit_type":      row.SubmitType,
			"submitter_id":     row.SubmitterId,
			"submitter_name":   row.SubmitterName,
			"form_schema_json": row.FormSchemaJson,
			"form_data_json":   row.FormDataJson,
			"diff_json":        row.DiffJson,
			"comment":          row.Comment,
			"created_at":       createdAt,
		})
	}
	if _, err := formSnapshotModel(sysCtx).Data(data).Insert(); err != nil {
		return gerror.Wrap(err, "复制表单历史快照失败")
	}
	return nil
}

// loadFormSnapshots 按租户 + 实例读取表单历史快照（版本号倒序）。
func loadFormSnapshots(ctx context.Context, tenantId int64, instanceId string) ([]*sysin.FormSnapshotModel, error) {
	if tenantId <= 0 || strings.TrimSpace(instanceId) == "" {
		return []*sysin.FormSnapshotModel{}, nil
	}
	sysCtx := systemTenantCtx(tenantId, "approval-form-snapshots")
	var rows []*formSnapshotRow
	if err := formSnapshotModel(sysCtx).Where("tenant_id", tenantId).Where("instance_id", instanceId).
		OrderDesc("version_no").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取表单历史快照失败")
	}
	out := make([]*sysin.FormSnapshotModel, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		diff := make([]*sysin.FormSnapshotDiff, 0)
		if strings.TrimSpace(row.DiffJson) != "" {
			_ = json.Unmarshal([]byte(row.DiffJson), &diff)
		}
		out = append(out, &sysin.FormSnapshotModel{
			Id: row.Id, VersionNo: row.VersionNo, SubmitType: row.SubmitType,
			SubmitterId: row.SubmitterId, SubmitterName: row.SubmitterName,
			FormSchemaJson: row.FormSchemaJson, FormDataJson: row.FormDataJson,
			DiffJson: row.DiffJson, Diff: diff, Comment: row.Comment, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

func flowActionPermissionBool(def *FlowDefRow, key string) (bool, bool) {
	if def == nil {
		return false, false
	}
	if adv := strings.TrimSpace(def.AdvancedJson); adv != "" && adv != "{}" {
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(adv), &obj); err == nil {
			if ap, ok := obj["actionPermissions"].(map[string]interface{}); ok {
				if v, ok := ap[key].(bool); ok {
					return v, true
				}
			}
		}
	}
	if dsl := strings.TrimSpace(def.DslJson); dsl != "" {
		var doc struct {
			RuleChain struct {
				AdditionalInfo map[string]interface{} `json:"additionalInfo"`
			} `json:"ruleChain"`
		}
		if err := json.Unmarshal([]byte(dsl), &doc); err == nil {
			if ap, ok := doc.RuleChain.AdditionalInfo["actionPermissions"].(map[string]interface{}); ok {
				if v, ok := ap[key].(bool); ok {
					return v, true
				}
			}
		}
	}
	return false, false
}

func flowAllowsResubmit(def *FlowDefRow) bool {
	if v, ok := flowActionPermissionBool(def, "resubmit"); ok {
		return v
	}
	return true
}

func latestRejectedHistoryItem(history []*mainsysin.BizApprovalHistoryItem) *mainsysin.BizApprovalHistoryItem {
	for i := len(history) - 1; i >= 0; i-- {
		item := history[i]
		if item == nil {
			continue
		}
		if item.Action == "pending" {
			continue
		}
		if item.Action == "rejected" || strings.EqualFold(item.Status, "returned") {
			return item
		}
		return nil
	}
	return nil
}

// lookupNodeRejectStrategy 查找流程树中指定节点的驳回策略（空则默认 terminate）。
func lookupNodeRejectStrategy(def *FlowDefRow, nodeKey string) string {
	if def == nil || strings.TrimSpace(nodeKey) == "" || strings.TrimSpace(def.TreeJson) == "" {
		return ""
	}
	tree, err := engine.ParseTree(def.TreeJson)
	if err != nil || tree == nil {
		return ""
	}
	var walk func([]*engine.TreeNode) string
	walk = func(nodes []*engine.TreeNode) string {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if n.Id == nodeKey && n.Approver != nil {
				return strings.TrimSpace(n.Approver.RejectStrategy)
			}
			for _, br := range n.Branches {
				if br != nil {
					if s := walk(br.Nodes); s != "" {
						return s
					}
				}
			}
			if s := walk(n.Nodes); s != "" {
				return s
			}
		}
		return ""
	}
	return walk(tree.Nodes)
}

// isActiveInstanceReturnedToStarter 严格校验运行中实例是否确实处于“退回发起人待重提”态：
// 1. 最近一条已完结轨迹为驳回/退回；
// 2. 若驳回节点明确配置为 toPrev/toNode（退回给前序审批人而非发起人）且发起人不是当前待办人，禁止发起人篡改在途单据；
// 3. 若本次退回之后已存在一次 resubmit 快照（说明已重提过，等待审批人处理），禁止无限次重复篡改。
func isActiveInstanceReturnedToStarter(ctx context.Context, e *engine.Engine, tenantId int64, actor gflowservice.Actor, instanceId string, def *FlowDefRow, history []*mainsysin.BizApprovalHistoryItem, snapshots []*sysin.FormSnapshotModel) bool {
	lastRej := latestRejectedHistoryItem(history)
	if lastRej == nil {
		return false
	}
	// 如果发起人本人就是当前可办待办人，直接允许重提。
	starterHasTask := e != nil && findMyActionableTask(ctx, e, strconv.FormatInt(tenantId, 10), actor, instanceId) != nil
	if !starterHasTask {
		// 退回动作（Return 产生的 returned 状态）或明确配置了 toPrev / toNode 退回给前序审批人，不得放行发起人修改。
		if strings.EqualFold(lastRej.Status, "returned") {
			return false
		}
		strategy := lookupNodeRejectStrategy(def, lastRej.NodeKey)
		if strategy == consts.RejectStrategyToPrev || strategy == consts.RejectStrategyToNode {
			return false
		}
		// 若最新 resubmit 快照时间不早于该次驳回时间，说明本轮已重提过，禁止反复篡改在途表单。
		if len(snapshots) > 0 && snapshots[0] != nil && snapshots[0].SubmitType == "resubmit" && snapshots[0].CreatedAt != nil {
			rejTime := lastRej.EndedAt
			if rejTime == nil {
				rejTime = lastRej.CreatedAt
			}
			if rejTime != nil && !snapshots[0].CreatedAt.Before(rejTime) {
				return false
			}
		}
	}
	return true
}

func submitterNameFromCtx(ctx context.Context) string {
	if u := contexts.GetUser(ctx); u != nil {
		if strings.TrimSpace(u.RealName) != "" {
			return u.RealName
		}
		return u.Username
	}
	return ""
}

// syncActiveTaskVariables 将重提后的表单变量同步到当前活跃任务快照：
// gflow-engine 驱动后续节点优先使用任务变量，仅更新实例变量会导致审批人仍看到旧表单。
func syncActiveTaskVariables(ctx context.Context, ts gflowservice.TaskService, tenantId int64, instanceId, operatorName string, vars map[string]interface{}) error {
	if ts == nil || tenantId <= 0 || strings.TrimSpace(instanceId) == "" {
		return nil
	}
	cleanVars := stripEngineReservedVars(vars)
	tenantStr := strconv.FormatInt(tenantId, 10)
	adminActor := gflowservice.Actor{UserID: "system", UserName: operatorName, TenantID: tenantStr, WorkflowAdmin: true}
	iid := instanceId
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		tasks, _, err := ts.GetTaskList(ctx, adminActor, &dto.TaskQuery{
			InstanceID: &iid,
			TaskTypes:  []string{gflowconsts.TaskTypeUserTask},
			PageRequest: dto.PageRequest{
				Page: 1, PageSize: 100,
				Status: []string{
					string(enums.TaskStatusActive), string(enums.TaskStatusPending),
					string(enums.TaskStatusCreated), string(enums.TaskStatusAssigned),
				},
			},
		})
		if err != nil {
			return gerror.Wrap(err, "查询活跃审批任务失败")
		}
		if len(tasks) > 0 {
			for _, task := range tasks {
				if task == nil {
					continue
				}
				taskActor := adminActor
				if task.Assignee != nil && strings.TrimSpace(*task.Assignee) != "" {
					taskActor = gflowservice.Actor{UserID: strings.TrimSpace(*task.Assignee), UserName: "system", TenantID: tenantStr}
				}
				if serr := ts.SetTaskVariables(ctx, taskActor, task.ID, cleanVars); serr != nil {
					return gerror.Wrap(serr, "同步审批任务表单变量失败")
				}
			}
			return nil
		}
		// 驳回回跳可能异步创建下一节点任务：短暂等待新任务出现后同步变量快照。
		if time.Now().After(deadline) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Resubmit 退回/驳回后修改并重新提交：
// - 退回发起人/驳回回跳（实例仍 active 且最近轨迹为驳回/退回）：更新实例变量并推进当前待办任务；
// - 驳回终止（实例终态 rejected）：基于原流程发起新实例并保留原表单快照链。
func (s *sSysApply) Resubmit(ctx context.Context, in *sysin.ApplyResubmitInp) (res *sysin.ApplyResubmitModel, err error) {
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
	sysCtx := systemTenantCtx(tenantId, "approval-resubmit")
	rec, rerr := engine.FindBizRecordByInstance(sysCtx, tenantId, instanceId)
	if rerr != nil {
		return nil, gerror.Wrap(rerr, "读取审批台账失败")
	}
	if rec == nil {
		return nil, gerror.New("审批实例不存在")
	}
	if rec.SubmitterId != userId {
		return nil, gerror.New("仅原单据发起人可以修改并重新提交")
	}
	def, derr := loadFlowDefByKey(ctx, rec.FlowKey)
	if derr != nil {
		return nil, derr
	}
	if def == nil {
		return nil, gerror.New("关联审批流不存在")
	}
	if def.Status != consts.FlowStatusEnabled {
		return nil, gerror.Newf("审批流「%s」已停用", def.FlowKey)
	}
	if !flowAllowsResubmit(def) {
		return nil, gerror.New("当前流程未开启重新提交")
	}
	actor := actorFromCtx(ctx, false)
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	rs := e.WF.GetRuntimeService()
	history, _, herr := buildInstanceHistory(ctx, tenantId, instanceId, actor)
	if herr != nil {
		return nil, herr
	}
	snapshots, _ := loadFormSnapshots(ctx, tenantId, instanceId)
	isTerminalRejected := rec.Status == consts.InstanceStatusRejected
	isActiveReturned := rec.Status == consts.InstanceStatusActive &&
		isActiveInstanceReturnedToStarter(ctx, e, tenantId, actor, instanceId, def, history, snapshots)
	if !isTerminalRejected && !isActiveReturned {
		return nil, gerror.New("当前单据未处于被驳回或退回状态，无法重新提交")
	}
	_, schema := flowFormInfo(ctx, def)
	cleanInput := sanitizeClientVars(in.Variables, true)
	if verr := validateFormRequired(schema, cleanInput); verr != nil {
		return nil, verr
	}
	inst, ierr := rs.GetProcessInstance(ctx, actor, instanceId)
	if ierr != nil || inst == nil {
		return nil, gerror.New("审批实例不存在")
	}
	merged := map[string]interface{}{}
	if inst.Variables != nil && strings.TrimSpace(*inst.Variables) != "" {
		_ = json.Unmarshal([]byte(*inst.Variables), &merged)
		merged = stripEngineReservedVars(merged)
	}
	// 重新计算自动摘要：剥离旧版本及客户端回传的系统保留键（summary/bizTitle 等），确保摘要随修改实时更新。
	delete(merged, "summary")
	delete(merged, "bizTitle")
	for k, v := range cleanInput {
		merged[k] = v
	}
	title := bizTitleFromVariables(def.Name, merged)
	summary := resolveApplySummary(schema, merged)
	merged["bizType"] = consts.BizTypeApprovalForm
	merged["bizTitle"] = title
	merged["flowName"] = def.Name
	if summary != "" {
		merged["summary"] = summary
	}
	comment := strings.TrimSpace(in.Comment)
	if comment == "" {
		comment = "修改并重新提交"
	}
	if isActiveReturned {
		if serr := rs.SetProcessInstanceVariables(ctx, actor, instanceId, merged); serr != nil {
			return nil, gerror.Wrap(serr, "更新流程变量失败")
		}
		ts := e.WF.GetTaskService()
		if serr := syncActiveTaskVariables(ctx, ts, tenantId, instanceId, submitterNameFromCtx(ctx), merged); serr != nil {
			return nil, serr
		}
		if task := findMyActionableTask(ctx, e, strconv.FormatInt(tenantId, 10), actor, instanceId); task != nil {
			if cerr := ensureTaskClaimed(ctx, ts, actor, task.ID); cerr != nil {
				return nil, gerror.Wrap(cerr, "推进退回任务失败")
			}
			if aerr := ts.Approve(ctx, actor, task.ID, comment, nil); aerr != nil {
				return nil, gerror.Wrap(aerr, "推进退回任务失败")
			}
		}
		_, _ = approvalRecordModel(sysCtx).Where("id", rec.Id).Data(g.Map{
			"biz_title": title, "summary": summary, "status": consts.InstanceStatusActive,
			"finished_at": nil, "updated_at": gtime.Now(),
		}).Update()
		version, serr := recordFormSnapshot(ctx, tenantId, instanceId, "resubmit", schema, merged, comment)
		if serr != nil {
			return nil, serr
		}
		return &sysin.ApplyResubmitModel{
			InstanceId: instanceId, Status: consts.InstanceStatusActive,
			CurrentNode: rec.CurrentNode, VersionNo: version,
		}, nil
	}
	// 驳回终止：基于原流程发起重提实例，并复制原快照链。
	if derr = ensureFlowDeployed(ctx, def); derr != nil {
		return nil, derr
	}
	newInstanceId, serr := rs.StartProcessInstanceByKey(ctx, actor, def.FlowKey, "", merged)
	if serr != nil {
		return nil, gerror.Wrap(serr, "重新提交发起失败")
	}
	if cerr := copyInstanceSnapshots(ctx, tenantId, instanceId, newInstanceId); cerr != nil {
		return nil, cerr
	}
	currentNode := flowStartNodeName(def)
	rec2 := &engine.BizRecord{
		TenantId: tenantId, InstanceId: newInstanceId, FlowKey: def.FlowKey, FlowName: def.Name,
		BizType: rec.BizType, BizId: rec.BizId, BizTitle: title, Summary: summary,
		JumpPath: rec.JumpPath, SubmitterId: userId, SubmitterName: submitterNameFromCtx(ctx),
		CurrentNode: currentNode, Status: consts.InstanceStatusActive,
	}
	if _, ierr := engine.InsertBizRecord(systemTenantCtx(tenantId, "approval-resubmit-record"), rec2); ierr != nil {
		return nil, gerror.Wrap(ierr, "写入审批台账失败")
	}
	finalStatus := consts.InstanceStatusActive
	if ni, gerr := rs.GetProcessInstance(ctx, actor, newInstanceId); gerr == nil && ni != nil {
		mapped := mapEngineStatusToBiz(ni.Status)
		if mapped != "" && mapped != consts.InstanceStatusActive {
			finalStatus = mapped
			now := gtime.Now()
			_ = engine.UpdateBizRecordByInstance(systemTenantCtx(tenantId, "approval-resubmit-sync"), tenantId, newInstanceId, g.Map{
				"status": finalStatus, "finished_at": now, "updated_at": now,
			})
		}
	}
	version, serr := recordFormSnapshot(ctx, tenantId, newInstanceId, "resubmit", schema, merged, comment)
	if serr != nil {
		return nil, serr
	}
	return &sysin.ApplyResubmitModel{
		InstanceId: newInstanceId, Status: finalStatus,
		CurrentNode: currentNode, VersionNo: version,
	}, nil
}

// unused import guard
var _ = dto.PageRequest{}
