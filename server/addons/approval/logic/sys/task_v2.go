package sys

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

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
	"hotgo/internal/library/hgorm/handler"
)

func normalizeInstanceStatusForUI(status, endReason string) string {
	switch status {
	case string(enums.InstanceStatusActive), string(enums.InstanceStatusSuspended):
		return consts.InstanceStatusActive
	case string(enums.InstanceStatusCompleted):
		return consts.InstanceStatusApproved
	case string(enums.InstanceStatusDraft):
		return "draft"
	case string(enums.InstanceStatusTerminated):
		lower := strings.ToLower(endReason)
		if strings.Contains(endReason, "拒绝") || strings.Contains(lower, "reject") {
			return consts.InstanceStatusRejected
		}
		return consts.InstanceStatusCanceled
	case string(enums.InstanceStatusCancelled):
		return consts.InstanceStatusCanceled
	default:
		if strings.Contains(endReason, "拒绝") {
			return consts.InstanceStatusRejected
		}
		return status
	}
}

func parseInstanceVariables(inst *gflowmodel.WfInstance) map[string]interface{} {
	if inst == nil || inst.Variables == nil || strings.TrimSpace(*inst.Variables) == "" {
		return map[string]interface{}{}
	}
	out := map[string]interface{}{}
	_ = json.Unmarshal([]byte(*inst.Variables), &out)
	return out
}

func findMyActionableTask(ctx context.Context, e *engine.Engine, tenantStr string, actor gflowservice.Actor, instanceId string) *gflowmodel.WfTask {
	ts := e.WF.GetTaskService()
	iid := instanceId
	tasks, _, err := ts.GetTaskList(ctx, actor, &dto.TaskQuery{
		InstanceID: &iid,
		Assignee:   actor.UserID,
		TaskTypes:  []string{constants.TaskTypeUserTask},
		PageRequest: dto.PageRequest{
			Page: 1, PageSize: 50,
			Status: []string{string(enums.TaskStatusPending), string(enums.TaskStatusActive), string(enums.TaskStatusCreated), string(enums.TaskStatusAssigned)},
		},
	})
	if err == nil {
		for _, t := range tasks {
			if t != nil && t.TaskType == constants.TaskTypeUserTask {
				return t
			}
		}
	}
	roleIds, _ := e.WF.GetIdentityService().GetRoleIDsByUserID(ctx, tenantStr, actor.UserID)
	deptIds, _ := e.WF.GetIdentityService().GetDepartmentIDsByUserID(ctx, tenantStr, actor.UserID)
	cands, _, cerr := ts.GetTaskList(ctx, actor, &dto.TaskQuery{
		InstanceID: &iid,
		TaskTypes:  []string{constants.TaskTypeUserTask},
		PageRequest: dto.PageRequest{
			Page: 1, PageSize: 50,
			Status: []string{string(enums.TaskStatusPending)},
		},
		CandidateUser: actor.UserID, CandidateRoleIDs: roleIds, CandidateDeptIDs: deptIds,
	})
	if cerr == nil {
		for _, t := range cands {
			if t != nil && t.TaskType == constants.TaskTypeUserTask {
				return t
			}
		}
	}
	return nil
}

func fetchInstancesAll(ctx context.Context, e *engine.Engine, actor gflowservice.Actor, tab, keyword string) ([]*gflowmodel.WfInstance, int64, error) {
	rs := e.WF.GetRuntimeService()
	all := make([]*gflowmodel.WfInstance, 0)
	var total int64
	for page := 1; page <= 25; page++ {
		var (
			list []*gflowmodel.WfInstance
			tot  int64
			err  error
		)
		switch tab {
		case "done":
			list, tot, err = rs.GetDoneProcessInstanceList(ctx, actor, page, 200, keyword, nil, "created_at", true, "")
		case "my":
			list, tot, err = rs.GetMyApplicationsProcessInstanceList(ctx, actor, page, 200, keyword, "created_at", true, "")
		case "cc":
			list, tot, err = rs.GetCcProcessInstanceList(ctx, actor, page, 200, keyword, nil, "created_at", true)
		default:
			list, tot, err = rs.GetTodoProcessInstanceList(ctx, actor, page, 200, keyword, nil, "created_at", true)
		}
		if err != nil {
			return nil, 0, err
		}
		all = append(all, list...)
		total = tot
		if int64(len(all)) >= tot || len(list) == 0 {
			break
		}
	}
	return all, total, nil
}

