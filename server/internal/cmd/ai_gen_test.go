package cmd

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gcmd"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
	"hotgo/utility/aikit"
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

func flagNamesFromArgs(args []gcmd.Argument) map[string]bool {
	out := make(map[string]bool, len(args))
	for _, a := range args {
		out[a.Name] = true
	}
	return out
}

func TestGenCLICommandsArgsInSync(t *testing.T) {
	cmds := map[string]*gcmd.Command{
		"gen addon":   GenAddon,
		"gen crud":    GenCrud,
		"gen dao":     GenDao,
		"gen service": GenService,
	}
	specs := aikit.CLICommands()
	for name, cmd := range cmds {
		var spec *aikit.CLICommandSpec
		for i := range specs {
			if specs[i].Name == name {
				spec = &specs[i]
				break
			}
		}
		if spec == nil {
			t.Fatalf("inspect.cliCommands 缺少 %s", name)
		}
		want := flagNamesFromArgs(cmd.Arguments)
		got := map[string]bool{}
		for _, a := range spec.Args {
			got[a.Name] = true
		}
		for flag := range want {
			key := "--" + flag
			if !got[key] {
				t.Errorf("%s 参数 %s 未同步到 inspect.cliCommands", name, key)
			}
		}
		for key := range got {
			flag := key
			for len(flag) > 0 && flag[0] == '-' {
				flag = flag[1:]
			}
			if !want[flag] {
				t.Errorf("%s inspect.cliCommands 声明了未实现参数 %s", name, key)
			}
		}
	}
	for _, spec := range specs {
		if spec.Name == "gen crud" {
			for _, a := range spec.Args {
				if a.Name == "--title" && !strings.Contains(a.Description, "实体名") {
					t.Errorf("--title 默认行为文档应与实现一致（默认实体名），实际 %q", a.Description)
				}
			}
		}
	}
}

func TestGenErrorEnvelopeShape(t *testing.T) {
	ge := aikit.NewGenError(aikit.GenCodeConflict, "存在冲突", "移除 --force")
	ge.Files = []aikit.GenFileResult{{Path: "server/addons/blog/main.go", Action: "conflict", Required: true}}
	env := aikit.ErrorEnvelope("gen addon", true, ge, aikit.GenCodeConfig, "兜底")
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err = json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schemaVersion", "success", "command", "dryRun", "code", "message", "error", "fixHint", "files", "sideEffects", "nextSteps"} {
		if _, ok := payload[key]; !ok {
			t.Fatalf("错误信封缺少字段 %q: %s", key, raw)
		}
	}
	if payload["code"] != aikit.GenCodeConflict || payload["success"] != false {
		t.Fatalf("错误信封字段值异常: %s", raw)
	}
	files, _ := payload["files"].([]any)
	if len(files) != 1 {
		t.Fatalf("CONFLICT 文件清单丢失: %s", raw)
	}
}

func TestSummarizeCrudPreviewFiles(t *testing.T) {
	repo := t.TempDir()
	preview := &sysin.GenCodesPreviewModel{Views: map[string]*sysin.GenFile{
		"api.go":     {Path: filepath.Join(repo, "server", "api.go"), Meth: consts.GenCodesBuildMethCreate, Required: true, Content: "package x"},
		"logic.go":   {Path: filepath.Join(repo, "server", "logic.go"), Meth: consts.GenCodesBuildMethSkip, Required: true, Content: "package x"},
		"source.sql": {Path: filepath.Join(repo, "server", "x_menu.sql"), Meth: consts.GenCodesBuildIgnore, Required: false, Content: "select 1"},
	}}
	files, actions, err := summarizeCrudPreviewFiles(repo, preview, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("Ignore 文件不应进入计划清单，期望 2 实际 %d", len(files))
	}
	if files[0].Action != "create" || files[1].Action != "skip" {
		t.Fatalf("action 映射错误: %+v", files)
	}
	if files[0].Bytes == 0 || len(files[0].SHA256) != 64 || files[0].Diff != "package x" {
		t.Fatalf("dry-run 文件元数据缺失: %+v", files[0])
	}
	if actions["api.go"] != "create" || actions["logic.go"] != "skip" {
		t.Fatalf("actions 映射错误: %v", actions)
	}
}
