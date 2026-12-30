package lc0079

// exist 使用原地标记并在回溯时恢复，判断单词是否存在于网格中。
func exist(board [][]byte, word string) bool {
	if len(word) == 0 || len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])
	var dfs func(r, c, index int) bool
	dfs = func(r, c, index int) bool {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[index] {
			return false
		}
		if index == len(word)-1 {
			return true
		}
		original := board[r][c]
		board[r][c] = '#'
		found := dfs(r+1, c, index+1) || dfs(r-1, c, index+1) || dfs(r, c+1, index+1) || dfs(r, c-1, index+1)
		board[r][c] = original
		return found
	}
	for r := range board {
		for c := range board[r] {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}

// existVisited 使用独立的 visited 矩阵，原棋盘保持不变。
func existVisited(board [][]byte, word string) bool {
	if len(word) == 0 || len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])
	visited := make([][]bool, rows)
	for r := range visited {
		visited[r] = make([]bool, cols)
	}
	var dfs func(r, c, index int) bool
	dfs = func(r, c, index int) bool {
		if r < 0 || r >= rows || c < 0 || c >= cols || visited[r][c] || board[r][c] != word[index] {
			return false
		}
		if index == len(word)-1 {
			return true
		}
		visited[r][c] = true
		found := dfs(r+1, c, index+1) || dfs(r-1, c, index+1) || dfs(r, c+1, index+1) || dfs(r, c-1, index+1)
		visited[r][c] = false
		return found
	}
	for r := range board {
		for c := range board[r] {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
