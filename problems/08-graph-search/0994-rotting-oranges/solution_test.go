package lc0994

import "testing"

func cloneIntGrid(grid [][]int) [][]int {
	out := make([][]int, len(grid))
	for i, row := range grid {
		out[i] = append([]int(nil), row...)
	}
	return out
}

func TestOrangesRotting(t *testing.T) {
	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{"示例一", [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}, 4},
		{"示例二_有橘子无法到达", [][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}, -1},
		{"示例三_没有新鲜橘子", [][]int{{0, 2}}, 0},
		{"只有空格", [][]int{{0, 0}, {0, 0}}, 0},
		{"单个腐烂橘子", [][]int{{2}}, 0},
		{"单个新鲜橘子", [][]int{{1}}, -1},
		{"全部已经腐烂", [][]int{{2, 2}, {2, 2}}, 0},
		{"只有新鲜橘子没有源", [][]int{{1, 1}, {1, 0}}, -1},
		{"单行两层扩散", [][]int{{2, 1, 1}}, 2},
		{"单行被空格阻断", [][]int{{2, 1, 0, 1}}, -1},
		{"相邻两个源", [][]int{{2, 2, 1}}, 1},
		{"四邻扩散两层", [][]int{{2, 1}, {1, 1}}, 2},
		{"两个源同时扩散", [][]int{{2, 1, 0, 2, 1}}, 1},
		{"空网格", nil, 0},
		{"空行", [][]int{{}}, 0},
	}
	impls := []struct {
		name string
		fn   func([][]int) int
	}{
		{"orangesRotting", orangesRotting},
		{"orangesRottingDist", orangesRottingDist},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := impl.fn(cloneIntGrid(tt.grid))
				if got != tt.want {
					t.Fatalf("%s(%v) = %d, want %d", impl.name, tt.grid, got, tt.want)
				}
			})
		}
	}
}
