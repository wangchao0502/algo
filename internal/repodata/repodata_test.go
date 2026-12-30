package repodata

import (
	"path/filepath"
	"testing"
)

func TestCurriculumDataIsConsistent(t *testing.T) {
	root, err := FindRoot(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("FindRoot: %v", err)
	}
	c, p, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(c.Modules) != 13 {
		t.Errorf("模块数 = %d，期望 13", len(c.Modules))
	}
	if len(c.Problems) != 70 {
		t.Errorf("题目数 = %d，期望 70", len(c.Problems))
	}
	if len(p.Days) != 30 {
		t.Errorf("计划天数 = %d，期望 30", len(p.Days))
	}
	counts := DifficultyCounts(c.Problems)
	if counts["简单"] != 14 || counts["中等"] != 42 || counts["困难"] != 14 {
		t.Errorf("难度分布 = %v，期望简单 14、中等 42、困难 14", counts)
	}
	days := PlanDays(p)
	if len(days) != len(c.Problems) {
		t.Errorf("计划覆盖题目数 = %d，期望 %d", len(days), len(c.Problems))
	}
	for _, q := range c.Problems {
		if days[q.ID] == 0 {
			t.Errorf("题目 %d 未安排计划日", q.ID)
		}
	}
}

func TestProblemMetadata(t *testing.T) {
	q := Problem{
		ID:     42,
		Title:  "接雨水",
		Slug:   "trapping-rain-water",
		Module: "01-array-two-pointers",
	}
	if got, want := ProblemDirSlash(q), "problems/01-array-two-pointers/0042-trapping-rain-water"; got != want {
		t.Errorf("ProblemDirSlash = %q，期望 %q", got, want)
	}
	if got, want := ReadmePath(q), "problems/01-array-two-pointers/0042-trapping-rain-water/README.md"; got != want {
		t.Errorf("ReadmePath = %q，期望 %q", got, want)
	}
	if got, want := LeetCodeURL(q), "https://leetcode.cn/problems/trapping-rain-water/"; got != want {
		t.Errorf("LeetCodeURL = %q，期望 %q", got, want)
	}
}
