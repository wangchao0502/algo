package lc0051

import (
	"math/bits"
	"strings"
)

// solveNQueens 用布尔数组记录列与两条对角线的占用情况，逐行回溯。
func solveNQueens(n int) [][]string {
	if n <= 0 {
		return [][]string{}
	}
	result := make([][]string, 0)
	cols := make([]bool, n)
	diag1 := make([]bool, 2*n-1) // 主对角线，row-col 为常数
	diag2 := make([]bool, 2*n-1) // 副对角线，row+col 为常数
	board := make([][]byte, n)
	for row := range board {
		board[row] = []byte(strings.Repeat(".", n))
	}
	var dfs func(row int)
	dfs = func(row int) {
		if row == n {
			solution := make([]string, n)
			for i := range board {
				solution[i] = string(board[i])
			}
			result = append(result, solution)
			return
		}
		for col := range cols {
			d1, d2 := row-col+n-1, row+col
			if cols[col] || diag1[d1] || diag2[d2] {
				continue
			}
			cols[col], diag1[d1], diag2[d2] = true, true, true
			board[row][col] = 'Q'
			dfs(row + 1)
			board[row][col] = '.'
			cols[col], diag1[d1], diag2[d2] = false, false, false
		}
	}
	dfs(0)
	return result
}

// solveNQueensBit 用位掩码记录列与两条对角线的占用情况，逐行回溯。
func solveNQueensBit(n int) [][]string {
	if n <= 0 {
		return [][]string{}
	}
	result := make([][]string, 0)
	board := make([][]byte, n)
	for row := range board {
		board[row] = []byte(strings.Repeat(".", n))
	}
	full := (1 << n) - 1
	var dfs func(row, cols, diag1, diag2 int)
	dfs = func(row, cols, diag1, diag2 int) {
		if row == n {
			solution := make([]string, n)
			for i := range board {
				solution[i] = string(board[i])
			}
			result = append(result, solution)
			return
		}
		available := full & ^(cols | diag1 | diag2)
		for available != 0 {
			bit := available & -available
			available -= bit
			col := bits.TrailingZeros(uint(bit))
			board[row][col] = 'Q'
			dfs(row+1, cols|bit, (diag1|bit)<<1, (diag2|bit)>>1)
			board[row][col] = '.'
		}
	}
	dfs(0, 0, 0, 0)
	return result
}
