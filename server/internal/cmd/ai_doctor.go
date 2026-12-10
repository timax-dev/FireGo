// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"

	"hotgo/utility/aikit"
)

var (
	// Doctor 架构体检命令：AI 改完代码一键自检，7 条规则零误报。
	Doctor = &gcmd.Command{
		Name:  "doctor",
		Brief: "架构体检（7 条确定性规则，有 ERROR 时退出码非 0）",
		Description: `
以 AST + 静态扫描检查 7 条架构红线，问题带文件与行号。

>> 人类可读报告 [go run main.go doctor]
>> 纯净 JSON 输出 [go run main.go doctor --json]
>> 全绿退出码 0，存在 ERROR 退出码 1
`,
		Arguments: []gcmd.Argument{
			{Name: "json", Brief: "输出纯净 JSON 到 stdout", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			report, err := runDoctorReport()
			if err != nil {
				return err
			}

			if aiHasOption(parser, "json") {
				if err = aiEmitJSON(report); err != nil {
					return err
				}
			} else {
				printDoctorReport(report)
			}

			if !report.Passed {
				os.Exit(1)
			}
			return nil
		},
	}
)

// printDoctorReport 人类可读体检报告。
func printDoctorReport(r *aikit.DoctorReport) {
	fmt.Printf("架构体检：%d 条规则，%d 个 ERROR\n\n", r.RuleCount, r.ErrorCount)
	for _, rule := range r.Rules {
		status := "PASS"
		if !rule.Passed {
			status = "FAIL"
		}
		fmt.Printf("[%s] %s %s（%d）\n", status, rule.RuleID, rule.Name, rule.IssueCount)
	}
	if len(r.Issues) == 0 {
		fmt.Printf("\n全绿：当前仓库基线 0 ERROR\n")
		return
	}
	fmt.Printf("\n问题清单：\n")
	for _, issue := range r.Issues {
		fmt.Printf("  %s %s:%d %s\n    修复：%s\n", issue.RuleID, issue.File, issue.Line, issue.Message, issue.FixHint)
	}
}

// runDoctorReport 定位仓库根并执行体检；兼容「独立 server 树」（如 test-tenant 副本）场景。
func runDoctorReport() (*aikit.DoctorReport, error) {
	repoRoot, err := aikit.ResolveRepoRoot(gfile.Pwd())
	if err == nil {
		if report, runErr := aikit.RunDoctor(repoRoot); runErr == nil {
			return report, nil
		}
	}
	serverRoot, rootErr := aikit.ResolveServerRoot(gfile.Pwd())
	if rootErr != nil {
		if err != nil {
			return nil, err
		}
		return nil, rootErr
	}
	return aikit.RunDoctor(serverRoot)
}
