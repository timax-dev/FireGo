// Package common
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package common

import "testing"

// TestSiteConfigPublicFields 登录前的 /site/config 不得回部署指纹：
// product 模式下 version（精确版本号）与 mode（develop 表示调试面开启）都必须为空。
func TestSiteConfigPublicFields(t *testing.T) {
	if version, mode := siteConfigPublicFields(true); version != "" || mode != "" {
		t.Fatalf("product 模式必须置空 version/mode，实际 version=%q mode=%q", version, mode)
	}
	if version, _ := siteConfigPublicFields(false); version == "" {
		t.Fatalf("非生产模式应返回版本号，实际为空")
	}
}
