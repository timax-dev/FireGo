package middleware

import (
	"strings"
	"testing"
)

func TestCORSResolveOptions(t *testing.T) {
	tests := []struct {
		name           string
		isProduct      bool
		allowedOrigins []string
		requestOrigin  string
		wantAllow      bool
		wantOrigin     string
	}{
		{name: "开发空白名单默认反射来源", requestOrigin: "http://localhost:8001", wantAllow: true, wantOrigin: "http://localhost:8001"},
		{name: "开发无Origin默认通配", wantAllow: true, wantOrigin: "*"},
		{name: "开发白名单命中", allowedOrigins: []string{" http://localhost:8001/ "}, requestOrigin: "http://localhost:8001/", wantAllow: true, wantOrigin: "http://localhost:8001/"},
		{name: "开发白名单拒绝", allowedOrigins: []string{"http://localhost:8001"}, requestOrigin: "https://evil.example", wantAllow: false},
		{name: "生产空白名单failclosed", isProduct: true, requestOrigin: "https://evil.example", wantAllow: false},
		{name: "生产仅空项同样failclosed", isProduct: true, allowedOrigins: []string{" ", "/"}, requestOrigin: "https://evil.example", wantAllow: false},
		{name: "生产白名单精准命中并去末尾斜线", isProduct: true, allowedOrigins: []string{" https://app.example.com/ "}, requestOrigin: "https://app.example.com/", wantAllow: true, wantOrigin: "https://app.example.com/"},
		{name: "生产拒绝非同源子域", isProduct: true, allowedOrigins: []string{"https://app.example.com"}, requestOrigin: "https://evil.app.example.com", wantAllow: false},
		{name: "生产拒绝同源前缀伪造", isProduct: true, allowedOrigins: []string{"https://app.example.com"}, requestOrigin: "https://app.example.com.evil.test", wantAllow: false},
		{name: "生产通配项不盲放", isProduct: true, allowedOrigins: []string{"*"}, requestOrigin: "https://evil.example", wantAllow: false},
		{name: "通配项不影响合法项", isProduct: true, allowedOrigins: []string{"*", "https://app.example.com"}, requestOrigin: "https://app.example.com", wantAllow: true, wantOrigin: "https://app.example.com"},
		{name: "生产同源无Origin无需跨域头", isProduct: true, wantAllow: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, allow := resolveCORSOptions(tt.isProduct, tt.allowedOrigins, tt.requestOrigin)
			if allow != tt.wantAllow {
				t.Fatalf("allow=%v，期望 %v", allow, tt.wantAllow)
			}
			if !allow {
				if opts.AllowOrigin != "" || opts.AllowCredentials != "" {
					t.Fatalf("拒绝跨域时不得输出任何放行配置: %+v", opts)
				}
				return
			}
			if opts.AllowOrigin != tt.wantOrigin {
				t.Errorf("AllowOrigin=%q，期望 %q", opts.AllowOrigin, tt.wantOrigin)
			}
			if opts.AllowCredentials != "true" {
				t.Errorf("放行配置应保留现有 Credentials 行为，实际为 %q", opts.AllowCredentials)
			}
			if tt.isProduct && tt.requestOrigin != "" && opts.AllowOrigin == "*" {
				t.Error("生产 Origin 请求不得使用通配反射")
			}
		})
	}
}

func TestMergeCORSAllowHeaders(t *testing.T) {
	opts, allow := resolveCORSOptions(true, []string{"https://app.example.com"}, "https://app.example.com")
	if !allow {
		t.Fatal("白名单 Origin 应允许跨域")
	}
	if !strings.Contains(opts.AllowHeaders, "X-Tenant-Id") {
		t.Fatalf("默认 AllowHeaders 必须包含代管租户头 X-Tenant-Id，实际=%q", opts.AllowHeaders)
	}
	merged := mergeCORSAllowHeaders(opts.AllowHeaders, "x-tenant-id, X-Custom-Trace, Accept-Language")
	if !strings.Contains(merged, "X-Custom-Trace") {
		t.Fatalf("应合并预检请求的自定义头 X-Custom-Trace，实际=%q", merged)
	}
	if strings.Count(strings.ToLower(merged), "x-tenant-id") != 1 {
		t.Fatalf("合并后不得重复出现 X-Tenant-Id，实际=%q", merged)
	}
}
