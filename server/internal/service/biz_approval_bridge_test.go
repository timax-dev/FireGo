package service

import (
	"context"
	"sort"
	"sync"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
)

type stubBizApproval struct{}

func (s *stubBizApproval) IsAvailable(ctx context.Context) bool { return true }

func (s *stubBizApproval) ListEnabledFlows(ctx context.Context, category string) ([]*sysin.BizApprovalFlowOption, error) {
	return []*sysin.BizApprovalFlowOption{{FlowKey: "gov_single_publish", Name: "单级审批", Category: category}}, nil
}

func (s *stubBizApproval) SubmitApproval(ctx context.Context, in *sysin.BizApprovalSubmitInp) (*sysin.BizApprovalSubmitModel, error) {
	return &sysin.BizApprovalSubmitModel{InstanceId: "inst-1", CurrentNode: "初审", Status: "active"}, nil
}

func (s *stubBizApproval) CancelApproval(ctx context.Context, in *sysin.BizApprovalCancelInp) error {
	return nil
}

func (s *stubBizApproval) GetBizApprovalStatus(ctx context.Context, in *sysin.BizApprovalStatusInp) (*sysin.BizApprovalStatusModel, error) {
	return &sysin.BizApprovalStatusModel{InstanceId: "inst-1", Status: "active"}, nil
}

func (s *stubBizApproval) ListTodoTasks(ctx context.Context, in *sysin.BizApprovalTaskQuery) ([]*sysin.BizApprovalTaskItem, int, error) {
	return []*sysin.BizApprovalTaskItem{{TaskId: "task-1", InstanceId: "inst-1"}}, 1, nil
}

func (s *stubBizApproval) ApproveTask(ctx context.Context, in *sysin.BizApprovalTaskActionInp) error {
	return nil
}

func (s *stubBizApproval) RejectTask(ctx context.Context, in *sysin.BizApprovalTaskActionInp) error {
	return nil
}

func (s *stubBizApproval) TransferTask(ctx context.Context, in *sysin.BizApprovalTransferInp) error {
	return nil
}

type stubBizCallback struct {
	bizType string
	events  []*sysin.BizApprovalEvent
}

func (c *stubBizCallback) OnApprovalEvent(ctx context.Context, evt *sysin.BizApprovalEvent) error {
	c.events = append(c.events, evt)
	return nil
}

