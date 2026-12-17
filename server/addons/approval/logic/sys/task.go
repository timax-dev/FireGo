package sys

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"
	"github.com/rulego/gflow-engine/types/constants"
	"github.com/rulego/gflow-engine/types/dto"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
	"hotgo/internal/library/hgorm/handler"
)

type sSysTask struct{}

func NewSysTask() *sSysTask { return &sSysTask{} }

func init() {
	service.RegisterSysTask(NewSysTask())
}

func (s *sSysTask) Todo(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return
	}
	actor := actorFromCtx(ctx, false)
	tenantStr := strconv.FormatInt(tenantId, 10)
	roleIds, _ := e.WF.GetIdentityService().GetRoleIDsByUserID(ctx, tenantStr, actor.UserID)
	deptIds, _ := e.WF.GetIdentityService().GetDepartmentIDsByUserID(ctx, tenantStr, actor.UserID)
	page, perPage := normalizePage(in)
	keyword := ""
	if in != nil {
		keyword = strings.TrimSpace(in.Keyword)
	}
	ts := e.WF.GetTaskService()
	q := &dto.TaskQuery{
		PageRequest: dto.PageRequest{
			Page:     1,
			PageSize: 500,
			Keyword:  keyword,
			Status:   []string{"pending", "active", "created", "assigned"},
		},
		Assignee:  actor.UserID,
		TaskTypes: []string{constants.TaskTypeUserTask},
	}
	tasks, _, err := ts.GetTaskList(ctx, actor, q)
	if err != nil {
		return nil, 0, gerror.Wrap(err, "查询我的待办失败")
	}
	// 候选池待办（角色/部门/个人候选，assignee 为空）：引擎候选过滤与 assignee 过滤互斥，合并去重后统一排序分页。
	merged := make([]*gflowmodel.WfTask, 0, len(tasks))
	seen := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		if t != nil && !seen[t.ID] {
			seen[t.ID] = true
			merged = append(merged, t)
		}
	}
	if len(roleIds) > 0 || len(deptIds) > 0 || actor.UserID != "" {
		candQuery := &dto.TaskQuery{
			PageRequest: dto.PageRequest{
				Page:     1,
				PageSize: 500,
				Keyword:  keyword,
				Status:   []string{"pending"},
			},
			CandidateUser:    actor.UserID,
			CandidateRoleIDs: roleIds,
			CandidateDeptIDs: deptIds,
			TaskTypes:        []string{constants.TaskTypeUserTask},
		}
		candTasks, _, cerr := ts.GetTaskList(ctx, actor, candQuery)
		if cerr == nil {
			for _, t := range candTasks {
				if t != nil && !seen[t.ID] {
					seen[t.ID] = true
					merged = append(merged, t)
				}
			}
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if !merged[i].CreatedAt.Equal(merged[j].CreatedAt) {
			return merged[i].CreatedAt.After(merged[j].CreatedAt)
		}
		return merged[i].ID > merged[j].ID
	})
	totalCount = len(merged)
	start := (page - 1) * perPage
	if start >= totalCount {
		return []*sysin.TaskListModel{}, totalCount, nil
	}
	end := start + perPage
	if end > totalCount {
		end = totalCount
	}
	list = enrichTasks(ctx, tenantId, merged[start:end])
	return list, totalCount, nil
}

func (s *sSysTask) Done(ctx context.Context, in *sysin.TaskListInp) (list []*sysin.TaskListModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return
	}
	actor := actorFromCtx(ctx, false)
	page, perPage := normalizePage(in)
	keyword := ""
	if in != nil {
		keyword = strings.TrimSpace(in.Keyword)
	}
	q := &dto.TaskQuery{
		PageRequest: dto.PageRequest{
			Page:     page,
			PageSize: perPage,
			Keyword:  keyword,
			Status:   []string{"completed", "returned", "withdrawn", "terminated"},
		},
		QueryHistory: true,
		Assignee:     actor.UserID,
		TaskTypes:    []string{constants.TaskTypeUserTask},
	}
	tasks, total, err := e.WF.GetTaskService().GetTaskList(ctx, actor, q)
	if err != nil {
		return nil, 0, gerror.Wrap(err, "查询我的已办失败")
	}
	list = enrichTasks(ctx, tenantId, tasks)
	return list, int(total), nil
}

