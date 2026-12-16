// UPG-UX1：tenantconf 白名单授权扩展回归（纯单元测试，不依赖数据库）
package tenantconf_test

import (
	"testing"

	"hotgo/internal/library/tenantconf"
)

// 9 个纯前端布局展示键必须在白名单内；敏感键仍被拒绝
func TestUx1ThemeOverridableKeys(t *testing.T) {
	themeKeys := []string{
		"themeNavMode", "themeHeaderFixed", "themeHeaderReload",
		"themeMultiTabsShow", "themeMultiTabsFixed", "themeCrumbsShow",
		"themeCrumbsShowIcon", "themeIsPageAnimate", "themePageAnimateType",
		"themeDarkTheme", "themeAppTheme", "themeNavTheme",
	}
	for _, k := range themeKeys {
		if !tenantconf.IsOverridable(k) {
			t.Errorf("theme 配置键 %q 应在租户可覆盖白名单内", k)
		}
	}
	for _, k := range []string{"basicDomain", "basicWsAddr", "basicSystemOpen", "smtpPass", "payAlipayAppId", "loginPolicy"} {
		if tenantconf.IsOverridable(k) {
			t.Errorf("敏感/平台键 %q 不应被允许租户覆盖", k)
		}
	}
	if got := len(tenantconf.OverridableKeys()); got != 5+12 {
		t.Errorf("OverridableKeys 数量应为 17（5 basic + 12 theme），实际 %d", got)
	}
}