func (s *sSysTask) Inbox(ctx context.Context, in *sysin.InboxInp) (list []*sysin.InboxItemModel, totalCount int, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		in = &sysin.InboxInp{}
	}
	tab := strings.ToLower(strings.TrimSpace(in.Tab))
	switch tab {
	case "todo", "done", "my", "cc":
	default:
		tab = "todo"
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, 0, eerr
	}
	actor := actorFromCtx(ctx, false)
	tenantStr := strconv.FormatInt(tenantId, 10)
	keyword := strings.TrimSpace(in.Keyword)
	instances, _, ferr := fetchInstancesAll(ctx, e, actor, tab, keyword)
	if ferr != nil {
		return nil, 0, gerror.Wrap(ferr, "查询收件箱失败")
	}
	instanceIds := make([]string, 0, len(instances))
	for _, inst := range instances {
		if inst != nil {
			instanceIds = append(instanceIds, inst.ID)
		}
	}
	sysCtx := systemTenantCtx(tenantId, "approval-inbox")
	records, _ := engine.FindBizRecordsByInstances(sysCtx, tenantId, instanceIds)
	recMap := make(map[string]*engine.BizRecord, len(records))
	for _, r := range records {
		recMap[r.InstanceId] = r
	}
	claimable := map[string]bool{}
	if tab == "todo" && len(instanceIds) > 0 {
		if ids, cerr := e.WF.GetTaskService().GetClaimableInstanceIDs(ctx, actor, instanceIds); cerr == nil {
			for _, id := range ids {
				claimable[id] = true
			}
		}
	}
	now := time.Now()
	items := make([]*sysin.InboxItemModel, 0, len(instances))
	for _, inst := range instances {
		if inst == nil {
			continue
		}
		rec := recMap[inst.ID]
		endReason := ""
		if inst.EndReason != nil {
			endReason = *inst.EndReason
		}
		status := normalizeInstanceStatusForUI(inst.Status, endReason)
		bucket := strings.ToLower(strings.TrimSpace(in.Bucket))
		if bucket != "" {
			matched := bucket == status ||
				(bucket == "completed" && status == consts.InstanceStatusApproved) ||
				(bucket == "withdrawn" && status == consts.InstanceStatusCanceled) ||
				(bucket == "approved" && status == consts.InstanceStatusApproved) ||
				(bucket == "canceled" && status == consts.InstanceStatusCanceled)
			if !matched {
				continue
			}
		}
		item := &sysin.InboxItemModel{
			InstanceId: inst.ID, BizType: consts.BizTypeApprovalForm,
			InstanceStatus: inst.Status, Status: status, EndReason: endReason,
			FormData: parseInstanceVariables(inst),
		}
		if inst.CreatedAt.IsZero() == false {
			item.CreatedAt = gtime.New(inst.CreatedAt)
		}
		if inst.UpdatedAt != nil {
			item.UpdatedAt = gtime.New(*inst.UpdatedAt)
		}
		if rec != nil {
			item.Title = rec.BizTitle
			item.BizTitle = rec.BizTitle
			item.BizType = rec.BizType
			item.BizId = rec.BizId
			item.Summary = rec.Summary
			item.FlowKey = rec.FlowKey
			item.FlowName = rec.FlowName
			item.SubmitterId = rec.SubmitterId
			item.SubmitterName = rec.SubmitterName
			item.CurrentNode = rec.CurrentNode
			item.JumpPath = rec.JumpPath
		}
		if item.Title == "" {
			item.Title = inst.Name
			item.BizTitle = inst.Name
		}
		if item.FlowName == "" {
			item.FlowName = inst.Name
		}
		if inst.CurrentActivityName != "" {
			item.CurrentNode = inst.CurrentActivityName
		}
		var task *gflowmodel.WfTask
		if tab == "todo" {
			task = findMyActionableTask(ctx, e, tenantStr, actor, inst.ID)
			if task != nil {
				item.TaskId = task.ID
				item.TaskName = task.Name
				item.TaskStatus = task.Status
				needsClaim := (task.Assignee == nil || strings.TrimSpace(*task.Assignee) == "") && task.Status == string(enums.TaskStatusPending)
				if claimable[inst.ID] {
					needsClaim = true
				}
				item.NeedsClaim = needsClaim
				overdue := false
				if task.DueDate != nil && task.DueDate.Before(now) {
					overdue = true
				}
				if now.Sub(task.CreatedAt) > 48*time.Hour {
					overdue = true
				}
				item.Overdue = overdue
				if item.CurrentNode == "" {
					item.CurrentNode = task.Name
				}
			}
			if in.ClaimableOnly && !item.NeedsClaim {
				continue
			}
			if in.OverdueOnly && !item.Overdue {
				continue
			}
		}
		items = append(items, item)
	}
	totalCount = len(items)
	page := in.Page
	if page <= 0 {
		page = 1
	}
	perPage := in.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	start := (page - 1) * perPage
	if start >= totalCount {
		return []*sysin.InboxItemModel{}, totalCount, nil
	}
	end := start + perPage
	if end > totalCount {
		end = totalCount
	}
	return items[start:end], totalCount, nil
}

