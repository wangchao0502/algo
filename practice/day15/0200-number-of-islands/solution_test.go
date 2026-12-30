package practice

import (
	"math/rand"
	"testing"
)

func gridFromStrings(rows []string) [][]byte {
	grid := make([][]byte, len(rows))
	for i, row := range rows {
		grid[i] = []byte(row)
	}
	return grid
}

func cloneGrid(grid [][]byte) [][]byte {
	out := make([][]byte, len(grid))
	for i, row := range grid {
		out[i] = append([]byte(nil), row...)
	}
	return out
}

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"示例一_一座岛", []string{"11110", "11010", "11000", "00000"}, 1},
		{"示例二_三座岛", []string{"11000", "11000", "00100", "00011"}, 3},
		{"空网格", nil, 0},
		{"单行空网格", []string{""}, 0},
		{"单格陆地", []string{"1"}, 1},
		{"单格水", []string{"0"}, 0},
		{"全是水", []string{"000", "000", "000"}, 0},
		{"全是陆地", []string{"111", "111", "111"}, 1},
		{"单行交替", []string{"10101"}, 3},
		{"单列交替", []string{"1", "0", "1", "1"}, 2},
		{"对角线不连通", []string{"10", "01"}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := numIslands(gridFromStrings(tt.grid))
			if got != tt.want {
				t.Fatalf("numIslands(%v) = %d, want %d", tt.grid, got, tt.want)
			}
		})
	}
}

// TestNumIslandsCheckerboard 用棋盘格制造大量互不连通的单格岛屿，验证计数与访问标记。
func TestNumIslandsCheckerboard(t *testing.T) {
	const rows, cols = 20, 20
	grid := make([][]byte, rows)
	want := 0
	for r := range grid {
		grid[r] = make([]byte, cols)
		for c := range grid[r] {
			if (r+c)%2 == 0 {
				grid[r][c] = '1'
				want++
			} else {
				grid[r][c] = '0'
			}
		}
	}
	if got := numIslands(cloneGrid(grid)); got != want {
		t.Fatalf("numIslands(棋盘格 %dx%d) = %d, want %d", rows, cols, got, want)
	}
}

// bruteNumIslands 用独立的 visited 矩阵和显式栈逐格连通搜索，作为对拍参照。
func bruteNumIslands(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	visited := make([][]bool, rows)
	for r := range visited {
		visited[r] = make([]bool, cols)
	}
	islands := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != '1' || visited[r][c] {
				continue
			}
			islands++
			visited[r][c] = true
			stack := [][2]int{{r, c}}
			for len(stack) > 0 {
				current := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nr, nc := current[0]+d[0], current[1]+d[1]
					if nr < 0 || nr >= rows || nc < 0 || nc >= cols || visited[nr][nc] || grid[nr][nc] != '1' {
						continue
					}
					visited[nr][nc] = true
					stack = append(stack, [2]int{nr, nc})
				}
			}
		}
	}
	return islands
}

// TestNumIslandsRandomized 用固定种子生成小网格，与暴力连通搜索对拍。
func TestNumIslandsRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := range 300 {
		rows, cols := rng.Intn(6), rng.Intn(6)
		grid := make([][]byte, rows)
		for r := range grid {
			grid[r] = make([]byte, cols)
			for c := range grid[r] {
				if rng.Intn(2) == 0 {
					grid[r][c] = '1'
				} else {
					grid[r][c] = '0'
				}
			}
		}
		want := bruteNumIslands(grid)
		if got := numIslands(cloneGrid(grid)); got != want {
			t.Fatalf("iteration=%d grid=%q: numIslands = %d, want %d", iteration, grid, got, want)
		}
	}
}
