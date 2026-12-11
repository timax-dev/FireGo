// Package genrouter
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package genrouter

import "hotgo/internal/controller/admin/sys"

func init() {
	PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter, sys.Package) // 套餐（平台域）
}
