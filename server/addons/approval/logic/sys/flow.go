package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	mainconsts "hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type sSysFlow struct{}

func NewSysFlow() *sSysFlow { return &sSysFlow{} }

func init() {
	service.RegisterSysFlow(NewSysFlow())
}

func toFlowModel(row *FlowDefRow) *sysin.FlowListModel {
	if row == nil {
		return nil
	}
	return &sysin.FlowListModel{
		Id:             row.Id,
		FlowKey:        row.FlowKey,
		Name:           row.Name,
		Category:       row.Category,
		Description:    row.Description,
		NodesJson:      row.NodesJson,
		DslJson:        row.DslJson,
		TreeJson:       row.TreeJson,
		AdvancedJson:   row.AdvancedJson,
		FormSchemaJson: row.FormSchemaJson,
		Icon:           row.Icon,
		FormId:         row.FormId,
		PublishStatus:  row.PublishStatus,
		Version:        row.Version,
		Status:         row.Status,
		Sort:           row.Sort,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func withFlowCategoryName(ctx context.Context, m *sysin.FlowListModel) *sysin.FlowListModel {
	if m == nil {
		return nil
	}
	names, _ := loadCategoryMaps(ctx)
	if name := names[m.Category]; name != "" {
		m.CategoryName = name
	} else if m.CategoryName == "" {
		m.CategoryName = m.Category
	}
	return m
}

func (s *sSysFlow) List(ctx context.Context, in *sysin.FlowListInp) (list []*sysin.FlowListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil {
		in = &sysin.FlowListInp{}
	}
	mod := flowDefModel(ctx)
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("(flow_key LIKE ? OR name LIKE ?)", like, like)
	}
	if in.Status > 0 {
		mod = mod.Where("status", in.Status)
	}
	if in.Category != "" {
		// 选择父分类时同时包含其子分类下的流程，配合左侧分类树筛选。
		mod = mod.WhereIn("category", categoryDescendantCodes(ctx, in.Category))
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	var rows []*FlowDefRow
	if err = mod.Page(page, perPage).OrderAsc("sort").OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "读取审批流列表失败")
		return
	}
	names, _ := loadCategoryMaps(ctx)
	// 单次按流程标识分组聚合历史总审批单数与在途单数（active/suspended/draft），避免逐流程 N+1 查询。
	type flowRecordStat struct {
		FlowKey       string `orm:"flow_key"`
		InstanceCount int    `orm:"instance_count"`
		ActiveCount   int    `orm:"active_count"`
	}
	statMap := make(map[string]*flowRecordStat, len(rows))
	if len(rows) > 0 {
		var stats []*flowRecordStat
		tenantId, _, _ := requireTenantIdentity(ctx)
		if serr := approvalRecordModel(ctx).
			Where("tenant_id", tenantId).
			Fields("flow_key, COUNT(*) AS instance_count, SUM(CASE WHEN status IN ('active','suspended','draft') THEN 1 ELSE 0 END) AS active_count").
			Group("flow_key").Scan(&stats); serr != nil {
			err = gerror.Wrap(serr, "统计审批流审批单数量失败")
			return
		}
		for _, st := range stats {
			if st != nil {
				statMap[st.FlowKey] = st
			}
		}
	}
	list = make([]*sysin.FlowListModel, 0, len(rows))
	for _, row := range rows {
		m := toFlowModel(row)
		if m != nil {
			if name := names[m.Category]; name != "" {
				m.CategoryName = name
			} else {
				m.CategoryName = m.Category
			}
			if st := statMap[row.FlowKey]; st != nil {
				m.InstanceCount = st.InstanceCount
				m.ActiveCount = st.ActiveCount
			}
		}
		list = append(list, m)
	}
	return
}

func (s *sSysFlow) View(ctx context.Context, in *sysin.FlowViewInp) (res *sysin.FlowViewModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("流程ID不能为空")
	}
	row, err := loadFlowDefByID(ctx, in.Id)
	if err != nil {
		return
	}
	res = withFlowCategoryName(ctx, toFlowModel(row))
	return
}

