package admin

import (
	"reflect"
	"testing"

	"hotgo/internal/consts"

	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
)

func TestFilterProductMenus(t *testing.T) {
	names := []string{
		"Monitors",
		"monitor_online",
		"system_cron",
		"system_blacklist",
		"develop_code",
		"develop_code_deploy",
		"develop_ai_code",
		"apidocs",
		"generateDemo",
		"Develops",
		"doc",
	}
	allMenus := make([]*adminin.MenuRouteSummary, 0, len(names))
	for _, name := range names {
		allMenus = append(allMenus, &adminin.MenuRouteSummary{
			AdminMenu: entity.AdminMenu{Name: name},
		})
	}

	menuNames := func(menus []*adminin.MenuRouteSummary) []string {
		result := make([]string, 0, len(menus))
		for _, menu := range menus {
			result = append(result, menu.Name)
		}
		return result
	}

	t.Run("development keeps operations and development menus", func(t *testing.T) {
		got := menuNames(filterProductMenus(allMenus, false))
		if !reflect.DeepEqual(got, names) {
			t.Fatalf("development menus changed: got %v, want %v", got, names)
		}
	})

	t.Run("production hides only development menus", func(t *testing.T) {
		want := []string{"Monitors", "monitor_online", "system_cron", "system_blacklist"}
		got := menuNames(filterProductMenus(allMenus, true))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("production menus mismatch: got %v, want %v", got, want)
		}
	})
}

func TestFilterPlaneMenus(t *testing.T) {
	menus := []*adminin.MenuRouteSummary{
		{AdminMenu: entity.AdminMenu{Id: 1, Name: "Monitors"}},
		{AdminMenu: entity.AdminMenu{Id: 2, Name: "apidocs", Tree: "tr_1 "}},
		{AdminMenu: entity.AdminMenu{Id: 3, Name: "generateDemo", Tree: "tr_1 "}},
		{AdminMenu: entity.AdminMenu{Id: 4, Name: "curdDemo", Tree: "tr_1 tr_3 "}},
		{AdminMenu: entity.AdminMenu{Id: 5, Name: "system_config"}},
		{AdminMenu: entity.AdminMenu{Id: 6, Name: "org_post"}},
	}
	for _, tc := range []struct {
		name      string
		platform  bool
		wantNames []string
	}{
		{name: "平台移除租户生成演示整棵子树", platform: true, wantNames: []string{"Monitors", "apidocs", "system_config", "org_post"}},
		{name: "租户移除平台运维与演示子树", platform: false, wantNames: []string{"system_config", "org_post"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := filterPlaneMenus(menus, tc.platform)
			if len(got) != len(tc.wantNames) {
				t.Fatalf("菜单数=%d，期望=%d: %v", len(got), len(tc.wantNames), got)
			}
			for i, name := range tc.wantNames {
				if got[i].Name != name {
					t.Errorf("第 %d 个菜单=%s，期望=%s", i, got[i].Name, name)
				}
			}
		})
	}
	if !consts.IsPlatformOnlyMenuName("apidocs") || !consts.IsPlatformOnlyPermission("/serveLog/list") || !consts.IsPlatformOnlyPermission("/smsLog/list") {
		t.Fatal("平台日志与 API 文档必须登记为租户禁用")
	}
}
