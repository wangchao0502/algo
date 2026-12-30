// verify 检查题库目录、讲解章节、本地链接、计划覆盖与 VS Code 配置。
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"algo/internal/repodata"
)

var linkPattern = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)

func main() {
	root, err := repodata.FindRoot(".")
	if err != nil {
		fail(err)
	}
	c, p, err := repodata.Load(root)
	if err != nil {
		fail(err)
	}
	var problems []string

	requiredDocs := []string{
		"README.md", "PLAN.md", "docs/study-guide.md", "docs/go-interview-checklist.md",
		"docs/leetcode-integration.md", "docs/leetcode-profile.md", "docs/problem-index.md",
		"docs/content-guide.md", "practice/README.md", ".vscode/extensions.json", ".vscode/settings.json",
		".vscode/tasks.json", ".vscode/launch.json",
	}
	for _, rel := range requiredDocs {
		if !fileExists(filepath.Join(root, filepath.FromSlash(rel))) {
			problems = append(problems, "缺少文件："+rel)
		}
	}
	for _, name := range []string{"extensions.json", "settings.json", "tasks.json", "launch.json"} {
		path := filepath.Join(root, ".vscode", name)
		if !fileExists(path) {
			continue
		}
		var v any
		if err := readJSON(path, &v); err != nil {
			problems = append(problems, fmt.Sprintf("VS Code 配置不是合法 JSON：%s（%v）", name, err))
		}
	}

	for _, m := range c.Modules {
		if !fileExists(filepath.Join(root, "problems", m.ID, "README.md")) {
			problems = append(problems, "缺少模块首页："+m.ID+"/README.md")
		}
	}
	for _, q := range c.Problems {
		dir := filepath.Join(root, filepath.FromSlash(repodata.ProblemDirSlash(q)))
		readmePath := filepath.Join(dir, "README.md")
		solutionPath := filepath.Join(dir, "solution.go")
		testPath := filepath.Join(dir, "solution_test.go")
		for _, path := range []string{readmePath, solutionPath, testPath} {
			if !fileExists(path) {
				problems = append(problems, fmt.Sprintf("题目 %d 缺少文件：%s", q.ID, path))
			}
		}
		if fileExists(readmePath) {
			b, _ := os.ReadFile(readmePath)
			text := string(b)
			if !strings.HasPrefix(text, fmt.Sprintf("# %d. %s", q.ID, q.Title)) {
				problems = append(problems, fmt.Sprintf("题目 %d 的 README 标题应为「# %d. %s」", q.ID, q.ID, q.Title))
			}
			required := []string{
				"## 题目描述（意译）", "## 算法知识", "## 解题思路", "## 解法对比",
				"## 易错点与边界", "## 同型变体", "## 自测清单", "## 参考资料",
			}
			for _, heading := range required {
				if !strings.Contains(text, heading) {
					problems = append(problems, fmt.Sprintf("题目 %d 的 README 缺少章节：%s", q.ID, heading))
				}
			}
			solutionHeadings := strings.Count(text, "\n## 解法")
			if solutionHeadings < 2 {
				problems = append(problems, fmt.Sprintf("题目 %d 的 README 至少需要两个「## 解法」小节（当前 %d 个）", q.ID, solutionHeadings))
			}
			if strings.Count(text, "```go") < 2 {
				problems = append(problems, fmt.Sprintf("题目 %d 的 README 至少需要两个 Go 代码块", q.ID))
			}
			if !strings.Contains(text, repodata.LeetCodeURL(q)) {
				problems = append(problems, fmt.Sprintf("题目 %d 的 README 缺少正确的力扣链接：%s", q.ID, repodata.LeetCodeURL(q)))
			}
			if utf8.RuneCountInString(text) < 700 {
				problems = append(problems, fmt.Sprintf("题目 %d 的 README 过短（不足 700 字符），需要补充讲解", q.ID))
			}
		}
		if fileExists(solutionPath) {
			b, _ := os.ReadFile(solutionPath)
			wantPkg := fmt.Sprintf("package lc%04d", q.ID)
			if !strings.Contains(string(b), wantPkg) {
				problems = append(problems, fmt.Sprintf("题目 %d 的 solution.go 应使用 %s", q.ID, wantPkg))
			}
		}
		if fileExists(testPath) {
			b, _ := os.ReadFile(testPath)
			if !strings.Contains(string(b), "func Test") {
				problems = append(problems, fmt.Sprintf("题目 %d 的 solution_test.go 没有测试函数", q.ID))
			}
			wantPkg := fmt.Sprintf("package lc%04d", q.ID)
			if !strings.Contains(string(b), wantPkg) {
				problems = append(problems, fmt.Sprintf("题目 %d 的 solution_test.go 应使用 %s", q.ID, wantPkg))
			}
		}
	}

	planText, _ := os.ReadFile(filepath.Join(root, "PLAN.md"))
	for _, q := range c.Problems {
		marker := fmt.Sprintf("<!-- problem:%d -->", q.ID)
		if strings.Count(string(planText), marker) != 1 {
			problems = append(problems, fmt.Sprintf("PLAN.md 中题目 %d 的标记应恰好出现一次", q.ID))
		}
	}
	for d := 1; d <= 30; d++ {
		marker := fmt.Sprintf("<!-- day:%d -->", d)
		if strings.Count(string(planText), marker) != 1 {
			problems = append(problems, fmt.Sprintf("PLAN.md 中 Day %d 的打卡标记应恰好出现一次", d))
		}
	}

	badLinks, checkedLinks := 0, 0
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "templates" || name == "playground" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		inFence := false
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			for _, m := range linkPattern.FindAllStringSubmatch(line, -1) {
				target := strings.TrimSpace(m[1])
				if target == "" || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "{{") {
					continue
				}
				lower := strings.ToLower(target)
				if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") {
					continue
				}
				if i := strings.IndexAny(target, "#?"); i >= 0 {
					target = target[:i]
				}
				target = strings.Trim(target, "<>")
				if decoded, decodeErr := url.PathUnescape(target); decodeErr == nil {
					target = decoded
				}
				if target == "" {
					continue
				}
				checkedLinks++
				var resolved string
				if strings.HasPrefix(target, "/") {
					resolved = filepath.Join(root, filepath.FromSlash(strings.TrimLeft(target, "/")))
				} else {
					resolved = filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
				}
				if _, statErr := os.Stat(resolved); statErr != nil {
					badLinks++
					rel, _ := filepath.Rel(root, path)
					problems = append(problems, fmt.Sprintf("本地链接失效：%s → %s", filepath.ToSlash(rel), target))
				}
			}
		}
		return nil
	})
	if err != nil {
		problems = append(problems, "遍历 Markdown 链接失败："+err.Error())
	}

	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "题库校验失败，共 %d 个问题：\n", len(problems))
		for _, item := range problems {
			fmt.Fprintln(os.Stderr, "-", item)
		}
		os.Exit(1)
	}
	counts := repodata.DifficultyCounts(c.Problems)
	fmt.Printf("校验通过：%d 个模块、%d 道题（简单 %d / 中等 %d / 困难 %d），30 天计划覆盖完整，%d 条本地链接有效。\n",
		len(c.Modules), len(c.Problems), counts["简单"], counts["中等"], counts["困难"], checkedLinks)
	fmt.Printf("计划标题：%s；已检查 VS Code 配置、README 章节、Go 包名与测试文件。\n", p.Title)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "verify:", err)
	os.Exit(1)
}
