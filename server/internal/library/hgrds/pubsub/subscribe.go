// Package pubsub
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package pubsub

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"hotgo/utility/simple"
)

type SubHandler func(ctx context.Context, message *gredis.Message)

type subscribeManager struct {
	mutex sync.RWMutex
	List  map[string]SubHandler
}

var subscribes = &subscribeManager{
	List: make(map[string]SubHandler),
}

// 订阅重连退避参数（P0-08）：Pub/Sub 断连后自动重连，指数退避封顶。
const (
	reconnectMinBackoff = 1 * time.Second
	reconnectMaxBackoff = 30 * time.Second
)

// SubscribeMap 订阅多个消息
func SubscribeMap(channels map[string]SubHandler) (err error) {
	if channels == nil || len(channels) == 0 {
		return
	}

	for channel, hr := range channels {
		if err = Subscribe(channel, hr); err != nil {
			return
		}
	}
	return
}

// Subscribe 订阅消息
func Subscribe(channel string, hr SubHandler) (err error) {
	subscribes.mutex.Lock()
	defer subscribes.mutex.Unlock()

	if _, ok := subscribes.List[channel]; ok {
		err = gerror.Newf("repeat the subscribe:%v register", channel)
		return
	}
	subscribes.List[channel] = hr
	simple.SafeGo(gctx.New(), func(ctx context.Context) {
		subscribeLoop(ctx, channel, hr)
	})
	return
}

// subscribeLoop 持续订阅并在断连后自动重连（P0-08）。
//
// 旧实现只在启动时建立一次连接，Redis 断连或异常后 ReceiveMessage 返回错误即退出，
// 该 channel 从此不再收敛，直到进程重启。集群广播因此可能长期失效而无人察觉。
// 这里改为常驻循环：断开后按指数退避重连，重连成功后立即执行订阅端登记的
// 全量加载回调（RegisterResync），弥补断连期间丢失的消息。
func subscribeLoop(ctx context.Context, channel string, hr SubHandler) {
	backoff := reconnectMinBackoff
	for {
		runSubscribeOnce(ctx, channel, hr)

		if ctx.Err() != nil {
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < reconnectMaxBackoff {
			backoff *= 2
			if backoff > reconnectMaxBackoff {
				backoff = reconnectMaxBackoff
			}
		}
	}
}

// runSubscribeOnce 建立一次订阅并持续接收消息，直到连接断开或上下文取消。
// 连接建立/重连成功后立即执行一次全量兜底，覆盖启动前与断连期间的变更。
func runSubscribeOnce(ctx context.Context, channel string, hr SubHandler) {
	conn, err := g.Redis().Conn(ctx)
	if err != nil {
		g.Log().Warningf(ctx, "pubsub 连接失败，稍后重连 channel:%v err:%v", channel, err)
		return
	}
	defer conn.Close(ctx)

	if _, err = conn.Subscribe(ctx, channel); err != nil {
		g.Log().Warningf(ctx, "pubsub 订阅失败，稍后重连 channel:%v err:%v", channel, err)
		return
	}

	// 首连（或重连）成功后立即全量兜底一次
	resync(channel)

	for {
		msg, rerr := conn.ReceiveMessage(ctx)
		if rerr != nil {
			if ctx.Err() == nil {
				g.Log().Warningf(ctx, "pubsub 订阅中断，将重连 channel:%v err:%v", channel, rerr)
			}
			return
		}
		handleMessage(hr, msg)
	}
}

func handleMessage(hr SubHandler, message *gredis.Message) {
	simple.SafeGo(gctx.New(), func(ctx context.Context) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		hr(ctx, message)
	})
}

// 订阅重连后的全量兜底回调（P0-08）：channel -> 重载函数
var (
	resyncMu        sync.RWMutex
	resyncByChannel = map[string][]func(ctx context.Context){}
)

// RegisterResync 为指定 channel 登记「重连后全量加载」回调。
//
// 无消息回放能力时，该回调保证断连期间的变更在重连后仍能收敛。
// 回调应实现幂等且可安全重复执行（例如全量刷新缓存）。
func RegisterResync(channel string, fn func(ctx context.Context)) {
	if channel == "" || fn == nil {
		return
	}
	resyncMu.Lock()
	defer resyncMu.Unlock()
	resyncByChannel[channel] = append(resyncByChannel[channel], fn)
}

// resync 执行该 channel 已登记的全量兜底回调。
func resync(channel string) {
	resyncMu.RLock()
	fns := append([]func(ctx context.Context){}, resyncByChannel[channel]...)
	resyncMu.RUnlock()
	if len(fns) == 0 {
		return
	}
	ctx := gctx.New()
	for _, fn := range fns {
		func(f func(ctx context.Context)) {
			defer func() {
				if r := recover(); r != nil {
					g.Log().Warningf(ctx, "pubsub 重连兜底回调 panic channel:%v err:%v", channel, r)
				}
			}()
			f(ctx)
		}(fn)
	}
}
