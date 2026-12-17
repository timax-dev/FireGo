package sys

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/hgorm/handler"
)

type sSysForm struct{}

func NewSysForm() *sSysForm { return &sSysForm{} }

func init() {
	service.RegisterSysForm(NewSysForm())
}

func formDefModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableFormDef).Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at")
}

func toFormModel(row *FormDefRow) *sysin.FormListModel {
	if row == nil {
		return nil
	}
	return &sysin.FormListModel{
		Id:          row.Id,
		FormKey:     row.FormKey,
		Name:        row.Name,
		Category:    row.Category,
		Description: row.Description,
		SchemaJson:  row.SchemaJson,
		Status:      row.Status,
		Sort:        row.Sort,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func loadFormDefByID(ctx context.Context, id int64) (*FormDefRow, error) {
	if id <= 0 {
		return nil, gerror.New("表单ID不能为空")
	}
	var row *FormDefRow
	if err := formDefModel(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取表单模板失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("表单模板不存在或已被删除")
	}
	return row, nil
}

func loadFormDefByKey(ctx context.Context, formKey string) (*FormDefRow, error) {
	formKey = strings.TrimSpace(formKey)
	if formKey == "" {
		return nil, nil
	}
	var row *FormDefRow
	if err := formDefModel(ctx).Where("form_key", formKey).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取表单模板失败")
	}
	if row == nil || row.Id == 0 {
		return nil, nil
	}
	return row, nil
}

func validateFormSchema(schemaJSON string) (string, error) {
	trimmed := strings.TrimSpace(schemaJSON)
	if trimmed == "" {
		return "[]", nil
	}
	var fields []map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &fields); err != nil {
		return "", gerror.New("表单 Schema 必须是 JSON 数组")
	}
	seen := map[string]bool{}
	for i, f := range fields {
		name := strings.TrimSpace(fmt.Sprintf("%v", f["name"]))
		if name == "" || name == "<nil>" {
			return "", gerror.Newf("表单 Schema 第 %d 个字段缺少 name", i+1)
		}
		if seen[name] {
			return "", gerror.Newf("表单 Schema 字段名重复：%s", name)
		}
		seen[name] = true
		typ := strings.TrimSpace(fmt.Sprintf("%v", f["type"]))
		switch typ {
		case "input", "textarea", "number", "money", "select", "radio", "checkbox",
			"date", "daterange", "switch", "phone", "file", "image", "user",
			"dept", "subtable", "divider", "alert":
		default:
			return "", gerror.Newf("表单字段「%s」类型不合法：%s", name, typ)
		}
	}
	raw, err := json.Marshal(fields)
	if err != nil {
		return "", gerror.Wrap(err, "序列化表单 Schema 失败")
	}
	return string(raw), nil
}

func (s *sSysForm) List(ctx context.Context, in *sysin.FormListInp) (list []*sysin.FormListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil {
		in = &sysin.FormListInp{}
	}
	mod := formDefModel(ctx)
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("(form_key LIKE ? OR name LIKE ?)", like, like)
	}
	if in.Status > 0 {
		mod = mod.Where("status", in.Status)
	}
	if in.Category != "" {
		mod = mod.Where("category", in.Category)
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	var rows []*FormDefRow
	if err = mod.Page(page, perPage).OrderAsc("sort").OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "读取表单模板列表失败")
		return
	}
	list = make([]*sysin.FormListModel, 0, len(rows))
	for _, row := range rows {
		list = append(list, toFormModel(row))
	}
	return
}

func (s *sSysForm) View(ctx context.Context, in *sysin.FormViewInp) (res *sysin.FormListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("表单ID不能为空")
	}
	row, err := loadFormDefByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	return toFormModel(row), nil
}

