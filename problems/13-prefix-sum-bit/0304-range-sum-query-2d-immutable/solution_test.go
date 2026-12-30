package lc0304

import (
	"math/rand"
	"testing"
)

type matrixSummer interface {
	SumRegion(row1, col1, row2, col2 int) int
}

type regionQuery struct {
	row1, col1, row2, col2 int
}

func TestNumMatrix(t *testing.T) {
	tests := []struct {
		name    string
		matrix  [][]int
		queries []regionQuery
		want    []int
	}{
		{
			name: "示例",
			matrix: [][]int{
				{3, 0, 1, 4, 2},
				{5, 6, 3, 2, 1},
				{1, 2, 0, 1, 5},
				{4, 1, 0, 1, 7},
				{1, 0, 3, 0, 5},
			},
			queries: []regionQuery{{2, 1, 4, 3}, {1, 1, 2, 2}, {1, 2, 2, 4}},
			want:    []int{8, 11, 12},
		},
		{name: "1x1", matrix: [][]int{{-5}}, queries: []regionQuery{{0, 0, 0, 0}}, want: []int{-5}},
		{name: "单行长矩阵", matrix: [][]int{{1, -2, 3, 4}}, queries: []regionQuery{{0, 0, 0, 3}, {0, 1, 0, 2}, {0, 3, 0, 3}}, want: []int{6, 1, 4}},
		{name: "单列长矩阵", matrix: [][]int{{1}, {-2}, {3}, {4}}, queries: []regionQuery{{0, 0, 3, 0}, {1, 0, 2, 0}, {3, 0, 3, 0}}, want: []int{6, 1, 4}},
		{
			name: "3x5 长宽不等",
			matrix: [][]int{
				{1, 2, 3, 4, 5},
				{6, 7, 8, 9, 10},
				{11, 12, 13, 14, 15},
			},
			queries: []regionQuery{{0, 0, 1, 4}, {1, 2, 2, 3}, {2, 4, 2, 4}, {0, 0, 2, 4}},
			want:    []int{55, 44, 15, 120},
		},
		{
			name: "全负数和零",
			matrix: [][]int{
				{-1, -2, 0},
				{-3, 0, -4},
				{0, -5, -6},
			},
			queries: []regionQuery{{0, 0, 2, 2}, {0, 0, 1, 1}, {1, 1, 2, 2}, {0, 2, 2, 2}},
			want:    []int{-21, -6, -15, -10},
		},
		{
			name: "重复元素",
			matrix: [][]int{
				{2, 2, 2},
				{2, 2, 2},
			},
			queries: []regionQuery{{0, 0, 1, 2}, {0, 0, 0, 1}, {1, 2, 1, 2}},
			want:    []int{12, 4, 2},
		},
	}

	impls := []struct {
		name string
		new  func([][]int) matrixSummer
	}{
		{name: "NumMatrix(二维前缀和)", new: func(m [][]int) matrixSummer { nm := Constructor(m); return &nm }},
		{name: "BruteNumMatrix(逐格累加)", new: func(m [][]int) matrixSummer { b := ConstructorBrute(m); return &b }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				nm := impl.new(tt.matrix)
				for i, q := range tt.queries {
					if got := nm.SumRegion(q.row1, q.col1, q.row2, q.col2); got != tt.want[i] {
						t.Errorf("%s: matrix=%v, SumRegion(%d,%d,%d,%d), 期望 %d, 实际 %d",
							impl.name, tt.matrix, q.row1, q.col1, q.row2, q.col2, tt.want[i], got)
					}
				}
			}
		})
	}
}

// 题目约束 m,n >= 1；这里只确认构造函数对空输入不会 panic。
func TestEmptyMatrixConstructor(t *testing.T) {
	_ = Constructor(nil)
	_ = Constructor([][]int{{}})
}

func TestNumMatrixInputIsolation(t *testing.T) {
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	prefix := Constructor(matrix)
	brute := ConstructorBrute(matrix)

	// 构造完成后修改输入矩阵，不应污染已经建好的结构。
	matrix[0][0] = 100
	matrix[1][2] = 600

	if got := prefix.SumRegion(0, 0, 1, 2); got != 21 {
		t.Errorf("构造后修改输入不应影响 NumMatrix: 期望 21, 实际 %d", got)
	}
	if got := brute.SumRegion(0, 0, 1, 2); got != 21 {
		t.Errorf("构造后修改输入不应影响 BruteNumMatrix: 期望 21, 实际 %d", got)
	}
}

func TestNumMatrixRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(304))
	for trial := 0; trial < 80; trial++ {
		rows := rng.Intn(6) + 1
		cols := rng.Intn(6) + 1
		matrix := make([][]int, rows)
		for i := range matrix {
			matrix[i] = make([]int, cols)
			for j := range matrix[i] {
				matrix[i][j] = rng.Intn(19) - 9
			}
		}
		prefix := Constructor(matrix)
		brute := ConstructorBrute(matrix)

		for q := 0; q < 20; q++ {
			row1 := rng.Intn(rows)
			row2 := rng.Intn(rows)
			if row1 > row2 {
				row1, row2 = row2, row1
			}
			col1 := rng.Intn(cols)
			col2 := rng.Intn(cols)
			if col1 > col2 {
				col1, col2 = col2, col1
			}

			want := 0
			for i := row1; i <= row2; i++ {
				for j := col1; j <= col2; j++ {
					want += matrix[i][j]
				}
			}
			if got := prefix.SumRegion(row1, col1, row2, col2); got != want {
				t.Errorf("第 %d 轮前缀和: matrix=%v, (%d,%d)-(%d,%d), 期望 %d, 实际 %d",
					trial, matrix, row1, col1, row2, col2, want, got)
			}
			if got := brute.SumRegion(row1, col1, row2, col2); got != want {
				t.Errorf("第 %d 轮逐格累加: matrix=%v, (%d,%d)-(%d,%d), 期望 %d, 实际 %d",
					trial, matrix, row1, col1, row2, col2, want, got)
			}
		}
	}
}
