// Package views
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 FireGo
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package views

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gstr"
)

// renderWebApiTemplate 用真实 web.api.ts.template 渲染前端 API 文件（不落仓库）。
func renderWebApiTemplate(t *testing.T, apiPrefix string) string {
	t.Helper()
	ctx := context.Background()

	view := gview.New()
	tplPath, err := findCurdTemplateDir()
	if err != nil {
		t.Fatalf("定位模板目录失败: %+v", err)
	}
	if err := view.SetConfigWithMap(g.Map{
		"Paths":      tplPath,
		"Delimiters": []string{"@{", "}"},
	}); err != nil {
		t.Fatalf("初始化模板失败: %+v", err)
	}
	// gview 按目录构建模板集，需绑定与 loadView 一致的函数表（同目录 api.go.template 等会一并解析）
	view.BindFuncMap(g.Map{
		"NowYear":   func() int { return 2026 },
		"ToLower":   strings.ToLower,
		"LcFirst":   gstr.LcFirst,
		"UcFirst":   gstr.UcFirst,
		"ToTSArray": ToTSArray,
	})
	view.Assigns(gview.Params{
		"tableComment": "测试模块",
		"apiPrefix":    apiPrefix,
		"options":      &CurdOptions{Step: &CurdStep{HasDel: true, HasEdit: true}},
	})
	out, err := view.Parse(ctx, "web.api.ts.template", g.Map{})
	if err != nil {
		t.Fatalf("渲染 web.api.ts.template 失败: %+v", err)
	}
	return out
}

// TestDp2CrudRenderArtifacts DP2-04 隔离单测：platform 与 tenant 两类表的 CRUD 渲染产物
// 必须同时满足「路由面正确 + 前端 API 相对路径 + 守卫注入正确」。
func TestDp2CrudRenderArtifacts(t *testing.T) {
	t.Run("platform表产物", func(t *testing.T) {
		router := renderRouterTemplate(t, DataScopePlatform, false)
		if !strings.Contains(router, "PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter") {
			t.Errorf("platform 表 router.go 应走 PlatformLoginRequiredRouter:\n%s", router)
		}
		if strings.Contains(router, "append(LoginRequiredRouter") {
			t.Errorf("platform 表 router.go 不应走 LoginRequiredRouter:\n%s", router)
		}

		logic := renderLogicTemplate(t, DataScopePlatform)
		if !strings.Contains(logic, "RequirePlatformIdentity") {
			t.Errorf("platform 表 logic.go 应包含 RequirePlatformIdentity 平台守卫")
		}

		api := renderWebApiTemplate(t, "testModule")
		if !strings.Contains(api, "url: '/testModule/list'") {
			t.Errorf("主模块 web/api 应为相对路径 /testModule/list:\n%s", api)
		}
		if strings.Contains(api, "'/platform/") || strings.Contains(api, "'/tenant/") {
			t.Errorf("web/api 不得内嵌双面前缀（由网关基座按登录面注入）:\n%s", api)
		}
	})

	t.Run("tenant表产物", func(t *testing.T) {
		router := renderRouterTemplate(t, DataScopeTenant, false)
		if !strings.Contains(router, "LoginRequiredRouter = append(LoginRequiredRouter") {
			t.Errorf("tenant 表 router.go 应走 LoginRequiredRouter:\n%s", router)
		}
		if strings.Contains(router, "PlatformLoginRequiredRouter") {
			t.Errorf("tenant 表 router.go 不应出现 PlatformLoginRequiredRouter:\n%s", router)
		}

		logic := renderLogicTemplate(t, DataScopeTenant)
		if strings.Contains(logic, "RequirePlatformIdentity") {
			t.Errorf("tenant 表 logic.go 不应注入平台守卫")
		}

		api := renderWebApiTemplate(t, "testModule")
		if !strings.Contains(api, "url: '/testModule/list'") {
			t.Errorf("tenant 表 web/api 应为相对路径:\n%s", api)
		}
	})
}
