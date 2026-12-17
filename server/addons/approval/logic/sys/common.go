package sys

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
)

// FlowDefRow hg_approval_flow_def 行结构。
type FlowDefRow struct {
	Id             int64       `json:"id"                orm:"id"`
	TenantId       int64       `json:"tenant_id"         orm:"tenant_id"`
	FlowKey        string      `json:"flow_key"          orm:"flow_key"`
	Name           string      `json:"name"              orm:"name"`
	Category       string      `json:"category"          orm:"category"`
	Description    string      `json:"description"       orm:"description"`
	NodesJson      string      `json:"nodes_json"        orm:"nodes_json"`
	DslJson        string      `json:"dsl_json"          orm:"dsl_json"`
	Version        int         `json:"version"           orm:"version"`
	Status         int         `json:"status"            orm:"status"`
	Sort           int         `json:"sort"              orm:"sort"`
	Icon           string      `json:"icon"              orm:"icon"`
	FormId         int64       `json:"form_id"           orm:"form_id"`
	FormSchemaJson string      `json:"form_schema_json"  orm:"form_schema_json"`
	TreeJson       string      `json:"tree_json"         orm:"tree_json"`
	AdvancedJson   string      `json:"advanced_json"     orm:"advanced_json"`
	PublishStatus  string      `json:"publish_status"    orm:"publish_status"`
	CreatedBy      int64       `json:"created_by"        orm:"created_by"`
	UpdatedBy      int64       `json:"updated_by"        orm:"updated_by"`
	CreatedAt      *gtime.Time `json:"created_at"        orm:"created_at"`
	UpdatedAt      *gtime.Time `json:"updated_at"        orm:"updated_at"`
	DeletedAt      *gtime.Time `json:"deleted_at"        orm:"deleted_at"`
}

// FormDefRow hg_approval_form_def 行结构。
type FormDefRow struct {
	Id          int64       `json:"id"          orm:"id"`
	TenantId    int64       `json:"tenant_id"   orm:"tenant_id"`
	FormKey     string      `json:"form_key"    orm:"form_key"`
	Name        string      `json:"name"        orm:"name"`
	Category    string      `json:"category"    orm:"category"`
	Description string      `json:"description" orm:"description"`
	SchemaJson  string      `json:"schema_json" orm:"schema_json"`
	Status      int         `json:"status"      orm:"status"`
	Sort        int         `json:"sort"        orm:"sort"`
	CreatedBy   int64       `json:"created_by"  orm:"created_by"`
	UpdatedBy   int64       `json:"updated_by"  orm:"updated_by"`
	CreatedAt   *gtime.Time `json:"created_at"  orm:"created_at"`
	UpdatedAt   *gtime.Time `json:"updated_at"  orm:"updated_at"`
	DeletedAt   *gtime.Time `json:"deleted_at"  orm:"deleted_at"`
}

func flowDefModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableFlowDef).Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at")
}

func loadFlowDefByID(ctx context.Context, id int64) (*FlowDefRow, error) {
	if id <= 0 {
		return nil, gerror.New("流程ID不能为空")
	}
	var row *FlowDefRow
	if err := flowDefModel(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取审批流失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("审批流不存在或已被删除")
	}
	return row, nil
}

func loadFlowDefByKey(ctx context.Context, flowKey string) (*FlowDefRow, error) {
	if strings.TrimSpace(flowKey) == "" {
		return nil, gerror.New("流程标识不能为空")
	}
	var row *FlowDefRow
	if err := flowDefModel(ctx).Where("flow_key", flowKey).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取审批流失败")
	}
	if row == nil || row.Id == 0 {
		return nil, nil
	}
	return row, nil
}

func requireTenantIdentity(ctx context.Context) (tenantId int64, userId int64, err error) {
	user := contexts.GetUser(ctx)
	if user == nil {
		return 0, 0, gerror.New("当前身份无效，请重新登录")
	}
	if user.TenantId <= 0 {
		return 0, 0, gerror.New("当前身份缺少租户信息，无法访问审批中心")
	}
	if user.Id <= 0 {
		return 0, 0, gerror.New("当前身份缺少成员信息，无法访问审批中心")
	}
	return user.TenantId, user.Id, nil
}

