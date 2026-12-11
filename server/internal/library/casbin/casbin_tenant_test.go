// Package casbin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package casbin

import (
	"context"
	"net/http"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"
)

// P3 鉴权主体租户维度测试（实施清单 P3 / 附录D 待确认项）
//
// 运行：server 目录下 go test ./internal/library/casbin/ -run 'TestSubject|TestTenantSubject' -v
//
// 背景：角色 key 由全局唯一改为租户内唯一（uk_admin_role_tenant_key）后，
// 不同租户可以存在同名 key。若策略主体仍用裸 key，两租户的同名角色会命中
// 同一批策略，造成跨租户权限串号（越权）。本用例验证主体带租户维度后不会串号。
//
// 夹具：角色 id=900/901，分属租户 8 与 900，故意使用同一个 key，
// 但各自只授予一个互不重叠的菜单权限。用完即删并重建策略。
// 种子菜单或夹具ID被占用时自动跳过，不会在其他环境误报失败。

const (
	isoRoleA   int64 = 900 // 租户 8
	isoRoleB   int64 = 901 // 租户 900（夹具租户，无需 sys_tenant 行，buildRules 只关联 role/role_menu/menu）
	isoTenantA int64 = 8
	isoTenantB int64 = 900
	isoSameKey       = "iso_p3_same_key"
	isoMenuA   int64 = 2112 // /dept/edit
	isoMenuB   int64 = 2064 // /post/list
	isoPathA         = "/dept/edit"
	isoPathB         = "/post/list"
)

// TestSubjectFormat 主体构造规则（纯单元，无数据库依赖）
func TestSubjectFormat(t *testing.T) {
	cases := []struct {
		tenantId int64
		roleKey  string
		want     string
	}{
		{0, "super", "0:super"},
		{0, "manage", "0:manage"},
		{8, "tenant", "8:tenant"},
		{900, "tenant", "900:tenant"},
	}
	for _, c := range cases {
		if got := Subject(c.tenantId, c.roleKey); got != c.want {
			t.Errorf("Subject(%d,%q) = %q, 期望 %q", c.tenantId, c.roleKey, got, c.want)
		}
	}

	// 同名 key 在不同租户下必须产生不同主体，这是不串号的前提
	if Subject(8, "manage") == Subject(900, "manage") {
		t.Error("不同租户的同名角色 key 产生了相同主体，存在权限串号风险")
	}

	// 租户ID 为数字前缀且以首个 ':' 分隔，即使 key 自身含 ':' 也不会与其他组合歧义
	if Subject(8, "1:x") == Subject(81, "x") {
		t.Error("含 ':' 的 key 与数字租户前缀发生主体歧义")
	}
}

// TestTenantSubjectIsolation 两租户同名角色 key 不得合并权限
func TestTenantSubjectIsolation(t *testing.T) {
	ctx := context.Background()

	if err := g.DB().PingMaster(); err != nil {
		t.Fatalf("数据库不可用，跳过 casbin 租户维度验证: %v", err)
	}

	// 种子菜单必须存在且权限标识未变，否则断言无意义
	menuCount, err := g.DB().Model("hg_admin_menu").Ctx(ctx).
		WhereIn("id", []int64{isoMenuA, isoMenuB}).
		WhereIn("permissions", []string{isoPathA, isoPathB}).
		Count()
	if err != nil || menuCount != 2 {
		t.Fatalf("种子菜单 %d/%d 或权限标识 %s/%s 未就绪，跳过", isoMenuA, isoMenuB, isoPathA, isoPathB)
	}

	// 夹具ID被占用时跳过，避免污染现有角色
	occupied, err := g.DB().Model("hg_admin_role").Ctx(ctx).
		WhereIn("id", []int64{isoRoleA, isoRoleB}).Count()
	if err != nil || occupied > 0 {
		t.Fatalf("夹具角色ID %d/%d 已被占用，跳过以免污染现有数据", isoRoleA, isoRoleB)
	}

	InitEnforcer(ctx)

	// 清理必须覆盖策略重建，否则夹具策略会残留在库中
	defer func() {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).WhereIn("role_id", []int64{isoRoleA, isoRoleB}).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).WhereIn("id", []int64{isoRoleA, isoRoleB}).Delete()
		if refreshErr := Refresh(ctx); refreshErr != nil {
			t.Errorf("清理夹具后重建策略失败: %+v", refreshErr)
		}
	}()

	// 两个租户、同一个 key、各自只授予一个互不重叠的权限
	roles := []g.Map{
		{"id": isoRoleA, "tenant_id": isoTenantA, "name": "P3夹具A", "key": isoSameKey,
			"pid": 0, "level": 1, "tree": "", "sort": 900, "status": 1, "data_scope": 1},
		{"id": isoRoleB, "tenant_id": isoTenantB, "name": "P3夹具B", "key": isoSameKey,
			"pid": 0, "level": 1, "tree": "", "sort": 901, "status": 1, "data_scope": 1},
	}
	if _, err = g.DB().Model("hg_admin_role").Ctx(ctx).Data(roles).Insert(); err != nil {
		t.Fatalf("写入夹具角色失败: %+v", err)
	}

	menus := []g.Map{
		{"role_id": isoRoleA, "menu_id": isoMenuA},
		{"role_id": isoRoleB, "menu_id": isoMenuB},
	}
	if _, err = g.DB().Model("hg_admin_role_menu").Ctx(ctx).Data(menus).Insert(); err != nil {
		t.Fatalf("写入夹具角色菜单失败: %+v", err)
	}

	if err = Refresh(ctx); err != nil {
		t.Fatalf("重建策略失败: %+v", err)
	}

	subA := Subject(isoTenantA, isoSameKey)
	subB := Subject(isoTenantB, isoSameKey)

	check := func(name string, sub, path, method string, want bool) {
		ok, enfErr := Enforcer.Enforce(sub, path, method)
		if enfErr != nil {
			t.Errorf("  [FAIL] %-42s Enforce 出错: %+v", name, enfErr)
			return
		}
		if ok != want {
			t.Errorf("  [FAIL] %-42s subject=%s path=%s allow=%v 期望=%v", name, sub, path, ok, want)
			return
		}
		t.Logf("  [PASS] %-42s subject=%s path=%s allow=%v", name, sub, path, ok)
	}

	// 各自授予的权限必须放行
	check("T18a 租户A 命中自身权限", subA, isoPathA, http.MethodPost, true)
	check("T18b 租户B 命中自身权限", subB, isoPathB, http.MethodGet, true)

	// 关键断言：同名 key 不得拿到对方租户的权限
	check("T18c 租户A 不得命中租户B权限", subA, isoPathB, http.MethodGet, false)
	check("T18d 租户B 不得命中租户A权限", subB, isoPathA, http.MethodPost, false)

	// 裸 key 不再是有效主体，旧格式策略必须已全部迁移
	check("T18e 裸key主体不再被授权", isoSameKey, isoPathA, http.MethodPost, false)

	// 库中不得残留任何裸 key 格式的同名策略
	bare, err := g.DB().Model("hg_admin_role_casbin").Ctx(ctx).
		Where("p_type", "p").Where("v0", isoSameKey).Count()
	if err != nil {
		t.Errorf("查询残留策略失败: %+v", err)
	} else if bare != 0 {
		t.Errorf("  [FAIL] %-42s 残留 %d 条裸key策略", "T18f 无裸key策略残留", bare)
	} else {
		t.Logf("  [PASS] %-42s 无裸key策略残留", "T18f 无裸key策略残留")
	}
}
