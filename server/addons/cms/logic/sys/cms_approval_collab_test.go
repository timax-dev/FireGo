package sys_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gmeta"

	portalapi "hotgo/addons/cms/api/api/portal"
	cmsconsts "hotgo/addons/cms/consts"
	cmsin "hotgo/addons/cms/model/input/sysin"
	cmsservice "hotgo/addons/cms/service"
	_ "hotgo/addons/modules"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	_ "hotgo/internal/logic"
	"hotgo/internal/model"
	"hotgo/internal/model/input/form"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

func collabVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("GOV1 协同测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func collabCtx(tenantId, memberId int64, username, realName, roleKey string, deptType string) context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: &model.Identity{
			Id:       memberId,
			App:      consts.AppTenant,
			TenantId: tenantId,
			DeptType: deptType,
			RoleKey:  roleKey,
			Username: username,
			RealName: realName,
		},
	})
}

func collabCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func findMenuByCode(list []*cmsin.MenuItemModel, code string) *cmsin.MenuItemModel {
	for _, item := range list {
		if item.Code == code {
			return item
		}
		if child := findMenuByCode(item.Children, code); child != nil {
			return child
		}
	}
	return nil
}

func createCollabMenu(t *testing.T, ctx context.Context, name, code string, needApproval int, flowKey string) int64 {
	t.Helper()
	err := cmsservice.SysMenu().Edit(ctx, &cmsin.MenuEditInp{
		Name:            name,
		Code:            code,
		MenuType:        cmsconsts.MenuTypeContent,
		NeedApproval:    needApproval,
		ApprovalFlowKey: flowKey,
		ShowInNav:       1,
		Sort:            100,
		Status:          1,
		Remark:          "collab test",
	})
	if err != nil {
		t.Fatalf("创建栏目 %s 失败: %v", code, err)
	}
	tree, err := cmsservice.SysMenu().Tree(ctx, &cmsin.MenuTreeInp{})
	if err != nil {
		t.Fatalf("读取栏目树失败: %v", err)
	}
	found := findMenuByCode(tree, code)
	if found == nil {
		t.Fatalf("未找到新建栏目 %s", code)
	}
	return found.Id
}

func createCollabArticle(t *testing.T, ctx context.Context, menuId int64, title string) int64 {
	t.Helper()
	_, err := cmsservice.SysArticle().Edit(ctx, &cmsin.ArticleEditInp{
		MenuId:      menuId,
		Title:       title,
		Subtitle:    "副标题",
		Summary:     "摘要-" + title,
		Author:      "政务管理员",
		Source:      "本站",
		Content:     "<p>正文-" + title + "</p>",
		Attachments: "[]",
		Sort:        10,
	})
	if err != nil {
		t.Fatalf("创建文章 %s 失败: %v", title, err)
	}
	list, _, err := cmsservice.SysArticle().List(ctx, &cmsin.ArticleListInp{
		PageReq: form.PageReq{Page: 1, PerPage: 20},
		Keyword: title,
	})
	if err != nil {
		t.Fatalf("查询新建文章失败: %v", err)
	}
	for _, item := range list {
		if item.Title == title {
			return item.Id
		}
	}
	t.Fatalf("未找到新建文章 %s", title)
	return 0
}

func getCollabArticle(t *testing.T, ctx context.Context, id int64) *cmsin.ArticleViewModel {
	t.Helper()
	view, err := cmsservice.SysArticle().View(ctx, &cmsin.ArticleViewInp{Id: id})
	if err != nil {
		t.Fatalf("读取文章 %d 失败: %v", id, err)
	}
	return view
}

