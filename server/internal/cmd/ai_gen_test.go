package cmd

import (
	"testing"

	"github.com/gogf/gf/v2/os/gcmd"
)

func TestIsLocalToolCommand(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"main", "inspect"}, true},
		{[]string{"main", "inspect", "--json"}, true},
		{[]string{"main", "doctor", "--json"}, true},
		{[]string{"main", "gen", "addon", "--name", "blog"}, true},
		{[]string{"main", "http"}, false},
		{[]string{"main"}, false},
		{[]string{"main", "--json", "inspect"}, true},
	}
	for _, tc := range cases {
		if got := IsLocalToolCommand(tc.args); got != tc.want {
			t.Fatalf("IsLocalToolCommand(%v) 期望 %v，实际 %v", tc.args, tc.want, got)
		}
	}
}

func TestAIOptionParsing(t *testing.T) {
	supported := map[string]bool{
		"name":    true,
		"dry-run": false,
		"json":    false,
		"scope":   true,
	}
	parser, err := gcmd.ParseArgs(
		[]string{"main", "gen", "addon", "--name", "blog", "--scope", "platform", "--dry-run", "--json"},
		supported,
	)
	if err != nil {
		t.Fatalf("ParseArgs 失败: %v", err)
	}

	if !aiHasOption(parser, "dry-run") || !aiHasOption(parser, "json") {
		t.Fatal("dry-run/json 开关未被识别")
	}
	if aiHasOption(parser, "addon") {
		t.Fatal("未传入的开关必须返回 false")
	}
	if got := aiOptionValue(parser, "name", ""); got != "blog" {
		t.Fatalf("--name 期望 blog，实际 %q", got)
	}
	if got := aiOptionValue(parser, "scope", "tenant"); got != "platform" {
		t.Fatalf("--scope 期望 platform，实际 %q", got)
	}
	if got := aiOptionValue(parser, "group", "1"); got != "1" {
		t.Fatalf("未传 --group 应返回默认值 1，实际 %q", got)
	}
	if aiHasOption(nil, "json") {
		t.Fatal("nil parser 必须安全返回 false")
	}
	if got := aiOptionValue(nil, "group", "2"); got != "2" {
		t.Fatalf("nil parser 应返回默认值，实际 %q", got)
	}
}
