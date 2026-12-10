// Package simple
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package simple

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gmode"
)

// AppName 应用名称
func AppName(ctx context.Context) string {
	return g.Cfg().MustGet(ctx, "system.appName", "firego").String()
}

// Debug 是否向前端输出错误堆栈。
//
// 缺省为 false 且 product 模式强制关闭（fail-closed）：堆栈会带出服务器绝对路径、
// 内部包结构与中间件链，属于部署级信息泄露；只在显式的开发/测试环境开启。
func Debug(ctx context.Context) bool {
	return debugEnabled(gmode.IsProduct(), func() bool {
		return g.Cfg().MustGet(ctx, "system.debug", false).Bool()
	})
}

// debugEnabled 是 Debug 的纯函数内核，便于单测覆盖「配置写了 true 也必须关」的语义。
// configured 用函数传入，保证 product 模式下完全不读配置。
func debugEnabled(isProduct bool, configured func() bool) bool {
	if isProduct {
		return false
	}
	return configured()
}

// IsDemo 是否为演示系统。
//
// 缺省为 false（fail-closed）：演示模式会放行 isLock 免验证码登录、并放行部分敏感配置展示，
// 缺失配置时不得默认为开启。需要演示环境的部署须在 config 中显式设置 system.isDemo: true。
func IsDemo(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "system.isDemo", false).Bool()
}

// IsCluster 是否为集群部署
func IsCluster(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "system.isCluster", false).Bool()
}