func (s *sSysForm) Edit(ctx context.Context, in *sysin.FormEditInp) (err error) {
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
	in.FormKey = strings.TrimSpace(in.FormKey)
	in.Name = strings.TrimSpace(in.Name)
	if in.FormKey == "" {
		return gerror.New("表单标识不能为空")
	}
	if in.Name == "" {
		return gerror.New("表单名称不能为空")
	}
	if in.Status == 0 {
		in.Status = consts.FlowStatusEnabled
	}
	if in.Status != consts.FlowStatusEnabled && in.Status != consts.FlowStatusDisabled {
		return gerror.Newf("表单状态不合法：%d", in.Status)
	}
	schema, serr := validateFormSchema(in.SchemaJson)
	if serr != nil {
		return serr
	}
	cols := g.Map{
		"form_key":    in.FormKey,
		"name":        in.Name,
		"category":    in.Category,
		"description": in.Description,
		"schema_json": schema,
		"status":      in.Status,
		"sort":        in.Sort,
		"updated_by":  userId,
		"updated_at":  gtime.Now(),
	}
	if in.Id > 0 {
		if _, lerr := loadFormDefByID(ctx, in.Id); lerr != nil {
			return lerr
		}
		dup, derr := formDefModel(ctx).Where("form_key", in.FormKey).WhereNot("id", in.Id).Count()
		if derr != nil {
			return gerror.Wrap(derr, "校验表单标识失败")
		}
		if dup > 0 {
			return gerror.New("表单标识已存在")
		}
		if _, eerr := formDefModel(ctx).Where("id", in.Id).Data(cols).Update(); eerr != nil {
			return gerror.Wrap(eerr, "更新表单模板失败")
		}
		return nil
	}
	dup, derr := formDefModel(ctx).Where("form_key", in.FormKey).Count()
	if derr != nil {
		return gerror.Wrap(derr, "校验表单标识失败")
	}
	if dup > 0 {
		return gerror.New("表单标识已存在")
	}
	cols["tenant_id"] = tenantId
	cols["created_by"] = userId
	cols["created_at"] = gtime.Now()
	if _, err = formDefModel(ctx).Data(cols).Insert(); err != nil {
		return gerror.Wrap(err, "创建表单模板失败")
	}
	return nil
}

func (s *sSysForm) Status(ctx context.Context, in *sysin.FormStatusInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("表单ID不能为空")
	}
	if in.Status != consts.FlowStatusEnabled && in.Status != consts.FlowStatusDisabled {
		return gerror.Newf("表单状态不合法：%d", in.Status)
	}
	if _, err = formDefModel(ctx).Where("id", in.Id).Data(g.Map{
		"status": in.Status, "updated_by": userId, "updated_at": gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新表单状态失败")
	}
	return nil
}

func (s *sSysForm) Delete(ctx context.Context, in *sysin.FormDeleteInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("表单ID不能为空")
	}
	row, err := loadFormDefByID(ctx, in.Id)
	if err != nil {
		return err
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	referenced, rerr := e.WF.GetProcessService().IsFormReferenced(ctx, fmt.Sprintf("%d", tenantId), row.FormKey)
	if rerr != nil {
		return gerror.Wrap(rerr, "检查表单引用失败")
	}
	if referenced {
		return gerror.Newf("表单「%s」正被生效中的流程引用，无法删除", row.FormKey)
	}
	if defCnt, cerr := flowDefModel(ctx).Where("form_id", row.Id).Count(); cerr == nil && defCnt > 0 {
		return gerror.Newf("表单「%s」正被审批流定义引用，无法删除", row.FormKey)
	}
	now := gtime.Now()
	if _, err = formDefModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now, "updated_by": userId, "updated_at": now,
	}).Update(); err != nil {
		return gerror.Wrap(err, "删除表单模板失败")
	}
	return nil
}

