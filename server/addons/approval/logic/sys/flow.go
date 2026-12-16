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
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	mainconsts "hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	mainsysin "hotgo/internal/model/input/sysin"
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
		Id:          row.Id,
		FlowKey:     row.FlowKey,
		Name:        row.Name,
		Category:    row.Category,
		Description: row.Description,
		NodesJson:   row.NodesJson,
		DslJson:     row.DslJson,
		Version:     row.Version,
		Status:      row.Status,
		Sort:        row.Sort,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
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
		mod = mod.Where("category", in.Category)
	}
	page := in.Page
	if page <= 0 {
		page = mainconsts.DefaultPage
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = mainconsts.DefaultPageSize
	}
	var rows []*FlowDefRow
	if err = mod.Page(page, perPage).OrderAsc("sort").OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "读取审批流列表失败")
		return
	}
	list = make([]*sysin.FlowListModel, 0, len(rows))
	for _, row := range rows {
		list = append(list, toFlowModel(row))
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
	res = toFlowModel(row)
	return
}

func (s *sSysFlow) Edit(ctx context.Context, in *sysin.FlowEditInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return gerror.New("参数不能为空")
	}
	in.FlowKey = strings.TrimSpace(in.FlowKey)
	in.Name = strings.TrimSpace(in.Name)
	if in.FlowKey == "" {
		return gerror.New("流程标识不能为空")
	}
	if in.Name == "" {
		return gerror.New("流程名称不能为空")
	}
	if in.Status == 0 {
		in.Status = consts.FlowStatusEnabled
	}
	if in.Status != consts.FlowStatusEnabled && in.Status != consts.FlowStatusDisabled {
		return gerror.Newf("流程状态不合法：%d", in.Status)
	}
	dsl, normalized, cerr := engine.CompileNodes(in.FlowKey, in.Name, in.Description, in.Nodes)
	if cerr != nil {
		return cerr
	}
	if verr := engine.ValidateDSL(dsl); verr != nil {
		return verr
	}
	nodesJson, merr := engine.MarshalNodes(normalized)
	if merr != nil {
		return merr
	}

	cols := g.Map{
		"flow_key":    in.FlowKey,
		"name":        in.Name,
		"category":    in.Category,
		"description": in.Description,
		"nodes_json":  nodesJson,
		"dsl_json":    dsl,
		"status":      in.Status,
		"sort":        in.Sort,
		"updated_by":  userId,
		"updated_at":  gtime.Now(),
	}
	var oldKey string
	var existingVersion int
	if in.Id > 0 {
		existing, lerr := loadFlowDefByID(ctx, in.Id)
		if lerr != nil {
			return lerr
		}
		oldKey = existing.FlowKey
		existingVersion = existing.Version
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).WhereNot("id", in.Id).Count()
		if derr != nil {
			return gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return gerror.New("流程标识已存在")
		}
	} else {
		dup, derr := flowDefModel(ctx).Where("flow_key", in.FlowKey).Count()
		if derr != nil {
			return gerror.Wrap(derr, "校验流程标识失败")
		}
		if dup > 0 {
			return gerror.New("流程标识已存在")
		}
	}

	// 启用态先向 gflow-engine 校验并部署，防止部署失败却在 hg_approval_flow_def 留下脏数据。
	if in.Status == consts.FlowStatusEnabled {
		previewRow := &FlowDefRow{
			TenantId:    tenantId,
			FlowKey:     in.FlowKey,
			Name:        in.Name,
			Category:    in.Category,
			Description: in.Description,
			NodesJson:   nodesJson,
			DslJson:     dsl,
			Status:      in.Status,
			CreatedBy:   userId,
			UpdatedBy:   userId,
		}
		if err = ensureFlowDeployed(ctx, previewRow); err != nil {
			return err
		}
	}

	var flowId int64
	if in.Id > 0 {
		cols["version"] = existingVersion + 1
		if _, err = flowDefModel(ctx).Where("id", in.Id).Data(cols).Update(); err != nil {
			return gerror.Wrap(err, "更新审批流失败")
		}
		flowId = in.Id
	} else {
		cols["tenant_id"] = tenantId
		cols["version"] = 1
		cols["created_by"] = userId
		cols["created_at"] = gtime.Now()
		flowId, err = flowDefModel(ctx).Data(cols).InsertAndGetId()
		if err != nil {
			return gerror.Wrap(err, "创建审批流失败")
		}
	}

	row, err := loadFlowDefByID(ctx, flowId)
	if err != nil {
		return err
	}
	if row.Status == consts.FlowStatusEnabled {
		_ = ensureFlowDeployed(ctx, row)
		if oldKey != "" && oldKey != row.FlowKey {
			_ = retireFlowKey(ctx, tenantId, oldKey, strconv.FormatInt(contexts.GetUserId(ctx), 10))
		}
	} else {
		_ = retireFlowKey(ctx, tenantId, row.FlowKey, strconv.FormatInt(contexts.GetUserId(ctx), 10))
	}
	return nil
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
		"status":     in.Status,
		"updated_by": userId,
		"updated_at": gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新审批流状态失败")
	}
	row.Status = in.Status
	if in.Status == consts.FlowStatusEnabled {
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
	now := gtime.Now()
	if _, err = flowDefModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now,
		"updated_by": userId,
		"updated_at": now,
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
	mod := flowDefModel(ctx).Where("status", consts.FlowStatusEnabled)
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
			FlowKey:     row.FlowKey,
			Name:        row.Name,
			Category:    row.Category,
			Description: row.Description,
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
	}
	var members []*memberInfo
	if err = handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at").Where("status", 1).OrderAsc("id").
		Fields("id,real_name,username,avatar,role_id,dept_id").Scan(&members); err != nil {
		return nil, gerror.Wrap(err, "读取审批人选项失败")
	}
	for _, m := range members {
		res.Users = append(res.Users, &sysin.ApproverUserModel{
			Id:       m.Id,
			Name:     m.displayName(),
			Username: m.Username,
			Avatar:   m.Avatar,
			RoleId:   m.RoleId,
			DeptId:   m.DeptId,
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
	return
}
