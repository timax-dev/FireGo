// 菜单结构不变量回归。
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestMenuShapeInvariants -v
//
// 背景（实测发现的菜单配置缺陷）：
//   代码生成器产出的是「目录(type=1) + 列表页(type=2, hidden=1)」两层结构。
//   当它被挂在已有目录下，侧边栏就出现「CURD列表」带展开箭头却展开为空、
//   点开跳旧 URL、标签页标题变成「CUDR列表列表」的现象。
//   同时「生成演示」被写成 type=2 却当容器用，
//   「短信记录」「在线服务」被写成 type=1 却挂真实页面组件。
//
// 口径（与「租户管理」「字典管理」等既有正确模块一致）：
//   一个业务模块 = 一个菜单(type=2，直接挂页面组件) + 若干按钮(type=3)；
//   目录(type=1)只用于真实分组，且其 component 应为 LAYOUT/ParentLayout。
//
// 本测试直接扫库校验四条不变量，任何新生成的菜单只要形状不对就会失败：
//   M01 type=1（目录）不得直接挂真实页面组件
//   M02 type=2（菜单）不得再含 type=1/2 子节点（有页面子节点就应是目录）
//   M03 type=1（目录）不得只有一个页面子节点（多余嵌套层）
//   M04 标题不得残留生成器拼写错误 CUDR
//
// 说明：M03 允许「目录只有一个页面子节点」的例外是「插件应用 → 功能案例」
// 这类**有意**的一层分组（跨插件聚合），故用白名单显式登记，不静默放过。
// 白名单外的任何新命中都必须显式评审后再加进来。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/text/gstr"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
)

// menuShapeAllowedSingleChild 允许「目录只有一个页面子节点」的例外。
//
// 只登记确属有意分组的节点；登记即意味着「这层聚合在 UI 上是有意义的」。
var menuShapeAllowedSingleChild = map[string]string{
	"插件应用": "跨插件聚合入口，各插件页面并列其下",
}

func menuShapeCtx() context.Context {
	// 菜单表是平台共享表（无 tenant_id），用平台作用域读取即可。
	return contexts.WithSystemScope(context.Background(), contexts.NewPlatformScope("menu:shape-check"))
}

func TestMenuShapeInvariants(t *testing.T) {
	ctx := menuShapeCtx()
	var menus []*entity.AdminMenu
	if err := handler.Model(dao.AdminMenu.Ctx(ctx)).Order("id asc").Scan(&menus); err != nil {
		t.Fatalf("读取菜单失败: %+v", err)
	}
	if len(menus) == 0 {
		t.Fatal("菜单表为空，跳过结构不变量检查")
	}

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-56s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-56s %s", name, detail)
		}
	}

	byId := make(map[int64]*entity.AdminMenu, len(menus))
	children := make(map[int64][]*entity.AdminMenu, len(menus))
	for _, m := range menus {
		byId[m.Id] = m
		children[m.Pid] = append(children[m.Pid], m)
	}
	// UPG-IA1 保留的旧空壳目录仅供审计，不再进入动态路由；可见形状断言排除停用子树。
	var effectivelyEnabled func(m *entity.AdminMenu) bool
	effectivelyEnabled = func(m *entity.AdminMenu) bool {
		if m == nil || m.Status != consts.StatusEnabled {
			return false
		}
		if m.Pid == 0 {
			return true
		}
		return effectivelyEnabled(byId[m.Pid])
	}
	// 页面级子节点：type 1(目录)/2(菜单)，按钮 type=3 不算
	pageChildren := func(id int64) []*entity.AdminMenu {
		out := make([]*entity.AdminMenu, 0, len(children[id]))
		for _, c := range children[id] {
			if c.Type == 1 || c.Type == 2 {
				out = append(out, c)
			}
		}
		return out
	}

	// ---------------- M01 目录不得直接挂真实页面组件 ----------------
	var m01 []string
	for _, m := range menus {
		if m.Type != 1 {
			continue
		}
		switch m.Component {
		case "", "LAYOUT", "ParentLayout":
			// 合规：容器组件或空
		default:
			m01 = append(m01, fmt.Sprintf("id=%d %s(component=%s)", m.Id, m.Title, m.Component))
		}
	}
	check("M01 目录(type=1)不直接挂真实页面组件", len(m01) == 0, fmt.Sprintf("违规 %d 个 %v", len(m01), m01))

	// ---------------- M02 菜单不得含页面级子节点 ----------------
	var m02 []string
	for _, m := range menus {
		if m.Type != 2 {
			continue
		}
		if kids := pageChildren(m.Id); len(kids) > 0 {
			m02 = append(m02, fmt.Sprintf("id=%d %s(子页面 %d 个)", m.Id, m.Title, len(kids)))
		}
	}
	check("M02 菜单(type=2)不含页面级子节点", len(m02) == 0, fmt.Sprintf("违规 %d 个 %v", len(m02), m02))

	// ---------------- M03 可见目录不得只有一个页面子节点 ----------------
	var m03 []string
	for _, m := range menus {
		if m.Type != 1 || !effectivelyEnabled(m) {
			continue
		}
		kids := pageChildren(m.Id)
		if len(kids) != 1 {
			continue
		}
		if _, allowed := menuShapeAllowedSingleChild[m.Title]; allowed {
			continue
		}
		m03 = append(m03, fmt.Sprintf("id=%d %s → 唯一子页 %s", m.Id, m.Title, kids[0].Title))
	}
	check("M03 可见目录不得只有一个页面子节点(多余嵌套)", len(m03) == 0, fmt.Sprintf("违规 %d 个 %v", len(m03), m03))

	// ---------------- M04 标题无生成器拼写错误 ----------------
	var m04 []string
	for _, m := range menus {
		if gstr.Contains(m.Title, "CUDR") {
			m04 = append(m04, fmt.Sprintf("id=%d %s", m.Id, m.Title))
		}
	}
	check("M04 菜单标题无 CUDR 拼写残留", len(m04) == 0, fmt.Sprintf("违规 %d 个 %v", len(m04), m04))

	// ---------------- M05 可见非根目录不得使用整站 LAYOUT 组件 ----------------
	// 二级及以下的可见目录若仍用 component='LAYOUT'，会在 System 的 Layout 内再渲染一层
	// 整站布局（侧边栏/头部/内容区），表现为页面套娃或打不开；应使用 ParentLayout 透传。
	var m05 []string
	for _, m := range menus {
		if m.Type != 1 || m.Pid == 0 || !effectivelyEnabled(m) {
			continue
		}
		if m.Component == "LAYOUT" {
			m05 = append(m05, fmt.Sprintf("id=%d %s", m.Id, m.Title))
		}
	}
	check("M05 可见非根目录不得使用整站 LAYOUT 组件", len(m05) == 0, fmt.Sprintf("违规 %d 个 %v", len(m05), m05))

	t.Logf("菜单结构不变量：PASS=%d FAIL=%d", pass, fail)
}
