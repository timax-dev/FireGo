package sys

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/hgorm/handler"
)

type sSysDelegate struct{}

func NewSysDelegate() *sSysDelegate { return &sSysDelegate{} }

func init() {
	service.RegisterSysDelegate(NewSysDelegate())
}

type DelegateRuleRow struct {
	Id               int64       `json:"id"                orm:"id"`
	TenantId         int64       `json:"tenant_id"         orm:"tenant_id"`
	DelegatorId      int64       `json:"delegator_id"      orm:"delegator_id"`
	DelegateeId      int64       `json:"delegatee_id"      orm:"delegatee_id"`
	StartTime        *gtime.Time `json:"start_time"        orm:"start_time"`
	EndTime          *gtime.Time `json:"end_time"          orm:"end_time"`
	TransferExisting int         `json:"transfer_existing" orm:"transfer_existing"`
	Source           string      `json:"source"            orm:"source"`
	Status           int         `json:"status"            orm:"status"`
	Remark           string      `json:"remark"            orm:"remark"`
	CreatedAt        *gtime.Time `json:"created_at"        orm:"created_at"`
	UpdatedAt        *gtime.Time `json:"updated_at"        orm:"updated_at"`
	DeletedAt        *gtime.Time `json:"deleted_at"        orm:"deleted_at"`
}

func delegateModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableDelegate).Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at")
}

func loadDelegateByID(ctx context.Context, id int64) (*DelegateRuleRow, error) {
	if id <= 0 {
		return nil, gerror.New("规则ID不能为空")
	}
	var row *DelegateRuleRow
	if err := delegateModel(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取离岗代审规则失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("离岗代审规则不存在或已删除")
	}
	return row, nil
}