func waitCollabArticleStatus(t *testing.T, ctx context.Context, id int64, want string, timeout time.Duration) *cmsin.ArticleViewModel {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last *cmsin.ArticleViewModel
	for {
		view, err := cmsservice.SysArticle().View(ctx, &cmsin.ArticleViewInp{Id: id})
		if err == nil && view != nil {
			last = view
			if view.PublishStatus == want {
				return view
			}
		}
		if time.Now().After(deadline) {
			status := "<nil>"
			if last != nil {
				status = last.PublishStatus
			}
			t.Fatalf("等待文章 %d 状态变为 %s 超时，当前=%s err=%v", id, want, status, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func setCollabPublishConfig(t *testing.T, adminCtx context.Context, needApproval bool, flowKey string, allowBypass bool) {
	t.Helper()
	err := cmsservice.SysConfig().Update(adminCtx, &cmsin.ConfigUpdateInp{
		UpdateAddonsConfigInp: mainsysin.UpdateAddonsConfigInp{
			Group: cmsconsts.ConfigGroupPublish,
			List: g.Map{
				cmsconsts.ConfigKeyPublishNeed: needApproval,
				cmsconsts.ConfigKeyPublishFlow: flowKey,
				cmsconsts.ConfigKeyAllowBypass: allowBypass,
			},
		},
	})
	if err != nil {
		t.Fatalf("更新发布配置失败: %v", err)
	}
}

// waitPendingTask 等待指定实例产生待办任务，返回 taskId 与节点Key。
func waitPendingTask(t *testing.T, approverCtx context.Context, instanceId string, timeout time.Duration) (taskId, nodeKey string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastHist int
	for {
		status, err := isc.BizApproval().GetBizApprovalStatus(approverCtx, &mainsysin.BizApprovalStatusInp{InstanceId: instanceId})
		if err == nil && status != nil {
			lastHist = len(status.History)
			for _, item := range status.History {
				if item.Action == "pending" && item.TaskId != "" {
					return item.TaskId, item.NodeKey
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待实例 %s 待办任务超时，history=%d err=%v", instanceId, lastHist, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func waitPendingTaskForNode(t *testing.T, ctx context.Context, instanceId, nodeKey string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		status, err := isc.BizApproval().GetBizApprovalStatus(ctx, &mainsysin.BizApprovalStatusInp{InstanceId: instanceId})
		if err == nil && status != nil {
			for _, item := range status.History {
				if item.Action == "pending" && item.NodeKey == nodeKey && item.TaskId != "" {
					return item.TaskId
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("等待实例 %s 节点 %s 待办超时 err=%v", instanceId, nodeKey, err)
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func todoContains(t *testing.T, ctx context.Context, instanceId string) bool {
	t.Helper()
	list, _, err := isc.BizApproval().ListTodoTasks(ctx, &mainsysin.BizApprovalTaskQuery{Page: 1, PerPage: 100})
	if err != nil {
		t.Fatalf("查询待办失败: %v", err)
	}
	for _, item := range list {
		if item.InstanceId == instanceId {
			return true
		}
	}
	return false
}

func TestCmsApprovalCollab(t *testing.T) {
	collabVerifyDB(t)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	adminCtx := collabCtx(8, 8, "ameng", "阿萌", "tenant", consts.DeptTypeTenant)
	submitterCtx := collabCtx(8, 11, "abai", "刘芳", "merchant", consts.DeptTypeTenant)
	approver11Ctx := submitterCtx
	submitter12Ctx := collabCtx(8, 12, "asong", "李明", "user", consts.DeptTypeTenant)
	tenantBCtx := collabCtx(99, 800, "tenantb", "租户B管理员", "tenant", consts.DeptTypeTenant)
	platformCtx := collabCtx(0, 1, "admin", "管理员", consts.SuperRoleKey, consts.DeptTypeCompany)

	t.Cleanup(func() {
		_ = cmsservice.SysConfig().Update(adminCtx, &cmsin.ConfigUpdateInp{
			UpdateAddonsConfigInp: mainsysin.UpdateAddonsConfigInp{
				Group: cmsconsts.ConfigGroupPublish,
				List: g.Map{
					cmsconsts.ConfigKeyPublishNeed: true,
					cmsconsts.ConfigKeyPublishFlow: "gov_single_publish",
					cmsconsts.ConfigKeyAllowBypass: false,
				},
			},
		})
	})

	// ---------------- S1 免审批直发 ----------------
	t.Run("S1_免审批直发", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, false, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S1栏目", "s1_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S1直发文章-"+suffix)
		pub, err := cmsservice.SysArticle().Publish(adminCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S1 Publish 失败: %v", err)
		}
		view := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPublished, 3*time.Second)
		collabCheck(t, "S1 直发模式与状态", pub.Mode == "direct" && pub.PublishStatus == cmsconsts.ArticleStatusPublished &&
			view.PublishedAt != nil && view.ApprovalInstanceId == "",
			fmt.Sprintf("mode=%s status=%s publishedAt=%v instanceId=%q", pub.Mode, pub.PublishStatus, view.PublishedAt != nil, view.ApprovalInstanceId))
	})

	// ---------------- S2 单级审批通过闭环 ----------------
	t.Run("S2_单级审批闭环", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S2栏目", "s2_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S2单级文章-"+suffix)
		pub, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S2 Publish 失败: %v", err)
		}
		view := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		okPub := pub.Mode == "approval" && pub.PublishStatus == cmsconsts.ArticleStatusPending &&
			pub.InstanceId != "" && strings.Contains(pub.ApprovalPath, "instanceId="+pub.InstanceId) &&
			view.ApprovalInstanceId == pub.InstanceId
		collabCheck(t, "S2 提交审批生成实例与跳转路径", okPub,
			fmt.Sprintf("mode=%s instanceId=%s path=%s", pub.Mode, pub.InstanceId, pub.ApprovalPath))

		// 审批中禁止编辑
		_, editErr := cmsservice.SysArticle().Edit(adminCtx, &cmsin.ArticleEditInp{
			Id: articleId, MenuId: menuId, Title: "S2试图修改-" + suffix, Content: "<p>changed</p>",
		})
		collabCheck(t, "S2 审批中禁止编辑", editErr != nil, fmt.Sprintf("err=%v", editErr))

		// 审批人待办命中
		deadline := time.Now().Add(5 * time.Second)
		todoHit := false
		for !todoHit && time.Now().Before(deadline) {
			todoHit = todoContains(t, adminCtx, pub.InstanceId)
			if !todoHit {
				time.Sleep(80 * time.Millisecond)
			}
		}
		collabCheck(t, "S2 审批人待办命中", todoHit, "instanceId="+pub.InstanceId)

		taskId, _ := waitPendingTask(t, adminCtx, pub.InstanceId, 5*time.Second)
		if err = isc.BizApproval().ApproveTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "S2同意发布"}); err != nil {
			t.Fatalf("S2 ApproveTask 失败: %v", err)
		}
		final := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPublished, 8*time.Second)
		collabCheck(t, "S2 审批通过回调自动发布", final.PublishStatus == cmsconsts.ArticleStatusPublished && final.ApprovalComment == "S2同意发布",
			fmt.Sprintf("status=%s comment=%s", final.PublishStatus, final.ApprovalComment))
	})

	// ---------------- S3 双级复审闭环 ----------------
	t.Run("S3_双级复审闭环", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_two_level_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S3栏目", "s3_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S3双级文章-"+suffix)
		pub, err := cmsservice.SysArticle().Publish(submitter12Ctx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S3 Publish 失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		firstTask, firstNode := waitPendingTask(t, adminCtx, pub.InstanceId, 5*time.Second)
		if err = isc.BizApproval().ApproveTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: firstTask, Comment: "S3初审通过"}); err != nil {
			t.Fatalf("S3 初审通过失败: %v", err)
		}
		// 初审通过后仍为 pending
		view := getCollabArticle(t, adminCtx, articleId)
		collabCheck(t, "S3 初审后文章保持 pending", view.PublishStatus == cmsconsts.ArticleStatusPending,
			fmt.Sprintf("status=%s firstNode=%s", view.PublishStatus, firstNode))

		secondTask := waitPendingTaskForNode(t, adminCtx, pub.InstanceId, "node_final_review", 5*time.Second)
		if err = isc.BizApproval().ApproveTask(approver11Ctx, &mainsysin.BizApprovalTaskActionInp{TaskId: secondTask, Comment: "S3终审通过"}); err != nil {
			t.Fatalf("S3 终审通过失败: %v", err)
		}
		final := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPublished, 8*time.Second)
		collabCheck(t, "S3 终审通过回调发布", final.PublishStatus == cmsconsts.ArticleStatusPublished,
			fmt.Sprintf("status=%s comment=%s", final.PublishStatus, final.ApprovalComment))
	})

	// ---------------- S4 驳回与重提闭环 ----------------
	t.Run("S4_驳回与重提闭环", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S4栏目", "s4_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S4驳回文章-"+suffix)
		pub, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S4 Publish 失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		taskId, _ := waitPendingTask(t, adminCtx, pub.InstanceId, 5*time.Second)
		comment := "S4内容不合规-" + suffix
		if err = isc.BizApproval().RejectTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: comment}); err != nil {
			t.Fatalf("S4 RejectTask 失败: %v", err)
		}
		rejected := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusRejected, 8*time.Second)
		collabCheck(t, "S4 驳回回调置为 rejected 并落意见", rejected.PublishStatus == cmsconsts.ArticleStatusRejected && strings.Contains(rejected.ApprovalComment, comment),
			fmt.Sprintf("status=%s comment=%s", rejected.PublishStatus, rejected.ApprovalComment))

		// 修改内容并重新发布
		if _, err = cmsservice.SysArticle().Edit(submitterCtx, &cmsin.ArticleEditInp{
			Id: articleId, MenuId: menuId, Title: "S4驳回后修改-" + suffix, Summary: "修改摘要",
			Content: "<p>已修改内容</p>", Attachments: "[]",
		}); err != nil {
			t.Fatalf("S4 驳回后编辑失败: %v", err)
		}
		pub2, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S4 重新提交审批失败: %v", err)
		}
		if pub2.InstanceId == pub.InstanceId {
			t.Fatalf("S4 重提应生成新实例，仍为 %s", pub2.InstanceId)
		}
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		taskId2, _ := waitPendingTask(t, adminCtx, pub2.InstanceId, 5*time.Second)
		if err = isc.BizApproval().ApproveTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId2, Comment: "S4重提通过"}); err != nil {
			t.Fatalf("S4 重提审批通过失败: %v", err)
		}
		final := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPublished, 8*time.Second)
		collabCheck(t, "S4 重提通过后发布", final.PublishStatus == cmsconsts.ArticleStatusPublished,
			fmt.Sprintf("status=%s instance=%s", final.PublishStatus, pub2.InstanceId))
	})

	// ---------------- S5 发起人撤回闭环 ----------------
	t.Run("S5_发起人撤回闭环", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S5栏目", "s5_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S5撤回文章-"+suffix)
		pub, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S5 Publish 失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		_, _ = waitPendingTask(t, adminCtx, pub.InstanceId, 5*time.Second)
		if err = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: cmsconsts.ApprovalBizTypeArticle, BizId: articleId, InstanceId: pub.InstanceId, Reason: "S5撤回",
		}); err != nil {
			t.Fatalf("S5 CancelApproval 失败: %v", err)
		}
		draft := waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusDraft, 8*time.Second)
		_, editErr := cmsservice.SysArticle().Edit(submitterCtx, &cmsin.ArticleEditInp{
			Id: articleId, MenuId: menuId, Title: "S5撤回后可编辑-" + suffix, Content: "<p>编辑</p>", Attachments: "[]",
		})
		collabCheck(t, "S5 撤回回调退回 draft 且可编辑", draft.PublishStatus == cmsconsts.ArticleStatusDraft && editErr == nil,
			fmt.Sprintf("status=%s editErr=%v", draft.PublishStatus, editErr))
	})

	// ---------------- S6 栏目级覆盖站点级策略 ----------------
	t.Run("S6_栏目覆盖站点策略", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, false, "gov_single_publish", false)
		menuRequire := createCollabMenu(t, adminCtx, "S6强制审批栏目", "s6_req_"+suffix, cmsconsts.NeedApprovalRequired, "gov_single_publish")
		article1 := createCollabArticle(t, adminCtx, menuRequire, "S6强制审批文章-"+suffix)
		pub1, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: article1})
		if err != nil {
			t.Fatalf("S6 强制审批发布失败: %v", err)
		}
		view1 := waitCollabArticleStatus(t, adminCtx, article1, cmsconsts.ArticleStatusPending, 3*time.Second)
		collabCheck(t, "S6 站点关闭但栏目强制审批走审批", pub1.Mode == "approval" && view1.PublishStatus == cmsconsts.ArticleStatusPending,
			fmt.Sprintf("mode=%s status=%s", pub1.Mode, view1.PublishStatus))

		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuExempt := createCollabMenu(t, adminCtx, "S6免审栏目", "s6_exempt_"+suffix, cmsconsts.NeedApprovalExempt, "")
		article2 := createCollabArticle(t, adminCtx, menuExempt, "S6免审批文章-"+suffix)
		pub2, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: article2})
		if err != nil {
			t.Fatalf("S6 免审批发布失败: %v", err)
		}
		view2 := waitCollabArticleStatus(t, adminCtx, article2, cmsconsts.ArticleStatusPublished, 3*time.Second)
		collabCheck(t, "S6 站点开启但栏目免审直发", pub2.Mode == "direct" && view2.PublishStatus == cmsconsts.ArticleStatusPublished,
			fmt.Sprintf("mode=%s status=%s", pub2.Mode, view2.PublishStatus))

		// 清理强制审批实例
		_ = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: cmsconsts.ApprovalBizTypeArticle, BizId: article1, InstanceId: pub1.InstanceId, Reason: "S6清理",
		})
		waitCollabArticleStatus(t, adminCtx, article1, cmsconsts.ArticleStatusDraft, 5*time.Second)
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
	})

	// ---------------- S7 多租户强隔离 ----------------
	t.Run("S7_多租户强隔离", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S7栏目", "s7_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		title := "S7租户A文章-" + suffix
		articleId := createCollabArticle(t, adminCtx, menuId, title)
		pub, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S7 Publish 失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusPending, 3*time.Second)
		taskId, _ := waitPendingTask(t, adminCtx, pub.InstanceId, 5*time.Second)

		treeB, errB := cmsservice.SysMenu().Tree(tenantBCtx, &cmsin.MenuTreeInp{})
		collabCheck(t, "S7 租户B看不到租户A栏目", errB == nil && len(treeB) == 0, fmt.Sprintf("len=%d err=%v", len(treeB), errB))

		listB, totalB, errLB := cmsservice.SysArticle().List(tenantBCtx, &cmsin.ArticleListInp{
			PageReq: form.PageReq{Page: 1, PerPage: 20}, Keyword: title,
		})
		collabCheck(t, "S7 租户B看不到租户A文章", errLB == nil && totalB == 0 && len(listB) == 0,
			fmt.Sprintf("total=%d err=%v", totalB, errLB))

		if _, verr := cmsservice.SysArticle().View(tenantBCtx, &cmsin.ArticleViewInp{Id: articleId}); verr == nil {
			t.Error("S7 租户B读取租户A文章应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B读取租户A文章被拒", verr.Error())
		}
		if _, derr := cmsservice.SysArticle().ApprovalDetail(tenantBCtx, &cmsin.ArticleApprovalDetailInp{Id: articleId}); derr == nil {
			t.Error("S7 租户B读取租户A审批进度应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B读取租户A审批进度被拒", derr.Error())
		}
		if aerr := isc.BizApproval().ApproveTask(tenantBCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "越权审批"}); aerr == nil {
			t.Error("S7 租户B越权审批租户A任务应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B越权审批被拒", aerr.Error())
		}
		if rerr := isc.BizApproval().RejectTask(tenantBCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: taskId, Comment: "越权驳回"}); rerr == nil {
			t.Error("S7 租户B越权驳回租户A任务应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B越权驳回被拒", rerr.Error())
		}
		if _, serr := isc.BizApproval().GetBizApprovalStatus(tenantBCtx, &mainsysin.BizApprovalStatusInp{InstanceId: pub.InstanceId}); serr == nil {
			t.Error("S7 租户B查看租户A实例应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B查看租户A实例被拒", serr.Error())
		}
		if todoContains(t, tenantBCtx, pub.InstanceId) {
			t.Error("S7 租户B待办不应包含租户A实例")
		} else {
			t.Logf("  [PASS] %-52s %s", "S7 租户B待办不含租户A实例", pub.InstanceId)
		}

		// 租户A修改站点配置不污染平台模板与租户B
		siteNameA := "S7站点A-" + suffix
		if err = cmsservice.SysConfig().Update(adminCtx, &cmsin.ConfigUpdateInp{
			UpdateAddonsConfigInp: mainsysin.UpdateAddonsConfigInp{
				Group: cmsconsts.ConfigGroupSite,
				List: g.Map{
					cmsconsts.ConfigKeySiteName:     siteNameA,
					cmsconsts.ConfigKeySiteLogo:     "",
					cmsconsts.ConfigKeyGovUnit:      "",
					cmsconsts.ConfigKeyGovCode:      "",
					cmsconsts.ConfigKeyIcpNo:        "",
					cmsconsts.ConfigKeyContactPhone: "",
					cmsconsts.ConfigKeyFooterText:   "",
					cmsconsts.ConfigKeySiteStatus:   true,
				},
			},
		}); err != nil {
			t.Fatalf("S7 更新租户A站点配置失败: %v", err)
		}
		cfgA, errA := cmsservice.SysConfig().Get(adminCtx, &cmsin.ConfigGetInp{
			GetAddonsConfigInp: mainsysin.GetAddonsConfigInp{Group: cmsconsts.ConfigGroupSite},
		})
		cfgB, errCfgB := cmsservice.SysConfig().Get(tenantBCtx, &cmsin.ConfigGetInp{
			GetAddonsConfigInp: mainsysin.GetAddonsConfigInp{Group: cmsconsts.ConfigGroupSite},
		})
		platformVal, _ := g.DB().Model("hg_sys_addons_config").Ctx(adminCtx).
			Where("tenant_id", 0).Where("addon_name", "cms").Where("group", cmsconsts.ConfigGroupSite).
			Where("key", cmsconsts.ConfigKeySiteName).Fields("value").Value()
		platformSiteName := platformVal.String()
		okCfg := errA == nil && errCfgB == nil &&
			cfgA.List[cmsconsts.ConfigKeySiteName] == siteNameA &&
			cfgB.List[cmsconsts.ConfigKeySiteName] != siteNameA &&
			platformSiteName == "政务门户网站"
		collabCheck(t, "S7 租户配置不污染平台模板与租户B", okCfg,
			fmt.Sprintf("A=%v B=%v platform=%v", cfgA.List[cmsconsts.ConfigKeySiteName], cfgB.List[cmsconsts.ConfigKeySiteName], platformSiteName))

		// 清理：恢复站点默认并撤回待审批文章
		_ = cmsservice.SysConfig().Update(adminCtx, &cmsin.ConfigUpdateInp{
			UpdateAddonsConfigInp: mainsysin.UpdateAddonsConfigInp{
				Group: cmsconsts.ConfigGroupSite,
				List: g.Map{
					cmsconsts.ConfigKeySiteName:     "政务门户网站",
					cmsconsts.ConfigKeySiteLogo:     "",
					cmsconsts.ConfigKeyGovUnit:      "",
					cmsconsts.ConfigKeyGovCode:      "",
					cmsconsts.ConfigKeyIcpNo:        "",
					cmsconsts.ConfigKeyContactPhone: "",
					cmsconsts.ConfigKeyFooterText:   "",
					cmsconsts.ConfigKeySiteStatus:   true,
				},
			},
		})
		_ = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: cmsconsts.ApprovalBizTypeArticle, BizId: articleId, InstanceId: pub.InstanceId, Reason: "S7清理",
		})
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusDraft, 5*time.Second)
	})

	// ---------------- S8 运行期模块启停协同 ----------------
	t.Run("S8_模块启停熔断", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S8栏目", "s8_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")
		articleId := createCollabArticle(t, adminCtx, menuId, "S8熔断文章-"+suffix)

		mod := addons.GetModule("approval")
		if err := addons.SetRuntimeStatus(adminCtx, mod, consts.AddonsInstallStatusUn); err != nil {
			t.Fatalf("S8 停用审批模块失败: %v", err)
		}
		addons.InvalidateModuleEnabledCache(adminCtx, "approval")
		t.Cleanup(func() {
			_ = addons.SetRuntimeStatus(adminCtx, mod, consts.AddonsInstallStatusOk)
			addons.InvalidateModuleEnabledCache(adminCtx, "approval")
		})

		if isc.BizApproval().IsAvailable(adminCtx) {
			t.Error("S8 停用后 IsAvailable 应为 false")
		}
		if _, ferr := isc.BizApproval().ListEnabledFlows(adminCtx, ""); ferr == nil {
			t.Error("S8 停用后 ListEnabledFlows 应返回错误")
		} else {
			t.Logf("  [PASS] %-52s %s", "S8 停用后审批契约返回明确错误", ferr.Error())
		}
		pub, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err == nil {
			t.Errorf("S8 审批模块停用时 CMS 提交审批应被拦截，实际成功: %+v", pub)
		} else {
			collabCheck(t, "S8 审批模块停用时 CMS 拒绝绕过发布", strings.Contains(err.Error(), "审批模块未启用"),
				err.Error())
		}
		stillDraft := getCollabArticle(t, adminCtx, articleId)
		if stillDraft.PublishStatus != cmsconsts.ArticleStatusDraft {
			t.Fatalf("S8 被拦截后文章不应发布，当前=%s", stillDraft.PublishStatus)
		}
		meta, metaErr := cmsservice.SysConfig().Meta(adminCtx)
		collabCheck(t, "S8 配置页元信息优雅降级", metaErr == nil && meta != nil && !meta.ApprovalEnabled && len(meta.Flows) == 0 && meta.Message != "",
			fmt.Sprintf("enabled=%v flows=%d msg=%s err=%v", boolPtr(meta), lenFlows(meta), msgOf(meta), metaErr))

		// 恢复启用后提交成功
		if err = addons.SetRuntimeStatus(adminCtx, mod, consts.AddonsInstallStatusOk); err != nil {
			t.Fatalf("S8 恢复审批模块失败: %v", err)
		}
		addons.InvalidateModuleEnabledCache(adminCtx, "approval")
		if !isc.BizApproval().IsAvailable(adminCtx) {
			t.Fatal("S8 恢复后 IsAvailable 应为 true")
		}
		pub2, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: articleId})
		if err != nil {
			t.Fatalf("S8 恢复后提交失败: %v", err)
		}
		collabCheck(t, "S8 恢复启用后提交审批成功", pub2.Mode == "approval" && pub2.PublishStatus == cmsconsts.ArticleStatusPending,
			fmt.Sprintf("mode=%s status=%s", pub2.Mode, pub2.PublishStatus))
		_ = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: cmsconsts.ApprovalBizTypeArticle, BizId: articleId, InstanceId: pub2.InstanceId, Reason: "S8清理",
		})
		waitCollabArticleStatus(t, adminCtx, articleId, cmsconsts.ArticleStatusDraft, 5*time.Second)
	})

	// ---------------- S9 套餐按模块自动发现 ----------------
	t.Run("S9_套餐模块自动发现", func(t *testing.T) {
		groups, err := isc.SysPackage().ModuleGroups(platformCtx)
		if err != nil {
			t.Fatalf("S9 ModuleGroups 失败: %v", err)
		}
		var approvalGroup, cmsGroup *mainsysin.PackageModuleGroup
		for _, grp := range groups {
			switch grp.Name {
			case "approval":
				approvalGroup = grp
			case "cms":
				cmsGroup = grp
			}
		}
		okFound := approvalGroup != nil && cmsGroup != nil &&
			approvalGroup.Scope == consts.ModuleScopeTenant && cmsGroup.Scope == consts.ModuleScopeTenant &&
			approvalGroup.RootMenuId > 0 && cmsGroup.RootMenuId > 0 &&
			len(approvalGroup.MenuIds) > 0 && len(cmsGroup.MenuIds) > 0
		collabCheck(t, "S9 识别 approval/cms 两个租户域模块", okFound,
			fmt.Sprintf("approval=%v cms=%v", approvalGroup != nil, cmsGroup != nil))

		allSafe := true
		for _, grp := range []*mainsysin.PackageModuleGroup{approvalGroup, cmsGroup} {
			if grp == nil {
				continue
			}
			var rows []struct {
				Id          int64  `json:"id" orm:"id"`
				Name        string `json:"name" orm:"name"`
				Permissions string `json:"permissions" orm:"permissions"`
				Tree        string `json:"tree" orm:"tree"`
			}
			if err = g.DB().Model("hg_admin_menu").Ctx(platformCtx).WhereIn("id", grp.MenuIds).Scan(&rows); err != nil {
				t.Fatalf("S9 读取菜单失败: %v", err)
			}
			rootTreeToken := fmt.Sprintf("tr_%d ", grp.RootMenuId)
			for _, row := range rows {
				if consts.IsPlatformOnlyMenuName(row.Name) || consts.IsPlatformOnlyPermission(row.Permissions) {
					allSafe = false
					t.Logf("平台专属菜单混入模块 %s: id=%d name=%s", grp.Name, row.Id, row.Name)
				}
				if row.Id != grp.RootMenuId && !strings.Contains(row.Tree, rootTreeToken) {
					allSafe = false
					t.Logf("菜单 %d 不在模块 %s 根子树下 tree=%q", row.Id, grp.Name, row.Tree)
				}
			}
		}
		collabCheck(t, "S9 模块菜单子树不含平台专属菜单", allSafe, "approval/cms menu trees safe")

		if _, terr := isc.SysPackage().ModuleGroups(adminCtx); terr == nil {
			t.Error("S9 租户身份调用 ModuleGroups 应被拒绝")
		} else {
			t.Logf("  [PASS] %-52s %s", "S9 租户身份读取模块分组被拒", terr.Error())
		}
	})

	// ---------------- S10 门户只读接口安全过滤 ----------------
	t.Run("S10_门户只读过滤", func(t *testing.T) {
		prefix := "S10POR-" + suffix + "-"
		setCollabPublishConfig(t, adminCtx, false, "gov_single_publish", false)
		menuId := createCollabMenu(t, adminCtx, "S10栏目", "s10_menu_"+suffix, cmsconsts.NeedApprovalFollow, "")

		pubArticleId := createCollabArticle(t, adminCtx, menuId, prefix+"已发布")
		if _, err := cmsservice.SysArticle().Publish(adminCtx, &cmsin.ArticlePublishInp{Id: pubArticleId}); err != nil {
			t.Fatalf("S10 发布文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, pubArticleId, cmsconsts.ArticleStatusPublished, 3*time.Second)

		draftId := createCollabArticle(t, adminCtx, menuId, prefix+"草稿")

		offlineId := createCollabArticle(t, adminCtx, menuId, prefix+"下线")
		if _, err := cmsservice.SysArticle().Publish(adminCtx, &cmsin.ArticlePublishInp{Id: offlineId}); err != nil {
			t.Fatalf("S10 发布待下线文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, offlineId, cmsconsts.ArticleStatusPublished, 3*time.Second)
		if err := cmsservice.SysArticle().Offline(adminCtx, &cmsin.ArticleOfflineInp{Id: offlineId}); err != nil {
			t.Fatalf("S10 下线文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, offlineId, cmsconsts.ArticleStatusOffline, 3*time.Second)

		setCollabPublishConfig(t, adminCtx, true, "gov_single_publish", false)
		pendingId := createCollabArticle(t, adminCtx, menuId, prefix+"审批中")
		pubPending, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: pendingId})
		if err != nil {
			t.Fatalf("S10 提交审批中文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, pendingId, cmsconsts.ArticleStatusPending, 3*time.Second)

		rejectedId := createCollabArticle(t, adminCtx, menuId, prefix+"已驳回")
		pubRejected, err := cmsservice.SysArticle().Publish(submitterCtx, &cmsin.ArticlePublishInp{Id: rejectedId})
		if err != nil {
			t.Fatalf("S10 提交驳回文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, rejectedId, cmsconsts.ArticleStatusPending, 3*time.Second)
		rejectTask, _ := waitPendingTask(t, adminCtx, pubRejected.InstanceId, 5*time.Second)
		if err = isc.BizApproval().RejectTask(adminCtx, &mainsysin.BizApprovalTaskActionInp{TaskId: rejectTask, Comment: "S10驳回"}); err != nil {
			t.Fatalf("S10 驳回失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, rejectedId, cmsconsts.ArticleStatusRejected, 8*time.Second)

		list, total, err := cmsservice.SysPortal().Articles(context.Background(), &cmsin.PortalListInp{
			PageReq:  form.PageReq{Page: 1, PerPage: 100},
			TenantId: 8,
			Keyword:  prefix,
		})
		if err != nil {
			t.Fatalf("S10 门户查询失败: %v", err)
		}
		ids := map[int64]bool{}
		for _, item := range list {
			ids[item.Id] = true
		}
		onlyPublished := ids[pubArticleId] &&
			!ids[draftId] && !ids[offlineId] && !ids[pendingId] && !ids[rejectedId]
		for _, item := range list {
			view := getCollabArticle(t, adminCtx, item.Id)
			if view.PublishStatus != cmsconsts.ArticleStatusPublished {
				onlyPublished = false
			}
		}
		collabCheck(t, "S10 门户仅返回已发布文章", onlyPublished && total == len(list),
			fmt.Sprintf("ids=%d total=%d", len(ids), total))

		if _, err = cmsservice.SysPortal().Article(context.Background(), &cmsin.PortalArticleViewInp{TenantId: 8, Id: draftId}); err == nil {
			t.Error("S10 门户详情不应返回草稿文章")
		} else {
			t.Logf("  [PASS] %-52s %s", "S10 门户详情隐藏草稿", err.Error())
		}
		detail, err := cmsservice.SysPortal().Article(context.Background(), &cmsin.PortalArticleViewInp{TenantId: 8, Id: pubArticleId})
		collabCheck(t, "S10 门户详情可读取已发布文章", err == nil && detail != nil && detail.Title == prefix+"已发布" && strings.Contains(detail.Content, prefix+"已发布"),
			fmt.Sprintf("err=%v", err))

		leakList, leakTotal, leakErr := cmsservice.SysPortal().Articles(context.Background(), &cmsin.PortalListInp{
			PageReq:  form.PageReq{Page: 1, PerPage: 100},
			TenantId: 99,
			Keyword:  prefix,
		})
		collabCheck(t, "S10 其他租户门户不可见目标租户文章", leakErr == nil && leakTotal == 0 && len(leakList) == 0,
			fmt.Sprintf("total=%d err=%v", leakTotal, leakErr))

		_, _ = cmsservice.SysPortal().Menus(context.Background(), &cmsin.PortalMenuInp{TenantId: 8})
		site, siteErr := cmsservice.SysPortal().Site(context.Background(), &cmsin.PortalSiteInp{TenantId: 8})
		collabCheck(t, "S10 门户网站配置可读", siteErr == nil && site != nil && site.SiteName != "",
			fmt.Sprintf("site=%+v err=%v", site, siteErr))

		// 清理审批中实例
		_ = isc.BizApproval().CancelApproval(submitterCtx, &mainsysin.BizApprovalCancelInp{
			BizType: cmsconsts.ApprovalBizTypeArticle, BizId: pendingId, InstanceId: pubPending.InstanceId, Reason: "S10清理",
		})
		waitCollabArticleStatus(t, adminCtx, pendingId, cmsconsts.ArticleStatusDraft, 5*time.Second)
	})

	// =========================================================================
	// S11: 加固回归（已发布禁原地改 / 顶级栏目防环 / 停用栏目隐藏文章 / 门户路由不双前缀）
	// =========================================================================
	t.Run("S11_HardeningAndPortalRoute", func(t *testing.T) {
		setCollabPublishConfig(t, adminCtx, false, "gov_single_publish", false)
		rootCode := fmt.Sprintf("root_cycle_%d", time.Now().UnixNano())
		if err := cmsservice.SysMenu().Edit(adminCtx, &cmsin.MenuEditInp{
			Pid: 0, Name: "顶级防环栏目", Code: rootCode, MenuType: cmsconsts.MenuTypeContent, ShowInNav: 1, Status: consts.StatusEnabled,
		}); err != nil {
			t.Fatalf("S11 创建顶级栏目失败: %v", err)
		}
		rootVal, _ := g.DB().Model(cmsconsts.TableMenu).Ctx(context.Background()).
			Where("tenant_id", 8).Where("code", rootCode).WhereNull("deleted_at").Value("id")
		rootId := rootVal.Int64()

		childCode := fmt.Sprintf("child_cycle_%d", time.Now().UnixNano())
		if err := cmsservice.SysMenu().Edit(adminCtx, &cmsin.MenuEditInp{
			Pid: rootId, Name: "子防环栏目", Code: childCode, MenuType: cmsconsts.MenuTypeContent, ShowInNav: 1, Status: consts.StatusEnabled,
		}); err != nil {
			t.Fatalf("S11 创建子栏目失败: %v", err)
		}
		childVal, _ := g.DB().Model(cmsconsts.TableMenu).Ctx(context.Background()).
			Where("tenant_id", 8).Where("code", childCode).WhereNull("deleted_at").Value("id")
		childId := childVal.Int64()

		if err := cmsservice.SysMenu().Edit(adminCtx, &cmsin.MenuEditInp{
			Id: rootId, Pid: childId, Name: "顶级防环栏目", Code: rootCode, MenuType: cmsconsts.MenuTypeContent, ShowInNav: 1, Status: consts.StatusEnabled,
		}); err == nil {
			t.Error("S11 将顶级栏目移到自己子栏目下应被防环拦截")
		} else {
			t.Logf("  [PASS] %-52s %s", "S11 顶级栏目移至子栏目被防环拦截", err.Error())
		}

		// 已发布文章禁止原地编辑绕过审批，且所属栏目停用后门户不可见
		artId := createCollabArticle(t, adminCtx, childId, "S11加固文章")
		if _, err := cmsservice.SysArticle().Publish(adminCtx, &cmsin.ArticlePublishInp{Id: artId}); err != nil {
			t.Fatalf("S11 发布文章失败: %v", err)
		}
		waitCollabArticleStatus(t, adminCtx, artId, cmsconsts.ArticleStatusPublished, 3*time.Second)

		if _, err := cmsservice.SysArticle().Edit(adminCtx, &cmsin.ArticleEditInp{
			Id: artId, MenuId: childId, Title: "S11越权篡改已发布文章", Content: "<p>tampered</p>",
		}); err == nil {
			t.Error("S11 已发布文章不应允许原地编辑绕过审批")
		} else {
			t.Logf("  [PASS] %-52s %s", "S11 已发布文章禁止原地编辑", err.Error())
		}

		if err := cmsservice.SysMenu().Status(adminCtx, &cmsin.MenuStatusInp{Id: childId, Status: consts.StatusDisable}); err != nil {
			t.Fatalf("S11 停用栏目失败: %v", err)
		}
		if _, err := cmsservice.SysPortal().Article(context.Background(), &cmsin.PortalArticleViewInp{TenantId: 8, Id: artId}); err == nil {
			t.Error("S11 停用栏目下的文章不应在门户详情可见")
		} else {
			t.Logf("  [PASS] %-52s %s", "S11 停用栏目文章门户详情隐藏", err.Error())
		}

		// 门户 API 路由前缀校验（不产生 /api/cms/cms/articles 双前缀）
		reqPath := gmeta.Get(portalapi.ArticlesReq{}, "path").String()
		prefix := addons.RouterPrefix(context.Background(), consts.AppApi, "cms")
		fullPath := prefix + reqPath
		collabCheck(t, "S11 门户前缀与路径拼接无双 /cms", reqPath == "/articles" && prefix == "/api/cms" && fullPath == "/api/cms/articles", fullPath)
	})
}

func boolPtr(m *cmsin.ConfigMetaModel) bool {
	if m == nil {
		return false
	}
	return m.ApprovalEnabled
}

func lenFlows(m *cmsin.ConfigMetaModel) int {
	if m == nil {
		return -1
	}
	return len(m.Flows)
}

func msgOf(m *cmsin.ConfigMetaModel) string {
	if m == nil {
		return ""
	}
	return m.Message
}
