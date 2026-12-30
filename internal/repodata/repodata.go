// Package repodata 读取并校验题库与刷题计划的数据源。
package repodata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DifficultyOrder 是生成文档时统一的难度顺序。
var DifficultyOrder = []string{"简单", "中等", "困难"}

// Module 描述一个题型模块。
type Module struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Subtitle     string   `json:"subtitle"`
	Intro        string   `json:"intro"`
	CorePatterns []string `json:"corePatterns"`
	Pitfalls     []string `json:"pitfalls"`
}

// Problem 描述一道题。目录由四位题号和 slug 推导。
type Problem struct {
	ID         int      `json:"id"`
	Title      string   `json:"title"`
	Slug       string   `json:"slug"`
	Difficulty string   `json:"difficulty"`
	Level      string   `json:"level"`
	Module     string   `json:"module"`
	Tags       []string `json:"tags"`
}

// Curriculum 是 curriculum.json 的结构。
type Curriculum struct {
	Modules  []Module  `json:"modules"`
	Problems []Problem `json:"problems"`
}

// Day 描述一天的任务。
type Day struct {
	Day      int      `json:"day"`
	Theme    string   `json:"theme"`
	Focus    string   `json:"focus"`
	Problems []int    `json:"problems"`
	Reviews  []string `json:"reviews"`
}

// Plan 是 plan.json 的结构。
type Plan struct {
	Title string `json:"title"`
	Days  []Day  `json:"days"`
}

// FindRoot 从 start 向上寻找同时包含 curriculum.json 与 plan.json 的目录。
func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if fileExists(filepath.Join(dir, "curriculum.json")) && fileExists(filepath.Join(dir, "plan.json")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("找不到包含 curriculum.json 和 plan.json 的工程根目录")
		}
		dir = parent
	}
}

// Load 读取并校验课程与计划数据。
func Load(root string) (*Curriculum, *Plan, error) {
	var c Curriculum
	if err := readJSON(filepath.Join(root, "curriculum.json"), &c); err != nil {
		return nil, nil, err
	}
	var p Plan
	if err := readJSON(filepath.Join(root, "plan.json"), &p); err != nil {
		return nil, nil, err
	}
	if err := Validate(&c, &p); err != nil {
		return nil, nil, err
	}
	return &c, &p, nil
}

