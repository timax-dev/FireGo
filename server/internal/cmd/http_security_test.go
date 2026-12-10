// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
)

// TestProductDebugSurfaceConfig 生产模式必须关闭 pprof、OpenAPI/Swagger 与 Server 指纹头。
// 这些均是无需登录即可访问的部署指纹泄露面：pprof 协程栈会带出依赖模块精确版本，
// OpenAPI 暴露全部后台路由与入参结构，serverAgent 暴露框架标识。
func TestProductDebugSurfaceConfig(t *testing.T) {
	cfg := productDebugSurfaceConfig()

	if v, ok := cfg["pprofEnabled"]; !ok || v != false {
		t.Fatalf("pprofEnabled 必须为 false，实际 %v", cfg["pprofEnabled"])
	}
	if v, ok := cfg["openapiPath"]; !ok || v != "" {
		t.Fatalf("openapiPath 必须为空，实际 %v", cfg["openapiPath"])
	}
	if v, ok := cfg["swaggerPath"]; !ok || v != "" {
		t.Fatalf("swaggerPath 必须为空，实际 %v", cfg["swaggerPath"])
	}
	if v, ok := cfg["serverAgent"]; !ok || v != "" {
		t.Fatalf("serverAgent 必须为空，实际 %v", cfg["serverAgent"])
	}
}

// TestApplyProductSecurityConfig 真实 *ghttp.Server 与 ServerConfig 覆盖验证：
// 1) 即使配置预先开启了 pprof/openapi/swagger/serverAgent，覆盖后四项必须全部清零，
//    且不误伤 Address/ClientMaxBodySize 等业务配置；
// 2) 不得破坏已通过 server.logger.level 设定的日志级别。
func TestApplyProductSecurityConfig(t *testing.T) {
	// 1) 验证 GoFrame SetConfigWithMap 底层所用的 gconv.Struct 增量覆盖语义
	sc := ghttp.NewConfig()
	sc.Address = ":8000"
	sc.ClientMaxBodySize = 200 * 1024 * 1024
	sc.PProfEnabled = true
	sc.OpenApiPath = "/api.json"
	sc.SwaggerPath = "/swagger"
	sc.ServerAgent = "HG HTTP Server"

	if err := gconv.Struct(productDebugSurfaceConfig(), &sc); err != nil {
		t.Fatalf("gconv.Struct 覆盖 ServerConfig 失败: %v", err)
	}
	if sc.PProfEnabled || sc.OpenApiPath != "" || sc.SwaggerPath != "" || sc.ServerAgent != "" {
		t.Fatalf("生产安全配置未清零所有调试/指纹项: pprof=%v openapi=%q swagger=%q agent=%q",
			sc.PProfEnabled, sc.OpenApiPath, sc.SwaggerPath, sc.ServerAgent)
	}
	if sc.Address != ":8000" || sc.ClientMaxBodySize != 200*1024*1024 {
		t.Fatalf("生产安全配置误伤其他字段: addr=%q maxBody=%d", sc.Address, sc.ClientMaxBodySize)
	}

	// 2) 验证真实 *ghttp.Server 上应用后 OpenApiPath 清零且 Logger 级别不被重置
	s := ghttp.GetServer("test-product-security-surface")
	if err := s.SetConfigWithMap(map[string]any{
		"pprofEnabled": true,
		"openapiPath":  "/api.json",
		"swaggerPath":  "/swagger",
		"serverAgent":  "HG HTTP Server",
	}); err != nil {
		t.Fatalf("初始化测试 server 配置失败: %v", err)
	}
	// 模拟 gins.Server() 在 SetConfigWithMap 之后加载 server.logger.level = "warn"
	if err := s.Logger().SetLevelStr("warn"); err != nil {
		t.Fatalf("设置测试 Logger 级别失败: %v", err)
	}

	if err := applyProductSecurityConfig(s); err != nil {
		t.Fatalf("applyProductSecurityConfig 失败: %v", err)
	}

	if got := s.GetOpenApiPath(); got != "" {
		t.Fatalf("应用生产安全配置后 OpenApiPath 必须为空，实际 %q", got)
	}
	gotLevel := s.Logger().GetLevel()
	if gotLevel&glog.LEVEL_DEBU != 0 || gotLevel&glog.LEVEL_INFO != 0 || gotLevel&glog.LEVEL_WARN == 0 {
		t.Fatalf("应用生产安全配置不得把 Logger 级别重置为 all，实际 level=%d", gotLevel)
	}
}