func (s *sSysForm) Copy(ctx context.Context, in *sysin.FormCopyInp) (res *sysin.FormListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("表单ID不能为空")
	}
	row, err := loadFormDefByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	newKey := strings.TrimSpace(in.FormKey)
	if newKey == "" {
		newKey = fmt.Sprintf("%s_copy_%d", row.FormKey, time.Now().Unix())
	}
	newName := strings.TrimSpace(in.Name)
	if newName == "" {
		newName = row.Name + " 副本"
	}
	dup, derr := formDefModel(ctx).Where("form_key", newKey).Count()
	if derr != nil {
		return nil, gerror.Wrap(derr, "校验表单标识失败")
	}
	if dup > 0 {
		return nil, gerror.New("表单标识已存在")
	}
	now := gtime.Now()
	id, ierr := formDefModel(ctx).Data(g.Map{
		"tenant_id": tenantId, "form_key": newKey, "name": newName, "category": row.Category,
		"description": row.Description, "schema_json": row.SchemaJson, "status": consts.FlowStatusEnabled,
		"sort": row.Sort, "created_by": userId, "updated_by": userId, "created_at": now, "updated_at": now,
	}).InsertAndGetId()
	if ierr != nil {
		return nil, gerror.Wrap(ierr, "复制表单模板失败")
	}
	created, err := loadFormDefByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toFormModel(created), nil
}

func (s *sSysForm) Options(ctx context.Context) (res *sysin.FormOptionsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	var rows []*FormDefRow
	if err = formDefModel(ctx).Where("status", consts.FlowStatusEnabled).OrderAsc("sort").OrderDesc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取表单模板选项失败")
	}
	res = &sysin.FormOptionsModel{List: make([]*sysin.FormListModel, 0, len(rows))}
	for _, row := range rows {
		res.List = append(res.List, toFormModel(row))
	}
	return
}

func (s *sSysForm) Export(ctx context.Context, in *sysin.FormViewInp) (res *sysin.FormExportModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("表单ID不能为空")
	}
	row, err := loadFormDefByID(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	return &sysin.FormExportModel{
		FormKey: row.FormKey, Name: row.Name, Category: row.Category,
		Description: row.Description, SchemaJson: row.SchemaJson,
	}, nil
}

func (s *sSysForm) Import(ctx context.Context, in *sysin.FormImportInp) (res *sysin.FormListModel, err error) {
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
	var payload sysin.FormExportModel
	if jerr := json.Unmarshal([]byte(in.Data), &payload); jerr != nil {
		return nil, gerror.New("导入数据不是合法 JSON")
	}
	payload.FormKey = strings.TrimSpace(payload.FormKey)
	payload.Name = strings.TrimSpace(payload.Name)
	if payload.FormKey == "" || payload.Name == "" {
		return nil, gerror.New("导入数据缺少 formKey 或 name")
	}
	schema, serr := validateFormSchema(payload.SchemaJson)
	if serr != nil {
		return nil, serr
	}
	existing, lerr := loadFormDefByKey(ctx, payload.FormKey)
	if lerr != nil {
		return nil, lerr
	}
	now := gtime.Now()
	if existing != nil {
		if _, uerr := formDefModel(ctx).Where("id", existing.Id).Data(g.Map{
			"name": payload.Name, "category": payload.Category, "description": payload.Description,
			"schema_json": schema, "updated_by": userId, "updated_at": now,
		}).Update(); uerr != nil {
			return nil, gerror.Wrap(uerr, "导入更新表单模板失败")
		}
		updated, _ := loadFormDefByID(ctx, existing.Id)
		return toFormModel(updated), nil
	}
	id, ierr := formDefModel(ctx).Data(g.Map{
		"tenant_id": tenantId, "form_key": payload.FormKey, "name": payload.Name,
		"category": payload.Category, "description": payload.Description, "schema_json": schema,
		"status": consts.FlowStatusEnabled, "created_by": userId, "updated_by": userId,
		"created_at": now, "updated_at": now,
	}).InsertAndGetId()
	if ierr != nil {
		return nil, gerror.Wrap(ierr, "导入表单模板失败")
	}
	created, _ := loadFormDefByID(ctx, id)
	return toFormModel(created), nil
}
