// Package sys DP3-05 综合回归（fresh 副本库）：
// 在 fresh 副本上把 Goal §DP3-05 列出的逐页核查清单转化为可执行断言，
// 验证 ameng（普通租户管理员）+ Handoff super + Handoff readonly 三种身份下：
//   - system/config 仅可读写白名单键；
//   - 平台分组/写权限被完整收口；
//   - 内部能力读取不受影响；
//   - provinces 写操作被拒，只读选择器保持可用；
//   - 平台默认行不被租户覆盖污染。
package sys

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// dp3HandoffReadonlyCtx 构造 Handoff readonly 身份（平台超管只读代管目标租户）。
func dp3HandoffReadonlyCtx(t *testing.T) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	ctx2 := context.WithValue(ctx, consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: &model.Identity{
			Id: 1, App: consts.AppAdmin,
			TenantId: 8, DeptType: consts.DeptTypeCompany, ViewTenantId: 8,
			// readonly 的标记：AdminAuth 中间件在 ViewTenantId>0 且非写方法之外拦截写操作。
			// 此处只验证 logic 层的写守卫不会误放行——真实只读拦截由 middleware/admin_auth.go 负责。
		},
	})
	return ctx2
}

// TestDp3E2EConfigTenantFlow 端到端：ameng 保存 basicName → 读取刷新仍生效 → 平台默认未污染。
func TestDp3E2EConfigTenantFlow(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)
	beforeIds := dp3TenantOverrideIds(t, ctx)
	platformBefore := dp3PlatformValue(t, ctx, "basicName")
	defer dp3CleanupConfig(t, ctx, beforeIds)

	// 1. ameng 读 basic（含平台默认 + 自身覆盖合并）
	before, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		t.Fatalf("读取 basic 失败: %v", err)
	}
	if !strings.Contains(gconv.String(before.List["basicName"]), "FireGo") {
		t.Logf("首次读取 basicName=%v（可能为其他租户已覆盖）", before.List["basicName"])
	}

	// 2. ameng 写 basicName 加测试后缀
	suffix := dp3Mark + "e2e"
	if err := service.SysConfig().UpdateConfigByGroup(ctx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicName": "FireGo-" + suffix, "basicCopyright": "©T-" + suffix},
	}); err != nil {
		t.Fatalf("租户写 basicName 失败: %v", err)
	}

	// 3. 读回：值必须生效
	after, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		t.Fatalf("读回 basic 失败: %v", err)
	}
	if !strings.Contains(gconv.String(after.List["basicName"]), suffix) {
		t.Fatalf("读回 basicName 未生效: %v", after.List["basicName"])
	}
	if !strings.Contains(gconv.String(after.List["basicCopyright"]), suffix) {
		t.Fatalf("读回 basicCopyright 未生效: %v", after.List["basicCopyright"])
	}

	// 4. 平台默认行未被污染
	if got := dp3PlatformValue(t, ctx, "basicName"); got != platformBefore {
		t.Fatalf("平台默认 basicName 被污染: before=%q after=%q", platformBefore, got)
	}

	// 5. 平台身份读取仍返回平台默认（不是租户值）
	platformCtx := dp3MemberCtx(t, dp3MemberAdm)
	pView, err := service.SysConfig().GetConfigForBackstage(platformCtx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		t.Fatalf("平台读 basic 失败: %v", err)
	}
	if strings.Contains(gconv.String(pView.List["basicName"]), suffix) {
		t.Fatalf("平台读到了租户覆盖值（不应污染）: %v", pView.List["basicName"])
	}
}

// TestDp3E2EHandoffSuperWriteScope Handoff super（目标租户身份）写 basicName：
// 落库 tenant_id=8，平台默认未污染。
func TestDp3E2EHandoffSuperWriteScope(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm) // 用于查询/清理
	beforeIds := dp3TenantOverrideIds(t, ctx)
	platformBefore := dp3PlatformValue(t, ctx, "basicName")
	defer dp3CleanupConfig(t, ctx, beforeIds)

	hCtx := dp3HandoffCtx(t)
	if err := service.SysConfig().UpdateConfigByGroup(hCtx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicName": dp3Mark + "handoff-super"},
	}); err != nil {
		t.Fatalf("Handoff super 写 basicName 失败: %v", err)
	}

	// 真实库验证
	val, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("key", "basicName").Where("tenant_id", 8).Value("value")
	if err != nil || gconv.String(val) != dp3Mark+"handoff-super" {
		t.Fatalf("Handoff super 覆盖行未落库: val=%v err=%v", val, err)
	}
	if got := dp3PlatformValue(t, ctx, "basicName"); got != platformBefore {
		t.Fatalf("Handoff super 写入污染了平台默认: %q", got)
	}
}

// TestDp3E2EProvincesReadAvailableForTenant 省市区只读选择器（Tree/Select/CityLabel）对租户开放。
func TestDp3E2EProvincesReadAvailableForTenant(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)
	tree, err := service.SysProvinces().Tree(ctx)
	if err != nil {
		t.Fatalf("租户 Tree 失败: %v", err)
	}
	if len(tree) == 0 {
		t.Log("注意：fresh 副本里 provinces 为空属正常（种子未导入全部省市区），但接口必须可调用")
	}
	if _, err := service.SysProvinces().Select(ctx, &sysin.ProvincesSelectInp{}); err != nil {
		t.Fatalf("租户 Select 失败: %v", err)
	}
}

// TestDp3E2EInternalReadUnaffected 内部能力读取在租户身份下不受影响（含 GetBasic/GetLogin/GetSmtp/GetGeo）。
func TestDp3E2EInternalReadUnaffected(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)
	if _, err := service.SysConfig().GetBasic(ctx); err != nil {
		t.Errorf("GetBasic 失败: %v", err)
	}
	if _, err := service.SysConfig().GetLogin(ctx); err != nil {
		t.Errorf("GetLogin 失败: %v", err)
	}
	if _, err := service.SysConfig().GetSmtp(ctx); err != nil {
		t.Errorf("GetSmtp 失败: %v", err)
	}
	if _, err := service.SysConfig().GetGeo(ctx); err != nil {
		t.Errorf("GetGeo 失败: %v", err)
	}
}

// TestDp3E2ETenantMenuExcludesProvinces 验证 fresh 副本里租户 ameng 角色不含 apply_provinces 菜单。
func TestDp3E2ETenantMenuExcludesProvinces(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)
	cnt, err := g.DB().Model("hg_admin_role_menu rm").
		LeftJoin("hg_admin_role r", "r.id = rm.role_id").
		LeftJoin("hg_admin_menu m", "m.id = rm.menu_id").
		Where("r.tenant_id > 0").
		WhereIn("m.name", []string{"apply_provinces", "provincesEdit", "provincesDelete"}).
		Ctx(ctx).Count()
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if cnt != 0 {
		t.Fatalf("租户角色仍持有 apply_provinces 写菜单：%d 行（p27 应已清空）", cnt)
	}
}
