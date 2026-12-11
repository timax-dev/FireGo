// 平台默认范围与跨租户运维视图测试（P0-03 验收，对应测试矩阵 MT-03）
//
// 运行：server 目录下 go test ./internal/library/hgorm/ -run TestPlatformDefaultScope -v
//
// 覆盖：
//   - 平台超管默认只读 tenant_id=0；
//   - 平台超管走运维选项可跨租户读取；
//   - 平台普通成员（company 但非 super）即使走运维选项也收敛 tenant_id=0；
//   - 租户身份不受 CrossTenant 选项影响，仍按本租户过滤；
//   - 代管态优先收敛到代管租户（覆盖运维选项）。

package hgorm_test

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
)

func TestPlatformDefaultScope(t *testing.T) {
	root := isoCtx()
	if !isoSeedReady(root) {
		t.Fatal("标准种子数据未就绪，跳过平台默认范围基线")
	}

	c := &isoChecker{t: t}

	// ---------------- 平台超管：默认只读 tenant_id=0 ----------------
	admin := isoMustBind(t, "admin(1)", 1)
	m, sql := ssCapture(ssOrderModel(admin))
	_, _ = m.Count()
	c.check("PD01 平台超管默认只读 tenant_id=0",
		strings.Contains(*sql, `"tenant_id"`) && !strings.Contains(*sql, "1=0"), *sql)

	// 运维选项：超管可跨租户
	m, sql = ssCapture(handler.Model(g.DB().Model(ssOrderTable).Ctx(admin).Safe(), handler.PlatformOpsOption()))
	_, _ = m.Count()
	c.check("PD02 平台超管运维选项可跨租户",
		!strings.Contains(*sql, `"tenant_id"`) && !strings.Contains(*sql, "1=0"), *sql)

	// ---------------- 平台普通成员（company 但非 super） ----------------
	// 用 admin 建完整上下文后把角色改成非 super，模拟平台普通成员。
	normalCtx := isoMustBind(t, "admin(1)", 1)
	if u := contexts.GetUser(normalCtx); u != nil {
		u.RoleKey = "platformStaff"
	}
	m, sql = ssCapture(handler.Model(g.DB().Model(ssOrderTable).Ctx(normalCtx).Safe(), handler.PlatformOpsOption()))
	_, _ = m.Count()
	c.check("PD03 平台普通成员运维选项仍收敛 tenant_id=0",
		strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- 租户身份不受 CrossTenant 影响 ----------------
	aLeader := isoMustBind(t, "ameng(8)", 8)
	m, sql = ssCapture(handler.Model(g.DB().Model(ssOrderTable).Ctx(aLeader).Safe(), handler.PlatformOpsOption()))
	_, _ = m.Count()
	c.check("PD04 租户身份忽略 CrossTenant 仍按本租户过滤",
		strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- 代管态优先收敛 ----------------
	imp := isoMustBind(t, "admin(1)", 1)
	if !contexts.SetViewTenant(imp, 8) {
		t.Fatal("无法设置代管目标，跳过代管态断言")
	}
	c.check("PD05a 代管态已生效", contexts.IsImpersonating(imp), "")
	m, sql = ssCapture(handler.Model(g.DB().Model(ssOrderTable).Ctx(imp).Safe(), handler.PlatformOpsOption()))
	_, _ = m.Count()
	c.check("PD05b 代管态即使运维选项也收敛到代管租户",
		strings.Contains(*sql, `"tenant_id"`), *sql)
}
