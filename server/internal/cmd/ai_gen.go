// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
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
>> 生成 DAO 模型  [go run main.go gen dao --dry-run --json]
>> 生成 service   [go run main.go gen service --addon blog --dry-run --json]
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
			{Name: "force", Brief: "仅覆盖带 @AutoGenerate 标记的文件", Orphan: true},
			{Name: "diff", Brief: "输出新文件内容（截断标注）", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			dryRun := aiHasOption(parser, "dry-run")
			repoRoot, err := aikit.ResolveRepoRoot(gfile.Pwd())
			if err != nil {
				return genEmitError(jsonMode, "gen addon", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, err.Error(), "在包含 server/ 与 web/ 的仓库根目录（或 server 根目录）执行"),
					aikit.GenCodeConfig, "检查仓库布局后重试")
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
				DryRun:   dryRun,
				Force:    aiHasOption(parser, "force"),
				Diff:     aiHasOption(parser, "diff"),
			}
			result, err := aikit.GenAddon(ctx, repoRoot, spec)
			if err != nil {
				return genEmitError(jsonMode, "gen addon", dryRun, err, aikit.GenCodeValidation, "检查 gen addon 参数后重试")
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
			{Name: "title", Brief: "菜单标题，默认取实体名"},
			{Name: "db", Brief: "数据库分组"},
			{Name: "tree-title", Brief: "树表标题字段（缺省自动推断 title/name）"},
			{Name: "menu-pid", Brief: "菜单父级 ID"},
			{Name: "menu-icon", Brief: "菜单图标"},
			{Name: "menu-sort", Brief: "菜单排序"},
			{Name: "no-menu", Brief: "不生成菜单权限与 SQL", Orphan: true},
			{Name: "force", Brief: "允许覆盖带 @AutoGenerate 标记的文件", Orphan: true},
			{Name: "diff", Brief: "输出新文件内容（截断标注）", Orphan: true},
			{Name: "dry-run", Brief: "仅预览不落盘", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			dryRun := aiHasOption(parser, "dry-run")

			repoRoot, _, err := prepareGenServer(ctx)
			if err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun, err, aikit.GenCodeConfig, "检查 server/hack/config.yaml 与仓库根目录后重试")
			}

			db := aiOptionValue(parser, "db", "default")
			tablePrefix := ""
			if conf := g.DB(db).GetConfig(); conf != nil {
				tablePrefix = conf.Prefix
			}

			var genConf model.GenerateConfig
			if err = g.Cfg().MustGet(ctx, "hggen").Scan(&genConf); err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, "读取 hggen 生成配置失败："+err.Error(), "检查 server/manifest/config/config.yaml 的 hggen 节点"),
					aikit.GenCodeConfig, "检查 hggen 配置")
			}

			addon := aiOptionValue(parser, "addon", "")
			templateIndex, err := aikit.SelectCrudTemplateIndex(genConf.Application.Crud.Templates, addon != "")
			if err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, err.Error(), "检查 hggen.application.crud.templates 配置（主模块/插件模板）"),
					aikit.GenCodeConfig, "检查 hggen 模板配置")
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
				TreeTitle:   aiOptionValue(parser, "tree-title", ""),
				MenuPid:     gconv.Int(aiOptionValue(parser, "menu-pid", "0")),
				MenuIcon:    aiOptionValue(parser, "menu-icon", ""),
				MenuSort:    gconv.Int(aiOptionValue(parser, "menu-sort", "0")),
				NoMenu:      aiHasOption(parser, "no-menu"),
				Force:       aiHasOption(parser, "force"),
				Diff:        aiHasOption(parser, "diff"),
			}
			codes, err := aikit.BuildCrudGenCodes(spec, tablePrefix)
			if err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun,
					aikit.NewGenError(aikit.GenCodeValidation, err.Error(), "检查 --table/--scope/--type/--var-name 参数"),
					aikit.GenCodeValidation, "检查参数")
			}

			// 读取表字段并填充 MasterColumns（与网页版同源，仅读库不写库）。
			cols, err := hggen.TableColumns(ctx, normalizeColumnListInp(db, codes.TableName))
			if err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun,
					aikit.NewGenError(aikit.GenCodeDB,
						fmt.Sprintf("读取表 %s 字段失败：%v", codes.TableName, err),
						fmt.Sprintf("确认表存在且数据库可达（bash scripts/preflight.sh）；检查 --table %s 与 --db %s", codes.TableName, spec.Db)),
					aikit.GenCodeDB, "检查数据库连接与表名")
			}
			if len(cols) == 0 {
				return genEmitError(jsonMode, "gen crud", dryRun,
					aikit.NewGenError(aikit.GenCodeDB,
						fmt.Sprintf("表 %s 不存在或没有可读字段", codes.TableName),
						fmt.Sprintf("确认表存在且数据库可达（bash scripts/preflight.sh）；检查 --table %s 与 --db %s", codes.TableName, spec.Db)),
					aikit.GenCodeDB, "检查表名与数据库连接")
			}
			columnNames := make([]string, 0, len(cols))
			for _, col := range cols {
				columnNames = append(columnNames, col.Name)
			}
			codes.MasterColumns = gjson.New(cols)

			treeTitleColumn := ""
			if codes.GenType == consts.GenCodesTypeTree {
				treeTitleColumn, err = aikit.ApplyTreeTitleColumn(codes, columnNames, spec.TreeTitle)
				if err != nil {
					return genEmitError(jsonMode, "gen crud", dryRun,
						aikit.NewGenError(aikit.GenCodeValidation, err.Error(),
							"为 --type tree 传入 --tree-title <column>（例如 name 或 title 列）"),
						aikit.GenCodeValidation, "使用 --tree-title 指定树标题字段")
				}
			}
			scopeResolved := aikit.ResolveCrudScope(spec.Scope, columnNames)

			preview, err := hggen.Preview(ctx, &sysin.GenCodesPreviewInp{SysGenCodes: *codes})
			if err != nil {
				var conflictErr *hggen.ForceConflictError
				if errors.As(err, &conflictErr) {
					conflictFiles := make([]aikit.GenFileResult, 0, len(conflictErr.Paths))
					for _, p := range conflictErr.Paths {
						conflictFiles = append(conflictFiles, aikit.GenFileResult{
							Path: repoRelative(repoRoot, p), Action: "conflict", Required: true,
						})
					}
					ge := aikit.NewGenError(aikit.GenCodeConflict, conflictErr.Error(),
						"手工维护文件缺少 @AutoGenerate 标记，拒绝 --force 覆盖；请移除 --force 或改用新 --var-name")
					ge.Files = conflictFiles
					return genEmitError(jsonMode, "gen crud", dryRun, ge, aikit.GenCodeConflict, "移除 --force 或使用新名称")
				}
				code, hint := classifyCrudError("preview", err)
				return genEmitError(jsonMode, "gen crud", dryRun, aikit.NewGenError(code, err.Error(), hint), code, hint)
			}

			fileResults, fileActions, err := summarizeCrudPreviewFiles(repoRoot, preview, spec.Diff)
			if err != nil {
				return genEmitError(jsonMode, "gen crud", dryRun, err, aikit.GenCodeConfig, "检查生成预览结果")
			}

			result := &crudGenResult{
				GenEnvelope: aikit.GenEnvelope{
					SchemaVersion: aikit.GenSchemaVersion,
					Success:       true,
					Command:       "gen crud",
					DryRun:        dryRun,
					Files:         fileResults,
					SideEffects:   []aikit.GenSideEffect{},
					NextSteps:     crudNextSteps(dryRun),
				},
				Table:           codes.TableName,
				Scope:           spec.Scope,
				ScopeResolved:   scopeResolved,
				GenType:         strings.ToLower(spec.Type),
				GenTemplate:     codes.GenTemplate,
				Addon:           codes.AddonName,
				VarName:         codes.VarName,
				DaoName:         codes.DaoName,
				DbName:          codes.DbName,
				TreeTitleColumn: treeTitleColumn,
			}
			if result.GenType == "" {
				result.GenType = "curd"
			}

			if dryRun {
				result.Message = "dry-run 完成（未写入文件）"
				if jsonMode {
					return aiEmitJSON(result)
				}
				printGenCrudResult(result)
				return nil
			}

			if err = aiSilenceGeneratorStdout(func() error {
				return hggen.Build(ctx, &sysin.GenCodesBuildInp{SysGenCodes: *codes})
			}); err != nil {
				var sideErr *hggen.SideEffectError
				if errors.As(err, &sideErr) {
					relFile := repoRelative(repoRoot, sideErr.File)
					name := mapSideEffectName(sideErr.Name)
					result.SideEffects = append(result.SideEffects, aikit.GenSideEffect{
						Name: name, Status: "failed", File: relFile, Error: err.Error(),
					})
					result.Success = false
					result.Code = aikit.GenCodeSideEffect
					result.Message = err.Error()
					result.Error = err.Error()
					result.FixHint = fmt.Sprintf("自动副作用 %s 执行失败，请修复后重试", name)
					if sideErr.Name == "menu_sql" {
						result.FixHint = fmt.Sprintf("菜单 SQL 导入失败，SQL 文件已保留：%s；检查数据库连接/菜单冲突后重试", relFile)
					}
					if jsonMode {
						if emitErr := aiEmitJSON(result); emitErr != nil {
							return emitErr
						}
						os.Exit(1)
					}
					return err
				}
				code, hint := classifyCrudError("build", err)
				result.Success = false
				result.Code = code
				result.Message = err.Error()
				result.Error = err.Error()
				result.FixHint = hint
				if jsonMode {
					if emitErr := aiEmitJSON(result); emitErr != nil {
						return emitErr
					}
					os.Exit(1)
				}
				return err
			}

			result.SideEffects = buildCrudSideEffects(repoRoot, preview, fileActions, codes)
			result.Message = "生成成功"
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
			{Name: "dry-run", Brief: "仅输出将写/跳过的文件清单", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			dryRun := aiHasOption(parser, "dry-run")
			repoRoot, serverRoot, err := prepareGenServer(ctx)
			if err != nil {
				return genEmitError(jsonMode, "gen dao", dryRun, err, aikit.GenCodeConfig, "检查 server/hack/config.yaml 配置后重试")
			}
			plan, err := hggen.PlanDao(ctx)
			if err != nil {
				return genEmitError(jsonMode, "gen dao", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, err.Error(), "检查 server/hack/config.yaml 的 gfcli.gen.dao 配置与 tables 清单"),
					aikit.GenCodeConfig, "检查 gfcli.gen.dao 配置")
			}
			files := planFilesToResults(repoRoot, serverRoot, plan)
			result := &aikit.GenEnvelope{
				SchemaVersion: aikit.GenSchemaVersion,
				Success:       true,
				Command:       "gen dao",
				DryRun:        dryRun,
				Message:       "dry-run 完成（未写入文件）",
				Files:         files,
				SideEffects:   []aikit.GenSideEffect{},
				NextSteps:     []string{"bash scripts/verify.sh --fast", "cd server && go run main.go doctor --json"},
			}
			if !dryRun {
				if err = aiSilenceGeneratorStdout(func() error { return hggen.Dao(ctx) }); err != nil {
					code, hint := classifyCrudError("dao", err)
					return genEmitError(jsonMode, "gen dao", dryRun, aikit.NewGenError(code, err.Error(), hint), code, hint)
				}
				result.Message = "生成成功"
				result.SideEffects = append(result.SideEffects, aikit.GenSideEffect{Name: "gen dao", Status: "executed"})
			}
			if jsonMode {
				return aiEmitJSON(result)
			}
			if dryRun {
				fmt.Printf("gen dao dry-run：将处理 %d 个文件（写入 %d / 跳过 %d）\n", len(files), countAction(files, "create")+countAction(files, "cover"), countAction(files, "skip"))
				for _, f := range files {
					fmt.Printf("  %-7s %s\n", f.Action, f.Path)
				}
				return nil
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
			{Name: "dry-run", Brief: "仅输出将写/跳过的文件清单", Orphan: true},
			{Name: "json", Brief: "输出 JSON", Orphan: true},
		},
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			aiMuteStdout(ctx)
			jsonMode := aiHasOption(parser, "json")
			dryRun := aiHasOption(parser, "dry-run")
			repoRoot, serverRoot, err := prepareGenServer(ctx)
			if err != nil {
				return genEmitError(jsonMode, "gen service", dryRun, err, aikit.GenCodeConfig, "检查 server/hack/config.yaml 配置后重试")
			}
			cfg := hggen.GetServiceConfig()
			addon := aiOptionValue(parser, "addon", "")
			if addon != "" {
				cfg.SrcFolder = "addons/" + addon + "/logic"
				cfg.DstFolder = "addons/" + addon + "/service"
			}
			// 源目录预检：避免底层生成器 Fatalf 绕过 JSON 信封。
			if !gfile.Exists(cfg.SrcFolder) {
				return genEmitError(jsonMode, "gen service", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, fmt.Sprintf("service 源目录不存在：%s", cfg.SrcFolder),
						"检查 --addon 参数或 server/hack/config.yaml 的 gfcli.gen.service 配置"),
					aikit.GenCodeConfig, "检查 service 配置")
			}
			plan, err := hggen.PlanServiceWithCfg(ctx, cfg)
			if err != nil {
				return genEmitError(jsonMode, "gen service", dryRun,
					aikit.NewGenError(aikit.GenCodeConfig, err.Error(), "检查 service 源目录与配置"),
					aikit.GenCodeConfig, "检查 service 配置")
			}
			files := planFilesToResults(repoRoot, serverRoot, plan)
			result := &aikit.GenEnvelope{
				SchemaVersion: aikit.GenSchemaVersion,
				Success:       true,
				Command:       "gen service",
				DryRun:        dryRun,
				Message:       "dry-run 完成（未写入文件）",
				Files:         files,
				SideEffects:   []aikit.GenSideEffect{},
				NextSteps:     []string{"bash scripts/verify.sh --fast", "cd server && go run main.go doctor --json"},
			}
			if !dryRun {
				if err = aiSilenceGeneratorStdout(func() error { return hggen.ServiceWithCfg(ctx, cfg) }); err != nil {
					code, hint := classifyCrudError("service", err)
					return genEmitError(jsonMode, "gen service", dryRun, aikit.NewGenError(code, err.Error(), hint), code, hint)
				}
				result.Message = "生成成功"
				result.SideEffects = append(result.SideEffects, aikit.GenSideEffect{Name: "gen service", Status: "executed"})
			}
			if jsonMode {
				return aiEmitJSON(result)
			}
			if dryRun {
				fmt.Printf("gen service dry-run：将处理 %d 个文件（写入 %d / 跳过 %d）\n", len(files), countAction(files, "create")+countAction(files, "cover"), countAction(files, "skip"))
				for _, f := range files {
					fmt.Printf("  %-7s %s\n", f.Action, f.Path)
				}
				return nil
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

// normalizeColumnListInp 构造字段读取入参（默认数据库分组 default）。
func normalizeColumnListInp(db, table string) *sysin.GenCodesColumnListInp {
	if db == "" {
		db = "default"
	}
	return &sysin.GenCodesColumnListInp{Name: db, Table: table}
}

// prepareGenServer 解析仓库根并切换工作目录到 server 根，加载 hggen CLI 配置。
//
// hggen 的模板与生成路径、gf gen 的写入路径都相对 server 根，CLI 必须在该目录执行。
func prepareGenServer(ctx context.Context) (repoRoot, serverRoot string, err error) {
	repoRoot, err = aikit.ResolveRepoRoot(gfile.Pwd())
	if err != nil {
		return "", "", aikit.NewGenError(aikit.GenCodeConfig, err.Error(),
			"在包含 server/ 与 web/ 的仓库根目录（或 server 根目录）执行")
	}
	serverRoot = filepath.Join(repoRoot, "server")
	if filepath.Clean(gfile.Pwd()) != filepath.Clean(serverRoot) {
		if err = os.Chdir(serverRoot); err != nil {
			return "", "", aikit.NewGenError(aikit.GenCodeConfig, fmt.Sprintf("切换工作目录失败：%s: %v", serverRoot, err),
				"检查 server 目录权限")
		}
	}
	if initErr := hggen.Init(ctx); initErr != nil {
		return "", "", aikit.NewGenError(aikit.GenCodeConfig, initErr.Error(),
			"检查 server/hack/config.yaml 的 gfcli.gen 配置（dao/service）")
	}
	return repoRoot, serverRoot, nil
}

// genEmitError 统一失败输出：--json 输出合法信封并退出 1；人类模式返回 error。
func genEmitError(jsonMode bool, command string, dryRun bool, err error, fallbackCode, fallbackHint string) error {
	if !jsonMode {
		return err
	}
	env := aikit.ErrorEnvelope(command, dryRun, err, fallbackCode, fallbackHint)
	if emitErr := aiEmitJSON(env); emitErr != nil {
		return emitErr
	}
	os.Exit(1)
	return nil
}

func classifyCrudError(stage string, err error) (code, hint string) {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "pq:") || strings.Contains(msg, "connect") || strings.Contains(msg, "connection") ||
		strings.Contains(msg, "database") || strings.Contains(msg, "数据库") || strings.Contains(msg, "no such table") ||
		strings.Contains(msg, "does not exist") || strings.Contains(msg, "字段失败"):
		return aikit.GenCodeDB, "检查数据库连接（bash scripts/preflight.sh）、表名与 --db 分组"
	case strings.Contains(msg, "config") || strings.Contains(msg, "配置") || strings.Contains(msg, "template") || strings.Contains(msg, "模板"):
		return aikit.GenCodeConfig, "检查 server/hack/config.yaml 与 hggen 配置"
	case strings.Contains(msg, "冲突") || strings.Contains(msg, "已存在") || strings.Contains(msg, "拒绝覆盖"):
		return aikit.GenCodeConflict, "移除 --force 或调整 --var-name/菜单别名后重试"
	default:
		if stage == "dao" || stage == "service" || stage == "build" {
			return aikit.GenCodeSideEffect, "检查生成器日志后重试；必要时查看上方已生成的计划文件"
		}
		return aikit.GenCodeValidation, "检查 gen " + stage + " 参数后重试"
	}
}

