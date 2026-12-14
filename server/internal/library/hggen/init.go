// Package hggen
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hggen

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gconv"
	"gopkg.in/yaml.v3"
	"hotgo/internal/library/hggen/internal/cmd/gendao"
	"hotgo/internal/library/hggen/internal/cmd/genservice"
)

const (
	cliFolderName    = `hack/config.yaml`
	RequiredErrorTag = `the cli configuration file must be configured %s`
)

var (
	config        g.Map
	daoConfig     []interface{}
	serviceConfig g.Map

	// 生成service默认参数，请不要直接修改以下配置，如需调整请到/hack/config.yaml，可参考：https://goframe.org/pages/viewpage.action?pageId=49770772
	defaultGenServiceInput = genservice.CGenServiceInput{
		SrcFolder:       "internal/logic",
		DstFolder:       "internal/service",
		DstFileNameCase: "Snake",
		StPattern:       `s([A-Z]\w+)`,
		Clear:           false,
	}

	// 生成dao默认参数，请不要直接修改以下配置，如需调整请到/hack/config.yaml，可参考：https://goframe.org/pages/viewpage.action?pageId=3673173
	defaultGenDaoInput = gendao.CGenDaoInput{
		Path:           "internal",
		Group:          "default",
		JsonCase:       "CamelLower",
		DaoPath:        "dao",
		DoPath:         "model/do",
		EntityPath:     "model/entity",
		StdTime:        false,
		WithTime:       false,
		GJsonSupport:   false,
		OverwriteDao:   false,
		DescriptionTag: true,
		NoJsonTag:      false,
		NoModelComment: false,
		Clear:          false,
	}
)

func GetServiceConfig() genservice.CGenServiceInput {
	inp := defaultGenServiceInput
	_ = gconv.Scan(serviceConfig, &inp)
	return inp
}

func GetDaoConfig(group string) gendao.CGenDaoInput {
	find := func(group string) g.Map {
		for _, v := range daoConfig {
			if v.(g.Map)["group"].(string) == group {
				return v.(g.Map)
			}
		}
		return nil
	}

	v := find(group)
	inp := defaultGenDaoInput
	if v != nil {
		if err := gconv.Scan(v, &inp); err != nil {
			panic(err)
		}
	}
	return inp
}

// Init 加载 `hack/config.yaml` 的 gfcli.gen 配置；失败返回 error，不触发 Fatalf/退出。
func Init(ctx context.Context) error {
	_ = ctx
	path, err := gfile.Search(cliFolderName)
	if err != nil {
		return gerror.Wrapf(err, "查找 CLI 配置 %s 失败", cliFolderName)
	}
	if path == "" {
		return gerror.Newf("未找到 CLI 配置 %s（需在 server 根目录执行）", cliFolderName)
	}
	config = make(g.Map)
	if err = yaml.Unmarshal(gfile.GetBytes(path), &config); err != nil {
		return gerror.Wrapf(err, "解析 CLI 配置 %s 失败", cliFolderName)
	}
	return loadConfig(ctx)
}

// InIt 兼容旧调用入口：配置错误时按框架日志 fatal 中断（CLI 新入口改用 Init 返回错误）。
func InIt(ctx context.Context) {
	if err := Init(ctx); err != nil {
		g.Log().Fatalf(ctx, "%+v", err)
	}
}

func loadConfig(ctx context.Context) error {
	_ = ctx
	gfcli, ok := config["gfcli"].(g.Map)
	if !ok {
		return gerror.Newf(RequiredErrorTag, "gfcli")
	}
	gen, ok := gfcli["gen"].(map[string]interface{})
	if !ok {
		return gerror.Newf(RequiredErrorTag, "gfcli.gen")
	}
	dao, ok := gen["dao"]
	if !ok {
		return gerror.Newf(RequiredErrorTag, "gfcli.gen.dao")
	}
	daoConf, ok := dao.([]interface{})
	if !ok {
		return gerror.Newf(RequiredErrorTag, "gfcli.gen.dao format error")
	}
	daoConfig = daoConf
	for _, v := range daoConfig {
		m, ok := v.(g.Map)
		if !ok {
			return gerror.Newf("gfcli.gen.dao item must be map in %s", cliFolderName)
		}
		if _, ok := m["group"].(string); !ok {
			return gerror.Newf("group must be configured in %s: `gfcli.gen.dao` and must be the same as the database group", cliFolderName)
		}
	}
	if serviceConf, ok := gen["service"]; ok {
		if sc, ok := serviceConf.(g.Map); ok {
			serviceConfig = sc
		} else if sc, ok := serviceConf.(map[string]interface{}); ok {
			serviceConfig = g.Map(sc)
		} else {
			return gerror.New(fmt.Sprintf("gfcli.gen.service format error in %s", cliFolderName))
		}
	}
	return nil
}
