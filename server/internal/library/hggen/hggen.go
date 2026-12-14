// Package hggen
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hggen

import (
	_ "hotgo/internal/library/hggen/internal/cmd/gendao"
	"hotgo/internal/library/hggen/internal/utility/utils"
	_ "unsafe"

	"github.com/gogf/gf/v2/os/gfile"

	"context"
	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/hggen/internal/cmd"
	"hotgo/internal/library/hggen/internal/cmd/gendao"
	"hotgo/internal/library/hggen/internal/cmd/genservice"
	"hotgo/internal/library/hggen/internal/utility/mlog"
	"hotgo/internal/library/hggen/views"
	"hotgo/internal/model"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

//go:linkname doGenDaoForArray hotgo/internal/library/hggen/internal/cmd/gendao.doGenDaoForArray
func doGenDaoForArray(ctx context.Context, index int, in gendao.CGenDaoInput)

// Dao 生成数据库实体
func Dao(ctx context.Context) (err error) {
	// 在执行gf gen dao时，先将生成文件放在临时路径，生成完成后再拷贝到项目
	// 目的是希望减少触发gf热编译的几率，防止热编译运行时代码生成流程未结束被自动重启打断
	// gf gen dao 的执行时长主要取决于需要生成数据库表的数量，表越多速度越慢
	tempPathPrefix := views.GetTempGeneratePath(ctx) + "/dao"

	for _, v := range daoConfig {
		inp := defaultGenDaoInput
		if err = gconv.Scan(v, &inp); err != nil {
			return
		}
		// 预检数据库可达性，避免 gendao 内部 Fatalf 绕过 CLI JSON 信封；
		// hack/config.yaml 占位 link 回退使用 manifest 数据库配置。
		if strings.TrimSpace(inp.Link) == "" || strings.Contains(inp.Link, "CHANGE_ME") {
			inp.Link = ""
			db := g.DB(inp.Group)
			if db == nil {
				return gerror.Newf("数据库分组 %q 未配置，请检查 server/manifest/config/config.yaml", inp.Group)
			}
			if _, dbErr := db.Tables(ctx); dbErr != nil {
				return gerror.Wrapf(dbErr, "数据库不可达或配置错误（group=%s）", inp.Group)
			}
		}
		oldPath := inp.Path
		inp.ImportPrefix = utils.GetImportPath(inp.Path)
		inp.Path = tempPathPrefix + "/" + inp.Path

		if err = gfile.RemoveAll(inp.Path); err != nil {
			err = gerror.Newf("清理临时生成目录失败:%v", err)
			return err
		}

		if err = gfile.Mkdir(inp.Path); err != nil {
			err = gerror.Newf("创建临时生成目录失败:%v", err)
			return err
		}

		doGenDaoForArray(ctx, -1, inp)

		if err = gfile.CopyDir(inp.Path, gfile.Pwd()+"/"+oldPath); err != nil {
			err = gerror.Newf("拷贝生成文件失败:%v", err)
			return err
		}
	}
	return
}

// SetGeneratorStdoutPrint 控制底层 gf 生成器的进度输出。
//
// AI 原生 CLI 的 `gen dao` / `gen service` / `gen crud`（非 dry-run）会复用生成器，
// 其进度行直接写 stdout；传 false 可保证 `--json` 输出不被污染。
func SetGeneratorStdoutPrint(enabled bool) {
	mlog.SetStdoutPrint(enabled)
}

// Service 生成业务接口
func Service(ctx context.Context) (err error) {
	return ServiceWithCfg(ctx, GetServiceConfig())
}

// ServiceWithCfg 生成业务接口
func ServiceWithCfg(ctx context.Context, cfg ...genservice.CGenServiceInput) (err error) {
	c := GetServiceConfig()
	if len(cfg) > 0 {
		c = cfg[0]
	}
	_, err = cmd.Gen.Service(ctx, c)
	return
}

// TableColumns 获取指定表生成字段列表
func TableColumns(ctx context.Context, in *sysin.GenCodesColumnListInp) (fields []*sysin.GenCodesColumnListModel, err error) {
	return views.DoTableColumns(ctx, in, GetDaoConfig(in.Name))
}

func TableSelects(ctx context.Context, in *sysin.GenCodesSelectsInp) (res *sysin.GenCodesSelectsModel, err error) {
	res = new(sysin.GenCodesSelectsModel)
	res.GenType, err = GenTypeSelect(ctx)
	if err != nil {
		return
	}

	res.Db = DbSelect(ctx)

	for k, v := range consts.GenCodesStatusNameMap {
		res.Status = append(res.Status, &form.Select{
			Value: k,
			Name:  v,
			Label: v,
		})
	}
	sort.Sort(res.Status)

	for k, v := range consts.GenCodesJoinNameMap {
		res.LinkMode = append(res.LinkMode, &form.Select{
			Value: k,
			Name:  v,
			Label: v,
		})
	}
	sort.Sort(res.LinkMode)

	for k, v := range consts.GenCodesBuildMethNameMap {
		res.BuildMeth = append(res.BuildMeth, &form.Select{
			Value: k,
			Name:  v,
			Label: v,
		})
	}
	sort.Sort(res.BuildMeth)

	for _, v := range views.FormModes {
		res.FormMode = append(res.FormMode, &form.Select{
			Value: v,
			Name:  views.FormModeMap[v],
			Label: views.FormModeMap[v],
		})
	}
	sort.Sort(res.FormMode)

	for k, v := range views.FormRoleMap {
		res.FormRole = append(res.FormRole, &form.Select{
			Value: k,
			Name:  v,
			Label: v,
		})
	}
	sort.Sort(res.FormRole)

	dictMode, err := service.SysDictType().TreeSelect(ctx, &sysin.DictTreeSelectInp{})
	if err != nil {
		return
	}
	res.DictMode = dictMode

	for _, v := range views.WhereModes {
		res.WhereMode = append(res.WhereMode, &form.Select{
			Value: v,
			Name:  v,
			Label: v,
		})
	}
	for _, v := range views.TableAligns {
		res.TableAlign = append(res.TableAlign, &form.Select{
			Value: v,
			Name:  views.TableAlignMap[v],
			Label: views.TableAlignMap[v],
		})
	}

	res.Addons = addons.ModuleSelect()
	res.TreeStyleType = consts.GenCodesTreeStyleTypeOptions
	return
}

// GenTypeSelect 获取生成类型选项
func GenTypeSelect(ctx context.Context) (res sysin.GenTypeSelects, err error) {
	for k, v := range consts.GenCodesTypeNameMap {
		row := &sysin.GenTypeSelect{
			Value:     k,
			Name:      v,
			Label:     v,
			Templates: make(sysin.GenTemplateSelects, 0),
		}

		km := k
		if km == consts.GenCodesTypeTree {
			km = consts.GenCodesTypeCurd
		}
		confName, ok := consts.GenCodesTypeConfMap[km]
		if ok {
			var temps []*model.GenerateAppCrudTemplate
			err = g.Cfg().MustGet(ctx, "hggen.application."+confName+".templates").Scan(&temps)
			if err != nil {
				return
			}
			if len(temps) > 0 {
				for index, temp := range temps {
					row.Templates = append(row.Templates, &sysin.GenTemplateSelect{
						Value:   index,
						Label:   temp.Group,
						Name:    temp.Group,
						IsAddon: temp.IsAddon,
					})
				}
				sort.Sort(row.Templates)
			}
		}

		res = append(res, row)
	}
	sort.Sort(res)
	return
}

// DbSelect db选项
func DbSelect(ctx context.Context) (res form.Selects) {
	dbs := g.Cfg().MustGet(ctx, "hggen.selectDbs")
	if len(dbs.Strings()) == 0 {
		res = make(form.Selects, 0)
		return res
	}

	for _, v := range dbs.Strings() {
		res = append(res, &form.Select{
			Value: v,
			Label: v,
			Name:  v,
		})
	}
	return res
}

// Preview 生成预览
func Preview(ctx context.Context, in *sysin.GenCodesPreviewInp) (res *sysin.GenCodesPreviewModel, err error) {
	genConfig, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return nil, err
	}

	switch in.GenType {
	case consts.GenCodesTypeCurd, consts.GenCodesTypeTree:
		return views.Curd.DoPreview(ctx, &views.CurdPreviewInput{
			In:        in,
			DaoConfig: GetDaoConfig(in.DbName),
			Config:    genConfig,
		})
	case consts.GenCodesTypeQueue:
		err = gerror.Newf("生成类型开发中！")
		return
	default:
		err = gerror.Newf("生成类型暂不支持！")
		return
	}
}

