// Package genrouter
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package genrouter

import "hotgo/internal/controller/admin/sys"

func init() {
	PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter, sys.AiCode) // AI 代码工作台（平台域，只读）
}
