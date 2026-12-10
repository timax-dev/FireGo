// Package main
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package main

import (
	_ "hotgo/internal/packed"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/os/gctx"
	_ "hotgo/addons/modules"
	"hotgo/internal/cmd"
	"hotgo/internal/global"
	_ "hotgo/internal/logic"
	"os"
)

func main() {
	var ctx = gctx.GetInitCtx()

	// AI 原生本地工具链（inspect/doctor/gen）不启动服务、不执行数据库迁移：
	// 既避免启动横幅污染 stdout（--json 必须可被 jq 直接解析），
	// 也让自省与体检在全新检出（无数据库）上可用。
	// 需要数据库的 gen crud/dao 由 GoFrame 按配置懒连接，不依赖 global.Init。
	if cmd.IsLocalToolCommand(os.Args) {
		cmd.Main.Run(ctx)
		return
	}

	global.Init(ctx)
	cmd.Main.Run(ctx)
}