func (s *sSysFlow) Edit(ctx context.Context, in *sysin.FlowEditInp) (err error) {
	if in == nil {
		return gerror.New("参数不能为空")
	}
	saveIn := &sysin.FlowSaveInp{
		Id: in.Id, FlowKey: in.FlowKey, Name: in.Name, Category: in.Category,
		Description: in.Description, Icon: in.Icon, FormId: in.FormId,
		FormSchemaJson: in.FormSchemaJson, TreeJson: in.TreeJson, AdvancedJson: in.AdvancedJson,
		Nodes: in.Nodes, Sort: in.Sort, Status: in.Status,
	}
	if in.Status == consts.FlowStatusDisabled {
		_, err = s.SaveDraft(ctx, saveIn)
		if err != nil {
			return err
		}
		row, lerr := loadFlowDefByKey(ctx, strings.TrimSpace(in.FlowKey))
		if lerr == nil && row != nil {
			tenantId, userId, _ := requireTenantIdentity(ctx)
			_ = retireFlowKey(ctx, tenantId, row.FlowKey, strconv.FormatInt(userId, 10))
		}
		return err
	}
	_, err = s.Publish(ctx, saveIn)
	return err
}

// resolveFlowForm 解析流程绑定的表单模板 Key 与 Schema。
func resolveFlowForm(ctx context.Context, formId int64, formSchema string) (formKey, schema string, err error) {
	schema = strings.TrimSpace(formSchema)
	if formId > 0 {
		row, lerr := loadFormDefByID(ctx, formId)
		if lerr != nil {
			return "", "", lerr
		}
		formKey = row.FormKey
		if schema == "" || schema == "[]" {
			schema = row.SchemaJson
		}
	}
	if schema == "" {
		schema = "[]"
	}
	if schema != "[]" {
		schema, err = validateFormSchema(schema)
		if err != nil {
			return "", "", err
		}
	}
	return formKey, schema, nil
}

// compileFlow 按树形/1.0 线性配置编译 DSL，并返回规范化 nodes_json。
func compileFlow(flowKey, name, description string, in *sysin.FlowSaveInp, formKey, formSchema string, existing *FlowDefRow) (dsl, nodesJSON, treeJSON string, err error) {
	treeJSON = strings.TrimSpace(in.TreeJson)
	if treeJSON == "" && existing != nil && len(in.Nodes) == 0 {
		treeJSON = strings.TrimSpace(existing.TreeJson)
	}
	advanced := strings.TrimSpace(in.AdvancedJson)
	if advanced == "" && existing != nil {
		advanced = existing.AdvancedJson
	}
	switch {
	case treeJSON != "" && treeJSON != "{}":
		dsl, err = engine.CompileTree(flowKey, name, description, treeJSON, advanced, formSchema, formKey)
		if err != nil {
			return "", "", "", err
		}
		// 树形流程也生成一份可读 nodes_json（便于 1.0 兼容展示）
		approvers := engine.TreeApproverNodes(treeJSON)
		specs := make([]*engine.NodeSpec, 0, len(approvers))
		for i, n := range approvers {
			spec := &engine.NodeSpec{NodeKey: n.Id, Name: n.Name, SignMode: consts.ApprovalSignModeAny, ApproverType: consts.ApproverTypeUser}
			if n.Approver != nil {
				spec.ApproverType = n.Approver.Type
				if spec.ApproverType == "" {
					spec.ApproverType = consts.ApproverTypeUser
				}
				if spec.ApproverType == consts.ApproverTypeRole {
					for _, rid := range n.Approver.RoleIds {
						v, _ := strconv.ParseInt(rid, 10, 64)
						spec.RoleIds = append(spec.RoleIds, v)
					}
				} else {
					for _, uid := range n.Approver.UserIds {
						v, _ := strconv.ParseInt(uid, 10, 64)
						spec.UserIds = append(spec.UserIds, v)
					}
				}
				if n.Approver.ApproveMode == consts.ApproveModeAll {
					spec.SignMode = consts.ApprovalSignModeAll
				}
			}
			if spec.NodeKey == "" {
				spec.NodeKey = fmt.Sprintf("node_%d", i+1)
			}
			specs = append(specs, spec)
		}
		if len(specs) > 0 {
			if raw, merr := json.Marshal(specs); merr == nil {
				nodesJSON = string(raw)
			}
		}
		if nodesJSON == "" {
			nodesJSON = "[]"
		}
		return dsl, nodesJSON, treeJSON, nil
	case len(in.Nodes) > 0:
		dsl, normalized, cerr := engine.CompileNodes(flowKey, name, description, in.Nodes)
		if cerr != nil {
			return "", "", "", cerr
		}
		nodesJSON, err = engine.MarshalNodes(normalized)
		if err != nil {
			return "", "", "", err
		}
		return dsl, nodesJSON, "", nil
	case existing != nil && existing.DslJson != "" && existing.DslJson != "{}":
		return existing.DslJson, existing.NodesJson, existing.TreeJson, nil
	default:
		return "", "", "", gerror.New("请配置树形流程或审批环节")
	}
}

