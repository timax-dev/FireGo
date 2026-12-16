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
		Id     int64
		Pid    int64
		Level  int
		Title  string
		Name   string
		Icon   string
		Type   int
		Status int
		Hidden int
	}
	if err := g.DB().Model("hg_admin_menu").Ctx(ctx).
		Fields("id", "pid", "level", "title", "name", "icon", "type", "status", "hidden").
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

	// ICON04：除历史示例菜单外，启用中的目录/菜单禁止落入兜底图标 AppstoreOutlined
	placeholderMenus := make([]string, 0)
	for _, menu := range menus {
		if menu.Status != 1 || menu.Hidden != 0 {
			continue
		}
		if menu.Name == "hgexample" || menu.Name == "Org" {
			continue
		}
		if menu.Icon == "AppstoreOutlined" {
			placeholderMenus = append(placeholderMenus, fmt.Sprintf("%s(%s)", menu.Title, menu.Name))
		}
	}
	menuIACheck(t, "ICON04 启用菜单禁止使用兜底占位图标 AppstoreOutlined", len(placeholderMenus) == 0,
		g.Map{"placeholder": placeholderMenus})

	// ICON05：启用可见的一级目录之间、以及同父级下启用可见子菜单之间禁止图标重复
	byParent := map[int64]map[string][]string{}
	for _, menu := range menus {
		if menu.Status != 1 || menu.Hidden != 0 {
			continue
		}
		if byParent[menu.Pid] == nil {
			byParent[menu.Pid] = map[string][]string{}
		}
		byParent[menu.Pid][menu.Icon] = append(byParent[menu.Pid][menu.Icon], fmt.Sprintf("%s(%s)", menu.Title, menu.Name))
	}
	dupSiblings := make([]string, 0)
	for pid, iconMap := range byParent {
		for icon, names := range iconMap {
			if len(names) > 1 {
				dupSiblings = append(dupSiblings, fmt.Sprintf("pid=%d icon=%s menus=%v", pid, icon, names))
			}
		}
	}
	menuIACheck(t, "ICON05 同父级启用可见菜单图标不得重复", len(dupSiblings) == 0, g.Map{"duplicates": dupSiblings})

	// ICON06：全部 biz_*.sql 迁移中插入的 type=1/2 菜单不得留空 icon 或使用 AppstoreOutlined 占位
	bizFiles, gerr := filepath.Glob(filepath.Join(serverRoot, aikit.MigrationDir, "biz_*.sql"))
	if gerr != nil {
		t.Fatalf("扫描 biz 迁移脚本失败: %v", gerr)
	}
	emptyBizIcons := make([]string, 0)
	reMenuIconVal := regexp.MustCompile(`(?is)INSERT\s+INTO\s+hg_admin_menu\s*\([^)]*\bicon\b[^)]*\)\s*SELECT\s+[^;]*?'([^']*)'\s*,\s*(1|2)\s*,`)
	for _, f := range bizFiles {
		raw, rerr := os.ReadFile(f)
		if rerr != nil {
			t.Fatalf("读取 %s 失败: %v", f, rerr)
		}
		for _, m := range reMenuIconVal.FindAllStringSubmatch(string(raw), -1) {
			iconVal := strings.TrimSpace(m[1])
			if iconVal == "" || iconVal == "AppstoreOutlined" || !iconPattern.MatchString(iconVal) {
				emptyBizIcons = append(emptyBizIcons, fmt.Sprintf("%s:icon=%q(type=%s)", filepath.Base(f), iconVal, m[2]))
			}
		}
	}
	menuIACheck(t, "ICON06 业务迁移 biz_*.sql 菜单均显式配置合法非兜底 icon", len(emptyBizIcons) == 0, g.Map{"invalid": emptyBizIcons})
}