// Build 提交生成
func Build(ctx context.Context, in *sysin.GenCodesBuildInp) (err error) {
	genConfig, err := service.SysConfig().GetLoadGenerate(ctx)
	if err != nil {
		return err
	}

	switch in.GenType {
	case consts.GenCodesTypeCurd, consts.GenCodesTypeTree:
		pin := &sysin.GenCodesPreviewInp{SysGenCodes: in.SysGenCodes}
		return views.Curd.DoBuild(ctx, &views.CurdBuildInput{
			PreviewIn: &views.CurdPreviewInput{
				In:        pin,
				DaoConfig: GetDaoConfig(in.DbName),
				Config:    genConfig,
			},
			BeforeEvent: views.CurdBuildEvent{"runDao": Dao},
			AfterEvent: views.CurdBuildEvent{"runService": func(ctx context.Context) (err error) {
				cfg := GetServiceConfig()

				// 插件模块，切换到插件下运行gen service
				if genConfig.Application.Crud.Templates[pin.GenTemplate].IsAddon {
					// 依然使用配置中的参数，只是将生成路径指向插件模块路径
					cfg.SrcFolder = "addons/" + pin.AddonName + "/logic"
					cfg.DstFolder = "addons/" + pin.AddonName + "/service"
				}
				err = ServiceWithCfg(ctx, cfg)
				return
			}},
		})
	case consts.GenCodesTypeQueue:
		err = gerror.Newf("生成类型开发中！")
		return
	default:
		err = gerror.Newf("生成类型暂不支持！")
		return
	}
}