func TestBizApprovalBridge(t *testing.T) {
	// 保存并恢复全局注册状态，避免污染同包其他用例。
	origApproval := BizApproval()
	origCallbacks := map[string]IBizApprovalCallback{}
	origModules := map[string]*sysin.BizApprovalModuleMeta{}
	bizApprovalMu.RLock()
	for k, v := range bizApprovalCallbacks {
		origCallbacks[k] = v
	}
	for k, v := range bizApprovalModules {
		origModules[k] = v
	}
	bizApprovalMu.RUnlock()
	t.Cleanup(func() {
		RegisterBizApproval(origApproval)
		bizApprovalMu.Lock()
		bizApprovalCallbacks = origCallbacks
		bizApprovalModules = origModules
		bizApprovalMu.Unlock()
	})

	ctx := context.Background()

	t.Run("未注册时安全判空不 panic", func(t *testing.T) {
		RegisterBizApproval(nil)
		bizApprovalMu.Lock()
		bizApprovalCallbacks = map[string]IBizApprovalCallback{}
		bizApprovalModules = map[string]*sysin.BizApprovalModuleMeta{}
		bizApprovalMu.Unlock()

		if HasBizApproval() {
			t.Fatal("未注册时 HasBizApproval 应为 false")
		}
		if BizApproval() != nil {
			t.Fatal("未注册时 BizApproval 应返回 nil")
		}
		if got := ListBizApprovalCallbackTypes(); len(got) != 0 {
			t.Fatalf("未注册回调时类型列表应为空，实际 %v", got)
		}
	})

	t.Run("注册后可调用契约方法", func(t *testing.T) {
		RegisterBizApproval(&stubBizApproval{})
		if !HasBizApproval() {
			t.Fatal("注册后 HasBizApproval 应为 true")
		}
		impl := BizApproval()
		if impl == nil {
			t.Fatal("注册后 BizApproval 不应为 nil")
		}
		if !impl.IsAvailable(ctx) {
			t.Fatal("IsAvailable 应为 true")
		}
		flows, err := impl.ListEnabledFlows(ctx, "gov")
		if err != nil || len(flows) != 1 || flows[0].FlowKey != "gov_single_publish" {
			t.Fatalf("ListEnabledFlows 结果异常: flows=%v err=%v", flows, err)
		}
		sub, err := impl.SubmitApproval(ctx, &sysin.BizApprovalSubmitInp{BizType: "cms_article", BizId: 1})
		if err != nil || sub.InstanceId != "inst-1" {
			t.Fatalf("SubmitApproval 结果异常: %v err=%v", sub, err)
		}
		if err = impl.CancelApproval(ctx, &sysin.BizApprovalCancelInp{InstanceId: "inst-1"}); err != nil {
			t.Fatalf("CancelApproval 失败: %v", err)
		}
		status, err := impl.GetBizApprovalStatus(ctx, &sysin.BizApprovalStatusInp{InstanceId: "inst-1"})
		if err != nil || status.Status != "active" {
			t.Fatalf("GetBizApprovalStatus 结果异常: %v err=%v", status, err)
		}
	})

	t.Run("按 bizType 注册与查找回调", func(t *testing.T) {
		cbArticle := &stubBizCallback{bizType: "cms_article"}
		cbOrder := &stubBizCallback{bizType: "order"}
		RegisterBizApprovalCallback("cms_article", cbArticle)
		RegisterBizApprovalCallback("order", cbOrder)
		RegisterBizApprovalCallback("", &stubBizCallback{}) // 空类型应被忽略

		if got := GetBizApprovalCallback("cms_article"); got != cbArticle {
			t.Fatal("cms_article 回调未命中")
		}
		if got := GetBizApprovalCallback("order"); got != cbOrder {
			t.Fatal("order 回调未命中")
		}
		if got := GetBizApprovalCallback("unknown"); got != nil {
			t.Fatal("未注册 bizType 应返回 nil")
		}

		types := ListBizApprovalCallbackTypes()
		sort.Strings(types)
		if len(types) != 2 || types[0] != "cms_article" || types[1] != "order" {
			t.Fatalf("回调类型列表异常: %v", types)
		}

		evt := &sysin.BizApprovalEvent{TenantId: 8, BizType: "cms_article", BizId: 12, EventType: sysin.BizApprovalEventApproved}
		if err := cbArticle.OnApprovalEvent(ctx, evt); err != nil {
			t.Fatalf("OnApprovalEvent 失败: %v", err)
		}
		if len(cbArticle.events) != 1 || cbArticle.events[0].EventType != sysin.BizApprovalEventApproved {
			t.Fatalf("回调事件未记录: %+v", cbArticle.events)
		}

		// 覆盖同一 bizType 应替换旧回调。
		replacement := &stubBizCallback{bizType: "cms_article"}
		RegisterBizApprovalCallback("cms_article", replacement)
		if got := GetBizApprovalCallback("cms_article"); got != replacement {
			t.Fatal("重复注册同一 bizType 应覆盖")
		}
	})

	t.Run("并发注册与读取安全", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				cb := &stubBizCallback{}
				RegisterBizApprovalCallback("concurrent", cb)
				_ = GetBizApprovalCallback("concurrent")
				_ = ListBizApprovalCallbackTypes()
				_ = HasBizApproval()
			}(i)
		}
		wg.Wait()
		if GetBizApprovalCallback("concurrent") == nil {
			t.Fatal("并发注册后回调应可读取")
		}
	})

	t.Run("标准业务模块元数据与回调一体化注册", func(t *testing.T) {
		bizApprovalMu.Lock()
		bizApprovalCallbacks = map[string]IBizApprovalCallback{}
		bizApprovalModules = map[string]*sysin.BizApprovalModuleMeta{}
		bizApprovalMu.Unlock()

		cb := &stubBizCallback{bizType: "contract_sign"}
		RegisterBizApprovalModule(&sysin.BizApprovalModuleMeta{
			BizType:     "contract_sign",
			AddonName:   "contract",
			ModuleLabel: "合同管理 · 合同用印",
			JumpPath:    "/contract/list",
			Fields: []*sysin.BizApprovalField{
				{Name: "contractAmount", Label: "合同金额", Type: "number"},
			},
			Events: []string{sysin.BizApprovalEventApproved, sysin.BizApprovalEventRejected},
		}, cb)
		// 同时验证旧版仅注册回调的兼容回退
		RegisterBizApprovalCallback("legacy_order", &stubBizCallback{bizType: "legacy_order"})

		got := GetBizApprovalModule("contract_sign")
		if got == nil || got.ModuleLabel != "合同管理 · 合同用印" || !got.HasCallback || len(got.Fields) != 1 {
			t.Fatalf("标准模块元数据读取异常: %+v", got)
		}
		// 校验防御性拷贝：修改返回值不污染全局注册表
		got.Fields[0].Label = "被篡改"
		if GetBizApprovalModule("contract_sign").Fields[0].Label != "合同金额" {
			t.Fatal("GetBizApprovalModule 应返回防御性拷贝")
		}
		list := ListBizApprovalModules()
		if len(list) != 2 || list[0].BizType != "contract_sign" || list[1].BizType != "legacy_order" {
			t.Fatalf("模块列表排序或兼容回退异常: %+v", list)
		}
	})
}