// ensureTaskClaimed 对处于候选池未认领状态（status=pending 且 assignee 为空）的任务自动调用
// gflow-engine 原生 Claim（引擎内建候选人/角色/部门归属校验，非候选人 fail-closed 拒绝）。
func ensureTaskClaimed(ctx context.Context, ts gflowservice.TaskService, actor gflowservice.Actor, taskId string) error {
	task, err := ts.GetTask(ctx, actor, taskId)
	if err != nil || task == nil {
		return nil
	}
	if task.Status == string(enums.TaskStatusPending) && (task.Assignee == nil || strings.TrimSpace(*task.Assignee) == "") {
		if cerr := ts.Claim(ctx, actor, taskId); cerr != nil {
			return cerr
		}
	}
	return nil
}

func (s *sSysTask) Approve(ctx context.Context, in *sysin.TaskApproveInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return
	}
	actor := actorFromCtx(ctx, false)
	ts := e.WF.GetTaskService()
	attachTask, err := prepareTaskAttachments(ctx, e, actor, in.TaskId, in.Attachments)
	if err != nil {
		return err
	}
	if err = ensureTaskClaimed(ctx, ts, actor, in.TaskId); err != nil {
		return gerror.Wrap(err, "认领审批任务失败")
	}
	if err = ts.Approve(ctx, actor, in.TaskId, strings.TrimSpace(in.Comment), nil); err != nil {
		return gerror.Wrap(err, "审批通过失败")
	}
	if err = saveAttachmentsForTask(ctx, tenantId, userId, actor.UserName, "approve", in.TaskId, attachTask, in.Attachments); err != nil {
		return err
	}
	return nil
}

func (s *sSysTask) Reject(ctx context.Context, in *sysin.TaskRejectInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	comment := strings.TrimSpace(in.Comment)
	if comment == "" {
		return gerror.New("驳回意见不能为空")
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return
	}
	actor := actorFromCtx(ctx, false)
	ts := e.WF.GetTaskService()
	attachTask, err := prepareTaskAttachments(ctx, e, actor, in.TaskId, in.Attachments)
	if err != nil {
		return err
	}
	if err = ensureTaskClaimed(ctx, ts, actor, in.TaskId); err != nil {
		return gerror.Wrap(err, "认领审批任务失败")
	}
	if err = ts.Reject(ctx, actor, in.TaskId, comment, nil); err != nil {
		return gerror.Wrap(err, "审批驳回失败")
	}
	if err = saveAttachmentsForTask(ctx, tenantId, userId, actor.UserName, "reject", in.TaskId, attachTask, in.Attachments); err != nil {
		return err
	}
	return nil
}

func (s *sSysTask) Transfer(ctx context.Context, in *sysin.TaskTransferInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	if in.ToUserId <= 0 {
		return gerror.New("目标成员不能为空")
	}
	// 校验目标成员属于当前租户且启用（越权转办防护）。
	count, qerr := handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("id", in.ToUserId).Where("status", 1).WhereNull("deleted_at").Count()
	if qerr != nil {
		return gerror.Wrap(qerr, "校验目标成员失败")
	}
	if count <= 0 {
		return gerror.New("目标成员不属于当前租户或已停用")
	}
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return
	}
	actor := actorFromCtx(ctx, false)
	ts := e.WF.GetTaskService()
	attachTask, err := prepareTaskAttachments(ctx, e, actor, in.TaskId, in.Attachments)
	if err != nil {
		return err
	}
	if err = ensureTaskClaimed(ctx, ts, actor, in.TaskId); err != nil {
		return gerror.Wrap(err, "认领审批任务失败")
	}
	if err = ts.Transfer(ctx, actor, in.TaskId, strconv.FormatInt(in.ToUserId, 10), strings.TrimSpace(in.Reason)); err != nil {
		return gerror.Wrap(err, "转办失败")
	}
	if err = saveAttachmentsForTask(ctx, tenantId, userId, actor.UserName, "transfer", in.TaskId, attachTask, in.Attachments); err != nil {
		return err
	}
	return nil
}

