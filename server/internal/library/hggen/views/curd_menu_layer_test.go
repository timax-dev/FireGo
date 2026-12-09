package views

import "testing"

// TestResolveMenuLayer 菜单层级解析：
// 默认页面级（与官方 curdDemo 一致），显式 layer>=2 才是目录级。
func TestResolveMenuLayer(t *testing.T) {
	cases := []struct {
		name string
		menu *CurdOptionsMenu
		want int
	}{
		{"nil 默认页面级", nil, MenuLayerPage},
		{"Layer=0 默认页面级", &CurdOptionsMenu{}, MenuLayerPage},
		{"Layer=1 页面级", &CurdOptionsMenu{Layer: 1}, MenuLayerPage},
		{"Layer=2 目录级", &CurdOptionsMenu{Layer: 2}, MenuLayerDir},
		{"Layer=3 视为目录级", &CurdOptionsMenu{Layer: 3}, MenuLayerDir},
	}
	for _, c := range cases {
		if got := resolveMenuLayer(c.menu); got != c.want {
			t.Errorf("%s: resolveMenuLayer = %d, want %d", c.name, got, c.want)
		}
	}
}
