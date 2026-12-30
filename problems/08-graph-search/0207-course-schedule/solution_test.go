package lc0207

import "testing"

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
	impls := []struct {
		name string
		fn   func(int, [][]int) bool
	}{
		{"canFinish", canFinish},
		{"canFinishDFS", canFinishDFS},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := impl.fn(tt.numCourses, tt.prerequisites)
				if got != tt.want {
					t.Fatalf("%s(%d, %v) = %t, want %t", impl.name, tt.numCourses, tt.prerequisites, got, tt.want)
				}
			})
		}
	}
}
