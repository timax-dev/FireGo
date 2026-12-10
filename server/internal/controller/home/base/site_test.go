// Package base
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package base

import "testing"

// TestHomePublicVersion 生产模式下未登录欢迎页 /home 不得暴露精确版本号。
func TestHomePublicVersion(t *testing.T) {
	if got := homePublicVersion(true); got != "" {
		t.Fatalf("product 模式 /home 版本号必须为空，实际 %q", got)
	}
	if got := homePublicVersion(false); got == "" {
		t.Fatalf("非生产模式 /home 应返回版本号，实际为空")
	}
}