func (s *sSysTask) Buckets(ctx context.Context, keyword string) (res *sysin.BucketsModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	actor := actorFromCtx(ctx, false)
	ts := e.WF.GetTaskService()
	rs := e.WF.GetRuntimeService()
	res = &sysin.BucketsModel{MyBuckets: map[string]int64{}, DoneBuckets: map[string]int64{}}
	if stats, serr := ts.GetApprovalStatistics(ctx, actor); serr == nil {
		res.TodoCount = g.NewVar(stats["todoCount"]).Int64()
		res.ActiveCount = g.NewVar(stats["activeCount"]).Int64()
		res.DoneCount = g.NewVar(stats["doneCount"]).Int64()
		res.CcCount = g.NewVar(stats["ccCount"]).Int64()
		res.MyApplicationCount = g.NewVar(stats["applicationCount"]).Int64()
		res.OverdueCount = g.NewVar(stats["overdueCount"]).Int64()
	}
	if mb, merr := rs.CountMyApplicationsByBuckets(ctx, actor, keyword); merr == nil {
		res.MyBuckets = mb
		if res.MyApplicationCount == 0 {
			res.MyApplicationCount = mb["total"]
		}
	}
	if db, derr := rs.CountDoneByBuckets(ctx, actor, keyword, nil); derr == nil {
		res.DoneBuckets = db
		if res.DoneCount == 0 {
			res.DoneCount = db["total"]
		}
	}
	// 待签收计数
	if todoInstances, _, terr := fetchInstancesAll(ctx, e, actor, "todo", keyword); terr == nil {
		ids := make([]string, 0, len(todoInstances))
		for _, inst := range todoInstances {
			if inst != nil {
				ids = append(ids, inst.ID)
			}
		}
		if len(ids) > 0 {
			if claimIds, cerr := ts.GetClaimableInstanceIDs(ctx, actor, ids); cerr == nil {
				res.ClaimableCount = int64(len(claimIds))
			}
		}
	}
	_ = tenantId
	return res, nil
}

func (s *sSysTask) Claim(ctx context.Context, in *sysin.TaskClaimInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetTaskService().Claim(ctx, actorFromCtx(ctx, false), strings.TrimSpace(in.TaskId)); err != nil {
		return gerror.Wrap(err, "签收任务失败")
	}
	return nil
}

func (s *sSysTask) Unclaim(ctx context.Context, in *sysin.TaskClaimInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetTaskService().Unclaim(ctx, actorFromCtx(ctx, false), strings.TrimSpace(in.TaskId)); err != nil {
		return gerror.Wrap(err, "取消签收失败")
	}
	return nil
}

func (s *sSysTask) batchAction(ctx context.Context, in *sysin.TaskBatchInp, approve bool) (res *sysin.TaskBatchResultModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || len(in.TaskIds) == 0 {
		return nil, gerror.New("任务ID不能为空")
	}
	res = &sysin.TaskBatchResultModel{Failed: make([]*sysin.TaskBatchFailed, 0)}
	for _, taskId := range in.TaskIds {
		taskId = strings.TrimSpace(taskId)
		if taskId == "" {
			continue
		}
		var aerr error
		if approve {
			aerr = s.Approve(ctx, &sysin.TaskApproveInp{TaskId: taskId, Comment: in.Comment})
		} else {
			if strings.TrimSpace(in.Comment) == "" {
				aerr = gerror.New("驳回意见不能为空")
			} else {
				aerr = s.Reject(ctx, &sysin.TaskRejectInp{TaskId: taskId, Comment: in.Comment})
			}
		}
		if aerr != nil {
			res.Failed = append(res.Failed, &sysin.TaskBatchFailed{TaskId: taskId, Error: aerr.Error()})
		} else {
			res.SuccessCount++
		}
	}
	res.FailedCount = len(res.Failed)
	return res, nil
}

func (s *sSysTask) BatchApprove(ctx context.Context, in *sysin.TaskBatchInp) (res *sysin.TaskBatchResultModel, err error) {
	return s.batchAction(ctx, in, true)
}

func (s *sSysTask) BatchReject(ctx context.Context, in *sysin.TaskBatchInp) (res *sysin.TaskBatchResultModel, err error) {
	return s.batchAction(ctx, in, false)
}

func ensureMemberActiveInTenant(ctx context.Context, tenantId, memberId int64) error {
	if memberId <= 0 {
		return gerror.New("成员ID不能为空")
	}
	cnt, err := handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("id", memberId).Where("status", 1).WhereNull("deleted_at").Count()
	if err != nil {
		return gerror.Wrap(err, "校验目标成员失败")
	}
	if cnt <= 0 {
		return gerror.New("目标成员不属于当前租户或已停用")
	}
	return nil
}

