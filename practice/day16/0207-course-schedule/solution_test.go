package practice

import (
	"math/rand"
	"testing"
)

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name          string
		numCourses    int
		prerequisites [][]int
		want          bool
	}{
		{"无先修课程", 1, nil, true},
		{"线性依赖", 3, [][]int{{1, 0}, {2, 1}}, true},
		{"多个连通分量且无环", 6, [][]int{{1, 0}, {2, 1}, {4, 3}}, true},
		{"两条链汇合", 4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}, true},
		{"空课程表", 0, nil, true},
		{"两门课互相依赖", 2, [][]int{{1, 0}, {0, 1}}, false},
		{"长环", 4, [][]int{{1, 0}, {2, 1}, {3, 2}, {1, 3}}, false},
		{"一个分量有环另一个无环", 6, [][]int{{1, 0}, {2, 1}, {4, 3}, {3, 4}}, false},
		{"自环", 1, [][]int{{0, 0}}, false},
		{"重复边", 2, [][]int{{1, 0}, {1, 0}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canFinish(tt.numCourses, tt.prerequisites)
			if got != tt.want {
				t.Fatalf("canFinish(%d, %v) = %t, want %t", tt.numCourses, tt.prerequisites, got, tt.want)
			}
		})
	}
}

// bruteCanFinish 用传递闭包求可达关系，再检查是否存在课程可达自身（即有环）。
func bruteCanFinish(numCourses int, prerequisites [][]int) bool {
	reachable := make([][]bool, numCourses)
	for i := range reachable {
		reachable[i] = make([]bool, numCourses)
	}
	for _, prerequisite := range prerequisites {
		course, required := prerequisite[0], prerequisite[1]
		reachable[required][course] = true
	}
	for k := 0; k < numCourses; k++ {
		for i := 0; i < numCourses; i++ {
			if !reachable[i][k] {
				continue
			}
			for j := 0; j < numCourses; j++ {
				if reachable[k][j] {
					reachable[i][j] = true
				}
			}
		}
	}
	for i := 0; i < numCourses; i++ {
		if reachable[i][i] {
			return false
		}
	}
	return true
}

// TestCanFinishRandomized 用固定种子混合生成无环图与任意依赖图，与传递闭包对拍。
func TestCanFinishRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := range 400 {
		numCourses := rng.Intn(9)
		prerequisites := make([][]int, 0)
		if numCourses > 0 {
			if iteration%2 == 0 {
				// 先修课程编号严格小于后续课程，保证这一半样本一定无环。
				for range rng.Intn(15) {
					if numCourses < 2 {
						break
					}
					course := 1 + rng.Intn(numCourses-1)
					required := rng.Intn(course)
					prerequisites = append(prerequisites, []int{course, required})
				}
			} else {
				for range rng.Intn(15) {
					prerequisites = append(prerequisites, []int{rng.Intn(numCourses), rng.Intn(numCourses)})
				}
			}
		}
		want := bruteCanFinish(numCourses, prerequisites)
		if got := canFinish(numCourses, prerequisites); got != want {
			t.Fatalf("iteration=%d numCourses=%d prerequisites=%v: canFinish = %t, want %t", iteration, numCourses, prerequisites, got, want)
		}
	}
}
