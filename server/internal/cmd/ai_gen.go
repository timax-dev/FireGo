// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/library/hggen"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/aikit"
)

var (
	// Gen 面向 AI 的无头代码生成命令。
	Gen = &gcmd.Command{
		Name:  "gen",
		Brief: "无头代码生成（addon/crud/dao/service）",
		Description: `
复用 P8 hggen 三域引擎，无需先操作网页表单。

>> 生成插件骨架  [go run main.go gen addon --name blog --label 博客 --dry-run --json]
>> 生成 CRUD 骨架 [go run main.go gen crud --table hg_xxx --scope tenant --dry-run --json]
>> 生成 DAO 模型  [go run main.go gen dao]
>> 生成 service   [go run main.go gen service --addon blog]
`,
	}

	// GenAddon 生成插件骨架。
	GenAddon = &gcmd.Command{
		Name:  "addon",
		Brief: "生成符合 UPG-M1 规范的插件骨架",
		Arguments: []gcmd.Argument{
			{Name: "name", Brief: "模块名"},
			{Name: "label", Brief: "模块显示名"},
			{Name: "scope", Brief: "归属域 tenant/platform/account"},
			{Name: "group", Brief: "分组 1..4"},
			{Name: "menu-root", Brief: "菜单根节点"},
			{Name: "repo", Brief: "来源仓库"},
			{Name: "brief", Brief: "简介"},
			{Name: "author", Brief: "作者"},
			{Name: "version", Brief: "版本号"},
			{Name: "dry-run", Brief: "仅输出文件清单", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			repoRoot, err := aikit.ResolveRepoRoot(gfile.Pwd())
			if err != nil {
				return genFail(jsonMode, "gen addon", err)
			}
			spec := aikit.GenAddonSpec{
				Name:     aiOptionValue(parser, "name", ""),
				Label:    aiOptionValue(parser, "label", ""),
				Scope:    aiOptionValue(parser, "scope", ""),
				Group:    gconv.Int(aiOptionValue(parser, "group", "1")),
				MenuRoot: aiOptionValue(parser, "menu-root", ""),
				Repo:     aiOptionValue(parser, "repo", ""),
				Brief:    aiOptionValue(parser, "brief", ""),
				Author:   aiOptionValue(parser, "author", ""),
				Version:  aiOptionValue(parser, "version", ""),
				DryRun:   aiHasOption(parser, "dry-run"),
			}
			result, err := aikit.GenAddon(ctx, repoRoot, spec)
			if err != nil {
				return genFail(jsonMode, "gen addon", err)
			}
			if jsonMode {
				return aiEmitJSON(result)
			}
			printGenAddonResult(result)
			return nil
		},
	}

	// GenCrud 基于数据库表生成 CRUD 骨架。
	GenCrud = &gcmd.Command{
		Name:  "crud",
		Brief: "基于数据库表生成三域 CRUD 骨架",
		Arguments: []gcmd.Argument{
			{Name: "table", Brief: "数据库表名"},
			{Name: "scope", Brief: "归属域 tenant/platform/account"},
			{Name: "type", Brief: "curd/tree"},
			{Name: "addon", Brief: "插件名"},
			{Name: "var-name", Brief: "实体命名"},
			{Name: "title", Brief: "菜单标题"},
			{Name: "db", Brief: "数据库分组"},
			{Name: "dry-run", Brief: "仅预览不落盘", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			dryRun := aiHasOption(parser, "dry-run")

			repoRoot, _, err := prepareGenServer(ctx)
			if err != nil {
				return genFail(jsonMode, "gen crud", err)
			}

			db := aiOptionValue(parser, "db", "default")
			tablePrefix := ""
			if conf := g.DB(db).GetConfig(); conf != nil {
				tablePrefix = conf.Prefix
			}

			var genConf model.GenerateConfig
			if err = g.Cfg().MustGet(ctx, "hggen").Scan(&genConf); err != nil {
				return genFail(jsonMode, "gen crud", gerror.Wrap(err, "读取 hggen 生成配置失败"))
			}

			addon := aiOptionValue(parser, "addon", "")
			templateIndex, err := aikit.SelectCrudTemplateIndex(genConf.Application.Crud.Templates, addon != "")
			if err != nil {
				return genFail(jsonMode, "gen crud", err)
			}

			spec := aikit.CrudGenSpec{
				Table:       aiOptionValue(parser, "table", ""),
				Scope:       aiOptionValue(parser, "scope", ""),
				Type:        aiOptionValue(parser, "type", ""),
				Addon:       addon,
				VarName:     aiOptionValue(parser, "var-name", ""),
				Title:       aiOptionValue(parser, "title", ""),
				Db:          db,
				GenTemplate: templateIndex,
			}
			codes, err := aikit.BuildCrudGenCodes(spec, tablePrefix)
			if err != nil {
				return genFail(jsonMode, "gen crud", err)
			}

			// 读取表字段并填充 MasterColumns（与网页版同源，仅读库不写库）。
			cols, err := hggen.TableColumns(ctx, &sysin.GenCodesColumnListInp{Name: db, Table: codes.TableName})
			if err != nil {
				return genFail(jsonMode, "gen crud", gerror.Wrapf(err, "读取表 %s 字段失败", codes.TableName))
			}
			codes.MasterColumns = gjson.New(cols)

			preview, err := hggen.Preview(ctx, &sysin.GenCodesPreviewInp{SysGenCodes: *codes})
			if err != nil {
				return genFail(jsonMode, "gen crud", err)
			}

			if !dryRun {
				if err = aiSilenceGeneratorStdout(func() error {
					return hggen.Build(ctx, &sysin.GenCodesBuildInp{SysGenCodes: *codes})
				}); err != nil {
					return genFail(jsonMode, "gen crud", err)
				}
			}

			result := summarizeCrudPreview(repoRoot, spec, codes, preview, dryRun)
			if jsonMode {
				return aiEmitJSON(result)
			}
			printGenCrudResult(result)
			return nil
		},
	}

	// GenDao 生成 entity/do/dao。
	GenDao = &gcmd.Command{
		Name:  "dao",
		Brief: "生成 entity/do/dao/internal/dao",
		Arguments: []gcmd.Argument{
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			if _, _, err = prepareGenServer(ctx); err != nil {
				return genFail(jsonMode, "gen dao", err)
			}
			if err = aiSilenceGeneratorStdout(func() error { return hggen.Dao(ctx) }); err != nil {
				return genFail(jsonMode, "gen dao", err)
			}
			if jsonMode {
				return aiEmitJSON(g.Map{"success": true, "command": "gen dao", "dryRun": false})
			}
			fmt.Println("gen dao 完成：entity/do/dao 已生成")
			return nil
		},
	}

	// GenService 生成 service 接口。
	GenService = &gcmd.Command{
		Name:  "service",
		Brief: "扫描 logic 生成 service 接口",
		Arguments: []gcmd.Argument{
			{Name: "addon", Brief: "插件名"},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			if _, _, err = prepareGenServer(ctx); err != nil {
				return genFail(jsonMode, "gen service", err)
			}
			cfg := hggen.GetServiceConfig()
			addon := aiOptionValue(parser, "addon", "")
			if addon != "" {
				cfg.SrcFolder = "addons/" + addon + "/logic"
				cfg.DstFolder = "addons/" + addon + "/service"
			}
			if err = aiSilenceGeneratorStdout(func() error { return hggen.ServiceWithCfg(ctx, cfg) }); err != nil {
				return genFail(jsonMode, "gen service", err)
			}
			if jsonMode {
				return aiEmitJSON(g.Map{"success": true, "command": "gen service", "addon": addon, "dryRun": false})
			}
			fmt.Println("gen service 完成")
			return nil
		},
	}
)

func init() {
	if err := Gen.AddCommand(GenAddon, GenCrud, GenDao, GenService); err != nil {
		panic(err)
	}
}

// prepareGenServer 解析仓库根并切换工作目录到 server 根，加载 hggen CLI 配置。
//
// hggen 的模板与生成路径、gf gen 的写入路径都相对 server 根，CLI 必须在该目录执行。
func prepareGenServer(ctx context.Context) (repoRoot, serverRoot string, err error) {
	repoRoot, err = aikit.ResolveRepoRoot(gfile.Pwd())
	if err != nil {
		return "", "", err
	}
	serverRoot = filepath.Join(repoRoot, "server")
	if filepath.Clean(gfile.Pwd()) != filepath.Clean(serverRoot) {
		if err = os.Chdir(serverRoot); err != nil {
			return "", "", gerror.Wrapf(err, "切换工作目录失败：%s", serverRoot)
		}
	}
	hggen.InIt(ctx)
	return repoRoot, serverRoot, nil
}

// genFail JSON 模式下输出结构化错误并退出 1；人类模式直接返回 error。
func genFail(jsonMode bool, command string, err error) error {
	if !jsonMode {
		return err
	}
	_ = aiEmitJSON(g.Map{
		"success": false,
		"command": command,
		"error":   err.Error(),
	})
	os.Exit(1)
	return nil
}

func printGenAddonResult(r *aikit.GenAddonResult) {
	mode := "已生成"
	if r.DryRun {
		mode = "dry-run（未落盘）"
	}
	fmt.Printf("gen addon %s：%s（scope=%s menuRoot=%s group=%d）\n", r.Name, mode, r.Scope, r.MenuRoot, r.Group)
	for _, file := range r.Files {
		fmt.Printf("  + %s\n", file.Path)
	}
	fmt.Printf("\n后续步骤：\n")
	for _, step := range r.NextSteps {
		fmt.Printf("  - %s\n", step)
	}
}

type crudFileSummary struct {
	Key      string `json:"key"      dc:"生成项"`
	Path     string `json:"path"     dc:"文件路径（仓库相对）"`
	Required bool   `json:"required" dc:"是否必要文件"`
	Bytes    int    `json:"bytes"    dc:"内容字节数"`
}

type crudGenResult struct {
	Success     bool              `json:"success"     dc:"是否成功"`
	DryRun      bool              `json:"dryRun"      dc:"是否 dry-run"`
	Table       string            `json:"table"       dc:"表名"`
	Scope       string            `json:"scope"       dc:"声明归属域（空为按表结构推断）"`
	GenType     string            `json:"genType"     dc:"curd/tree"`
	GenTemplate int               `json:"genTemplate" dc:"模板索引"`
	Addon       string            `json:"addon"       dc:"插件名"`
	VarName     string            `json:"varName"     dc:"实体命名"`
	DaoName     string            `json:"daoName"     dc:"DAO 名"`
	DbName      string            `json:"dbName"      dc:"数据库分组"`
	Files       []crudFileSummary `json:"files"       dc:"生成文件清单"`
	NextSteps   []string          `json:"nextSteps"   dc:"后续步骤"`
}

func summarizeCrudPreview(repoRoot string, spec aikit.CrudGenSpec, codes *entity.SysGenCodes, preview *sysin.GenCodesPreviewModel, dryRun bool) *crudGenResult {
	result := &crudGenResult{
		Success:     true,
		DryRun:      dryRun,
		Table:       codes.TableName,
		Scope:       spec.Scope,
		GenType:     strings.ToLower(spec.Type),
		GenTemplate: codes.GenTemplate,
		Addon:       codes.AddonName,
		VarName:     codes.VarName,
		DaoName:     codes.DaoName,
		DbName:      codes.DbName,
	}
	if result.GenType == "" {
		result.GenType = "curd"
	}

	if preview != nil && len(preview.Views) > 0 {
		keys := make([]string, 0, len(preview.Views))
		for key := range preview.Views {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			file := preview.Views[key]
			path := file.Path
			if rel, relErr := filepath.Rel(repoRoot, file.Path); relErr == nil {
				path = filepath.ToSlash(rel)
			}
			result.Files = append(result.Files, crudFileSummary{
				Key:      key,
				Path:     path,
				Required: file.Required,
				Bytes:    len(file.Content),
			})
		}
	}

	steps := []string{"cd server && go run main.go doctor", "bash scripts/test-tenant.sh --fresh"}
	if dryRun {
		steps = append([]string{"去掉 --dry-run 重新执行以落盘"}, steps...)
	}
	result.NextSteps = steps
	return result
}

func printGenCrudResult(r *crudGenResult) {
	mode := "已生成"
	if r.DryRun {
		mode = "dry-run（未落盘）"
	}
	fmt.Printf("gen crud %s：%s（scope=%s type=%s varName=%s template=%d）\n",
		r.Table, mode, r.Scope, r.GenType, r.VarName, r.GenTemplate)
	for _, file := range r.Files {
		fmt.Printf("  + %-40s %6d bytes required=%v\n", file.Path, file.Bytes, file.Required)
	}
	fmt.Printf("\n后续步骤：\n")
	for _, step := range r.NextSteps {
		fmt.Printf("  - %s\n", step)
	}
}