// SaveDraft 保存流程草稿：仅写入草稿版本，不替换线上生效版本。
func (s *sSysFlow) SaveDraft(ctx context.Context, in *sysin.FlowSaveInp) (res *sysin.FlowListModel, err error) {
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
	in.FlowKey = strings.TrimSpace(in.FlowKey)
	in.Name = strings.TrimSpace(in.Name)
	if in.FlowKey == "" || in.Name == "" {
		return nil, gerror.New("流程标识和流程名称不能为空")
	}
	var existing *FlowDefRow
	if in.Id > 0 {
		existing, err = loadFlowDefByID(ctx, in.Id)
		if err != nil {
			return
		}
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).WhereNot("id", in.Id).Count()
		if derr != nil {
			return nil, gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return nil, gerror.New("流程标识已存在")
		}
	} else {
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).Count()
		if derr != nil {
			return nil, gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return nil, gerror.New("流程标识已存在")
		}
	}
	formKey, formSchema, ferr := resolveFlowForm(ctx, in.FormId, in.FormSchemaJson)
	if ferr != nil {
		return nil, ferr
	}
	dsl, nodesJSON, treeJSON, cerr := compileFlow(in.FlowKey, in.Name, in.Description, in, formKey, formSchema, existing)
	if cerr != nil {
		return nil, cerr
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	if verr := engine.ValidateDSL(dsl); verr != nil {
		return nil, verr
	}
	// 在引擎侧仅保存草稿版本，不影响线上 active 版本。
	actor := gflowservice.Actor{
		UserID: strconv.FormatInt(userId, 10), UserName: "system",
		TenantID: strconv.FormatInt(tenantId, 10), WorkflowAdmin: true,
	}
	tenantStr := strconv.FormatInt(tenantId, 10)
	userStr := strconv.FormatInt(userId, 10)
	var category, description *string
	if in.Category != "" {
		category = &in.Category
	}
	if in.Description != "" {
		description = &in.Description
	}
	proc := &gflowmodel.WfProcess{
		ProcessKey: in.FlowKey, Name: in.Name, Category: category, Description: description,
		DefinitionJSON: dsl, TenantID: tenantStr, CreatedBy: userStr,
	}
	mgr := e.WF.GetProcessService()
	latest, _ := mgr.GetByKey(ctx, tenantStr, in.FlowKey)
	if latest != nil && latest.Status == string(enums.ProcessStatusDraft) {
		proc.ID = latest.ID
		_ = mgr.Update(ctx, actor, proc)
	} else {
		if _, derr := mgr.Create(ctx, actor, proc, true); derr != nil {
			g.Log().Warningf(ctx, "保存引擎草稿失败 flowKey=%s err=%v", in.FlowKey, derr)
		}
	}

	icon := strings.TrimSpace(in.Icon)
	if icon == "" {
		icon = "AuditOutlined"
	}
	cols := g.Map{
		"flow_key": in.FlowKey, "name": in.Name, "category": in.Category,
		"description": in.Description, "nodes_json": nodesJSON, "dsl_json": dsl,
		"tree_json": treeJSON, "advanced_json": in.AdvancedJson, "form_schema_json": formSchema,
		"icon": icon, "form_id": in.FormId, "publish_status": consts.PublishStatusDraft,
		"status": consts.FlowStatusDisabled, "sort": in.Sort, "updated_by": userId, "updated_at": gtime.Now(),
	}
	var flowId int64
	if in.Id > 0 {
		if _, uerr := flowDefModel(ctx).Where("id", in.Id).Data(cols).Update(); uerr != nil {
			return nil, gerror.Wrap(uerr, "保存流程草稿失败")
		}
		flowId = in.Id
	} else {
		cols["tenant_id"] = tenantId
		cols["version"] = 1
		cols["status"] = consts.FlowStatusDisabled
		cols["created_by"] = userId
		cols["created_at"] = gtime.Now()
		flowId, err = flowDefModel(ctx).Data(cols).InsertAndGetId()
		if err != nil {
			return nil, gerror.Wrap(err, "创建流程草稿失败")
		}
	}
	row, err := loadFlowDefByID(ctx, flowId)
	if err != nil {
		return nil, err
	}
	return withFlowCategoryName(ctx, toFlowModel(row)), nil
}