func repoRelative(repoRoot, path string) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(repoRoot, "server", path)
	} else {
		if rel, err := filepath.Rel(repoRoot, path); err != nil || strings.HasPrefix(rel, "..") {
			path = filepath.Join(repoRoot, "server", path)
		}
	}
	if rel, err := filepath.Rel(repoRoot, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

func summarizeCrudPreviewFiles(repoRoot string, preview *sysin.GenCodesPreviewModel, includeDiff bool) ([]aikit.GenFileResult, map[string]string, error) {
	if preview == nil {
		return []aikit.GenFileResult{}, map[string]string{}, nil
	}
	keys := make([]string, 0, len(preview.Views))
	for key := range preview.Views {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	results := make([]aikit.GenFileResult, 0, len(keys))
	actions := make(map[string]string, len(keys))
	for _, key := range keys {
		file := preview.Views[key]
		if file == nil {
			continue
		}
		action := buildMethToAction(file.Meth)
		if action == "" {
			continue
		}
		path := file.Path
		if rel, err := filepath.Rel(repoRoot, path); err == nil {
			path = filepath.ToSlash(rel)
		} else {
			path = filepath.ToSlash(path)
		}
		results = append(results, aikit.NewGenFileResult(key, path, action, file.Required, file.Content, includeDiff))
		actions[key] = action
	}
	return results, actions, nil
}

func buildMethToAction(meth int) string {
	switch meth {
	case consts.GenCodesBuildMethCreate:
		return "create"
	case consts.GenCodesBuildMethCover:
		return "cover"
	case consts.GenCodesBuildMethSkip:
		return "skip"
	default:
		return ""
	}
}

func crudNextSteps(dryRun bool) []string {
	steps := []string{
		"bash scripts/verify.sh --fast",
		"cd server && go run main.go doctor --json",
	}
	if dryRun {
		steps = append([]string{"去掉 --dry-run 重新执行以落盘"}, steps...)
	}
	return steps
}

func mapSideEffectName(name string) string {
	switch name {
	case "menu_sql":
		return "menu_sql"
	case "runDao":
		return "gen dao"
	case "runService":
		return "gen service"
	default:
		return name
	}
}

func buildCrudSideEffects(repoRoot string, preview *sysin.GenCodesPreviewModel, actions map[string]string, codes *entity.SysGenCodes) []aikit.GenSideEffect {
	out := make([]aikit.GenSideEffect, 0, 3)
	if preview != nil {
		if sqlFile, ok := preview.Views["source.sql"]; ok && sqlFile != nil {
			action := actions["source.sql"]
			path := sqlFile.Path
			if rel, err := filepath.Rel(repoRoot, path); err == nil {
				path = filepath.ToSlash(rel)
			}
			if action == "create" || action == "cover" {
				out = append(out, aikit.GenSideEffect{Name: "menu_sql", Status: "executed", File: path})
			} else {
				out = append(out, aikit.GenSideEffect{Name: "menu_sql", Status: "skipped", File: path, Detail: "菜单 SQL 已存在或未启用"})
			}
		} else {
			out = append(out, aikit.GenSideEffect{Name: "menu_sql", Status: "skipped", Detail: "未启用菜单生成（--no-menu 或 autoOps 未包含 genMenuPermissions）"})
		}
	}
	autoOps := []string{}
	if codes != nil && codes.Options != nil {
		autoOps = codes.Options.Get("autoOps").Strings()
	}
	contains := func(s string) bool {
		for _, v := range autoOps {
			if v == s {
				return true
			}
		}
		return false
	}
	if contains("runDao") {
		out = append(out, aikit.GenSideEffect{Name: "gen dao", Status: "executed"})
	} else {
		out = append(out, aikit.GenSideEffect{Name: "gen dao", Status: "skipped"})
	}
	if contains("runService") {
		out = append(out, aikit.GenSideEffect{Name: "gen service", Status: "executed"})
	} else {
		out = append(out, aikit.GenSideEffect{Name: "gen service", Status: "skipped"})
	}
	return out
}

func planFilesToResults(repoRoot, serverRoot string, plan []hggen.GeneratedFilePlan) []aikit.GenFileResult {
	out := make([]aikit.GenFileResult, 0, len(plan))
	for _, f := range plan {
		path := f.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(serverRoot, path)
		}
		if rel, err := filepath.Rel(repoRoot, path); err == nil {
			path = filepath.ToSlash(rel)
		} else {
			path = filepath.ToSlash(path)
		}
		out = append(out, aikit.GenFileResult{
			Path:     path,
			Action:   f.Action,
			Required: f.Required,
		})
	}
	return out
}

func countAction(files []aikit.GenFileResult, action string) int {
	n := 0
	for _, f := range files {
		if f.Action == action {
			n++
		}
	}
	return n
}

func printGenAddonResult(r *aikit.GenAddonResult) {
	mode := "已生成"
	if r.DryRun {
		mode = "dry-run（未落盘）"
	}
	fmt.Printf("gen addon %s：%s（scope=%s menuRoot=%s group=%d）\n", r.Name, mode, r.Scope, r.MenuRoot, r.Group)
	for _, file := range r.Files {
		fmt.Printf("  %-7s %s\n", file.Action, file.Path)
	}
	fmt.Printf("\n后续步骤：\n")
	for _, step := range r.NextSteps {
		fmt.Printf("  - %s\n", step)
	}
}

type crudGenResult struct {
	aikit.GenEnvelope
	Table           string `json:"table"           dc:"表名"`
	Scope           string `json:"scope"           dc:"声明归属域（空为按表结构推断）"`
	ScopeResolved   string `json:"scopeResolved"   dc:"实际生效归属域（含自动推断）"`
	GenType         string `json:"genType"         dc:"curd/tree"`
	GenTemplate     int    `json:"genTemplate"     dc:"模板索引"`
	Addon           string `json:"addon"           dc:"插件名"`
	VarName         string `json:"varName"         dc:"实体命名"`
	DaoName         string `json:"daoName"         dc:"DAO 名"`
	DbName          string `json:"dbName"          dc:"数据库分组"`
	TreeTitleColumn string `json:"treeTitleColumn,omitempty" dc:"树表标题字段"`
}

func printGenCrudResult(r *crudGenResult) {
	mode := "已生成"
	if r.DryRun {
		mode = "dry-run（未落盘）"
	}
	fmt.Printf("gen crud %s：%s（scope=%s scopeResolved=%s type=%s varName=%s template=%d）\n",
		r.Table, mode, r.Scope, r.ScopeResolved, r.GenType, r.VarName, r.GenTemplate)
	for _, file := range r.Files {
		fmt.Printf("  %-7s %-40s %6d bytes required=%v\n", file.Action, file.Path, file.Bytes, file.Required)
	}
	if len(r.SideEffects) > 0 {
		fmt.Printf("\n副作用：\n")
		for _, se := range r.SideEffects {
			fmt.Printf("  - %-12s %-8s %s %s\n", se.Name, se.Status, se.File, se.Detail)
		}
	}
	fmt.Printf("\n后续步骤：\n")
	for _, step := range r.NextSteps {
		fmt.Printf("  - %s\n", step)
	}
}
