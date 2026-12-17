package sys_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"hotgo/addons/approval/consts"
	approvalin "hotgo/addons/approval/model/input/sysin"
	approvalservice "hotgo/addons/approval/service"
	"hotgo/internal/model/input/form"
)

func catFindByCode(t *testing.T, list []*approvalin.FlowCategoryModel, code string) *approvalin.FlowCategoryModel {
	t.Helper()
	for _, item := range list {
		if item != nil && item.Code == code {
			return item
		}
	}
	t.Fatalf("未找到分类 code=%s", code)
	return nil
}

func catFindInTree(nodes []*approvalin.FlowCategoryModel, id int64) *approvalin.FlowCategoryModel {
	for _, item := range nodes {
		if item == nil {
			continue
		}
		if item.Id == id {
			return item
		}
		if found := catFindInTree(item.Children, id); found != nil {
			return found
		}
	}
	return nil
}

func TestApprovalCategoryTree(t *testing.T) {
	approvalTenantVerifyDB(t)
	adminCtx := v2AdminCtx()
	tenantBCtx := approvalTenantCtx(99, 800, "tenantb", "租户B管理员", "tenant")
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	// 1) 种子分类在分类树中可见
	initial, err := approvalservice.SysFlow().Categories(adminCtx)
	if err != nil {
		t.Fatalf("读取流程分类失败: %v", err)
	}
	finance := catFindByCode(t, initial.List, consts.CategoryFinance)
	approvalTenantCheck(t, "种子分类 finance 存在且名称正确", finance.Name == "财务审批", finance.Name)

	// 2) 新增根分类与子分类
	rootCode := "cat_root_" + suffix
	childCode := "cat_child_" + suffix
	if err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Pid: 0, Name: "测试根分类", Code: rootCode, Sort: 99,
	}); err != nil {
		t.Fatalf("创建根分类失败: %v", err)
	}
	afterRoot, err := approvalservice.SysFlow().Categories(adminCtx)
	if err != nil {
		t.Fatalf("读取分类失败: %v", err)
	}
	root := catFindByCode(t, afterRoot.List, rootCode)
	if err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Pid: root.Id, Name: "测试子分类", Code: childCode, Sort: 1,
	}); err != nil {
		t.Fatalf("创建子分类失败: %v", err)
	}
	afterChild, err := approvalservice.SysFlow().Categories(adminCtx)
	if err != nil {
		t.Fatalf("读取分类失败: %v", err)
	}
	child := catFindByCode(t, afterChild.List, childCode)
	rootInTree := catFindInTree(afterChild.Tree, root.Id)
	approvalTenantCheck(t, "分类树挂载父子关系",
		rootInTree != nil && len(rootInTree.Children) > 0 && rootInTree.Children[0].Id == child.Id,
		fmt.Sprintf("root=%d child=%d", root.Id, child.Id))

	// 3) 编码重复、非法编码与循环父级校验
	err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Pid: 0, Name: "重复编码", Code: rootCode, Sort: 1,
	})
	approvalTenantCheck(t, "重复编码被拒绝", err != nil && strings.Contains(err.Error(), "已存在"), fmt.Sprintf("%v", err))
	err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Pid: 0, Name: "非法编码", Code: "bad code!", Sort: 1,
	})
	approvalTenantCheck(t, "非法编码被拒绝", err != nil && strings.Contains(err.Error(), "仅支持"), fmt.Sprintf("%v", err))
	err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Id: root.Id, Pid: child.Id, Name: "测试根分类", Code: rootCode, Sort: 99,
	})
	approvalTenantCheck(t, "不能把父分类移动到子分类下", err != nil && strings.Contains(err.Error(), "自身或子分类"), fmt.Sprintf("%v", err))
	err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Id: child.Id, Pid: root.Id, Name: "测试子分类改名", Code: "changed_code", Sort: 1,
	})
	approvalTenantCheck(t, "分类编码创建后不可修改", err != nil && strings.Contains(err.Error(), "不可修改"), fmt.Sprintf("%v", err))

	// 4) 编辑分类名称并校验流程列表分类名联动
	if err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Id: child.Id, Pid: root.Id, Name: "测试子分类改名", Code: childCode, Sort: 2,
	}); err != nil {
		t.Fatalf("更新子分类失败: %v", err)
	}
	flowKey := fmt.Sprintf("cat_flow_%s", suffix)
	flowTree := v2ChainTree(v2ApproverNode("cat_node", "分类审批", []string{"8"}, "single"))
	flowRes, err := approvalservice.SysFlow().Publish(adminCtx, &approvalin.FlowSaveInp{
		FlowKey: flowKey, Name: "分类测试流程", Category: childCode, TreeJson: flowTree,
		AdvancedJson: v2FlowAdvanced(), Status: 1, Sort: 100,
	})
	if err != nil {
		t.Fatalf("创建分类测试流程失败: %v", err)
	}
	if flowRes == nil || flowRes.Id <= 0 {
		t.Fatalf("创建分类测试流程未返回ID")
	}
	t.Cleanup(func() {
		_ = approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: flowRes.Id})
		_ = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: child.Id})
		_ = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: root.Id})
	})

	list, _, err := approvalservice.SysFlow().List(adminCtx, &approvalin.FlowListInp{
		PageReq: form.PageReq{Page: 1, PerPage: 50}, Category: rootCode,
	})
	if err != nil {
		t.Fatalf("按父分类筛选流程失败: %v", err)
	}
	foundFlow := false
	for _, item := range list {
		if item != nil && item.FlowKey == flowKey {
			foundFlow = true
			approvalTenantCheck(t, "父分类筛选包含子分类流程且分类名联动",
				item.CategoryName == "测试子分类改名", fmt.Sprintf("%s/%s", item.Category, item.CategoryName))
		}
	}
	approvalTenantCheck(t, "父分类筛选命中子分类下流程", foundFlow, flowKey)

	// 5) 删除保护：含子分类 / 含流程均拒绝
	err = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: root.Id})
	approvalTenantCheck(t, "存在子分类时禁止删除", err != nil && strings.Contains(err.Error(), "子分类"), fmt.Sprintf("%v", err))
	err = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: child.Id})
	approvalTenantCheck(t, "分类下存在流程时禁止删除", err != nil && strings.Contains(err.Error(), "流程"), fmt.Sprintf("%v", err))

	// 6) 跨租户隔离：租户B看不到且不能删除租户A分类
	resB, err := approvalservice.SysFlow().Categories(tenantBCtx)
	if err != nil {
		t.Fatalf("租户B读取分类失败: %v", err)
	}
	leaked := false
	for _, item := range resB.List {
		if item != nil && (item.Code == rootCode || item.Code == childCode) {
			leaked = true
		}
	}
	approvalTenantCheck(t, "跨租户分类不可见", !leaked, rootCode)
	err = approvalservice.SysFlow().CategoryDelete(tenantBCtx, &approvalin.FlowCategoryDeleteInp{Id: root.Id})
	approvalTenantCheck(t, "跨租户删除分类被拒绝", err != nil, fmt.Sprintf("%v", err))

	// 6b) 外部业务分类标记、子分类继承与发起申请页自动隐藏
	if err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Id: root.Id, Pid: 0, Name: root.Name, Code: root.Code, Sort: root.Sort, IsExternal: true,
	}); err != nil {
		t.Fatalf("设置根分类为外部业务分类失败: %v", err)
	}
	extCats, err := approvalservice.SysFlow().Categories(adminCtx)
	if err != nil {
		t.Fatalf("读取外部业务分类失败: %v", err)
	}
	var rootAfter, childAfter *approvalin.FlowCategoryModel
	for _, item := range extCats.List {
		if item == nil {
			continue
		}
		if item.Id == root.Id {
			rootAfter = item
		} else if item.Id == child.Id {
			childAfter = item
		}
	}
	approvalTenantCheck(t, "外部业务分类标记及子分类级联继承",
		rootAfter != nil && rootAfter.IsExternal && rootAfter.EffectiveExternal &&
			childAfter != nil && !childAfter.IsExternal && childAfter.EffectiveExternal,
		fmt.Sprintf("root=%+v child=%+v", rootAfter, childAfter))

	tplHidden, err := approvalservice.SysApply().Templates(adminCtx, &approvalin.ApplyTemplatesInp{})
	if err != nil {
		t.Fatalf("读取发起申请模板失败: %v", err)
	}
	childFlowFound := false
	govFlowFound := false
	for _, item := range tplHidden.List {
		if item == nil {
			continue
		}
		if item.FlowKey == flowKey {
			childFlowFound = true
		}
		if item.FlowKey == "gov_single_publish" || item.FlowKey == "gov_two_level_publish" {
			govFlowFound = true
		}
	}
	approvalTenantCheck(t, "外部业务分类（含子分类）与归口后的CMS发布流自动隐藏于发起申请页",
		!childFlowFound && !govFlowFound,
		fmt.Sprintf("childFlowFound=%v govFlowFound=%v", childFlowFound, govFlowFound))

	// 切回普通 OA 分类后重新可见
	if err = approvalservice.SysFlow().CategoryEdit(adminCtx, &approvalin.FlowCategoryEditInp{
		Id: root.Id, Pid: 0, Name: root.Name, Code: root.Code, Sort: root.Sort, IsExternal: false,
	}); err != nil {
		t.Fatalf("恢复普通分类失败: %v", err)
	}
	tplVisible, err := approvalservice.SysApply().Templates(adminCtx, &approvalin.ApplyTemplatesInp{})
	if err != nil {
		t.Fatalf("恢复普通分类后读取发起申请模板失败: %v", err)
	}
	restored := false
	for _, item := range tplVisible.List {
		if item != nil && item.FlowKey == flowKey {
			restored = true
		}
	}
	approvalTenantCheck(t, "取消外部业务标记后流程重新出现在发起申请页", restored, flowKey)

	// 7) 清理引用后删除子分类与根分类成功
	if err = approvalservice.SysFlow().Delete(adminCtx, &approvalin.FlowDeleteInp{Id: flowRes.Id}); err != nil {
		t.Fatalf("清理测试流程失败: %v", err)
	}
	if err = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: child.Id}); err != nil {
		t.Fatalf("删除子分类失败: %v", err)
	}
	if err = approvalservice.SysFlow().CategoryDelete(adminCtx, &approvalin.FlowCategoryDeleteInp{Id: root.Id}); err != nil {
		t.Fatalf("删除根分类失败: %v", err)
	}
	finalRes, err := approvalservice.SysFlow().Categories(adminCtx)
	if err != nil {
		t.Fatalf("读取最终分类失败: %v", err)
	}
	stillExists := false
	for _, item := range finalRes.List {
		if item != nil && (item.Code == rootCode || item.Code == childCode) {
			stillExists = true
		}
	}
	approvalTenantCheck(t, "删除后分类列表不再返回", !stillExists, rootCode+","+childCode)
}
