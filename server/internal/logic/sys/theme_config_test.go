// UPG-UX1 全局默认菜单与外观配置回归测试（UX1-01）
//
// 锁定：
//
//	U1 租户 ameng 读 GetConfigForBackstage(group=theme) 返回全部 12 个 theme* 键；
//	U2 租户 ameng 写 themeNavMode=vertical 仅落库 tenant_id=8，平台默认行不变；
//	U3 同租户普通成员 abai 调用 LoginMemberInfo 得到 DefaultTheme.NavMode=vertical，
//	   平台 admin 仍为平台默认值；
//	U4 非法枚举值写入返回明确业务错误；horizontal + light 规范化为 dark。
//
// 运行：在 fresh/verify 副本库执行（写库测试，夹具用完即清理并失效租户配置缓存）。
package sys

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"

	_ "hotgo/internal/logic/common"
)

const (
	ux1TenantId  = int64(8)
	ux1MemberAm  = int64(8)  // ameng 租户管理员
	ux1MemberBai = int64(11) // abai 租户普通成员
	ux1MemberAdm = int64(1)  // admin 平台超管
)

type ux1ThemeRow struct {
	Id    int64
	Key   string
	Value string
}

func ux1TenantThemeRows(t *testing.T, ctx context.Context, tenantId int64) []ux1ThemeRow {
	t.Helper()
	var rows []ux1ThemeRow
	if err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Fields("id", "key", "value").
		Where("group", "theme").Where("tenant_id", tenantId).Scan(&rows); err != nil {
		t.Fatalf("读取租户主题配置行失败: %v", err)
	}
	return rows
}

func ux1SnapshotTheme(t *testing.T, ctx context.Context) map[int64]string {
	t.Helper()
	snap := map[int64]string{}
	for _, tid := range []int64{0, ux1TenantId} {
		for _, row := range ux1TenantThemeRows(t, ctx, tid) {
			snap[row.Id] = row.Value
		}
	}
	return snap
}

func ux1RestoreTheme(t *testing.T, ctx context.Context, snap map[int64]string) {
	t.Helper()
	for _, tid := range []int64{0, ux1TenantId} {
		for _, row := range ux1TenantThemeRows(t, ctx, tid) {
			if val, ok := snap[row.Id]; ok {
				if val != row.Value {
					_, _ = g.DB().Model("hg_sys_config").Ctx(ctx).Where("id", row.Id).Data(g.Map{"value": val}).Update()
				}
				continue
			}
			_, _ = g.DB().Model("hg_sys_config").Ctx(ctx).Where("id", row.Id).Delete()
		}
	}
	tenantconf.Invalidate(ctx, ux1TenantId)
	tenantconf.Invalidate(ctx, 0)
}

func ux1ThemeValue(t *testing.T, ctx context.Context, tenantId int64, key string) string {
	t.Helper()
	val, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "theme").Where("key", key).Where("tenant_id", tenantId).Value("value")
	if err != nil {
		t.Fatalf("读取主题配置 %s(tenant=%d) 失败: %v", key, tenantId, err)
	}
	return gconv.String(val)
}

// U1 租户读 theme 分组：返回全部 12 个 theme* 键
func TestUx1ThemeConfigTenantReadAllKeys(t *testing.T) {
	ctx := dp3MemberCtx(t, ux1MemberAm)
	res, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: "theme"})
	if err != nil {
		t.Fatalf("租户读 theme 分组应成功: %v", err)
	}
	wantKeys := []string{
		"themeDarkTheme", "themeAppTheme", "themeNavTheme",
		"themeNavMode", "themeHeaderFixed", "themeHeaderReload",
		"themeMultiTabsShow", "themeMultiTabsFixed", "themeCrumbsShow",
		"themeCrumbsShowIcon", "themeIsPageAnimate", "themePageAnimateType",
	}
	for _, k := range wantKeys {
		if _, ok := res.List[k]; !ok {
			t.Errorf("租户读 theme 缺少键 %q", k)
		}
	}
	if len(res.List) != len(wantKeys) {
		t.Errorf("租户读 theme 应恰好返回 %d 个键，实际 %d 个", len(wantKeys), len(res.List))
	}
	t.Logf("[PASS] U1 租户 theme 分组返回全部 12 个键")
}

