// Package simple
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package simple

import (
	"testing"

	"github.com/gogf/gf/v2/util/gmode"
)

// TestDebugEnabled 堆栈输出的放行规则：生产模式无条件关闭（fail-closed），
// 非生产模式才看 system.debug 配置。这里直接测纯函数内核，不依赖配置文件。
func TestDebugEnabled(t *testing.T) {
	cases := []struct {
		name       string
		isProduct  bool
		configured bool
		want       bool
	}{
		{"product 即使配置 true 也必须关闭", true, true, false},
		{"product 配置 false 关闭", true, false, false},
		{"develop 配置 true 放行", false, true, true},
		{"develop 配置 false 关闭", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := debugEnabled(tc.isProduct, func() bool { return tc.configured })
			if got != tc.want {
				t.Fatalf("debugEnabled(%v, configured=%v) 期望 %v，实际 %v", tc.isProduct, tc.configured, tc.want, got)
			}
		})
	}
}

// TestDebugProductSkipsConfig product 模式下不得读配置（即使配置读取会报错也要返回 false）。
func TestDebugProductSkipsConfig(t *testing.T) {
	origin := gmode.Mode()
	t.Cleanup(func() { gmode.Set(origin) })

	gmode.SetProduct()
	called := false
	got := debugEnabled(gmode.IsProduct(), func() bool {
		called = true
		return true
	})
	if got || called {
		t.Fatalf("product 模式必须直接返回 false 且不读配置，got=%v called=%v", got, called)
	}
}