func actorFromCtx(ctx context.Context, admin bool) gflowservice.Actor {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gflowservice.Actor{WorkflowAdmin: admin}
	}
	name := user.RealName
	if name == "" {
		name = user.Username
	}
	return gflowservice.Actor{
		UserID:        strconv.FormatInt(user.Id, 10),
		UserName:      name,
		TenantID:      strconv.FormatInt(user.TenantId, 10),
		WorkflowAdmin: admin,
	}
}

func systemTenantCtx(tenantId int64, purpose string) context.Context {
	return contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tenantId, purpose))
}

func isTenantAdmin(ctx context.Context) bool {
	key := contexts.GetRoleKey(ctx)
	switch key {
	case "tenant", "super", "manage", "admin":
		return true
	}
	return false
}

func requireApprovalModule(ctx context.Context) error {
	return addons.RequireModuleEnabled(ctx, "approval")
}

func requireTenantAdmin(ctx context.Context) (int64, int64, error) {
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return 0, 0, err
	}
	if !isTenantAdmin(ctx) {
		return 0, 0, gerror.New("无权访问：仅租户管理员可操作")
	}
	return tenantId, userId, nil
}

// ensureFlowDeployed 确保流程定义已以最新 DSL 部署到 gflow-engine。
func ensureFlowDeployed(ctx context.Context, def *FlowDefRow) error {
	if def == nil {
		return gerror.New("审批流不存在")
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return err
	}
	if err := engine.ValidateDSL(def.DslJson); err != nil {
		return gerror.Wrap(err, "审批流 DSL 非法")
	}
	tenantStr := strconv.FormatInt(def.TenantId, 10)
	userStr := strconv.FormatInt(def.UpdatedBy, 10)
	if userStr == "0" {
		userStr = strconv.FormatInt(def.CreatedBy, 10)
	}
	if userStr == "0" {
		userStr = "1"
	}
	actor := gflowservice.Actor{
		UserID:        userStr,
		UserName:      "system",
		TenantID:      tenantStr,
		WorkflowAdmin: true,
	}
	mgr := e.WF.GetProcessService()
	existing, _ := mgr.GetByKey(ctx, tenantStr, def.FlowKey)
	if existing != nil && existing.Status == string(enums.ProcessStatusActive) && existing.DefinitionJSON == def.DslJson {
		if def.Id > 0 && existing.Version > 0 && existing.Version != int32(def.Version) {
			_, _ = flowDefModel(ctx).Where("id", def.Id).Data(g.Map{"version": existing.Version, "updated_at": gtime.Now()}).Update()
		}
		return nil
	}
	var category, description *string
	if def.Category != "" {
		category = &def.Category
	}
	if def.Description != "" {
		description = &def.Description
	}
	proc := &gflowmodel.WfProcess{
		ProcessKey:     def.FlowKey,
		Name:           def.Name,
		Category:       category,
		Description:    description,
		DefinitionJSON: def.DslJson,
		Status:         string(enums.ProcessStatusActive),
		TenantID:       tenantStr,
		CreatedBy:      userStr,
	}
	deployed, err := mgr.Deploy(ctx, actor, proc, true)
	if err != nil {
		return gerror.Wrap(err, "部署审批流到引擎失败")
	}
	if def.Id > 0 && deployed != nil && deployed.Version > 0 && deployed.Version != int32(def.Version) {
		_, _ = flowDefModel(ctx).Where("id", def.Id).Data(g.Map{"version": deployed.Version, "updated_at": gtime.Now()}).Update()
	}
	return nil
}