// SideEffectError / ForceConflictError 透出 views 层结构化错误，供 CLI 映射 JSON code。
type SideEffectError = views.SideEffectError
type ForceConflictError = views.ForceConflictError

// GeneratedFilePlan 生成器计划写入/跳过的文件（dry-run 与统一报告共用）。
type GeneratedFilePlan struct {
	Path     string `json:"path"`
	Action   string `json:"action" dc:"create|skip|cover"`
	Required bool   `json:"required"`
}

// PlanService 静态计算 gen service 将写/跳过的文件清单，不写盘。
func PlanService(ctx context.Context) (files []GeneratedFilePlan, err error) {
	return PlanServiceWithCfg(ctx, GetServiceConfig())
}

// PlanServiceWithCfg 使用指定配置静态计算 gen service 文件清单（支持 --addon 路径）。
func PlanServiceWithCfg(ctx context.Context, cfg genservice.CGenServiceInput) (files []GeneratedFilePlan, err error) {
	_ = ctx
	src := filepath.ToSlash(strings.TrimRight(cfg.SrcFolder, "/"))
	if src == "" {
		src = "internal/logic"
	}
	if !gfile.Exists(src) {
		return nil, gerror.Newf("service 源目录不存在：%s（请检查 hack/config.yaml 与当前工作目录）", src)
	}
	entries, err := gfile.ScanDir(src, "*", false)
	if err != nil {
		return nil, err
	}
	files = make([]GeneratedFilePlan, 0)
	for _, entry := range entries {
		if !gfile.IsDir(entry) {
			continue
		}
		goFiles, scanErr := gfile.ScanDir(entry, "*.go", false)
		if scanErr != nil {
			return nil, scanErr
		}
		if len(goFiles) == 0 {
			continue
		}
		pkgName := filepath.Base(entry)
		dstName := gstr.CaseConvert(pkgName, gstr.CaseTypeMatch(cfg.DstFileNameCase))
		if dstName == pkgName || dstName == "" {
			dstName = gstr.CaseSnake(pkgName)
		}
		dst := filepath.ToSlash(filepath.Join(cfg.DstFolder, dstName+".go"))
		action := "create"
		if gfile.Exists(dst) {
			if utils.IsFileDoNotEdit(dst) {
				action = "cover"
			} else {
				action = "skip"
			}
		}
		files = append(files, GeneratedFilePlan{Path: dst, Action: action, Required: true})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func planExistsAction(path string, overwrite bool) string {
	if !gfile.Exists(path) {
		return "create"
	}
	if overwrite {
		return "cover"
	}
	return "skip"
}

// PlanDao 静态计算 gen dao 将写/跳过的文件清单（不写盘）。
//
// 优先使用 gfcli.gen.dao.tables 显式表清单；未配置时回退扫描现有 internal/dao/internal/*.go，
// 保证全新检出/无数据库环境也能给出可审阅计划。
func PlanDao(ctx context.Context) (files []GeneratedFilePlan, err error) {
	_ = ctx
	if len(daoConfig) == 0 {
		return nil, gerror.New("未加载到 gfcli.gen.dao 配置，请先在 server 根目录执行并检查 hack/config.yaml")
	}
	seen := make(map[string]bool)
	add := func(path, action string) {
		path = filepath.ToSlash(path)
		if seen[path] {
			return
		}
		seen[path] = true
		files = append(files, GeneratedFilePlan{Path: path, Action: action, Required: true})
	}
	for _, raw := range daoConfig {
		conf, ok := raw.(g.Map)
		if !ok {
			continue
		}
		inp := defaultGenDaoInput
		if scanErr := gconv.Scan(conf, &inp); scanErr != nil {
			return nil, gerror.Wrapf(scanErr, "解析 gfcli.gen.dao 配置失败")
		}
		rootPath := inp.Path
		if rootPath == "" {
			rootPath = "internal"
		}
		daoPath := inp.DaoPath
		if daoPath == "" {
			daoPath = "dao"
		}
		doPath := inp.DoPath
		if doPath == "" {
			doPath = "model/do"
		}
		entityPath := inp.EntityPath
		if entityPath == "" {
			entityPath = "model/entity"
		}
		tables := gstr.SplitAndTrim(inp.Tables, ",")
		if len(tables) > 0 {
			excluded := map[string]bool{}
			for _, ex := range gstr.SplitAndTrim(inp.TablesEx, ",") {
				excluded[ex] = true
			}
			for _, table := range tables {
				if excluded[table] {
					continue
				}
				newName := table
				for _, prefix := range gstr.SplitAndTrim(inp.RemovePrefix, ",") {
					newName = gstr.TrimLeftStr(newName, prefix, 1)
				}
				snake := gstr.CaseSnake(newName)
				fileName := strings.Trim(snake, "-_.")
				if len(fileName) > 5 && strings.HasSuffix(fileName, "_test") {
					fileName += "_table"
				}
				daoIndex := filepath.ToSlash(filepath.Join(rootPath, daoPath, fileName+".go"))
				add(daoIndex, planExistsAction(daoIndex, inp.OverwriteDao))
				daoInternal := filepath.ToSlash(filepath.Join(rootPath, daoPath, "internal", fileName+".go"))
				add(daoInternal, planExistsAction(daoInternal, true))
				doFile := filepath.ToSlash(filepath.Join(rootPath, doPath, snake+".go"))
				add(doFile, planExistsAction(doFile, true))
				entityFile := filepath.ToSlash(filepath.Join(rootPath, entityPath, snake+".go"))
				add(entityFile, planExistsAction(entityFile, true))
			}
			continue
		}
		internalDir := filepath.ToSlash(filepath.Join(rootPath, daoPath, "internal"))
		entries, readErr := gfile.ScanDirFile(internalDir, "*.go", false)
		if readErr != nil {
			continue
		}
		for _, entry := range entries {
			base := strings.TrimSuffix(filepath.Base(entry), ".go")
			daoIndex := filepath.ToSlash(filepath.Join(rootPath, daoPath, base+".go"))
			add(daoIndex, planExistsAction(daoIndex, inp.OverwriteDao))
			add(filepath.ToSlash(filepath.Join(rootPath, daoPath, "internal", base+".go")), "cover")
			add(filepath.ToSlash(filepath.Join(rootPath, doPath, base+".go")), planExistsAction(filepath.ToSlash(filepath.Join(rootPath, doPath, base+".go")), true))
			add(filepath.ToSlash(filepath.Join(rootPath, entityPath, base+".go")), planExistsAction(filepath.ToSlash(filepath.Join(rootPath, entityPath, base+".go")), true))
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}
