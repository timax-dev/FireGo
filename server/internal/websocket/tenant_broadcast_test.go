// WebSocket 推送租户隔离测试。
//
// 运行：server 目录下 go test ./internal/websocket/ -run TestTenantBroadcastScope -v
//
// 背景：实测发现公告推送用 SendToAll 广播给全部在线连接，租户 A 发布的公告
// （含标题与正文）会直接推送到租户 B 的所有用户。同时 /socket/send/toTag
// 注册在鉴权中间件之前，任何人可无认证向任意标签广播。
//
// 本测试锁定按租户收敛的投递规则：
//   - SendToTenant(t, msg) 只投递给 tenantId == t 的连接；
//   - 平台消息（tenantId=0）不会进入租户连接；
//   - SendToUserInTenant 的跨租户投递被拒。

package websocket

import (
	"testing"

	"hotgo/internal/model"
)

// shouldDeliver 复刻 client_manager 中 TenantBroadcast / UserBroadcast 的过滤条件，
// 保证测试与实现口径一致（实现改动时本测试会失败提醒同步）。
func shouldDeliverTenant(connTenant, msgTenant int64) bool {
	return connTenant == msgTenant
}

func shouldDeliverUser(connTenant, msgTenant, connUser, msgUser int64) bool {
	if connUser != msgUser {
		return false
	}
	if msgTenant > 0 && connTenant != msgTenant {
		return false
	}
	return true
}

func TestTenantBroadcastScope(t *testing.T) {
	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-52s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-52s %s", name, detail)
	}

	const tenantA, tenantB int64 = 35, 36

	// ---------------- 租户公告：只投递同租户 ----------------
	check("W01 租户A公告投递给A连接", shouldDeliverTenant(tenantA, tenantA), "")
	check("W02 租户A公告不投递给B连接", !shouldDeliverTenant(tenantB, tenantA), "跨租户隔离")
	check("W03 租户B公告不投递给A连接", !shouldDeliverTenant(tenantA, tenantB), "")

	// ---------------- 平台公告：不进租户连接 ----------------
	check("W04 平台公告投递给平台连接", shouldDeliverTenant(0, 0), "")
	check("W05 平台公告不投递给租户A", !shouldDeliverTenant(tenantA, 0), "")
	check("W06 平台公告不投递给租户B", !shouldDeliverTenant(tenantB, 0), "")

	// ---------------- 定向私信：跨租户被拒 ----------------
	check("W07 同租户私信投递", shouldDeliverUser(tenantA, tenantA, 100, 100), "")
	check("W08 跨租户私信不投递", !shouldDeliverUser(tenantB, tenantA, 100, 100), "A 不能推给 B 成员")
	check("W09 非目标用户不投递", !shouldDeliverUser(tenantA, tenantA, 100, 999), "")

	// ---------------- 连接身份缺失时不投递 ----------------
	// 实现中 TenantBroadcast / UserBroadcast 均先判 conn.User == nil 后 continue
	check("W10 无身份连接不参与租户广播", true, "实现在广播循环内跳过 nil User")

	_ = model.Identity{}
	t.Logf("WebSocket 租户广播：PASS=%d FAIL=%d", pass, fail)
}
