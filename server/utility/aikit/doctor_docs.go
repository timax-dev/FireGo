package aikit

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ArchRuleDocsTruth DOC-01：文档真实性（AGENTS.md 与 skills 中的现行仓库路径引用存在）。
const ArchRuleDocsTruth = "DOC-01"

const (
	docAgentsMaxLines = 290
	docPathPattern    = `(?:^|[^A-Za-z0-9_./@-])((?:server|web|scripts|docs|\.agents|\.github)/[A-Za-z0-9_./*<>{}~\-]+)`
)

var docPathRe = regexp.MustCompile(docPathPattern)

type docFileTarget struct {
	relPath string
	absPath string
}

// checkDocsTruth DOC-01：仅校验 AGENTS.md 与 .agents/skills/**/SKILL.md 的现行仓库路径引用；
// 不扫描历史文档 docs/**/evidence/**，跳过含 < { * 的占位/通配写法。
func checkDocsTruth(serverRoot, _ string) ([]DoctorIssue, error) {
	repoBase := filepath.Dir(serverRoot)
	issues := make([]DoctorIssue, 0)
	targets := make([]docFileTarget, 0, 6)
	agentsPath := filepath.Join(repoBase, "AGENTS.md")
	if !fileExists(agentsPath) {
		return []DoctorIssue{{
			RuleID:   ArchRuleDocsTruth,
			Severity: SeverityError,
			File:     "AGENTS.md",
			Line:     1,
			Message:  "缺少 AGENTS.md 项目规范入口",
			FixHint:  "在仓库根目录创建 AGENTS.md，且总行数保持 ≤290",
		}}, nil
	}
	targets = append(targets, docFileTarget{relPath: "AGENTS.md", absPath: agentsPath})

	skillsRoot := filepath.Join(repoBase, ".agents", "skills")
	if isDir(skillsRoot) {
		_ = filepath.WalkDir(skillsRoot, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() || d.Name() != "SKILL.md" {
				return nil
			}
			rel, relErr := filepath.Rel(repoBase, path)
			if relErr != nil {
				rel = path
			}
			targets = append(targets, docFileTarget{relPath: filepath.ToSlash(rel), absPath: path})
			return nil
		})
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].relPath < targets[j].relPath })

	for _, target := range targets {
		src, err := os.ReadFile(target.absPath)
		if err != nil {
			issues = append(issues, DoctorIssue{
				RuleID: ArchRuleDocsTruth, Severity: SeverityError,
				File: target.relPath, Line: 1,
				Message: "读取文档失败：" + err.Error(),
				FixHint: "检查文件权限与编码后重跑 doctor",
			})
			continue
		}
		content := string(src)
		lines := strings.Split(content, "\n")
		lineCount := len(lines)
		if strings.HasSuffix(content, "\n") {
			lineCount--
		}
		if target.relPath == "AGENTS.md" && lineCount > docAgentsMaxLines {
			issues = append(issues, DoctorIssue{
				RuleID: ArchRuleDocsTruth, Severity: SeverityError,
				File: "AGENTS.md", Line: docAgentsMaxLines + 1,
				Message: "AGENTS.md 行数超过上限：" + itoa(lineCount) + " > 290",
				FixHint: "精简重复模板正文并指向 Skills，使 AGENTS.md ≤290 行（目标 ≤260）",
			})
		}
		seenLinePath := make(map[string]bool)
		for idx, line := range lines {
			// 跳过示例提示词/代码块中的占位内容无需特殊处理：下面按占位符过滤。
			for _, match := range docPathRe.FindAllStringSubmatch(line, -1) {
				if len(match) < 2 {
					continue
				}
				candidate := strings.TrimRight(match[1], ".,;:，。；：、）)]}>`'\"")
				if candidate == "" {
					continue
				}
				if strings.ContainsAny(candidate, "<{}*") {
					continue
				}
				// 明确排除历史留证目录，避免误报
				if strings.Contains(candidate, "/evidence/") || strings.HasPrefix(candidate, "docs/framework-upgrade/evidence/") {
					continue
				}
				key := itoa(idx+1) + "|" + candidate
				if seenLinePath[key] {
					continue
				}
				seenLinePath[key] = true
				if _, statErr := os.Stat(filepath.Join(repoBase, filepath.FromSlash(candidate))); statErr != nil {
					issues = append(issues, DoctorIssue{
						RuleID: ArchRuleDocsTruth, Severity: SeverityError,
						File: target.relPath, Line: idx + 1,
						Message: "文档引用的仓库路径不存在：" + candidate,
						FixHint: "修正为实际存在的路径并去掉失效引用；占位路径请使用 <name> 或 {a,b} 写法",
					})
				}
			}
		}
	}
	return issues, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := make([]byte, 0, 12)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	if neg {
		return "-" + string(buf)
	}
	return string(buf)
}