// U2+U3+U4 写隔离、成员下发、非法值拒绝与联动规范化
func TestUx1ThemeConfigTenantWriteAndMemberInfo(t *testing.T) {
	ctxAm := dp3MemberCtx(t, ux1MemberAm)
	ctxAdm := dp3MemberCtx(t, ux1MemberAdm)
	ctxBai := dp3MemberCtx(t, ux1MemberBai)

	// 测试进程初始化超管缓存（生产由启动流程加载）
	service.AdminMember().LoadSuperAdmin(ctxAdm)

	snap := ux1SnapshotTheme(t, ctxAm)
	platformBefore := ux1ThemeValue(t, ctxAm, 0, "themeNavMode")
	t.Cleanup(func() { ux1RestoreTheme(t, context.Background(), snap) })

	// U4 非法枚举值拒绝
	if err := service.SysConfig().UpdateConfigByGroup(ctxAm, &sysin.UpdateConfigInp{
		Group: "theme", List: g.Map{"themeNavMode": "invalid"},
	}); err == nil {
		t.Fatal("非法 themeNavMode 必须返回业务错误")
	} else if !strings.Contains(err.Error(), "themeNavMode") {
		t.Fatalf("错误信息应指明非法键 themeNavMode，实际: %v", err)
	}
	// 非法色值
	if err := service.SysConfig().UpdateConfigByGroup(ctxAm, &sysin.UpdateConfigInp{
		Group: "theme", List: g.Map{"themeAppTheme": "red"},
	}); err == nil {
		t.Fatal("非法 themeAppTheme 必须返回业务错误")
	}
	// 非法动画类型
	if err := service.SysConfig().UpdateConfigByGroup(ctxAm, &sysin.UpdateConfigInp{
		Group: "theme", List: g.Map{"themePageAnimateType": "not-existent"},
	}); err == nil {
		t.Fatal("非法 themePageAnimateType 必须返回业务错误")
	}
	t.Logf("[PASS] U4 非法枚举/色值/动画类型均被拒绝")

	// U2 租户写入 themeNavMode=vertical 仅落库 tenant_id=8
	if err := service.SysConfig().UpdateConfigByGroup(ctxAm, &sysin.UpdateConfigInp{
		Group: "theme", List: g.Map{"themeNavMode": "vertical"},
	}); err != nil {
		t.Fatalf("租户写 themeNavMode=vertical 应成功: %v", err)
	}
	if got := ux1ThemeValue(t, ctxAm, ux1TenantId, "themeNavMode"); got != "vertical" {
		t.Fatalf("租户覆盖行未落库: got=%q want=vertical", got)
	}
	if got := ux1ThemeValue(t, ctxAm, 0, "themeNavMode"); got != platformBefore {
		t.Fatalf("平台默认 themeNavMode 被污染: before=%q after=%q", platformBefore, got)
	}
	t.Logf("[PASS] U2 租户写入仅落库 tenant_id=%d，平台默认行未变", ux1TenantId)

	// U3 普通成员 abai 登录信息拿到租户默认 vertical，平台 admin 仍为平台默认值
	infoBai, err := service.AdminMember().LoginMemberInfo(ctxBai)
	if err != nil {
		t.Fatalf("abai LoginMemberInfo 失败: %v", err)
	}
	if infoBai.DefaultTheme == nil {
		t.Fatal("abai LoginMemberInfo 应返回 DefaultTheme")
	}
	if infoBai.DefaultTheme.NavMode != "vertical" {
		t.Fatalf("abai DefaultTheme.NavMode=%q want=vertical", infoBai.DefaultTheme.NavMode)
	}
	infoAdm, err := service.AdminMember().LoginMemberInfo(ctxAdm)
	if err != nil {
		t.Fatalf("admin LoginMemberInfo 失败: %v", err)
	}
	if infoAdm.DefaultTheme == nil || infoAdm.DefaultTheme.NavMode != platformBefore {
		t.Fatalf("平台 admin DefaultTheme.NavMode=%v want=%q", infoAdm.DefaultTheme, platformBefore)
	}
	if infoAdm.DefaultTheme.DarkTheme != "light" || infoAdm.DefaultTheme.NavTheme != "light" {
		t.Fatalf("默认主题基线应与前端浅色基线一致: darkTheme=%q navTheme=%q", infoAdm.DefaultTheme.DarkTheme, infoAdm.DefaultTheme.NavTheme)
	}
	t.Logf("[PASS] U3 abai 继承租户默认(%s)，平台 admin 保持平台默认(%s)", infoBai.DefaultTheme.NavMode, infoAdm.DefaultTheme.NavMode)

	// U4 联动规范化：horizontal + light -> dark
	if err := service.SysConfig().UpdateConfigByGroup(ctxAm, &sysin.UpdateConfigInp{
		Group: "theme", List: g.Map{"themeNavMode": "horizontal", "themeNavTheme": "light"},
	}); err != nil {
		t.Fatalf("写 horizontal + light 应成功并规范化: %v", err)
	}
	if got := ux1ThemeValue(t, ctxAm, ux1TenantId, "themeNavTheme"); got != "dark" {
		t.Fatalf("horizontal + light 应规范化为 dark，实际 %q", got)
	}
	t.Logf("[PASS] U4 horizontal + light 自动规范化为 dark")
}
