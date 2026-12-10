package admin

import (
	"reflect"
	"testing"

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
