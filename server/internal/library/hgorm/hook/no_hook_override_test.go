// ORM Hook 防覆盖静态检查（P0-06 验收，对应测试矩阵 MT-06）
//
// 运行：server 目录下 go test ./internal/library/hgorm/hook/ -run TestNoHookOverride -v
//
// 背景：gf v2.10.6 的 Model.Hook 是**覆盖**语义，`handler.Model(...).Hook(X)` 会顶掉
// 统一入口挂载的共享表守卫与兜底审计。构建期无法强制，故用源码静态扫描兜住：
//   - 扫描 server 下所有非测试 .go 文件；
//   - 查找 `handler.Model(` 调用，若其后（同一表达式内）出现 `.Hook(` 则报告违规；
//   - 允许例外：显式使用 `hook.TenantHooks`/`hook.MemberInfo`/`hook.MemberSummary`
//     等已在包内串联租户钩子的安全钩子（白名单），以及注释行。
//
// 命名空间：任何违规都会让本测试失败，阻止「静默覆盖审计」的回归。

package hook_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hookAllowedSuffix 安全钩子：它们内部已串联 TenantHooks / AuditTenantSelect。
var hookAllowedSuffix = []string{
	"hook.TenantHooks",
	"hook.MemberInfo",
	"hook.MemberSummary",
	"hook.CityLabel",
	"hook.Provinces",
}

// handlerModelHookRe 匹配 handler.Model(...) 之后同一表达式内追加的 .Hook(
// 采用宽松匹配：从 handler.Model( 起 200 字符窗口内出现 .Hook(。
var handlerModelStart = "handler.Model("

func TestNoHookOverride(t *testing.T) {
	root, err := findServerRoot()
	if err != nil {
		t.Fatalf("定位 server 根目录失败: %+v", err)
	}

	var (
		scanned  int
		problems []string
	)

	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			// 跳过依赖与生成目录
			base := filepath.Base(path)
			if base == ".git" || base == "node_modules" || base == ".temp" || base == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(content)
		scanned++

		idx := 0
		for {
			pos := strings.Index(text[idx:], handlerModelStart)
			if pos < 0 {
				break
			}
			abs := idx + pos
			// 向前定位语句起点（最多一行），跳过注释行
			lineStart := strings.LastIndex(text[:abs], "\n") + 1
			prefix := text[lineStart:abs]
			if strings.Contains(strings.TrimSpace(prefix), "//") {
				// 该 handler.Model( 出现在注释里，忽略
				idx = abs + len(handlerModelStart)
				continue
			}

			// 取从 handler.Model( 开始到语句结束的表达式窗口
			window := compact(expressionWindow(text[abs:]))
			if strings.Contains(window, ".Hook(") && !hasAllowedHook(window) {
				rel, _ := filepath.Rel(root, path)
				line := 1 + strings.Count(text[:abs], "\n")
				problems = append(problems, rel+":"+itoaTest(line)+" → "+firstLine(window))
			}
			idx = abs + len(handlerModelStart)
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("扫描失败: %+v", walkErr)
	}

	if scanned == 0 {
		t.Fatal("未扫描到任何 Go 文件，检查根目录是否定位正确")
	}
	if len(problems) > 0 {
		t.Fatalf("发现 %d 处在 handler.Model(...) 上直接追加 .Hook( 的覆盖风险（会顶掉租户守卫/审计）:\n%s",
			len(problems), strings.Join(problems, "\n"))
	}
	t.Logf("Hook 防覆盖静态检查通过：扫描 %d 个非测试 Go 文件，无违规", scanned)
}

// expressionWindow 返回从给定 snippet 起始、到语句终止（换行后非续行）为止的表达式。
// 简化策略：最多取 400 字符或到第一个分号为止。
func expressionWindow(s string) string {
	const maxLen = 400
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	if pos := strings.Index(s, ";\n"); pos > 0 {
		s = s[:pos]
	}
	return s
}

// compact 去掉空白与换行，便于识别被换行拆开的方法链（如 ".\n\tHook("）。
func compact(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case ' ', '\t', '\r', '\n':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hasAllowedHook(window string) bool {
	for _, a := range hookAllowedSuffix {
		if strings.Contains(window, a) {
			return true
		}
	}
	return false
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if pos := strings.IndexByte(s, '\n'); pos > 0 {
		s = s[:pos]
	}
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}

// findServerRoot 从当前工作目录向上查找包含 go.mod 的 server 根目录。
func findServerRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

func itoaTest(v int) string {
	if v == 0 {
		return "0"
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}

// TestScanSnippetDetectsViolation 用最小样例验证扫描判定逻辑本身有效（正例/反例），
// 避免「扫描实现失效但静默通过」。
func TestScanSnippetDetectsViolation(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want bool // true = 应判定为违规
	}{
		{
			name: "直接追加业务 Hook 判定违规",
			src:  "\treturn handler.Model(dao.AdminOrder.Ctx(ctx)).Hook(hook.SaveTenant)\n",
			want: true,
		},
		{
			name: "多行链式追加业务 Hook 判定违规",
			src:  "\tm := handler.Model(dao.AdminOrder.Ctx(ctx)).\n\t\tHook(hook.SaveTenant)\n",
			want: true,
		},
		{
			name: "使用安全钩子不判定违规",
			src:  "\treturn handler.Model(dao.AdminOrder.Ctx(ctx)).Hook(hook.MemberInfo)\n",
			want: false,
		},
		{
			name: "无 Hook 调用不判定违规",
			src:  "\treturn handler.Model(dao.AdminOrder.Ctx(ctx))\n",
			want: false,
		},
	}

	for _, tc := range cases {
		window := compact(expressionWindow(tc.src))
		got := strings.Contains(window, ".Hook(") && !hasAllowedHook(window)
		if got != tc.want {
			t.Errorf("%s: 判定=%v want=%v window=%q", tc.name, got, tc.want, window)
		}
	}
}
