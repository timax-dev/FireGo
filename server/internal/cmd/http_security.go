// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import "github.com/gogf/gf/v2/net/ghttp"

// productDebugSurfaceConfig 返回生产模式下需要强制关闭的调试/文档/指纹面配置。
//
// 关闭原因（均为无需登录即可访问的部署指纹泄露面）：
//   - pprof：协程栈与堆快照里带依赖模块的精确版本（如 gogf/gf/v2@v2.10.7）与源码路径，
//     可直接反查 CVE；/pprof/cmdline 还会回显启动参数。
//   - openapiPath / swaggerPath：完整接口契约，暴露全部后台路由与入参结构。
//   - serverAgent：HTTP 响应头 Server 字段（默认 HG HTTP Server），直接暴露框架指纹。
//
// 只做「有用」的定值覆盖，不读配置：即使部署方在 config 里写了 true/非空值，
// 生产模式也必须关闭，避免留下一个配置漏项就重新开门。
func productDebugSurfaceConfig() map[string]any {
	return map[string]any{
		"pprofEnabled": false,
		"openapiPath":  "",
		"swaggerPath":  "",
		"serverAgent":  "",
	}
}

// applyProductSecurityConfig 在生产模式下关闭调试与指纹面，同时保护已加载的 Logger 级别。
//
// GoFrame 的 SetConfigWithMap 会重跑 SetConfig(s.config)，其中 Logger.SetLevelStr(s.config.LogLevel)
// 会把通过 server.logger.level 配置好的日志级别重置回默认 "all"。这里先记录再恢复，
// 避免安全收口产生静默放开日志级别的副作用。
func applyProductSecurityConfig(s *ghttp.Server) error {
	var (
		logger   = s.Logger()
		hasLevel = logger != nil
		level    int
	)
	if hasLevel {
		level = logger.GetLevel()
	}
	if err := s.SetConfigWithMap(productDebugSurfaceConfig()); err != nil {
		return err
	}
	if hasLevel {
		s.Logger().SetLevel(level)
	}
	return nil
}