// Publish 校验并发布流程：调用 gflow-engine Deploy 生成新版本上线。
func (s *sSysFlow) Publish(ctx context.Context, in *sysin.FlowSaveInp) (res *sysin.FlowListModel, err error) {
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
	in.FlowKey = strings.TrimSpace(in.FlowKey)
	in.Name = strings.TrimSpace(in.Name)
	if in.FlowKey == "" || in.Name == "" {
		return nil, gerror.New("流程标识和流程名称不能为空")
	}
	var existing *FlowDefRow
	if in.Id > 0 {
		existing, err = loadFlowDefByID(ctx, in.Id)
		if err != nil {
			return
		}
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).WhereNot("id", in.Id).Count()
		if derr != nil {
			return nil, gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return nil, gerror.New("流程标识已存在")
		}
	} else {
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).Count()
		if derr != nil {
			return nil, gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return nil, gerror.New("流程标识已存在")
		}
	}
	formKey, formSchema, ferr := resolveFlowForm(ctx, in.FormId, in.FormSchemaJson)
	if ferr != nil {
		return nil, ferr
	}
	dsl, nodesJSON, treeJSON, cerr := compileFlow(in.FlowKey, in.Name, in.Description, in, formKey, formSchema, existing)
	if cerr != nil {
		return nil, cerr
	}
	if _, eerr := engine.EnsureEngine(ctx); eerr != nil {
		return nil, eerr
	}
	if verr := engine.ValidateDSL(dsl); verr != nil {
		return nil, verr
	}
	// 先向引擎部署验证，失败不落关心脏数据。
	preview := &FlowDefRow{
		TenantId: tenantId, FlowKey: in.FlowKey, Name: in.Name, Category: in.Category,
		Description: in.Description, NodesJson: nodesJSON, DslJson: dsl, Status: consts.FlowStatusEnabled,
		CreatedBy: userId, UpdatedBy: userId,
	}
	if derr := ensureFlowDeployed(ctx, preview); derr != nil {
		return nil, derr
	}
	icon := strings.TrimSpace(in.Icon)
	if icon == "" {
		icon = "AuditOutlined"
	}
	cols := g.Map{
		"flow_key": in.FlowKey, "name": in.Name, "category": in.Category,
		"description": in.Description, "nodes_json": nodesJSON, "dsl_json": dsl,
		"tree_json": treeJSON, "advanced_json": in.AdvancedJson, "form_schema_json": formSchema,
		"icon": icon, "form_id": in.FormId, "publish_status": consts.PublishStatusPublished,
		"status": consts.FlowStatusEnabled, "sort": in.Sort,
		"updated_by": userId, "updated_at": gtime.Now(),
	}
	oldKey := ""
	var flowId int64
	if in.Id > 0 {
		oldKey = existing.FlowKey
		if _, uerr := flowDefModel(ctx).Where("id", in.Id).Data(cols).Update(); uerr != nil {
			return nil, gerror.Wrap(uerr, "发布流程失败")
		}
		flowId = in.Id
	} else {
		cols["tenant_id"] = tenantId
		cols["version"] = 1
		cols["created_by"] = userId
		cols["created_at"] = gtime.Now()
		flowId, err = flowDefModel(ctx).Data(cols).InsertAndGetId()
		if err != nil {
			return nil, gerror.Wrap(err, "创建流程失败")
		}
	}
	row, err := loadFlowDefByID(ctx, flowId)
	if err != nil {
		return nil, err
	}
	if derr := ensureFlowDeployed(ctx, row); derr != nil {
		return nil, derr
	}
	if oldKey != "" && oldKey != row.FlowKey {
		_ = retireFlowKey(ctx, tenantId, oldKey, strconv.FormatInt(contexts.GetUserId(ctx), 10))
	}
	// Deploy 可能更新版本号，重新读取返回。
	if updated, lerr := loadFlowDefByID(ctx, flowId); lerr == nil {
		row = updated
	}
	return withFlowCategoryName(ctx, toFlowModel(row)), nil
}

