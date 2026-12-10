// 后台导航菜单 icon 完整性回归。
//
// 运行：bash scripts/test-tenant.sh --fresh
package sys

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/migrate"
	"hotgo/utility/aikit"
)

func TestMenuIconsConfigured(t *testing.T) {
	requireVerifyDB(t)
	ctx := pkgCtx()

	var menus []*struct {
		Id    int64
		Level int
		Title string
		Name  string
		Icon  string
		Type  int
	}
	if err := g.DB().Model("hg_admin_menu").Ctx(ctx).
		Fields("id", "level", "title", "name", "icon", "type").
		WhereIn("type", []int{1, 2}).
		OrderAsc("level, sort, id").
		Scan(&menus); err != nil {
		t.Fatalf("读取导航菜单失败: %v", err)
	}

	missing := make([]string, 0)
	invalid := make([]string, 0)
	iconPattern := regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Outlined$`)
	for _, menu := range menus {
		if strings.TrimSpace(menu.Icon) == "" {
			missing = append(missing, fmt.Sprintf("%s(%s/level=%d)", menu.Title, menu.Name, menu.Level))
			continue
		}
		if !iconPattern.MatchString(menu.Icon) {
			invalid = append(invalid, fmt.Sprintf("%s(%s/icon=%s)", menu.Title, menu.Name, menu.Icon))
		}
	}
	menuIACheck(t, "ICON01 所有目录/菜单均配置合法 icon", len(menus) > 0 && len(missing) == 0 && len(invalid) == 0,
		g.Map{"total": len(menus), "missing": missing, "invalid": invalid})

	required := map[string]string{
		"system_config": "SettingOutlined",
		"Logs":          "FileTextOutlined",
		"login_log":     "LoginOutlined",
		"home_message":  "MessageOutlined",
		"system_tenant": "TeamOutlined",
		"generateDemo":  "ExperimentOutlined",
		"testCategory":  "TagsOutlined",
	}
	iconsByName := make(map[string]string, len(menus))
	for _, menu := range menus {
		iconsByName[menu.Name] = menu.Icon
	}
	mismatched := make([]string, 0)
	for name, want := range required {
		if iconsByName[name] != want {
			mismatched = append(mismatched, fmt.Sprintf("%s=%q(want %q)", name, iconsByName[name], want))
		}
	}
	menuIACheck(t, "ICON02 二三级核心菜单图标映射正确", len(mismatched) == 0, g.Map{"mismatched": mismatched})

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("获取工作目录失败: %v", err)
	}
	serverRoot, err := aikit.ResolveServerRoot(wd)
	if err != nil {
		t.Fatalf("定位 server 根失败: %v", err)
	}
	script, err := os.ReadFile(filepath.Join(serverRoot, aikit.MigrationDir, "p21_menu_icons_pgsql.sql"))
	if err != nil {
		t.Fatalf("读取 p21 迁移失败: %v", err)
	}
	transactionErr := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		for round := 1; round <= 2; round++ {
			for _, statement := range migrate.SplitStatements(string(script)) {
				statement = strings.TrimSpace(statement)
				if statement == "" {
					continue
				}
				if _, execErr := tx.Exec(statement); execErr != nil {
					return fmt.Errorf("p21 第 %d 次执行失败: %w", round, execErr)
				}
			}
		}
		return errMenuIAReorgRollback
	})
	menuIACheck(t, "ICON03 p21 连续执行两次幂等且事务回滚", errors.Is(transactionErr, errMenuIAReorgRollback), transactionErr)
}
