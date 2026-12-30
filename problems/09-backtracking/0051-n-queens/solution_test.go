package lc0051

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func normalizeQueens(solutions [][]string) [][]string {
	out := make([][]string, 0, len(solutions))
	for _, board := range solutions {
		out = append(out, append([]string(nil), board...))
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.Join(out[i], "\n") < strings.Join(out[j], "\n")
	})
	return out
}

func validQueensBoard(board []string, n int) bool {
	if len(board) != n {
		return false
	}
	cols := make([]bool, n)
	diag1 := make([]bool, 2*n)
	diag2 := make([]bool, 2*n)
	queens := 0
	for row, line := range board {
		if len(line) != n {
			return false
		}
		for col := range line {
			switch line[col] {
			case '.':
			case 'Q':
				queens++
				d1, d2 := row-col+n-1, row+col
				if cols[col] || diag1[d1] || diag2[d2] {
					return false
				}
				cols[col], diag1[d1], diag2[d2] = true, true, true
			default:
				return false
			}
		}
	}
	return queens == n
}

func TestSolveNQueens(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want [][]string
	}{
		{"零皇后", 0, [][]string{}},
		{"一个皇后", 1, [][]string{{"Q"}}},
		{"两个皇后无解", 2, [][]string{}},
		{"三个皇后无解", 3, [][]string{}},
		{"四个皇后的两个解", 4, [][]string{
			{".Q..", "...Q", "Q...", "..Q."},
			{"..Q.", "Q...", "...Q", ".Q.."},
		}},
	}
	impls := []struct {
		name string
		fn   func(int) [][]string
	}{
		{"solveNQueens", solveNQueens},
		{"solveNQueensBit", solveNQueensBit},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := normalizeQueens(impl.fn(tt.n))
				want := normalizeQueens(tt.want)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s(%d) = %#v, want %#v", impl.name, tt.n, got, tt.want)
				}
			})
		}
	}
}

// TestSolveNQueensProperties 校验 n=0..8 时的解数、解的合法性、互不重复以及两种实现一致。
func TestSolveNQueensProperties(t *testing.T) {
	expected := map[int]int{0: 0, 1: 1, 2: 0, 3: 0, 4: 2, 5: 10, 6: 4, 7: 40, 8: 92}
	for n := 0; n <= 8; n++ {
		first := normalizeQueens(solveNQueens(n))
		second := normalizeQueens(solveNQueensBit(n))
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("n=%d: solveNQueens 与 solveNQueensBit 结果不同", n)
		}
		if len(first) != expected[n] {
			t.Fatalf("n=%d: 解数 = %d, want %d", n, len(first), expected[n])
		}
		seen := make(map[string]struct{}, len(first))
		for _, board := range first {
			key := strings.Join(board, "\n")
			if _, ok := seen[key]; ok {
				t.Fatalf("n=%d: 解重复 %q", n, board)
			}
			seen[key] = struct{}{}
			if !validQueensBoard(board, n) {
				t.Fatalf("n=%d: 非法棋盘 %q", n, board)
			}
		}
	}
}