func toDelegateListModel(row *DelegateRuleRow, members map[string]*memberInfo) *sysin.DelegateListModel {
	if row == nil {
		return nil
	}
	model := &sysin.DelegateListModel{
		Id: row.Id, DelegatorId: row.DelegatorId, DelegateeId: row.DelegateeId,
		StartTime: row.StartTime, EndTime: row.EndTime,
		TransferExisting: row.TransferExisting == 1, Source: row.Source,
		Status: row.Status, Remark: row.Remark, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if m, ok := members[strconv.FormatInt(row.DelegatorId, 10)]; ok {
		model.DelegatorName = m.displayName()
	}
	if m, ok := members[strconv.FormatInt(row.DelegateeId, 10)]; ok {
		model.DelegateeName = m.displayName()
	}
	return model
}

func (s *sSysDelegate) List(ctx context.Context, in *sysin.DelegateListInp) (list []*sysin.DelegateListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.DelegateListInp{}
	}
	mod := delegateModel(ctx)
	if in.Status > 0 {
		mod = mod.Where("status", in.Status)
	}
	if in.OnlyMine {
		mod = mod.Where("delegator_id", userId)
	} else if !isTenantAdmin(ctx) {
		mod = mod.Where("(delegator_id = ? OR delegatee_id = ?)", userId, userId)
	}
	if kw := strings.TrimSpace(in.Keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("remark LIKE ?", like)
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	var rows []*DelegateRuleRow
	if err = mod.Page(page, perPage).OrderDesc("id").ScanAndCount(&rows, &totalCount, false); err != nil {
		return nil, 0, gerror.Wrap(err, "读取离岗代审规则列表失败")
	}
	ids := make([]string, 0, len(rows)*2)
	for _, row := range rows {
		ids = append(ids, strconv.FormatInt(row.DelegatorId, 10), strconv.FormatInt(row.DelegateeId, 10))
	}
	members := loadMemberMap(ctx, tenantId, ids)
	list = make([]*sysin.DelegateListModel, 0, len(rows))
	for _, row := range rows {
		list = append(list, toDelegateListModel(row, members))
	}
	return list, totalCount, nil
}

func normalizeGTime(t *gtime.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	tt := t.Time
	return &tt
}

// validateOverlap 校验同一委托人/代理人时段重叠冲突与串联代理。
func validateOverlap(ctx context.Context, tenantId, delegatorId, delegateeId, excludeId int64, start time.Time, end *time.Time) error {
	check := func(column string, id int64, label string) error {
		mod := delegateModel(ctx).Where("tenant_id", tenantId).
			Where("status", consts.DelegateStatusActive).
			Where(column, id)
		if excludeId > 0 {
			mod = mod.WhereNot("id", excludeId)
		}
		// 时间段重叠：existing.start < newEnd（若 newEnd 非空）且 (existing.end IS NULL OR existing.end > newStart)
		if end != nil {
			mod = mod.Where("start_time < ?", *end)
		}
		mod = mod.Where("(end_time IS NULL OR end_time > ?)", start)
		cnt, err := mod.Count()
		if err != nil {
			return gerror.Wrap(err, "校验离岗代审时段冲突失败")
		}
		if cnt > 0 {
			return gerror.Newf("%s在该时段已存在生效中的离岗代审规则", label)
		}
		return nil
	}
	if err := check("delegator_id", delegatorId, "委托人"); err != nil {
		return err
	}
	// 禁止串联代理：代理人同期不能再委托给他人
	if err := check("delegator_id", delegateeId, "代理人"); err != nil {
		return gerror.New("禁止串联代理：代理人在同一时段不能同时作为委托人")
	}
	// 禁止串联代理：委托人同期不能已经被委托给他人（A→B 存在时不能再建 B→C）
	mod := delegateModel(ctx).Where("tenant_id", tenantId).
		Where("status", consts.DelegateStatusActive).
		Where("delegatee_id", delegatorId)
	if excludeId > 0 {
		mod = mod.WhereNot("id", excludeId)
	}
	if end != nil {
		mod = mod.Where("start_time < ?", *end)
	}
	mod = mod.Where("(end_time IS NULL OR end_time > ?)", start)
	cnt, err := mod.Count()
	if err != nil {
		return gerror.Wrap(err, "校验串联代理失败")
	}
	if cnt > 0 {
		return gerror.New("禁止串联代理：委托人在该时段已被委托给他人")
	}
	return nil
}

func (s *sSysDelegate) Edit(ctx context.Context, in *sysin.DelegateEditInp) (id int64, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return 0, gerror.New("参数不能为空")
	}
	if in.DelegateeId <= 0 {
		return 0, gerror.New("代理人不能为空")
	}
	delegatorId := in.DelegatorId
	if !isTenantAdmin(ctx) {
		if delegatorId > 0 && delegatorId != userId {
			return 0, gerror.New("仅租户管理员可为他人配置离岗代审规则")
		}
		delegatorId = userId
	} else if delegatorId <= 0 {
		delegatorId = userId
	}
	if delegatorId == in.DelegateeId {
		return 0, gerror.New("不能选择本人作为代理人")
	}
	if err = ensureMemberActiveInTenant(ctx, tenantId, delegatorId); err != nil {
		return 0, gerror.New("委托人必须是当前租户启用成员")
	}
	if err = ensureMemberActiveInTenant(ctx, tenantId, in.DelegateeId); err != nil {
		return 0, err
	}
	now := time.Now()
	start := now
	if in.StartTime != nil && !in.StartTime.IsZero() {
		start = in.StartTime.Time
	}
	var end *time.Time
	if in.EndTime != nil && !in.EndTime.IsZero() {
		et := in.EndTime.Time
		if !et.After(start) {
			return 0, gerror.New("结束时间必须晚于开始时间")
		}
		end = &et
	}
	if err = validateOverlap(ctx, tenantId, delegatorId, in.DelegateeId, in.Id, start, end); err != nil {
		return 0, err
	}
	transferExisting := 0
	if in.TransferExisting {
		transferExisting = 1
	}
	data := g.Map{
		"tenant_id": tenantId, "delegator_id": delegatorId, "delegatee_id": in.DelegateeId,
		"start_time": start, "end_time": end, "transfer_existing": transferExisting,
		"status": consts.DelegateStatusActive, "remark": in.Remark, "updated_at": gtime.Now(),
	}
	if in.Id > 0 {
		row, lerr := loadDelegateByID(ctx, in.Id)
		if lerr != nil {
			return 0, lerr
		}
		if row.DelegatorId != userId && !isTenantAdmin(ctx) {
			return 0, gerror.New("仅委托人本人或租户管理员可编辑该规则")
		}
		if _, uerr := delegateModel(ctx).Where("id", in.Id).Data(data).Update(); uerr != nil {
			return 0, gerror.Wrap(uerr, "更新离岗代审规则失败")
		}
		id = in.Id
	} else {
		data["source"] = "self"
		data["created_at"] = gtime.Now()
		id, err = delegateModel(ctx).Data(data).InsertAndGetId()
		if err != nil {
			return 0, gerror.Wrap(err, "创建离岗代审规则失败")
		}
	}
	if in.TransferExisting {
		_, _ = s.transferExistingByRule(ctx, tenantId, delegatorId, in.DelegateeId)
	}
	return id, nil
}