func (s *sSysFlow) Status(ctx context.Context, in *sysin.FlowStatusInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("流程ID不能为空")
	}
	if in.Status != consts.FlowStatusEnabled && in.Status != consts.FlowStatusDisabled {
		return gerror.Newf("流程状态不合法：%d", in.Status)
	}
	row, err := loadFlowDefByID(ctx, in.Id)
	if err != nil {
		return err
	}
	if _, err = flowDefModel(ctx).Where("id", in.Id).Data(g.Map{
		"status": in.Status, "updated_by": userId, "updated_at": gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新审批流状态失败")
	}
	row.Status = in.Status
	if in.Status == consts.FlowStatusEnabled {
		if _, derr := engine.EnsureEngine(ctx); derr != nil {
			return derr
		}
		if verr := engine.ValidateDSL(row.DslJson); verr != nil {
			return verr
		}
		return ensureFlowDeployed(ctx, row)
	}
	return retireFlowKey(ctx, tenantId, row.FlowKey, strconv.FormatInt(contexts.GetUserId(ctx), 10))
}

func (s *sSysFlow) Delete(ctx context.Context, in *sysin.FlowDeleteInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("流程ID不能为空")
	}
	row, err := loadFlowDefByID(ctx, in.Id)
	if err != nil {
		return err
	}
	// 防误删守卫：凡已产生过审批单（任意状态）的流程一律禁止删除，只能停用，保障审计留痕完整。
	recordCount, cerr := approvalRecordModel(ctx).Where("tenant_id", tenantId).Where("flow_key", row.FlowKey).Count()
	if cerr != nil {
		return gerror.Wrap(cerr, "校验审批流审批记录失败")
	}
	if recordCount > 0 {
		return gerror.Newf("该流程已产生 %d 条审批记录，为保障审计追溯不可删除，请改为「停用」", recordCount)
	}
	now := gtime.Now()
	if _, err = flowDefModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now, "updated_by": userId, "updated_at": now,
	}).Update(); err != nil {
		return gerror.Wrap(err, "删除审批流失败")
	}
	if rerr := retireFlowKey(ctx, tenantId, row.FlowKey, strconv.FormatInt(contexts.GetUserId(ctx), 10)); rerr != nil {
		g.Log().Warningf(ctx, "删除审批流时停用引擎定义失败 flowKey=%s err=%v", row.FlowKey, rerr)
	}
	return nil
}

