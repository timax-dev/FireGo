// @AutoGenerate
// Package global 插件全局初始化。
package global

import (
	"context"

	"hotgo/internal/library/addons"
)

// Init 注入模块骨架。
func Init(ctx context.Context, sk *addons.Skeleton) {
	skeleton = sk
}

// GetSkeleton 获取模块骨架。
func GetSkeleton() *addons.Skeleton {
	if skeleton == nil {
		panic("addon skeleton not initialized.")
	}
	return skeleton
}
