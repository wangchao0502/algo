package lc0547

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
	impls := []struct {
		name string
		fn   func([][]int) int
	}{
		{"findCircleNum", findCircleNum},
		{"findCircleNumUnionFind", findCircleNumUnionFind},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := impl.fn(tt.isConnected)
				if got != tt.want {
					t.Fatalf("%s(%v) = %d, want %d", impl.name, tt.isConnected, got, tt.want)
				}
			})
		}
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
	got := findCircleNum(chainMatrix(n))
	if got != 1 {
		t.Fatalf("findCircleNum(链式 %d 个城市) = %d, want 1", n, got)
	}
	gotUnionFind := findCircleNumUnionFind(chainMatrix(n))
	if gotUnionFind != 1 {
		t.Fatalf("findCircleNumUnionFind(链式 %d 个城市) = %d, want 1", n, gotUnionFind)
	}
	isolated := make([][]int, n)
	for i := range isolated {
		isolated[i] = make([]int, n)
		isolated[i][i] = 1
	}
	if got := findCircleNum(isolated); got != n {
		t.Fatalf("findCircleNum(%d 座孤立城市) = %d, want %d", n, got, n)
	}
	if got := findCircleNumUnionFind(isolated); got != n {
		t.Fatalf("findCircleNumUnionFind(%d 座孤立城市) = %d, want %d", n, got, n)
	}
}

// TestFindCircleNumRandomized 用固定种子生成对称邻接矩阵，比较 DFS 与并查集的结果。
func TestFindCircleNumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := 0; iteration < 200; iteration++ {
		n := rng.Intn(13)
		matrix := make([][]int, n)
		for i := range matrix {
			matrix[i] = make([]int, n)
			matrix[i][i] = 1
		}
		for i := range matrix {
			for j := i + 1; j < n; j++ {
				if rng.Intn(3) == 0 {
					matrix[i][j] = 1
					matrix[j][i] = 1
				}
			}
		}
		want := findCircleNum(matrix)
		if got := findCircleNumUnionFind(matrix); got != want {
			t.Fatalf("n=%d matrix=%v: union-find = %d, DFS = %d", n, matrix, got, want)
		}
	}
}