func (s *sSysFlow) Options(ctx context.Context, in *sysin.FlowOptionsInp) (res *sysin.FlowOptionsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	mod := flowDefModel(ctx).Where("status", consts.FlowStatusEnabled).
		WhereNot("publish_status", consts.PublishStatusDraft)
	if in != nil && in.Category != "" {
		mod = mod.Where("category", in.Category)
	}
	var rows []*FlowDefRow
	if err = mod.OrderAsc("sort").OrderDesc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取审批流选项失败")
	}
	res = &sysin.FlowOptionsModel{List: make([]*mainsysin.BizApprovalFlowOption, 0, len(rows))}
	for _, row := range rows {
		res.List = append(res.List, &mainsysin.BizApprovalFlowOption{
			FlowKey: row.FlowKey, Name: row.Name, Category: row.Category, Description: row.Description,
		})
	}
	return
}

func (s *sSysFlow) ApproverOptions(ctx context.Context) (res *sysin.ApproverOptionsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	res = &sysin.ApproverOptionsModel{
		Users: make([]*sysin.ApproverUserModel, 0),
		Roles: make([]*sysin.ApproverRoleModel, 0),
		Depts: make([]*sysin.ApproverDeptModel, 0),
		Dicts: make([]*sysin.ApproverDictModel, 0),
	}
	var members []*memberInfo
	if err = handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at").Where("status", 1).OrderAsc("id").
		Fields("id,real_name,username,avatar,role_id,dept_id").Scan(&members); err != nil {
		return nil, gerror.Wrap(err, "读取审批人选项失败")
	}
	for _, m := range members {
		res.Users = append(res.Users, &sysin.ApproverUserModel{
			Id: m.Id, Name: m.displayName(), Username: m.Username, Avatar: m.Avatar,
			RoleId: m.RoleId, DeptId: m.DeptId,
		})
	}
	type roleRow struct {
		Id   int64  `json:"id" orm:"id"`
		Name string `json:"name" orm:"name"`
		Key  string `json:"key" orm:"key"`
	}
	var roles []*roleRow
	if err = handler.Model(g.DB().Model("hg_admin_role").Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where("status", 1).OrderAsc("sort").OrderAsc("id").
		Fields("id,name,key").Scan(&roles); err != nil {
		return nil, gerror.Wrap(err, "读取审批角色选项失败")
	}
	for _, r := range roles {
		res.Roles = append(res.Roles, &sysin.ApproverRoleModel{Id: r.Id, Name: r.Name, Key: r.Key})
	}
	var depts []*sysin.ApproverDeptModel
	if err = handler.Model(g.DB().Model("hg_admin_dept").Ctx(ctx), &handler.Option{FilterAuth: false}).
		OrderAsc("sort").OrderAsc("id").
		Fields("id,pid,name").Scan(&depts); err != nil {
		return nil, gerror.Wrap(err, "读取审批部门选项失败")
	}
	res.Depts = append(res.Depts, depts...)
	enumsMap := dict.GetAllEnums()
	keys := make([]string, 0, len(enumsMap))
	for key := range enumsMap {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		item := enumsMap[key]
		if item == nil {
			continue
		}
		res.Dicts = append(res.Dicts, &sysin.ApproverDictModel{
			Key: item.Key, Label: item.Label, Options: item.Opts,
		})
	}
	res.BizModules = make([]*mainsysin.BizApprovalModuleMeta, 0)
	for _, m := range isc.ListBizApprovalModules() {
		if m == nil {
			continue
		}
		if strings.TrimSpace(m.AddonName) != "" && !addons.IsModuleEnabled(ctx, strings.TrimSpace(m.AddonName)) {
			continue
		}
		res.BizModules = append(res.BizModules, m)
	}
	return
}

func (s *sSysFlow) Versions(ctx context.Context, in *sysin.FlowVersionsInp) (res *sysin.FlowVersionsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.FlowKey) == "" {
		return nil, gerror.New("流程标识不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	page, perPage := in.Page, in.PerPage
	if perPage <= 0 && in.PageSize > 0 {
		perPage = in.PageSize
	}
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	rows, total, gerr := e.WF.GetProcessService().GetVersions(ctx, strconv.FormatInt(tenantId, 10), strings.TrimSpace(in.FlowKey), page, perPage)
	if gerr != nil {
		return nil, gerror.Wrap(gerr, "读取流程历史版本失败")
	}
	res = &sysin.FlowVersionsModel{List: make([]*sysin.FlowVersionModel, 0, len(rows)), TotalCount: total}
	for _, p := range rows {
		if p == nil {
			continue
		}
		item := &sysin.FlowVersionModel{
			Id: p.ID, FlowKey: p.ProcessKey, Name: p.Name, Version: p.Version,
			Status: p.Status, Icon: p.Icon,
		}
		if !p.CreatedAt.IsZero() {
			item.CreatedAt = gtime.New(time.Unix(p.CreatedAt.Unix(), 0))
		}
		res.List = append(res.List, item)
	}
	return
}

func (s *sSysFlow) Copy(ctx context.Context, in *sysin.FlowCopyInp) (res *sysin.FlowListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("流程ID不能为空")
	}
	row, err := loadFlowDefByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	newKey := strings.TrimSpace(in.FlowKey)
	if newKey == "" {
		newKey = fmt.Sprintf("%s_copy_%d", row.FlowKey, time.Now().Unix())
	}
	newName := strings.TrimSpace(in.Name)
	if newName == "" {
		newName = row.Name + " 副本"
	}
	dup, derr := flowDefModel(ctx).Where("flow_key", newKey).Count()
	if derr != nil {
		return nil, gerror.Wrap(derr, "校验流程标识失败")
	}
	if dup > 0 {
		return nil, gerror.New("流程标识已存在")
	}
	saveIn := &sysin.FlowSaveInp{
		FlowKey: newKey, Name: newName, Category: row.Category, Description: row.Description,
		Icon: row.Icon, FormId: row.FormId, FormSchemaJson: row.FormSchemaJson,
		TreeJson: row.TreeJson, AdvancedJson: row.AdvancedJson, Sort: row.Sort,
	}
	if strings.TrimSpace(row.TreeJson) == "" && row.NodesJson != "" {
		if nodes, perr := engine.ParseNodes(row.NodesJson); perr == nil {
			saveIn.Nodes = nodes
		}
	}
	formKey := ""
	if row.FormId > 0 {
		if form, lerr := loadFormDefByID(ctx, row.FormId); lerr == nil {
			formKey = form.FormKey
		}
	}
	dsl, nodesJSON, treeJSON, cerr := compileFlow(newKey, newName, row.Description, saveIn, formKey, row.FormSchemaJson, nil)
	if cerr != nil {
		return nil, cerr
	}
	if _, eerr := engine.EnsureEngine(ctx); eerr != nil {
		return nil, eerr
	}
	if verr := engine.ValidateDSL(dsl); verr != nil {
		return nil, verr
	}
	now := gtime.Now()
	icon := row.Icon
	if icon == "" {
		icon = "AuditOutlined"
	}
	id, ierr := flowDefModel(ctx).Data(g.Map{
		"tenant_id": tenantId, "flow_key": newKey, "name": newName, "category": row.Category,
		"description": row.Description, "nodes_json": nodesJSON, "dsl_json": dsl,
		"tree_json": treeJSON, "advanced_json": row.AdvancedJson, "form_schema_json": row.FormSchemaJson,
		"icon": icon, "form_id": row.FormId, "publish_status": consts.PublishStatusDraft,
		"version": 1, "status": consts.FlowStatusDisabled, "sort": row.Sort,
		"created_by": userId, "updated_by": userId, "created_at": now, "updated_at": now,
	}).InsertAndGetId()
	if ierr != nil {
		return nil, gerror.Wrap(ierr, "复制流程失败")
	}
	created, _ := loadFlowDefByID(ctx, id)
	return withFlowCategoryName(ctx, toFlowModel(created)), nil
}

func (s *sSysFlow) Export(ctx context.Context, in *sysin.FlowViewInp) (res *sysin.FlowExportModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("流程ID不能为空")
	}
	row, err := loadFlowDefByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	formKey := ""
	if row.FormId > 0 {
		if form, lerr := loadFormDefByID(ctx, row.FormId); lerr == nil {
			formKey = form.FormKey
		}
	}
	return &sysin.FlowExportModel{
		FlowKey: row.FlowKey, Name: row.Name, Category: row.Category, Description: row.Description,
		Icon: row.Icon, FormKey: formKey, FormSchemaJson: row.FormSchemaJson,
		TreeJson: row.TreeJson, AdvancedJson: row.AdvancedJson, NodesJson: row.NodesJson, DslJson: row.DslJson,
	}, nil
}

