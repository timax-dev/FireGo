// Package crons 审批中心插件定时任务：任务超时巡检（ARCH-04 首行熔断）。
package crons

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowservice "github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/global"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/cron"
	"hotgo/internal/library/hgorm/handler"
)

func init() {
	cron.Register(OverdueSweep)
}

// OverdueSweep 审批任务超时巡检任务（每分钟由 hg_sys_cron 调度）。
var OverdueSweep = &cOverdueSweep{name: "approval_overdue_sweep"}

type cOverdueSweep struct {
	name string
}

func (c *cOverdueSweep) GetName() string {
	return c.name
}

// Execute 定时任务入口：首行必须做插件运行期熔断。
func (c *cOverdueSweep) Execute(ctx context.Context, parser *cron.Parser) (err error) {
	if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) {
		return nil
	}
	_, err = RunOverdueSweep(ctx)
	return err
}

func shouldSkipOverdueTask(ctx context.Context, tenantId int64, taskId, action string, since time.Time) (bool, error) {
	base := func() *gdb.Model {
		return handler.Model(g.DB().Model(consts.TableTimeoutLog).Ctx(ctx), &handler.Option{FilterAuth: false}).
			Where("tenant_id", tenantId).Where("task_id", taskId)
	}
	if action == "autoPass" || action == "autoReject" {
		// 终态自动处理成功后永久跳过；失败则按冷却窗口退避，避免每分钟死循环刷库。
		succCnt, err := base().Where("status", "success").WhereIn("action", []string{"autoPass", "autoReject"}).Count()
		if err != nil {
			return false, err
		}
		if succCnt > 0 {
			return true, nil
		}
		failCnt, err := base().Where("status", "failed").WhereIn("action", []string{"autoPass", "autoReject"}).Where("triggered_at > ?", since).Count()
		if err != nil {
			return false, err
		}
		return failCnt > 0, nil
	}
	cnt, err := base().Where("action", action).WhereIn("status", []string{"success", "failed", "skipped"}).Where("triggered_at > ?", since).Count()
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func insertTimeoutLog(ctx context.Context, tenantId int64, instanceId, taskId, nodeId, action, status, detail string) error {
	sysCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tenantId, "approval-timeout-log"))
	detail = strings.TrimSpace(detail)
	if runes := []rune(detail); len(runes) > 500 {
		detail = string(runes[:500])
	}
	_, err := handler.Model(g.DB().Model(consts.TableTimeoutLog).Ctx(sysCtx), &handler.Option{FilterAuth: false}).Data(g.Map{
		"tenant_id":    tenantId,
		"instance_id":  instanceId,
		"task_id":      taskId,
		"node_id":      nodeId,
		"action":       action,
		"status":       status,
		"detail":       detail,
		"triggered_at": gtime.Now(),
	}).Insert()
	return err
}

func resolveOverdueRecipients(sysCtx context.Context, e *engine.Engine, tenantId int64, tenantStr, instanceId, taskDefKey string, taskAssignee *string) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, 2)
	add := func(raw string) {
		uid, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err == nil && uid > 0 && !seen[uid] {
			seen[uid] = true
			out = append(out, uid)
		}
	}
	if taskAssignee != nil && strings.TrimSpace(*taskAssignee) != "" {
		add(*taskAssignee)
		return out
	}
	ts := e.WF.GetTaskService()
	actor := gflowservice.Actor{UserID: "system", UserName: "system", TenantID: tenantStr, WorkflowAdmin: true}
	idSvc := e.WF.GetIdentityService()
	cands, err := ts.GetTaskCandidates(sysCtx, actor, instanceId, taskDefKey)
	if err != nil {
		return out
	}
	for _, c := range cands {
		if c == nil || strings.TrimSpace(c.EntityID) == "" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(c.EntityType)) {
		case "person", "user":
			add(c.EntityID)
		case "role":
			if uids, rerr := idSvc.GetUserIDsByRoleID(sysCtx, tenantStr, strings.TrimSpace(c.EntityID)); rerr == nil {
				for _, u := range uids {
					add(u)
				}
			}
		case "department", "dept":
			if uids, derr := idSvc.GetUserIDsByDepartmentID(sysCtx, tenantStr, strings.TrimSpace(c.EntityID)); derr == nil {
				for _, u := range uids {
					add(u)
				}
			}
		}
	}
	return out
}