func (s *sSysTask) Delegate(ctx context.Context, in *sysin.TaskDelegateInp) (err error) {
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
	if err = ensureMemberActiveInTenant(ctx, tenantId, in.ToUserId); err != nil {
		return err
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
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
	if err = ts.Delegate(ctx, actor, in.TaskId, strconv.FormatInt(in.ToUserId, 10), strings.TrimSpace(in.Reason)); err != nil {
		return gerror.Wrap(err, "委派任务失败")
	}
	if err = saveAttachmentsForTask(ctx, tenantId, userId, actor.UserName, "delegate", in.TaskId, attachTask, in.Attachments); err != nil {
		return err
	}
	return nil
}

func (s *sSysTask) Resolve(ctx context.Context, in *sysin.TaskResolveInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	if err = e.WF.GetTaskService().Resolve(ctx, actorFromCtx(ctx, false), strings.TrimSpace(in.TaskId)); err != nil {
		return gerror.Wrap(err, "委派归还失败")
	}
	return nil
}

func (s *sSysTask) Return(ctx context.Context, in *sysin.TaskReturnInp) (err error) {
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
	if strings.TrimSpace(in.TargetActivityId) == "" {
		return gerror.New("回退目标节点不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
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
	if err = ts.Return(ctx, actor, in.TaskId, strings.TrimSpace(in.TargetActivityId), strings.TrimSpace(in.Reason)); err != nil {
		return gerror.Wrap(err, "回退任务失败")
	}
	if err = saveAttachmentsForTask(ctx, tenantId, userId, actor.UserName, "rollback", in.TaskId, attachTask, in.Attachments); err != nil {
		return err
	}
	return nil
}

func (s *sSysTask) AddSign(ctx context.Context, in *sysin.TaskAddSignInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	if len(in.UserIds) == 0 {
		return gerror.New("加签成员不能为空")
	}
	ids := make([]string, 0, len(in.UserIds))
	for _, uid := range in.UserIds {
		if err = ensureMemberActiveInTenant(ctx, tenantId, uid); err != nil {
			return err
		}
		ids = append(ids, strconv.FormatInt(uid, 10))
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	actor := actorFromCtx(ctx, false)
	ts := e.WF.GetTaskService()
	if err = ensureTaskClaimed(ctx, ts, actor, in.TaskId); err != nil {
		return gerror.Wrap(err, "认领审批任务失败")
	}
	if err = ts.AddSign(ctx, actor, in.TaskId, ids, strings.TrimSpace(in.Reason)); err != nil {
		return gerror.Wrap(err, "加签失败")
	}
	return nil
}

func (s *sSysTask) ReduceSign(ctx context.Context, in *sysin.TaskReduceSignInp) (err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	tenantId, _, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return gerror.New("任务ID不能为空")
	}
	if len(in.UserIds) == 0 {
		return gerror.New("减签成员不能为空")
	}
	ids := make([]string, 0, len(in.UserIds))
	for _, uid := range in.UserIds {
		if err = ensureMemberActiveInTenant(ctx, tenantId, uid); err != nil {
			return err
		}
		ids = append(ids, strconv.FormatInt(uid, 10))
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return eerr
	}
	actor := actorFromCtx(ctx, false)
	if err = e.WF.GetTaskService().ReduceSign(ctx, actor, in.TaskId, ids, strings.TrimSpace(in.Reason)); err != nil {
		return gerror.Wrap(err, "减签失败")
	}
	return nil
}

func (s *sSysTask) Comments(ctx context.Context, in *sysin.TaskCommentListInp) (list []*sysin.TaskCommentModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return nil, gerror.New("任务ID不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	rows, cerr := e.WF.GetTaskService().GetTaskComments(ctx, actorFromCtx(ctx, false), strings.TrimSpace(in.TaskId))
	if cerr != nil {
		return nil, gerror.Wrap(cerr, "读取任务评论失败")
	}
	list = make([]*sysin.TaskCommentModel, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		item := &sysin.TaskCommentModel{
			Id: row.ID, TaskId: row.TaskID, UserId: row.UserID, UserName: row.UserName, Content: row.Content,
		}
		if !row.CreatedAt.IsZero() {
			item.CreatedAt = gtime.New(row.CreatedAt)
		}
		list = append(list, item)
	}
	return list, nil
}

func (s *sSysTask) AddComment(ctx context.Context, in *sysin.TaskCommentAddInp) (id string, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return "", gerror.New("任务ID不能为空")
	}
	content := strings.TrimSpace(in.Content)
	if content == "" {
		return "", gerror.New("评论内容不能为空")
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return "", eerr
	}
	id, aerr := e.WF.GetTaskService().AddTaskComment(ctx, actorFromCtx(ctx, false), strings.TrimSpace(in.TaskId), content)
	if aerr != nil {
		return "", gerror.Wrap(aerr, "添加评论失败")
	}
	return id, nil
}

var _ = consts.TableFlowDef