func (s *sSysTask) TransferOptions(ctx context.Context) (res *sysin.TransferOptionsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	res = &sysin.TransferOptionsModel{Users: make([]*sysin.ApproverUserModel, 0)}
	var members []*memberInfo
	if err = handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at").Where("status", 1).OrderAsc("id").
		Fields("id,real_name,username,avatar,role_id,dept_id").Scan(&members); err != nil {
		return nil, gerror.Wrap(err, "读取转办成员选项失败")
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
	return res, nil
}

func normalizePage(in *sysin.TaskListInp) (page, perPage int) {
	page, perPage = 1, 20
	if in != nil {
		if in.Page > 0 {
			page = in.Page
		}
		if in.PerPage > 0 {
			perPage = in.PerPage
		}
	}
	return
}

func enrichTasks(ctx context.Context, tenantId int64, tasks []*gflowmodel.WfTask) []*sysin.TaskListModel {
	list := make([]*sysin.TaskListModel, 0, len(tasks))
	if len(tasks) == 0 {
		return list
	}
	instanceIds := make([]string, 0, len(tasks))
	assigneeIds := make([]string, 0, len(tasks))
	for _, t := range tasks {
		if t == nil {
			continue
		}
		if t.ProcessInstanceID != nil && *t.ProcessInstanceID != "" {
			instanceIds = append(instanceIds, *t.ProcessInstanceID)
		}
		if t.Assignee != nil && *t.Assignee != "" {
			assigneeIds = append(assigneeIds, *t.Assignee)
		}
	}
	sysCtx := systemTenantCtx(tenantId, "approval-task-enrich")
	records, _ := engine.FindBizRecordsByInstances(sysCtx, tenantId, instanceIds)
	recMap := make(map[string]*engine.BizRecord, len(records))
	for _, r := range records {
		recMap[r.InstanceId] = r
	}
	members := loadMemberMap(ctx, tenantId, assigneeIds)
	for _, t := range tasks {
		if t == nil {
			continue
		}
		instanceId := ""
		if t.ProcessInstanceID != nil {
			instanceId = *t.ProcessInstanceID
		}
		assignee := ""
		if t.Assignee != nil {
			assignee = *t.Assignee
		}
		assigneeName := ""
		if m, ok := members[assignee]; ok {
			assigneeName = m.displayName()
		}
		comment := ""
		if t.Comment != nil {
			comment = *t.Comment
		}
		if comment == "" {
			comment = engine.LookupTaskComment(tenantId, t.ID)
		}
		item := &sysin.TaskListModel{
			TaskId:       t.ID,
			InstanceId:   instanceId,
			NodeKey:      t.TaskDefKey,
			NodeName:     t.Name,
			TaskStatus:   t.Status,
			Assignee:     assignee,
			AssigneeName: assigneeName,
			Comment:      comment,
			CreatedAt:    gtimeFromPtr(&t.CreatedAt),
			EndedAt:      gtimeFromPtr(t.EndedAt),
		}
		if rec := recMap[instanceId]; rec != nil {
			item.BizType = rec.BizType
			item.BizId = rec.BizId
			item.BizTitle = rec.BizTitle
			item.Summary = rec.Summary
			item.FlowKey = rec.FlowKey
			item.FlowName = rec.FlowName
			item.InstanceStatus = rec.Status
			item.SubmittedAt = rec.CreatedAt
		}
		list = append(list, item)
	}
	return list
}