// RunOverdueSweep 执行一轮审批超时巡检：
// 通过 gflow-engine 原生 ScanOverdueTasks 获取已逾期任务，按节点 timeout.action 执行
// remind（60 分钟内幂等不刷屏）/autoPass/autoReject（任务级终态动作幂等防重）。
func RunOverdueSweep(ctx context.Context) (processed int, err error) {
	e, err := engine.EnsureEngine(ctx)
	if err != nil {
		return 0, err
	}
	// 扩大单轮扫描窗口至 1000（引擎内部分页），结合 failed/skipped 冷却退避避免滞留任务饿死其他租户。
	tasks, err := e.WF.GetTaskService().ScanOverdueTasks(ctx, 1000)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	for _, task := range tasks {
		if task == nil || strings.TrimSpace(task.ID) == "" {
			continue
		}
		tenantId, perr := strconv.ParseInt(strings.TrimSpace(task.TenantID), 10, 64)
		if perr != nil || tenantId <= 0 {
			continue
		}
		instanceId := ""
		if task.ProcessInstanceID != nil {
			instanceId = strings.TrimSpace(*task.ProcessInstanceID)
		}
		if instanceId == "" {
			continue
		}
		tenantStr := strconv.FormatInt(tenantId, 10)
		sysCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tenantId, "approval-overdue-sweep"))
		_, action := engine.LookupNodeTimeout(sysCtx, e, task.ProcessID, task.TaskDefKey)
		switch action {
		case "autoApprove", "autoPass":
			action = "autoPass"
		case "autoReject":
			action = "autoReject"
		default:
			action = "remind"
		}
		switch action {
		case "autoPass", "autoReject":
			skip, qerr := shouldSkipOverdueTask(sysCtx, tenantId, task.ID, action, now.Add(-60*time.Minute))
			if qerr != nil {
				g.Log().Warningf(sysCtx, "审批超时巡检读取处理日志失败 task=%s err=%v", task.ID, qerr)
				continue
			}
			if skip {
				continue
			}
			adminActor := gflowservice.Actor{
				UserID:        "system",
				UserName:      "系统管理员",
				TenantID:      tenantStr,
				WorkflowAdmin: true,
			}
			ts := e.WF.GetTaskService()
			// gflow-engine 的 ProxyAudit 拒绝未签收候选池任务（assignee 为空）：
			// 先将候选池任务指派给首位候选人（或无候选人时指派给系统管理员）后再代审推进。
			if task.Assignee == nil || strings.TrimSpace(*task.Assignee) == "" {
				assignTarget := adminActor.UserID
				if recipients := resolveOverdueRecipients(sysCtx, e, tenantId, tenantStr, instanceId, task.TaskDefKey, nil); len(recipients) > 0 {
					assignTarget = strconv.FormatInt(recipients[0], 10)
				}
				if serr := ts.SetAssignee(sysCtx, adminActor, task.ID, assignTarget); serr != nil {
					_ = insertTimeoutLog(sysCtx, tenantId, instanceId, task.ID, task.TaskDefKey, action, "failed", "候选池指派失败: "+serr.Error())
					g.Log().Warningf(sysCtx, "审批超时自动处理候选池指派失败 task=%s err=%v", task.ID, serr)
					continue
				}
			}
			approved := action == "autoPass"
			comment := "[超时自动处理] 任务已超过规定时限"
			if aerr := ts.ProxyAudit(sysCtx, adminActor, task.ID, approved, comment); aerr != nil {
				_ = insertTimeoutLog(sysCtx, tenantId, instanceId, task.ID, task.TaskDefKey, action, "failed", aerr.Error())
				g.Log().Warningf(sysCtx, "审批超时自动处理失败 task=%s action=%s err=%v", task.ID, action, aerr)
				continue
			}
			detail := "超时自动通过：" + task.Name
			if !approved {
				detail = "超时自动驳回：" + task.Name
			}
			if lerr := insertTimeoutLog(sysCtx, tenantId, instanceId, task.ID, task.TaskDefKey, action, "success", detail); lerr != nil {
				g.Log().Warningf(sysCtx, "审批超时处理日志写入失败 task=%s err=%v", task.ID, lerr)
			}
			processed++

		default: // remind
			skip, qerr := shouldSkipOverdueTask(sysCtx, tenantId, task.ID, "remind", now.Add(-60*time.Minute))
			if qerr != nil {
				g.Log().Warningf(sysCtx, "审批超时巡检读取提醒日志失败 task=%s err=%v", task.ID, qerr)
				continue
			}
			if skip {
				continue
			}
			recipients := resolveOverdueRecipients(sysCtx, e, tenantId, tenantStr, instanceId, task.TaskDefKey, task.Assignee)
			if len(recipients) == 0 {
				_ = insertTimeoutLog(sysCtx, tenantId, instanceId, task.ID, task.TaskDefKey, "remind", "skipped", "无可用提醒接收人")
				continue
			}
			bizTitle := task.Name
			if rec, rerr := engine.FindBizRecordByInstance(sysCtx, tenantId, instanceId); rerr == nil && rec != nil && strings.TrimSpace(rec.BizTitle) != "" {
				bizTitle = rec.BizTitle
			}
			title, content, remark := engine.BuildStructuredNotice("timeout_remind", bizTitle, task.Name, "系统", "任务已超过规定时限", instanceId)
			if nerr := engine.NotifyUsers(sysCtx, tenantId, recipients, title, content, remark); nerr != nil {
				g.Log().Warningf(sysCtx, "审批超时提醒通知写入失败 task=%s err=%v", task.ID, nerr)
				continue
			}
			detail := fmt.Sprintf("已向%d位当前办理人发送超时提醒", len(recipients))
			if lerr := insertTimeoutLog(sysCtx, tenantId, instanceId, task.ID, task.TaskDefKey, "remind", "success", detail); lerr != nil {
				g.Log().Warningf(sysCtx, "审批超时提醒日志写入失败 task=%s err=%v", task.ID, lerr)
			}
			processed++
		}
	}
	return processed, nil
}
