// progress 从 PLAN.md 的复选框中统计题目、复盘与每日打卡进度。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"algo/internal/repodata"
)

var (
	problemTask = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s+.*<!--\s*problem:(\d+)\s*-->\s*$`)
	reviewTask  = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s+.*<!--\s*review(?::\d+:\d+)?\s*-->\s*$`)
	dayTask     = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s+.*<!--\s*day:(\d+)\s*-->\s*$`)
)

func main() {
	root, err := repodata.FindRoot(".")
	if err != nil {
		fail(err)
	}
	c, _, err := repodata.Load(root)
	if err != nil {
		fail(err)
	}
	content, err := os.ReadFile(filepath.Join(root, "PLAN.md"))
	if err != nil {
		fail(fmt.Errorf("读取 PLAN.md：%w；可先运行 go run ./tools/gencurriculum", err))
	}

	problemDone := make(map[int]bool)
	dayDone := make(map[int]bool)
	reviewDone, reviewTotal := 0, 0
	for _, line := range strings.Split(string(content), "\n") {
		if m := problemTask.FindStringSubmatch(line); m != nil {
			id := atoi(m[2])
			problemDone[id] = isChecked(m[1])
		}
		if m := reviewTask.FindStringSubmatch(line); m != nil {
			reviewTotal++
			if isChecked(m[1]) {
				reviewDone++
			}
		}
		if m := dayTask.FindStringSubmatch(line); m != nil {
			dayDone[atoi(m[2])] = isChecked(m[1])
		}
	}

	problemCount := 0
	for id, done := range problemDone {
		if done && id > 0 {
			problemCount++
		}
	}
	dayCount := 0
	nextDay := 0
	for day := 1; day <= 30; day++ {
		if dayDone[day] {
			dayCount++
		} else if nextDay == 0 {
			nextDay = day
		}
	}
	totalDone := problemCount + reviewDone + dayCount
	totalTasks := len(c.Problems) + reviewTotal + 30

	fmt.Println("Go 算法面试刷题进度")
	fmt.Println("====================")
	fmt.Printf("题目      %3d / %-3d  %s\n", problemCount, len(c.Problems), bar(problemCount, len(c.Problems)))
	fmt.Printf("复盘任务  %3d / %-3d  %s\n", reviewDone, reviewTotal, bar(reviewDone, reviewTotal))
	fmt.Printf("每日打卡  %3d / %-3d  %s\n", dayCount, 30, bar(dayCount, 30))
	fmt.Printf("全部任务  %3d / %-3d  %s\n\n", totalDone, totalTasks, bar(totalDone, totalTasks))

	fmt.Println("按题型：")
	type moduleStat struct {
		id, title string
		total     int
	}
	modules := make([]moduleStat, 0, len(c.Modules))
	for _, m := range c.Modules {
		modules = append(modules, moduleStat{id: m.ID, title: m.Title})
	}
	modIndex := make(map[string]int, len(modules))
	for i, m := range modules {
		modIndex[m.id] = i
	}
	moduleDone := make([]int, len(modules))
	for _, q := range c.Problems {
		i := modIndex[q.Module]
		modules[i].total++
		if problemDone[q.ID] {
			moduleDone[i]++
		}
	}
	for i, m := range modules {
		fmt.Printf("  %-24s %2d / %-2d  %s\n", m.id, moduleDone[i], m.total, bar(moduleDone[i], m.total))
	}

	if nextDay == 0 {
		fmt.Println("\n下一个未完成：全部 30 天均已打卡。建议进入二刷与限时模拟。")
	} else {
		fmt.Printf("\n下一个未完成：Day %d。打开 PLAN.md，先完成当天的新题与复盘任务。\n", nextDay)
	}
}

func bar(done, total int) string {
	const width = 20
	if total <= 0 {
		return strings.Repeat("-", width)
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("#", filled) + strings.Repeat("-", width-filled) + "]"
}

func isChecked(s string) bool {
	return s == "x" || s == "X"
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "progress:", err)
	os.Exit(1)
}
