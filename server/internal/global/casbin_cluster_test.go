// Package global
//
// casbin 策略缓存集群同步测试（G-16）
//
// 运行：server 目录下 go test ./internal/global/ -run TestCasbinCluster -v
//
// 背景：casbin.Refresh 只重建本进程内存策略。角色/菜单授权变更若只刷新处理该请求
// 的节点，其余节点会一直用旧策略判定权限直到重启；撤权场景下会继续放行已撤销的
// 权限。本用例验证订阅端 syncCasbin 能让本节点从库表重建策略，授权与撤权都生效。
//
// 夹具：角色 id=988（租户 988，key=p16cb_role），仅授予一个菜单权限，用完即删。
// 与其他包夹具 ID 不重叠；菜单被占用或不存在时自动跳过，不在其他环境误报。
//
// 说明：「未广播前其他节点保持陈旧」这一对照组由双实例 HTTP 验证覆盖
// （隔离库、无并行干扰），此处只断言正向传播，避免跨包并行 Refresh 造成偶发抖动。
package global

import (
	"context"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/casbin"
)

const (
	cbRoleId   int64 = 988
	cbTenantId int64 = 988
	cbRoleKey        = "p16cb_role"
	cbMenuId   int64 = 2112 // /dept/edit
	cbPath           = "/dept/edit"
)

func TestCasbinClusterSync(t *testing.T) {
	ctx := context.Background()

	// 菜单必须存在且启用、权限串匹配，否则跳过（不同环境种子可能不同）
	menu, err := g.DB().Model("hg_admin_menu").Ctx(ctx).
		Where("id", cbMenuId).Where("status", 1).One()
	if err != nil {
		t.Fatalf("查询夹具菜单失败: %+v", err)
	}
	if menu.IsEmpty() || menu["permissions"].String() != cbPath {
		t.Fatalf("菜单 %d 不存在/未启用/权限串不符，跳过", cbMenuId)
	}

	deleteFixture := func() {
		_, _ = g.DB().Model("hg_admin_role_menu").Ctx(ctx).Where("role_id", cbRoleId).Delete()
		_, _ = g.DB().Model("hg_admin_role").Ctx(ctx).Where("id", cbRoleId).Delete()
	}
	cleanup := func() {
		deleteFixture()
		_ = casbin.Refresh(ctx) // 恢复策略，避免夹具残留影响其他用例
	}
	deleteFixture() // 前置清理：上次异常退出可能留下夹具（此时 enforcer 未初始化，不能 Refresh）
	t.Cleanup(cleanup)

	if _, err = g.DB().Model("hg_admin_role").Ctx(ctx).Data(g.Map{
		"id": cbRoleId, "tenant_id": cbTenantId, "name": "G16夹具", "key": cbRoleKey,
		"pid": 0, "level": 1, "tree": "", "sort": 988, "status": 1, "data_scope": 1,
	}).Insert(); err != nil {
		t.Fatalf("写入夹具角色失败: %+v", err)
	}

	casbin.InitEnforcer(ctx)
	sub := casbin.Subject(cbTenantId, cbRoleKey)

	enforce := func(name string, want bool) {
		ok, enfErr := casbin.Enforcer.Enforce(sub, cbPath, http.MethodPost)
		if enfErr != nil {
			t.Errorf("  [FAIL] %-44s Enforce 出错: %+v", name, enfErr)
			return
		}
		if ok != want {
			t.Errorf("  [FAIL] %-44s allow=%v 期望=%v", name, ok, want)
			return
		}
		t.Logf("  [PASS] %-44s allow=%v", name, ok)
	}

	// 未授权时拒绝
	enforce("CB00 未授权时拒绝", false)

	// ---- 授权传播 ----
	if _, err = g.DB().Model("hg_admin_role_menu").Ctx(ctx).
		Data(g.Map{"role_id": cbRoleId, "menu_id": cbMenuId}).Insert(); err != nil {
		t.Fatalf("写入夹具角色菜单失败: %+v", err)
	}
	syncCasbin(ctx, &gredis.Message{Channel: "cluster.sync.casbin"})
	enforce("CB01 收到广播后授权即时生效", true)

	// ---- 撤权传播（安全敏感方向）----
	if _, err = g.DB().Model("hg_admin_role_menu").Ctx(ctx).
		Where("role_id", cbRoleId).Delete(); err != nil {
		t.Fatalf("删除夹具角色菜单失败: %+v", err)
	}
	syncCasbin(ctx, &gredis.Message{Channel: "cluster.sync.casbin"})
	enforce("CB02 收到广播后撤权即时生效", false)

	// ---- nil 消息不得 panic，且仍完成重载 ----
	if _, err = g.DB().Model("hg_admin_role_menu").Ctx(ctx).
		Data(g.Map{"role_id": cbRoleId, "menu_id": cbMenuId}).Insert(); err != nil {
		t.Fatalf("重新写入夹具角色菜单失败: %+v", err)
	}
	syncCasbin(ctx, nil)
	enforce("CB03 nil 消息不 panic 且完成重载", true)

	// ---- 发布端：本地刷新成功后策略生效（单进程 IsCluster=false 不实际发布）----
	if _, err = g.DB().Model("hg_admin_role_menu").Ctx(ctx).
		Where("role_id", cbRoleId).Delete(); err != nil {
		t.Fatalf("删除夹具角色菜单失败: %+v", err)
	}
	if err = RefreshCasbinCluster(ctx); err != nil {
		t.Errorf("  [FAIL] CB04 RefreshCasbinCluster 返回错误: %+v", err)
	} else {
		enforce("CB04 发布端本地刷新后撤权生效", false)
	}
}
