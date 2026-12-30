package lc0200

import "testing"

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
	impls := []struct {
		name string
		fn   func([][]byte) int
	}{
		{"numIslands", numIslands},
		{"numIslandsBFS", numIslandsBFS},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				original := gridFromStrings(tt.grid)
				got := impl.fn(cloneGrid(original))
				if got != tt.want {
					t.Fatalf("%s(%v) = %d, want %d", impl.name, tt.grid, got, tt.want)
				}
			})
		}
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
	if got := numIslandsBFS(cloneGrid(grid)); got != want {
		t.Fatalf("numIslandsBFS(棋盘格 %dx%d) = %d, want %d", rows, cols, got, want)
	}
}
