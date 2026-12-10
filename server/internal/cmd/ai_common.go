// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"

	"hotgo/internal/library/hggen"
	"hotgo/utility/aikit"
)

// localToolCommands AI 原生本地工具链子命令。
//
// 这些命令只在本地执行、只读聚合或本地生成源码，不启动 HTTP/队列/定时任务；
// main() 依据本清单跳过 global.Init，从而：
//  1. 不执行数据库迁移、不打印启动横幅，保证 `--json` 的 stdout 可被 jq 直接解析；
//  2. inspect / doctor 在全新检出（无数据库）上即可运行。
var localToolCommands = map[string]bool{
	"inspect": true,
	"doctor":  true,
	"gen":     true,
}

// IsLocalToolCommand 判断当前命令行是否调用 AI 原生本地工具链。
func IsLocalToolCommand(args []string) bool {
	if len(args) < 2 {
		return false
	}
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			continue
		}
		return localToolCommands[arg]
	}
	return false
}

// aiHasOption 判断命令行是否显式传入某个开关（如 --json）。
//
// 命令定义中开关均为 Orphan（无需取值），GoFrame 解析后以空字符串值记录，
// 因此只判断 key 是否存在，不判断值。
func aiHasOption(parser *gcmd.Parser, name string) bool {
	if parser == nil {
		return false
	}
	_, ok := parser.GetOptAll()[name]
	return ok
}

// aiOptionValue 读取带值参数，未传时返回默认值。
func aiOptionValue(parser *gcmd.Parser, name, def string) string {
	if parser == nil {
		return def
	}
	v, ok := parser.GetOptAll()[name]
	if !ok || v == "" {
		return def
	}
	return v
}

// aiMuteStdout 关闭框架日志与数据库日志的 stdout 输出。
//
// 本地工具链要求 --json 的 stdout 只包含 JSON：GoFrame 默认日志与 database.logger
// 的 stdout/debug 都会污染解析，因此命令入口先统一静音（日志文件仍照常写入）。
func aiMuteStdout(ctx context.Context) {
	_ = ctx
	g.Log().SetStdoutPrint(false)
	// gins 负责从 manifest/config 装载 database 节点并创建实例；
	// 直接调 gdb.Instance() 会因包级配置尚未注入而报 "configuration is empty"。
	var db gdb.DB
	func() {
		defer func() { _ = recover() }()
		db = g.DB()
	}()
	if db == nil {
		return
	}
	db.SetDebug(false)
	if logger, ok := db.GetLogger().(*glog.Logger); ok {
		logger.SetStdoutPrint(false)
	}
}

// aiSilenceGeneratorStdout 在 fn 执行期间静默 gf 生成器进度输出。
//
// GoFrame 自带的 gen dao / gen service 生成器用独立 logger 直接打印进度；
// 通过 hggen.SetGeneratorStdoutPrint(false) 关闭，保证 `--json` 的 stdout 纯净。
func aiSilenceGeneratorStdout(fn func() error) error {
	hggen.SetGeneratorStdoutPrint(false)
	defer hggen.SetGeneratorStdoutPrint(true)
	return fn()
}

// aiServerRoot 解析 server 根目录（含 storage/data/migrate）。
func aiServerRoot() (string, error) {
	return aikit.ResolveServerRoot(gfile.Pwd())
}

// aiEmitJSON 输出纯净 JSON 到 stdout。
//
// 关闭默认日志的 stdout 输出，避免框架日志混入 JSON 破坏 jq / json.Unmarshal 解析。
func aiEmitJSON(v any) error {
	g.Log().SetStdoutPrint(false)
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return gerror.Wrap(err, "序列化 JSON 失败")
	}
	_, err = fmt.Fprintln(os.Stdout, string(b))
	return err
}
