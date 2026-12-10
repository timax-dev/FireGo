package middleware

import (
	"context"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gsession"

	"hotgo/internal/global"
)

type preFilterPlainInput struct {
	Name string `json:"name" v:"required#name is required"`
}

type preFilterPlainResponse struct {
	Name string `json:"name"`
}

type preFilterFilteredInput struct {
	Name string `json:"name" v:"required#name is required"`
}

func (in *preFilterFilteredInput) Filter(ctx context.Context) error {
	in.Name = strings.TrimSpace(in.Name) + "-filtered"
	return nil
}

type preFilterController struct{}

func (c *preFilterController) Plain(ctx context.Context, req *preFilterPlainInput) (res *preFilterPlainResponse, err error) {
	return &preFilterPlainResponse{Name: req.Name}, nil
}

func (c *preFilterController) Filtered(ctx context.Context, req *preFilterFilteredInput) (res *preFilterPlainResponse, err error) {
	return &preFilterPlainResponse{Name: req.Name}, nil
}

func TestNewRequestInput(t *testing.T) {
	pointer := newRequestInput(reflect.TypeOf(&preFilterPlainInput{}))
	if pointer.Kind() != reflect.Ptr || pointer.IsNil() || pointer.Type() != reflect.TypeOf(&preFilterPlainInput{}) {
		t.Fatalf("指针类型应构造可绑定的指针: %v", pointer.Type())
	}
	value := newRequestInput(reflect.TypeOf(preFilterPlainInput{}))
	if value.Kind() != reflect.Struct || !value.CanAddr() || value.Type() != reflect.TypeOf(preFilterPlainInput{}) {
		t.Fatalf("非指针类型应构造可寻址零值，不能 Elem panic: %v", value.Type())
	}
}

func TestPreFilterSkipsNonFilterAndRunsFilter(t *testing.T) {
	server := ghttp.GetServer("middleware-pre-filter")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(NewMiddleware().PreFilter, func(r *ghttp.Request) {
			r.Middleware.Next()
			if res, ok := r.GetHandlerResponse().(*preFilterPlainResponse); ok {
				r.Response.Write(res.Name)
			}
		})
		group.Bind(new(preFilterController))
	})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 PreFilter 测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	resetPreFilterRouteCache(t)

	for _, route := range server.GetRoutes() {
		if route.Handler == nil || route.Handler.Router == nil {
			continue
		}
		t.Logf("registered route: %s %s, strict=%v", route.Handler.Router.Method, route.Handler.Router.Uri, route.Handler.Info.IsStrictRoute)
	}
	for _, tc := range []struct {
		path string
		body string
		want string
	}{
		{path: "/plain", body: `{"name":"alice"}`, want: "alice"},
		{path: "/filtered", body: `{"name":" alice "}`, want: "alice-filtered"},
	} {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body)))
		responseBody := recorder.Body.String()
		if recorder.Code != 200 || !strings.Contains(responseBody, tc.want) {
			t.Errorf("%s 应正常执行，status=%d body=%s", tc.path, recorder.Code, responseBody)
		}
	}
}

func TestPreFilterRecoversFilterPanic(t *testing.T) {
	server := ghttp.GetServer("middleware-pre-filter-panic")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(NewMiddleware().PreFilter, func(r *ghttp.Request) {
			fmt.Fprint(r.Response.Writer, "panic-recovered")
		})
		group.Bind(new(preFilterPanicController))
	})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 PreFilter panic 测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	resetPreFilterRouteCache(t)

	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest("POST", "/panic", strings.NewReader(`{}`)))
	if !strings.Contains(recorder.Body.String(), "filter panic") || strings.Contains(recorder.Body.String(), "must-not-run") {
		t.Fatalf("Filter panic 必须经 validate.PreFilter 恢复并停止后续路由: %s", recorder.Body.String())
	}
}

type preFilterPanicInput struct{}

func (in *preFilterPanicInput) Filter(context.Context) error { panic("filter panic") }

type preFilterPanicController struct{}

func (c *preFilterPanicController) Panic(context.Context, *preFilterPanicInput) (*preFilterPlainResponse, error) {
	return &preFilterPlainResponse{Name: "must-not-run"}, nil
}

func TestPreFilterInvalidNonFilterRequestHandledOnceByRoute(t *testing.T) {
	server := ghttp.GetServer("middleware-pre-filter-single-validation")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(NewMiddleware().PreFilter, func(r *ghttp.Request) {
			fmt.Fprintf(r.Response.Writer, "next-called;")
			r.Middleware.Next()
		})
		group.Bind(new(preFilterController))
	})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 PreFilter 校验测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	resetPreFilterRouteCache(t)

	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest("POST", "/plain", strings.NewReader(`{}`)))
	if !strings.Contains(recorder.Body.String(), "next-called") {
		t.Fatalf("非 Filter 路由应跳过 PreFilter 解析并进入规范路由单次校验: %s", recorder.Body.String())
	}
}

func resetPreFilterRouteCache(t *testing.T) {
	t.Helper()
	original := preFilterRequestRoute
	preFilterRequestRoute = func(r *ghttp.Request) *global.HTTPRouter {
		for _, item := range r.Server.GetRoutes() {
			if item.Handler != nil && item.Handler.Router != nil &&
				item.Handler.Router.Uri == r.URL.Path && item.Handler.Info.IsStrictRoute {
				return &global.HTTPRouter{RouterItem: item}
			}
		}
		return nil
	}
	t.Cleanup(func() { preFilterRequestRoute = original })
}