func (s *sSysFlow) Import(ctx context.Context, in *sysin.FlowImportInp) (res *sysin.FlowListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.Data) == "" {
		return nil, gerror.New("导入数据不能为空")
	}
	var payload sysin.FlowExportModel
	if jerr := json.Unmarshal([]byte(in.Data), &payload); jerr != nil {
		return nil, gerror.New("导入数据不是合法 JSON")
	}
	payload.FlowKey = strings.TrimSpace(payload.FlowKey)
	payload.Name = strings.TrimSpace(payload.Name)
	if payload.FlowKey == "" || payload.Name == "" {
		return nil, gerror.New("导入数据缺少 flowKey 或 name")
	}
	dup, derr := flowDefModel(ctx).Where("flow_key", payload.FlowKey).Count()
	if derr != nil {
		return nil, gerror.Wrap(derr, "校验流程标识失败")
	}
	if dup > 0 {
		return nil, gerror.New("流程标识已存在")
	}
	formId := int64(0)
	if strings.TrimSpace(payload.FormKey) != "" {
		if form, lerr := loadFormDefByKey(ctx, payload.FormKey); lerr == nil && form != nil {
			formId = form.Id
		}
	}
	saveIn := &sysin.FlowSaveInp{
		FlowKey: payload.FlowKey, Name: payload.Name, Category: payload.Category,
		Description: payload.Description, Icon: payload.Icon, FormId: formId,
		FormSchemaJson: payload.FormSchemaJson, TreeJson: payload.TreeJson, AdvancedJson: payload.AdvancedJson,
	}
	if strings.TrimSpace(payload.TreeJson) == "" && payload.NodesJson != "" {
		if nodes, perr := engine.ParseNodes(payload.NodesJson); perr == nil {
			saveIn.Nodes = nodes
		}
	}
	dsl, nodesJSON, treeJSON, cerr := compileFlow(payload.FlowKey, payload.Name, payload.Description, saveIn, payload.FormKey, payload.FormSchemaJson, nil)
	if cerr != nil {
		if strings.TrimSpace(payload.DslJson) != "" {
			dsl = payload.DslJson
			nodesJSON = payload.NodesJson
			treeJSON = payload.TreeJson
			if nodesJSON == "" {
				nodesJSON = "[]"
			}
		} else {
			return nil, cerr
		}
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	if verr := engine.ValidateDSL(dsl); verr != nil {
		return nil, verr
	}
	_ = e
	now := gtime.Now()
	icon := payload.Icon
	if icon == "" {
		icon = "AuditOutlined"
	}
	formSchema := payload.FormSchemaJson
	if formSchema == "" {
		formSchema = "[]"
	}
	id, ierr := flowDefModel(ctx).Data(g.Map{
		"tenant_id": tenantId, "flow_key": payload.FlowKey, "name": payload.Name,
		"category": payload.Category, "description": payload.Description,
		"nodes_json": nodesJSON, "dsl_json": dsl, "tree_json": treeJSON,
		"advanced_json": payload.AdvancedJson, "form_schema_json": formSchema,
		"icon": icon, "form_id": formId, "publish_status": consts.PublishStatusDraft,
		"version": 1, "status": consts.FlowStatusDisabled, "sort": 0,
		"created_by": userId, "updated_by": userId, "created_at": now, "updated_at": now,
	}).InsertAndGetId()
	if ierr != nil {
		return nil, gerror.Wrap(ierr, "导入流程失败")
	}
	created, _ := loadFlowDefByID(ctx, id)
	return withFlowCategoryName(ctx, toFlowModel(created)), nil
}

// helper for future use
var _ = model.Option{}
var _ = mainconsts.DefaultPage
