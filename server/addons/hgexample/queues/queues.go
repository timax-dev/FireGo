// Package queues
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package queues

import (
	"context"

	"hotgo/addons/hgexample/global"
	"hotgo/internal/library/addons"
)

// Execute 演示队列消费者执行入口：模块停用时直接跳过，不进入业务处理。
func Execute(ctx context.Context, handler func(context.Context) error) error {
	if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) {
		return nil
	}
	if handler == nil {
		return nil
	}
	return handler(ctx)
}
