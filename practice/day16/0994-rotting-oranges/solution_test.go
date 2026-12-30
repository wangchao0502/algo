package practice

import (
	"math/rand"
	"testing"
)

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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := orangesRotting(cloneIntGrid(tt.grid))
			if got != tt.want {
				t.Fatalf("orangesRotting(%v) = %d, want %d", tt.grid, got, tt.want)
			}
		})
	}
}

// bruteOrangesRotting 每分钟扫描一次棋盘：同时标记所有与上一分钟腐烂橘子相邻的新鲜橘子。
func bruteOrangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	type cell struct{ row, col int }
	rows, cols := len(grid), len(grid[0])
	fresh := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == 1 {
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}
	minutes := 0
	for fresh > 0 {
		toRot := make([]cell, 0)
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if grid[r][c] != 1 {
					continue
				}
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nr, nc := r+d[0], c+d[1]
					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] == 2 {
						toRot = append(toRot, cell{r, c})
						break
					}
				}
			}
		}
		if len(toRot) == 0 {
			return -1
		}
		for _, current := range toRot {
			grid[current.row][current.col] = 2
			fresh--
		}
		minutes++
	}
	return minutes
}

// TestOrangesRottingRandomized 用固定种子生成小网格，与逐分钟模拟对拍。
func TestOrangesRottingRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := range 300 {
		rows, cols := rng.Intn(5), rng.Intn(5)
		grid := make([][]int, rows)
		for r := range grid {
			grid[r] = make([]int, cols)
			for c := range grid[r] {
				grid[r][c] = rng.Intn(3)
			}
		}
		want := bruteOrangesRotting(cloneIntGrid(grid))
		if got := orangesRotting(cloneIntGrid(grid)); got != want {
			t.Fatalf("iteration=%d grid=%v: orangesRotting = %d, want %d", iteration, grid, got, want)
		}
	}
}
