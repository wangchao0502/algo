package practice

import (
	"math/rand"
	"testing"
)

func TestFindCircleNum(t *testing.T) {
	tests := []struct {
		name        string
		isConnected [][]int
		want        int
	}{
		{"两个省份", [][]int{{1, 1, 0}, {1, 1, 0}, {0, 0, 1}}, 2},
		{"三座独立城市", [][]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, 3},
		{"全部连通", [][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}, 1},
		{"单个城市", [][]int{{1}}, 1},
		{"空图", nil, 0},
		{"两对城市", [][]int{{1, 1, 0, 0}, {1, 1, 0, 0}, {0, 0, 1, 1}, {0, 0, 1, 1}}, 2},
		{"链式连通", [][]int{{1, 1, 0, 0}, {1, 1, 1, 0}, {0, 1, 1, 1}, {0, 0, 1, 1}}, 1},
		{"对角与直接连接混合", [][]int{{1, 0, 0, 1}, {0, 1, 0, 0}, {0, 0, 1, 0}, {1, 0, 0, 1}}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findCircleNum(tt.isConnected)
			if got != tt.want {
				t.Fatalf("findCircleNum(%v) = %d, want %d", tt.isConnected, got, tt.want)
			}
		})
	}
}

func chainMatrix(n int) [][]int {
	matrix := make([][]int, n)
	for i := range matrix {
		matrix[i] = make([]int, n)
		matrix[i][i] = 1
	}
	for i := 0; i+1 < n; i++ {
		matrix[i][i+1] = 1
		matrix[i+1][i] = 1
	}
	return matrix
}

func TestFindCircleNumChain(t *testing.T) {
	const n = 50
	if got := findCircleNum(chainMatrix(n)); got != 1 {
		t.Fatalf("findCircleNum(链式 %d 个城市) = %d, want 1", n, got)
	}
	isolated := make([][]int, n)
	for i := range isolated {
		isolated[i] = make([]int, n)
		isolated[i][i] = 1
	}
	if got := findCircleNum(isolated); got != n {
		t.Fatalf("findCircleNum(%d 座孤立城市) = %d, want %d", n, got, n)
	}
}

// bruteFindCircleNum 用显式栈和 visited 数组统计连通分量，作为对拍参照。
func bruteFindCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	visited := make([]bool, n)
	provinces := 0
	for city := 0; city < n; city++ {
		if visited[city] {
			continue
		}
		provinces++
		visited[city] = true
		stack := []int{city}
		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for next := 0; next < n; next++ {
				if isConnected[current][next] == 1 && !visited[next] {
					visited[next] = true
					stack = append(stack, next)
				}
			}
		}
	}
	return provinces
}

// TestFindCircleNumRandomized 用固定种子生成对称邻接矩阵，与暴力连通搜索对拍。
func TestFindCircleNumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := range 300 {
		n := rng.Intn(13)
		matrix := make([][]int, n)
		for i := range matrix {
			matrix[i] = make([]int, n)
			matrix[i][i] = 1
		}
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				if rng.Intn(3) == 0 {
					matrix[i][j] = 1
					matrix[j][i] = 1
				}
			}
		}
		want := bruteFindCircleNum(matrix)
		if got := findCircleNum(matrix); got != want {
			t.Fatalf("iteration=%d n=%d matrix=%v: findCircleNum = %d, want %d", iteration, n, matrix, got, want)
		}
	}
}
