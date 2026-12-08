// Pub/Sub 可靠收敛测试（P0-08 验收，对应测试矩阵 MT-08）
//
// 运行：server 目录下 go test ./internal/library/hgrds/pubsub/ -run TestResync -v
//
// 覆盖不依赖真实 Redis 的可测部分：
//   - RegisterResync 登记后，重连兜底会执行已登记回调；
//   - 同一 channel 多次登记按顺序执行；
//   - 未登记 channel 执行兜底为空操作（不 panic）；
//   - 回调 panic 被隔离，不影响其他回调。
//
// 真实的「断连→重连→自动收敛」端到端行为由 tenantconf/tenant_cluster_test.go
// 的集群用例与运维手册的手工断连演练覆盖。

package pubsub

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestResync(t *testing.T) {
	const ch = "test.resync.channel"

	var order []string

	RegisterResync(ch, func(ctx context.Context) { order = append(order, "a") })
	RegisterResync(ch, func(ctx context.Context) { order = append(order, "b") })

	resync(ch)

	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Fatalf("兜底回调执行顺序/次数不符: %v", order)
	}

	// 未登记 channel：空操作，不 panic
	resync("test.no.such.channel")

	// panic 隔离：一个回调 panic 不阻止后续回调执行
	const ch2 = "test.resync.panic"
	var secondRan int32
	RegisterResync(ch2, func(ctx context.Context) { panic("boom") })
	RegisterResync(ch2, func(ctx context.Context) { atomic.StoreInt32(&secondRan, 1) })
	resync(ch2)
	if atomic.LoadInt32(&secondRan) != 1 {
		t.Fatal("panic 回调阻断了后续回调，隔离失效")
	}

	// 空参数登记应被忽略
	RegisterResync("", nil)
	RegisterResync("x", nil)
}

// TestReconnectBackoffBounds 校验退避常量处于合理区间，防止被误改成 0 或过大。
func TestReconnectBackoffBounds(t *testing.T) {
	if reconnectMinBackoff <= 0 {
		t.Fatalf("最小退避必须为正: %v", reconnectMinBackoff)
	}
	if reconnectMaxBackoff < reconnectMinBackoff {
		t.Fatalf("最大退避不应小于最小退避: min=%v max=%v", reconnectMinBackoff, reconnectMaxBackoff)
	}
	if reconnectMaxBackoff > 5*60*1e9 { // 5min
		t.Fatalf("最大退避过大: %v", reconnectMaxBackoff)
	}
}