func (s *sSysDelegate) transferExistingByRule(ctx context.Context, tenantId, delegatorId, delegateeId int64) (int, error) {
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return 0, eerr
	}
	tenantStr := strconv.FormatInt(tenantId, 10)
	delegatorStr := strconv.FormatInt(delegatorId, 10)
	delegateeStr := strconv.FormatInt(delegateeId, 10)
	actor := actorFromCtx(ctx, false)
	actor.TenantID = tenantStr
	if actor.UserID == "" {
		actor.UserID = strconv.FormatInt(contextsUserID(ctx), 10)
	}
	ts := e.WF.GetTaskService()
	all := make([]*gflowmodel.WfTask, 0)
	for page := 1; page <= 25; page++ {
		tasks, total, lerr := ts.GetTaskList(ctx, gflowservice.Actor{UserID: actor.UserID, TenantID: tenantStr, WorkflowAdmin: true}, &dto.TaskQuery{
			Assignee:  delegatorStr,
			TaskTypes: []string{constants.TaskTypeUserTask},
			PageRequest: dto.PageRequest{
				Page: page, PageSize: 200,
				Status: []string{string(enums.TaskStatusActive)},
			},
		})
		if lerr != nil {
			return 0, gerror.Wrap(lerr, "查询存量待办失败")
		}
		all = append(all, tasks...)
		if int64(len(all)) >= total || len(tasks) == 0 {
			break
		}
	}
	transferActor := gflowservice.Actor{
		UserID: delegatorStr, UserName: "system", TenantID: tenantStr, WorkflowAdmin: true,
	}
	count := 0
	for _, task := range all {
		if task == nil || task.TaskType != constants.TaskTypeUserTask {
			continue
		}
		if task.Assignee == nil || strings.TrimSpace(*task.Assignee) != delegatorStr {
			continue
		}
		if task.Status != string(enums.TaskStatusActive) {
			continue
		}
		if task.Variables != nil && strings.Contains(*task.Variables, "[离岗代审]") {
			continue
		}
		if terr := ts.Transfer(ctx, transferActor, task.ID, delegateeStr, "[离岗代审] 存量待办转交"); terr != nil {
			if _, rerr := ts.Reassign(ctx, transferActor, task.ID, delegateeStr, "[离岗代审] 存量待办转交"); rerr != nil {
				g.Log().Warningf(ctx, "离岗代审存量转交失败 task=%s transferErr=%v reassignErr=%v", task.ID, terr, rerr)
				continue
			}
		}
		count++
	}
	if count > 0 {
		_ = engine.NotifyUsers(ctx, tenantId, []int64{delegateeId}, "离岗代审转交通知",
			"您已接收离岗代审存量待办任务", "approval_delegate")
	}
	return count, nil
}

func contextsUserID(ctx context.Context) int64 {
	tenantId, userId, _ := requireTenantIdentity(ctx)
	_ = tenantId
	return userId
}

func (s *sSysDelegate) TransferExisting(ctx context.Context, in *sysin.DelegateActionInp) (res *sysin.DelegateTransferResult, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("规则ID不能为空")
	}
	row, lerr := loadDelegateByID(ctx, in.Id)
	if lerr != nil {
		return nil, lerr
	}
	if row.DelegatorId != userId && !isTenantAdmin(ctx) {
		return nil, gerror.New("仅委托人本人或租户管理员可操作")
	}
	if row.Status != consts.DelegateStatusActive {
		return nil, gerror.New("规则已结束，无法补转存量")
	}
	if row.DelegatorId == row.DelegateeId {
		return nil, gerror.New("规则代理关系非法")
	}
	count, terr := s.transferExistingByRule(ctx, tenantId, row.DelegatorId, row.DelegateeId)
	if terr != nil {
		return nil, terr
	}
	return &sysin.DelegateTransferResult{Transferred: count}, nil
}

func (s *sSysDelegate) Finish(ctx context.Context, in *sysin.DelegateActionInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("规则ID不能为空")
	}
	row, lerr := loadDelegateByID(ctx, in.Id)
	if lerr != nil {
		return lerr
	}
	if row.DelegatorId != userId && !isTenantAdmin(ctx) {
		return gerror.New("仅委托人本人或租户管理员可操作")
	}
	if _, uerr := delegateModel(ctx).Where("id", in.Id).Data(g.Map{
		"status": consts.DelegateStatusEnded, "updated_at": gtime.Now(),
	}).Update(); uerr != nil {
		return gerror.Wrap(uerr, "结束离岗代审规则失败")
	}
	return nil
}

func (s *sSysDelegate) Delete(ctx context.Context, in *sysin.DelegateActionInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("规则ID不能为空")
	}
	row, lerr := loadDelegateByID(ctx, in.Id)
	if lerr != nil {
		return lerr
	}
	if row.DelegatorId != userId && !isTenantAdmin(ctx) {
		return gerror.New("仅委托人本人或租户管理员可操作")
	}
	now := gtime.Now()
	if _, uerr := delegateModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now, "updated_at": now,
	}).Update(); uerr != nil {
		return gerror.Wrap(uerr, "删除离岗代审规则失败")
	}
	return nil
}
