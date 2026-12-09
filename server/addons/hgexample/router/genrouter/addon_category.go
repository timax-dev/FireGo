// Package genrouter
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package genrouter

import "hotgo/addons/hgexample/controller/admin/sys"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, sys.AddonCategory) // 插件测试分类
}