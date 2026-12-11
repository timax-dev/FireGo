// Package hgorm_test
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm_test

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

// requireVerifyDB 集成测试的库守卫（MT-08 09 文档 §6.5）。
//
// 约定：账号归属域端到端用例属于写库集成测试，只在验证库执行。
// 非验证库（开发库 hotgo）下 Skip —— 这是文档 §5.2 允许的「需真实环境的集成项」例外，
// 避免开发者本地跑 `go test ./...` 时误连开发库写入。
//
// 正式门禁必须用 scripts/test-tenant.sh --fresh（库名 hotgo_ci_verify），
// 那里不会 Skip，会真实执行全部断言。
func requireVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("账号归属域端到端为写库集成测试，跳过非验证库 db=%q；"+
			"请用 scripts/test-tenant.sh --fresh 执行", name)
	}
}
