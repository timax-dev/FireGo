// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"path/filepath"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/aikit"
)

type sSysAiCode struct{}

func NewSysAiCode() *sSysAiCode {
	return &sSysAiCode{}
}

func init() {
	service.RegisterSysAiCode(NewSysAiCode())
}

// Inspect 框架实时自省。
//
// 纯只读：复用 aikit.Inspect，与 CLI `inspect --json` 完全同源。
// 平台专属：AI 工作台暴露框架结构与架构体检，仅限平台开发使用。
func (s *sSysAiCode) Inspect(ctx context.Context) (res *sysin.AiCodeInspectModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "AI 代码工作台"); err != nil {
		return
	}

	serverRoot, err := aikit.ResolveServerRoot(gfile.Pwd())
	if err != nil {
		return
	}
	report, err := aikit.Inspect(ctx, serverRoot)
	if err != nil {
		return
	}
	tables, err := s.tableNames(ctx)
	if err != nil {
		return
	}

	res = &sysin.AiCodeInspectModel{
		InspectReport: report,
		Tables:        tables,
	}
	return
}

// Doctor 架构体检。
//
// 纯只读：复用 aikit.RunDoctor 的架构体检规则（规则数以报告 RuleCount 为准），绝不写源码。
func (s *sSysAiCode) Doctor(ctx context.Context) (res *sysin.AiCodeDoctorModel, err error) {
	if err = hgorm.RequirePlatformIdentity(ctx, "AI 代码工作台"); err != nil {
		return
	}

	serverRoot, err := aikit.ResolveServerRoot(gfile.Pwd())
	if err != nil {
		return
	}
	report, err := aikit.RunDoctor(filepath.Dir(serverRoot))
	if err != nil {
		// 兼容部署目录无 web/ 的场景：直接以 server 根体检（前端规则自动跳过）。
		report, err = aikit.RunDoctor(serverRoot)
		if err != nil {
			return
		}
	}
	res = &sysin.AiCodeDoctorModel{DoctorReport: report}
	return
}

// tableNames 读取当前默认库表名清单（供前端命令构建器下拉）。
//
// 仅 SELECT 元数据，不写库；排除 hggen.disableTables。
func (s *sSysAiCode) tableNames(ctx context.Context) ([]string, error) {
	conf := g.DB().GetConfig()
	var rows []struct {
		Name string `json:"name"`
	}
	var err error
	if conf.Type == consts.DBPgsql {
		err = g.DB().Ctx(ctx).Raw(`
			SELECT c.relname AS name
			FROM pg_class c
			JOIN pg_namespace n ON c.relnamespace = n.oid
			WHERE n.nspname = 'public' AND c.relkind = 'r'
			ORDER BY c.relname`).Scan(&rows)
	} else {
		err = g.DB().Ctx(ctx).Raw(
			"SELECT TABLE_NAME AS name FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME",
			conf.Name,
		).Scan(&rows)
	}
	if err != nil {
		return nil, gerror.Wrap(err, "读取数据库表清单失败")
	}

	disable := g.Cfg().MustGet(ctx, "hggen.disableTables").Strings()
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Name == "" || gstr.InArray(disable, row.Name) {
			continue
		}
		out = append(out, row.Name)
	}
	return out, nil
}
