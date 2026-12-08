// Package simple
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package simple

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

// AppName 应用名称
func AppName(ctx context.Context) string {
	return g.Cfg().MustGet(ctx, "system.appName", "firego").String()
}

// Debug debug
func Debug(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "system.debug", true).Bool()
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
