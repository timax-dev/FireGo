// 显式系统作用域与共享表白名单测试（P0-01 / P0-02 验收，对应测试矩阵 MT-01 / MT-02）
//
// 运行：server 目录下 go test ./internal/library/hgorm/ -run TestSystemScope -v
//
// 覆盖：
//   - SystemScope 各模式（platform/tenant/specified/all/account）的读取收敛；
//   - 无身份且未声明作用域时 fail-closed；
//   - 非法作用域（缺租户、空集合、未知模式）拒绝；
//   - 已认证身份不可借 SystemScope 提权；
//   - 共享表白名单：登记表放行、未登记且无 tenant_id 的表拒绝、含 tenant_id 的表由 FilterTenant 负责。
//
// 只做 SQL 捕获与元数据判定，不写业务数据；夹具表 hg_test_category 为种子自带基准表。

package hgorm_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
)

const ssOrderTable = "hg_addon_hgexample_tenant_order"

func ssOrderModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(ssOrderTable).Ctx(ctx).Safe())
}

func ssCapture(m *gdb.Model) (*gdb.Model, *string) {
	captured := new(string)
	return m.Hook(gdb.HookHandler{
		Select: func(ctx context.Context, in *gdb.HookSelectInput) (gdb.Result, error) {
			*captured = in.Sql
			return nil, nil
		},
	}), captured
}

func TestSystemScope(t *testing.T) {
	root := isoCtx()
	if !isoSeedReady(root) {
		t.Fatal("标准种子数据未就绪，跳过系统作用域基线")
	}
	if !isoFixtureFree(root) {
		t.Fatal("夹具ID 已被占用，跳过系统作用域基线")
	}

	c := &isoChecker{t: t}

	// ---------------- 无身份：缺省 fail-closed ----------------
	m, sql := ssCapture(ssOrderModel(root))
	_, _ = m.Count()
	c.check("S01 无身份且无作用域 fail-closed", strings.Contains(*sql, "1=0"), *sql)

	// ---------------- platform：仅 tenant_id=0 ----------------
	pctx := contexts.WithSystemScope(root, contexts.NewPlatformScope("test:platform"))
	m, sql = ssCapture(ssOrderModel(pctx))
	_, _ = m.Count()
	c.check("S02 platform 作用域限定 tenant_id",
		strings.Contains(*sql, `"tenant_id"`) && !strings.Contains(*sql, "1=0"), *sql)

	// ---------------- tenant：指定单租户 ----------------
	tctx := contexts.WithSystemScope(root, contexts.NewTenantScope(8, "test:tenant"))
	m, sql = ssCapture(ssOrderModel(tctx))
	_, _ = m.Count()
	c.check("S03 tenant 作用域限定 tenant_id",
		strings.Contains(*sql, `"tenant_id"`) && !strings.Contains(*sql, "1=0"), *sql)

	// ---------------- specified：租户集合 ----------------
	sctx := contexts.WithSystemScope(root, contexts.NewSpecifiedScope([]int64{8, 900}, "test:specified"))
	m, sql = ssCapture(ssOrderModel(sctx))
	_, _ = m.Count()
	c.check("S04 specified 作用域生成 IN 条件",
		strings.Contains(strings.ToUpper(*sql), "IN") && strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- all：跨租户批处理 + 审计 ----------------
	actx := contexts.WithSystemScope(root, contexts.NewAllScope("test:all"))
	m, sql = ssCapture(ssOrderModel(actx))
	_, _ = m.Count()
	c.check("S05 all 作用域不追加租户条件",
		!strings.Contains(*sql, "1=0") && !strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- account：P1 前按平台保守处理 ----------------
	acctx := contexts.WithSystemScope(root, contexts.NewAccountScope(1, "test:account"))
	m, sql = ssCapture(ssOrderModel(acctx))
	_, _ = m.Count()
	c.check("S06 account 作用域当前不追加非法条件", !strings.Contains(*sql, "1=0"), *sql)

	// ---------------- 非法作用域被拒绝 ----------------
	c.check("S07 空 tenantId 的 tenant 作用域非法", !contexts.NewTenantScope(0, "bad").Valid(), "")
	c.check("S08 空集合的 specified 作用域非法", !contexts.NewSpecifiedScope(nil, "bad").Valid(), "")
	c.check("S09 未知模式作用域非法", !(&contexts.SystemScope{Mode: "hack"}).Valid(), "")

	// 注入非法作用域后应被忽略（无法写入上下文）→ 仍 fail-closed
	badScopeCtx := contexts.WithSystemScope(root, contexts.NewTenantScope(0, "bad"))
	c.check("S10 非法作用域不会写入上下文", contexts.GetSystemScope(badScopeCtx) == nil, "")

	// ---------------- 已认证身份不得借作用域提权 ----------------
	identityCtx := isoMustBind(t, "user123(13)", 13)
	forged := contexts.WithSystemScope(identityCtx, contexts.NewAllScope("test:forge"))
	c.check("S11 已认证身份不返回系统作用域", contexts.GetSystemScope(forged) == nil, "")
	m, sql = ssCapture(ssOrderModel(forged))
	_, _ = m.Count()
	c.check("S12 已认证身份仍按本人租户过滤", strings.Contains(*sql, `"tenant_id"`), *sql)

	// ---------------- 共享表白名单 ----------------
	c.check("S13 登记表 hg_sys_tenant 判定为共享", hgorm.IsSharedTable("hg_sys_tenant"), "")
	c.check("S14 未登记表判定为非共享", !hgorm.IsSharedTable("hg_some_unknown"), "")
	c.check("S15 表名归一化忽略引号与别名", hgorm.IsSharedTable(`"hg_admin_menu" m`), "")

	// 未登记且不含 tenant_id 的表：身份请求应被 hook 拒绝（fail-closed 返回错误）。
	// hg_admin_role_menu 故意不登记白名单（关联行必须经租户内角色作用域访问）。
	unknownCtx := isoMustBind(t, "ameng(8)", 8)
	_, errUnknown := handler.Model(g.DB().Model("hg_admin_role_menu").Ctx(unknownCtx).Safe()).Count()
	c.check("S16 未登记无 tenant_id 表对租户身份拒绝",
		errUnknown != nil && strings.Contains(errUnknown.Error(), "未登记"), errString(errUnknown))

	// 登记表对租户身份放行
	menuCtx := isoMustBind(t, "ameng(8)", 8)
	_, errShared := handler.Model(g.DB().Model("hg_admin_menu").Ctx(menuCtx).Safe()).Count()
	c.check("S17 登记共享表对租户身份放行", errShared == nil, errString(errShared))

	// 平台身份访问未登记表不受白名单限制（运维工具场景）
	platformCtx := isoMustBind(t, "admin(1)", 1)
	_, errPlatform := handler.Model(g.DB().Model("hg_admin_role_menu").Ctx(platformCtx).Safe()).Count()
	c.check("S18 平台身份访问未登记表不受白名单限制", errPlatform == nil, errString(errPlatform))
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// 确保 consts/model 引用在将来扩展时不被误删
var _ = consts.PlatformTenantId
var _ = model.Identity{}
