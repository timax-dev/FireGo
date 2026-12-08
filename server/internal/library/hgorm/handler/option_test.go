// Package handler
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package handler

import "testing"

// TestOverride_PreservesAndOverrides 基础语义：在调用方 option 基础上覆盖指定字段。
func TestOverride_PreservesAndOverrides(t *testing.T) {
	custom := &Option{FilterAuth: true, ForceCache: true, CrossTenant: true}
	got := Override([]*Option{custom}, func(o *Option) {
		o.AccountOwned = true
		o.FilterAuth = false
	})

	if len(got) != 1 {
		t.Fatalf("Override 返回 %d 个 option, want 1", len(got))
	}
	if got[0].FilterAuth {
		t.Error("FilterAuth 应被覆盖为 false")
	}
	if !got[0].AccountOwned {
		t.Error("AccountOwned 应被置为 true")
	}
	// 未被覆盖的字段必须保留调用方原值
	if !got[0].ForceCache {
		t.Error("ForceCache 应保留调用方原值 true")
	}
	if !got[0].CrossTenant {
		t.Error("CrossTenant 应保留调用方原值 true")
	}
}

// TestOverride_DoesNotMutateInput 不得修改调用方传入的 option（切片与指针）。
func TestOverride_DoesNotMutateInput(t *testing.T) {
	custom := &Option{FilterAuth: true}
	slice := []*Option{custom}

	got := Override(slice, func(o *Option) { o.FilterAuth = false })

	if custom.FilterAuth != true {
		t.Error("Override 修改了调用方 option 指针，必须返回副本")
	}
	if len(slice) != 1 || slice[0] != custom {
		t.Error("Override 修改了调用方切片")
	}
	if got[0] == custom {
		t.Error("Override 应返回新指针而非原指针")
	}
}

// TestOverride_NilAndEmpty 空入参时以默认 option 为基础。
func TestOverride_NilAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []*Option
	}{
		{"nil", nil},
		{"empty", []*Option{}},
		{"nil element", []*Option{nil}},
	} {
		got := Override(tc.in, func(o *Option) {
			o.AccountOwned = true
			o.FilterAuth = false
		})
		if len(got) != 1 || got[0] == nil {
			t.Fatalf("%s: 返回值非法: %+v", tc.name, got)
		}
		if got[0].FilterAuth {
			t.Errorf("%s: FilterAuth 应为 false", tc.name)
		}
		if !got[0].AccountOwned {
			t.Errorf("%s: AccountOwned 应为 true", tc.name)
		}
	}
}

// TestOverride_DefaultOptionNotCorrupted 以 DefaultOption 为基础时不得污染全局默认值。
func TestOverride_DefaultOptionNotCorrupted(t *testing.T) {
	before := DefaultOption.FilterAuth
	_ = Override(nil, func(o *Option) { o.FilterAuth = false })
	if DefaultOption.FilterAuth != before {
		t.Error("Override 污染了全局 DefaultOption")
	}
}