// Validate 校验数据源的引用完整性和计划覆盖情况。
func Validate(c *Curriculum, p *Plan) error {
	var problems []string
	modules := make(map[string]Module, len(c.Modules))
	for i, m := range c.Modules {
		if strings.TrimSpace(m.ID) == "" || strings.TrimSpace(m.Title) == "" {
			problems = append(problems, fmt.Sprintf("第 %d 个模块缺少 id 或 title", i+1))
			continue
		}
		if _, exists := modules[m.ID]; exists {
			problems = append(problems, "模块 id 重复："+m.ID)
		}
		modules[m.ID] = m
		if len(m.CorePatterns) == 0 || len(m.Pitfalls) == 0 || strings.TrimSpace(m.Intro) == "" {
			problems = append(problems, fmt.Sprintf("模块 %s 缺少 intro/corePatterns/pitfalls", m.ID))
		}
	}

	byID := make(map[int]Problem, len(c.Problems))
	dirs := make(map[string]bool, len(c.Problems))
	slugs := make(map[string]bool, len(c.Problems))
	expectedLevel := map[string]string{"简单": "Easy", "中等": "Medium", "困难": "Hard"}
	for _, q := range c.Problems {
		if q.ID <= 0 {
			problems = append(problems, fmt.Sprintf("非法题号：%d", q.ID))
			continue
		}
		if _, exists := byID[q.ID]; exists {
			problems = append(problems, fmt.Sprintf("题号重复：%d", q.ID))
		}
		byID[q.ID] = q
		if _, ok := modules[q.Module]; !ok {
			problems = append(problems, fmt.Sprintf("题目 %d 引用了不存在的模块 %s", q.ID, q.Module))
		}
		if strings.TrimSpace(q.Title) == "" || strings.TrimSpace(q.Slug) == "" {
			problems = append(problems, fmt.Sprintf("题目 %d 缺少 title 或 slug", q.ID))
		}
		if expectedLevel[q.Difficulty] != q.Level {
			problems = append(problems, fmt.Sprintf("题目 %d 的难度 %q 与 level %q 不一致", q.ID, q.Difficulty, q.Level))
		}
		if len(q.Tags) == 0 {
			problems = append(problems, fmt.Sprintf("题目 %d 缺少 tags", q.ID))
		}
		dir := ProblemDir(q)
		if dirs[dir] {
			problems = append(problems, "题目目录重复："+dir)
		}
		dirs[dir] = true
		if slugs[q.Slug] {
			problems = append(problems, "题目 slug 重复："+q.Slug)
		}
		slugs[q.Slug] = true
	}

	if len(p.Days) != 30 {
		problems = append(problems, fmt.Sprintf("刷题计划应为 30 天，当前为 %d 天", len(p.Days)))
	}
	seen := make(map[int]int)
	for i, d := range p.Days {
		if d.Day != i+1 {
			problems = append(problems, fmt.Sprintf("第 %d 个计划项的 day=%d，应为 %d", i+1, d.Day, i+1))
		}
		if strings.TrimSpace(d.Theme) == "" || strings.TrimSpace(d.Focus) == "" {
			problems = append(problems, fmt.Sprintf("Day %d 缺少 theme 或 focus", d.Day))
		}
		if len(d.Reviews) == 0 {
			problems = append(problems, fmt.Sprintf("Day %d 没有复盘/输出任务", d.Day))
		}
		for _, id := range d.Problems {
			if _, ok := byID[id]; !ok {
				problems = append(problems, fmt.Sprintf("Day %d 引用了不存在的题目 %d", d.Day, id))
				continue
			}
			seen[id]++
			if seen[id] > 1 {
				problems = append(problems, fmt.Sprintf("题目 %d 在计划中出现多次", id))
			}
		}
	}
	for id := range byID {
		if seen[id] == 0 {
			problems = append(problems, fmt.Sprintf("题目 %d 未被刷题计划覆盖", id))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("数据校验失败：\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

// ProblemDir 返回题目相对工程根目录的目录路径。
func ProblemDir(q Problem) string {
	return filepath.Join("problems", q.Module, fmt.Sprintf("%04d-%s", q.ID, q.Slug))
}

// ProblemDirFromRoot 返回题目相对工程根目录、使用正斜杠的路径。
func ProblemDirSlash(q Problem) string {
	return filepath.ToSlash(ProblemDir(q))
}

// ReadmePath 返回相对工程根目录的题目讲解路径。
func ReadmePath(q Problem) string {
	return ProblemDirSlash(q) + "/README.md"
}

// LeetCodeURL 返回中文站题目链接。
func LeetCodeURL(q Problem) string {
	return "https://leetcode.cn/problems/" + q.Slug + "/"
}

// ModuleByID 按 id 查找模块。
func ModuleByID(c *Curriculum, id string) (Module, bool) {
	for _, m := range c.Modules {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}

// ProblemsByModule 按模块返回题目，保持课程数据中的顺序。
func ProblemsByModule(c *Curriculum, moduleID string) []Problem {
	var out []Problem
	for _, q := range c.Problems {
		if q.Module == moduleID {
			out = append(out, q)
		}
	}
	return out
}

// DifficultyCounts 统计各难度题目数。
func DifficultyCounts(problems []Problem) map[string]int {
	counts := make(map[string]int, len(DifficultyOrder))
	for _, q := range problems {
		counts[q.Difficulty]++
	}
	return counts
}

// PlanDays 返回题目 -> 计划日 的映射。
func PlanDays(p *Plan) map[int]int {
	days := make(map[int]int, len(p.Days)*3)
	for _, d := range p.Days {
		for _, id := range d.Problems {
			days[id] = d.Day
		}
	}
	return days
}

// DayForProblem 返回题目被安排在哪一天；不存在时返回 0。
func DayForProblem(p *Plan, id int) int {
	return PlanDays(p)[id]
}

// JoinTags 用顿号连接标签。
func JoinTags(tags []string) string {
	return strings.Join(tags, "、")
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取 %s：%w", path, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("解析 %s：%w", path, err)
	}
	return nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