// extractFlowBizType 从流程定义 advanced_json 提取绑定的外部业务类型（未绑定返回空串）。
// 兼容两种存储格式：标准 bizBinding.bizType 与历史种子使用的顶层 bizType。
func extractFlowBizType(row *FlowDefRow) string {
	if row == nil || strings.TrimSpace(row.AdvancedJson) == "" || strings.TrimSpace(row.AdvancedJson) == "{}" {
		return ""
	}
	var adv engine.AdvancedConfig
	if err := json.Unmarshal([]byte(row.AdvancedJson), &adv); err != nil {
		return ""
	}
	if adv.BizBinding != nil && strings.TrimSpace(adv.BizBinding.BizType) != "" {
		return strings.TrimSpace(adv.BizBinding.BizType)
	}
	var legacy struct {
		BizType string `json:"bizType"`
	}
	if err := json.Unmarshal([]byte(row.AdvancedJson), &legacy); err != nil {
		return ""
	}
	return strings.TrimSpace(legacy.BizType)
}

// mapEngineStatusToBiz 将 gflow-engine 实例状态映射为业务台账状态。
func mapEngineStatusToBiz(engineStatus string) string {
	switch strings.ToLower(strings.TrimSpace(engineStatus)) {
	case string(enums.InstanceStatusCompleted):
		return consts.InstanceStatusApproved
	case string(enums.InstanceStatusTerminated):
		return consts.InstanceStatusRejected
	case string(enums.InstanceStatusCancelled):
		return consts.InstanceStatusCanceled
	case string(enums.InstanceStatusActive), string(enums.InstanceStatusSuspended):
		return consts.InstanceStatusActive
	default:
		return ""
	}
}

// retireFlowKey 停用引擎侧流程定义（不存在时静默忽略）。
func retireFlowKey(ctx context.Context, tenantId int64, flowKey, operatorId string) error {
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return err
	}
	tenantStr := strconv.FormatInt(tenantId, 10)
	actor := gflowservice.Actor{UserID: operatorId, UserName: "system", TenantID: tenantStr, WorkflowAdmin: true}
	if actor.UserID == "" || actor.UserID == "0" {
		actor.UserID = "1"
	}
	mgr := e.WF.GetProcessService()
	existing, err := mgr.GetByKey(ctx, tenantStr, flowKey)
	if err != nil || existing == nil {
		return nil
	}
	if existing.Status == string(enums.ProcessStatusRetired) {
		return nil
	}
	if err = mgr.Retire(ctx, actor, existing.ID); err != nil && !strings.Contains(strings.ToLower(err.Error()), "not found") {
		return gerror.Wrap(err, "停用引擎流程定义失败")
	}
	return nil
}

// memberDirectory 租户成员基础信息（用于头像/姓名/名称解析）。
type memberInfo struct {
	Id       int64  `json:"id" orm:"id"`
	RealName string `json:"real_name" orm:"real_name"`
	Username string `json:"username" orm:"username"`
	Avatar   string `json:"avatar" orm:"avatar"`
	RoleId   int64  `json:"role_id" orm:"role_id"`
	DeptId   int64  `json:"dept_id" orm:"dept_id"`
}

func (m memberInfo) displayName() string {
	if strings.TrimSpace(m.RealName) != "" {
		return m.RealName
	}
	return m.Username
}

func loadMemberMap(ctx context.Context, tenantId int64, ids []string) map[string]*memberInfo {
	out := map[string]*memberInfo{}
	idInts := make([]int64, 0, len(ids))
	for _, id := range ids {
		v, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64)
		if err == nil && v > 0 {
			idInts = append(idInts, v)
		}
	}
	if len(idInts) == 0 {
		return out
	}
	tctx := systemTenantCtx(tenantId, "approval-member-directory")
	var rows []*memberInfo
	if err := handler.Model(g.DB().Model("hg_admin_member").Ctx(tctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).WhereIn("id", idInts).WhereNull("deleted_at").
		Fields("id,real_name,username,avatar,role_id,dept_id").Scan(&rows); err != nil {
		g.Log().Warningf(ctx, "读取审批成员信息失败: %v", err)
		return out
	}
	for _, row := range rows {
		out[strconv.FormatInt(row.Id, 10)] = row
	}
	return out
}

func gtimeFromPtr(t *time.Time) *gtime.Time {
	if t == nil {
		return nil
	}
	return gtime.New(t)
}
