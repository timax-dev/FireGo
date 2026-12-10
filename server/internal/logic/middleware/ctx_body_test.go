package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gsession"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestShouldCaptureRequestBody(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		contentLength int64
		want          bool
	}{
		{name: "普通POST小请求", method: http.MethodPost, path: "/admin/test", contentLength: 1, want: true},
		{name: "GET不读取", method: http.MethodGet, path: "/admin/test", contentLength: 1024, want: false},
		{name: "HEAD不读取", method: http.MethodHead, path: "/admin/test", contentLength: 1024, want: false},
		{name: "OPTIONS不读取", method: http.MethodOptions, path: "/admin/test", contentLength: 1024, want: false},
		{name: "忽略路由不读取", method: http.MethodPost, path: "/admin/upload/file", contentLength: 1, want: false},
		{name: "空体不读取", method: http.MethodPost, path: "/admin/test", contentLength: 0, want: false},
		{name: "未知空体允许限长读取", method: http.MethodPost, path: "/admin/test", contentLength: -1, want: true},
		{name: "64KB边界允许", method: http.MethodPost, path: "/admin/test", contentLength: 64 * 1024, want: true},
		{name: "声明超大包拒绝", method: http.MethodPost, path: "/admin/test", contentLength: 64*1024 + 1, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldCaptureRequestBody(tt.method, tt.path, tt.contentLength, NewMiddleware().NotRecordRequest)
			if got != tt.want {
				t.Fatalf("shouldCaptureRequestBody()=%v，期望 %v", got, tt.want)
			}
		})
	}
}

func TestCtxSkipsOversizedChunkedBody(t *testing.T) {
	body := bytes.Repeat([]byte("x"), 64*1024+1)
	req := httptest.NewRequest(http.MethodPost, "/admin/test", &oneByteReadCloser{reader: bytes.NewReader(body)})
	req.ContentLength = -1
	r := &ghttp.Request{Request: req}
	if got := readCaptureRequestBody(r); !got.IsNil() {
		t.Fatalf("chunked 大包不得读取或整包解析，实际 body=%v", got)
	}
	original, err := io.ReadAll(r.Request.Body)
	if err != nil {
		t.Fatalf("读取保留的大包失败: %v", err)
	}
	if !bytes.Equal(original, body) {
		t.Fatalf("chunked 大包未被完整保留：got=%d want=%d", len(original), len(body))
	}
}

func TestCtxCapturesNormalBody(t *testing.T) {
	body := bytes.NewBufferString(`{"username":"alice"}`)
	r := &ghttp.Request{Request: httptest.NewRequest(http.MethodPost, "/admin/test", body)}
	captured := readCaptureRequestBody(r)
	if captured.Get("username").String() != "alice" {
		t.Fatalf("正常小请求应保持采集，实际为 %s", captured.MustToJsonString())
	}
}

func TestCtxHandlesNilRequestBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/admin/test", nil)
	req.Body = nil
	r := &ghttp.Request{Request: req}
	if got := readCaptureRequestBody(r); !got.IsNil() {
		t.Fatalf("nil 请求体应安全返回空 JSON，实际=%v", got)
	}
}

func TestCtxDoesNotCreateFakeMiddlewareSpan(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	ctx, err := gtrace.WithTraceID(t.Context(), "0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("middleware-no-fake-span")
	server.SetSessionStorage(gsession.NewStorageMemory())
	server.BindMiddlewareDefault(NewMiddleware().Ctx)
	server.BindHandler("/context", func(r *ghttp.Request) {})
	server.SetPort(0)
	if err := server.Start(); err != nil {
		t.Fatalf("初始化 Tracing 测试服务器失败: %v", err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	mtSetCfg(t, "jaeger.switch", true)
	t.Cleanup(func() { mtSetCfg(t, "jaeger.switch", false) })

	server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/context", nil).WithContext(ctx))
	for _, span := range sr.Ended() {
		if span.Name() == "middleware.ctx" {
			t.Fatalf("Ctx 不得再创建立即结束的 middleware.ctx span")
		}
	}
}

type oneByteReadCloser struct {
	reader *bytes.Reader
}

func (r *oneByteReadCloser) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.reader.Read(p)
}

func (r *oneByteReadCloser) Close() error { return nil }
