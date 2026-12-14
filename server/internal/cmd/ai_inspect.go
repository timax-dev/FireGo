// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/os/gcmd"

	"hotgo/utility/aikit"
)

var (
	// Inspect 框架实时自省命令：AI 一条命令看清项目全貌。
	Inspect = &gcmd.Command{
		Name:  "inspect",
		Brief: "框架实时自省（架构拓扑/模块/平台专属/共享表/字典/迁移号/CLI/硬约束）",
		Description: `
实时聚合框架元数据，供 AI 与开发者共用，杜绝文档漂移。

>> 人类可读摘要  [go run main.go inspect]
>> 纯净 JSON 输出 [go run main.go inspect --json]
>> 按需项目地图  [go run main.go inspect --json --map]
`,
		Arguments: []gcmd.Argument{
			{Name: "json", Brief: "输出纯净 JSON 到 stdout", Orphan: true},
			{Name: "map", Brief: "按需附加全量项目地图 projectMap", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			root, err := aiServerRoot()
			if err != nil {
				return err
			}
			var opts []aikit.InspectOption
			if aiHasOption(parser, "map") {
				opts = append(opts, aikit.WithProjectMap())
			}
			report, err := aikit.Inspect(ctx, root, opts...)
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
//
// 架构心智模型置顶：新 AI 先建立正确认知（C 架构、双面分流、默认业务域），
// 再看模块/字典/迁移等明细，避免按单用户 RBAC 或在平台面开发租户业务。
func printInspectSummary(r *aikit.InspectReport) {
	fmt.Printf("FireGo v%s（Go %s）\n", r.AppVersion, r.GoVersion)
	fmt.Printf("server 根目录：%s\n", r.ServerRoot)

	if arch := r.Architecture; arch != nil {
		fmt.Printf("\n架构模型：%s（C 架构：全局账号 + 租户成员关系，authMembership.model=%s）\n",
			arch.AccountModel, arch.AccountModel)
		fmt.Printf("租户层级：%s\n", strings.Join(arch.TenantHierarchy, " → "))

		tables := make([]string, 0, len(arch.CoreTables))
		for table := range arch.CoreTables {
			tables = append(tables, table)
		}
		sort.Strings(tables)
		fmt.Println("核心表：")
		for _, table := range tables {
			fmt.Printf("  - %-18s %s\n", table, arch.CoreTables[table])
		}

		fmt.Println("双面拓扑：")
		for _, p := range arch.Planes {
			fmt.Printf("  - %s  %s  %s → %s\n", p.Prefix, p.Entry, p.Auth, p.Router)
			fmt.Printf("      %s\n", p.Purpose)
			if p.Note != "" {
				fmt.Printf("      %s\n", p.Note)
			}
		}

		fmt.Printf("默认业务域：%s\n", arch.DefaultBusinessScope)
		fmt.Printf("租户可覆盖配置键（%d）：%s\n", len(arch.TenantOverridableKeys), strings.Join(arch.TenantOverridableKeys, ", "))
	}

	fmt.Printf("\n已注册模块（%d）：\n", len(r.Modules))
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
