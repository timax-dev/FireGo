package middleware

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"
)

func TestCtxPreservesRequestCancellation(t *testing.T) {
	server := ghttp.GetServer("middleware-request-cancellation")
	server.SetSessionStorage(gsession.NewStorageMemory())
	requestCtx, cancel := context.WithCancel(context.Background())
	requestErr := make(chan error, 1)
	server.BindMiddlewareDefault(NewMiddleware().Ctx)
	server.BindHandler("/context", func(r *ghttp.Request) {
		cancel()
		requestErr <- r.Context().Err()
	})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 Context 测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })

	req := httptest.NewRequest("POST", "/context", nil).WithContext(requestCtx)
	recorder := httptest.NewRecorder()
	cancel()
	server.ServeHTTP(recorder, req)
	if err := <-requestErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("主请求应传播 context.Canceled，实际为 %v", err)
	}
}
