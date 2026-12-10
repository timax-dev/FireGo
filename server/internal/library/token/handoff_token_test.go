package token_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/consts"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
)

func requestWithToken(raw string) *ghttp.Request {
	req := httptest.NewRequest(http.MethodGet, "/tenant/member/info", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	return &ghttp.Request{Request: req.WithContext(gctx.WithCtx(req.Context()))}
}

func TestLoginHandoffKeepsCustomerSingleLogin(t *testing.T) {
	ctx := t.Context()
	cache.InitForTest()
	token.SetConfig(&model.TokenConfig{
		SecretKey:       "dual-plane-handoff-test",
		Expires:         3600,
		AutoRefresh:     true,
		RefreshInterval: 1,
		MaxRefreshTimes: 1,
	})
	cfg, err := gcfg.NewAdapterContent(`{"lock":{"driver":"memory"}}`)
	if err != nil {
		t.Fatalf("初始化内存配置失败: %v", err)
	}
	g.Cfg().SetAdapter(cfg)
	customer := &model.Identity{
		Id: 101, AccountId: 201, TenantId: 301, App: consts.AppAdmin,
		DeptType: consts.DeptTypeTenant, Username: "customer",
	}
	customerToken, _, err := token.Login(ctx, customer)
	if err != nil {
		t.Fatalf("客户登录失败: %v", err)
	}
	originalBind, err := cache.Instance().Get(ctx, token.GetBindKey(customer.App, customer.AccountId))
	if err != nil || originalBind.IsEmpty() {
		t.Fatalf("客户单端绑定键缺失: value=%v err=%v", originalBind, err)
	}

	proxy := *customer
	proxy.ImpersonatedBy = 1
	proxy.ImpersonatorName = "platform-admin"
	proxy.ImpersonateMode = consts.HandoffModeSuper
	handoffToken, _, err := token.LoginHandoff(ctx, &proxy)
	if err != nil {
		t.Fatalf("代理登录失败: %v", err)
	}
	if handoffToken == customerToken {
		t.Fatal("代理 Token 不得与客户 Token 相同")
	}
	bindAfterHandoff, err := cache.Instance().Get(ctx, token.GetBindKey(customer.App, customer.AccountId))
	if err != nil || bindAfterHandoff.String() != originalBind.String() {
		t.Fatalf("代理签发覆盖了客户绑定键: before=%s after=%s err=%v", originalBind.String(), bindAfterHandoff.String(), err)
	}

	// 客户原 Token 与绑定键应在代理认证、续期前后均保持有效。
	gotCustomer, err := token.ParseLoginUser(requestWithToken(customerToken))
	if err != nil || gotCustomer.Id != customer.Id || gotCustomer.ImpersonatedBy != 0 {
		t.Fatalf("客户原 Token 应保持有效: user=%+v err=%v", gotCustomer, err)
	}
	gotProxy, err := token.ParseLoginUser(requestWithToken(handoffToken))
	if err != nil {
		t.Fatalf("代理 Token 无效: %v", err)
	}
	if gotProxy.ImpersonatedBy != proxy.ImpersonatedBy || gotProxy.ImpersonatorName != proxy.ImpersonatorName || gotProxy.ImpersonateMode != proxy.ImpersonateMode {
		t.Fatalf("代理审计字段丢失: %+v", gotProxy)
	}
	tokenKey := token.GetTokenKey(customer.App, token.GetAuthKey(handoffToken))
	value, err := cache.Instance().Get(ctx, tokenKey)
	if err != nil {
		t.Fatalf("读取代理会话失败: %v", err)
	}
	var session *token.Token
	if err = value.Scan(&session); err != nil || session == nil {
		t.Fatalf("解析代理会话失败: session=%+v err=%v", session, err)
	}
	refreshCountBefore := session.RefreshCount
	session.RefreshAt = time.Now().Add(-2 * time.Second).Unix()
	if err = cache.Instance().Set(ctx, tokenKey, session, time.Hour); err != nil {
		t.Fatalf("设置代理续期夹具失败: %v", err)
	}
	if _, err = token.ParseLoginUser(requestWithToken(handoffToken)); err != nil {
		t.Fatalf("代理自动续期请求失败: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		latest, getErr := cache.Instance().Get(ctx, tokenKey)
		var refreshed *token.Token
		if getErr == nil && !latest.IsEmpty() && latest.Scan(&refreshed) == nil && refreshed != nil && refreshed.RefreshCount > refreshCountBefore {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("代理自动续期未发生: session=%+v err=%v", refreshed, getErr)
		}
		time.Sleep(10 * time.Millisecond)
	}
	bindAfterRefresh, err := cache.Instance().Get(ctx, token.GetBindKey(customer.App, customer.AccountId))
	if err != nil || bindAfterRefresh.String() != originalBind.String() {
		t.Fatalf("代理续期写回或覆盖了客户绑定键: before=%s after=%s err=%v", originalBind.String(), bindAfterRefresh.String(), err)
	}

	if err = token.Logout(requestWithToken(handoffToken)); err != nil {
		t.Fatalf("代理登出失败: %v", err)
	}
	if _, err = token.ParseLoginUser(requestWithToken(handoffToken)); err == nil {
		t.Fatal("代理登出后 Token 仍可用")
	}
	if _, err = token.ParseLoginUser(requestWithToken(customerToken)); err != nil {
		t.Fatalf("代理登出影响了客户原 Token: %v", err)
	}
}

func TestLoginHandoffRequiresImpersonator(t *testing.T) {
	_, _, err := token.LoginHandoff(t.Context(), &model.Identity{Id: 101, App: consts.AppAdmin})
	if err == nil {
		t.Fatal("缺少平台操作者时不得签发代理 Token")
	}
}