func TestFormDataSourceRegistry(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		User: &model.Identity{Id: 11, TenantId: 8},
	})
	key := "bridge_custom_ds_test"
	t.Cleanup(func() { UnregisterFormDataSource(key) })

	var gotTenant int64
	RegisterFormDataSource(&sysin.FormDataSourceMeta{
		Key: key, Label: "测试数据源", Description: "registry test",
	}, func(ctx context.Context, tenantId int64, keyword string, params map[string]interface{}) ([]*sysin.FormDataSourceOption, error) {
		gotTenant = tenantId
		return []*sysin.FormDataSourceOption{{
			Label: "选项-" + keyword,
			Value: "v1",
			Children: []*sysin.FormDataSourceOption{
				{Label: "子项", Value: "v1-1"},
			},
			Extra: map[string]interface{}{"tenant": tenantId},
		}}, nil
	})

	found := false
	for _, meta := range ListFormDataSources() {
		if meta != nil && meta.Key == key && meta.Label == "测试数据源" {
			found = true
		}
	}
	if !found {
		t.Fatalf("已注册数据源未出现在列表: %+v", ListFormDataSources())
	}

	opts, err := QueryFormDataSource(ctx, &sysin.FormDataSourceQueryInp{
		Key: key, Keyword: "abc", Params: map[string]interface{}{"tenantId": 99},
	})
	if err != nil {
		t.Fatalf("查询自定义数据源失败: %v", err)
	}
	if gotTenant != 8 || len(opts) != 1 || opts[0].Label != "选项-abc" || len(opts[0].Children) != 1 {
		t.Fatalf("数据源解析结果异常: tenant=%d opts=%+v", gotTenant, opts)
	}

	if _, err = QueryFormDataSource(ctx, &sysin.FormDataSourceQueryInp{Key: "missing_ds"}); err == nil {
		t.Fatal("未注册数据源应返回错误")
	}
	noTenantCtx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		User: &model.Identity{Id: 1, TenantId: 0},
	})
	if _, err = QueryFormDataSource(noTenantCtx, &sysin.FormDataSourceQueryInp{Key: key}); err == nil {
		t.Fatal("缺少租户身份应拒绝查询数据源")
	}
}
