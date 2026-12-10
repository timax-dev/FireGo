// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/os/gcmd"

	"hotgo/utility/aikit"
)

var (
	// Inspect 框架实时自省命令：AI 一条命令看清项目全貌。
	Inspect = &gcmd.Command{
		Name:  "inspect",
		Brief: "框架实时自省（模块/平台专属/共享表/字典/迁移号/CLI/硬约束）",
		Description: `
实时聚合框架元数据，供 AI 与开发者共用，杜绝文档漂移。

>> 人类可读摘要  [go run main.go inspect]
>> 纯净 JSON 输出 [go run main.go inspect --json]
`,
		Arguments: []gcmd.Argument{
			{Name: "json", Brief: "输出纯净 JSON 到 stdout", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			root, err := aiServerRoot()
			if err != nil {
				return err
			}
			report, err := aikit.Inspect(ctx, root)
			if err != nil {
				return err
			}
			if aiHasOption(parser, "json") {
				return aiEmitJSON(report)
			}
			printInspectSummary(report)
			return nil
		},
	}
)

// printInspectSummary 人类可读摘要。
func printInspectSummary(r *aikit.InspectReport) {
	fmt.Printf("FireGo v%s（Go %s）\n", r.AppVersion, r.GoVersion)
	fmt.Printf("server 根目录：%s\n\n", r.ServerRoot)

	fmt.Printf("已注册模块（%d）：\n", len(r.Modules))
	for _, m := range r.Modules {
		fmt.Printf("  - %-16s %-10s scope=%-8s menuRoot=%s\n", m.Name, m.Label, m.Scope, m.MenuRoot)
	}
	if len(r.Modules) == 0 {
		fmt.Println("  （当前二进制未编译注册任何业务模块）")
	}

	fmt.Printf("\n平台专属模块（%d）：\n", len(r.PlatformOnlyModules))
	for _, m := range r.PlatformOnlyModules {
		fmt.Printf("  - %-20s menus=%v\n", m.PermissionPrefix, m.MenuNames)
	}

	fmt.Printf("\n共享表白名单（%d）：\n", len(r.SharedTables))
	for _, t := range r.SharedTables {
		fmt.Printf("  - %-24s %s\n", t.Table, t.Reason)
	}

	fmt.Printf("\n可用字典（%d）：\n", len(r.Dicts))
	for _, d := range r.Dicts {
		fmt.Printf("  - %-28s %-6s %s\n", d.Key, d.Kind, d.Label)
	}

	fmt.Printf("\n迁移脚本：最新 p%d（%s），下一可用 %s，共 %d 份\n",
		r.Migrations.LatestNumber, r.Migrations.LatestFile, r.Migrations.NextPrefix, r.Migrations.Total)

	fmt.Printf("\nCLI 能力（%d）：\n", len(r.CLICommands))
	for _, c := range r.CLICommands {
		fmt.Printf("  - %-12s %s\n", c.Name, c.Summary)
	}

	fmt.Printf("\n架构硬约束（%d）：\n", len(r.HardRules))
	for _, h := range r.HardRules {
		fmt.Printf("  - %s %-12s [%s] %s\n", h.ID, h.Title, h.DoctorRuleID, h.Rule)
	}
}
