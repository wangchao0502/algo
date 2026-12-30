package practice

import (
	"math/rand"
	"reflect"
	"testing"
)

func boardFromStrings(rows []string) [][]byte {
	board := make([][]byte, len(rows))
	for i, row := range rows {
		board[i] = make([]byte, len(row))
		copy(board[i], row)
	}
	return board
}

func cloneBoard(board [][]byte) [][]byte {
	out := make([][]byte, len(board))
	for i, row := range board {
		out[i] = make([]byte, len(row))
		copy(out[i], row)
	}
	return out
}

func TestExist(t *testing.T) {
	classic := []string{"ABCE", "SFCS", "ADEE"}
	tests := []struct {
		name  string
		board []string
		word  string
		want  bool
	}{
		{"空棋盘", nil, "A", false},
		{"空行棋盘", []string{""}, "A", false},
		{"空单词", []string{"A"}, "", false},
		{"单格匹配", []string{"A"}, "A", true},
		{"单格不能重复使用", []string{"A"}, "AA", false},
		{"经典_ABCCED", classic, "ABCCED", true},
		{"经典_SEE", classic, "SEE", true},
		{"经典_ABCB", classic, "ABCB", false},
		{"经典_前缀匹配但多一位", classic, "ABCCEDX", false},
		{"重复字母需要回溯", []string{"AA", "AB"}, "AAA", true},
		{"重复字母但数量不足", []string{"AA", "AB"}, "AAAA", false},
		{"单行连续匹配", []string{"AA"}, "AA", true},
		{"单行长度不足", []string{"AA"}, "AAA", false},
		{"一次错误转向后成功", []string{"AB", "CD"}, "ABDC", true},
		{"不可达字符", []string{"AB", "CD"}, "ABCD", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := boardFromStrings(tt.board)
			board := cloneBoard(original)
			got := exist(board, tt.word)
			if got != tt.want {
				t.Fatalf("exist(%v, %q) = %t, want %t", tt.board, tt.word, got, tt.want)
			}
			if !reflect.DeepEqual(board, original) {
				t.Fatalf("exist(%v, %q) 返回后棋盘被修改为 %v", tt.board, tt.word, board)
			}
		})
	}
}

// bruteExist 用独立的 visited 矩阵标记路径，作为对拍参照，不修改原棋盘。
func bruteExist(board [][]byte, word string) bool {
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

// TestExistRandomized 用固定种子生成小写字母棋盘与单词，与独立 visited 实现比较并校验棋盘不被破坏。
func TestExistRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	letters := []byte{'A', 'B', 'C'}
	wordLetters := []byte{'A', 'B', 'C', 'D'}
	for iteration := range 500 {
		rows := 1 + rng.Intn(3)
		cols := 1 + rng.Intn(3)
		original := make([][]byte, rows)
		for r := range original {
			original[r] = make([]byte, cols)
			for c := range original[r] {
				original[r][c] = letters[rng.Intn(len(letters))]
			}
		}
		word := make([]byte, 1+rng.Intn(5))
		for i := range word {
			// 单词字母表比棋盘多一个字符 D，使部分单词必然无解。
			word[i] = wordLetters[rng.Intn(len(wordLetters))]
		}
		want := bruteExist(cloneBoard(original), string(word))
		board := cloneBoard(original)
		got := exist(board, string(word))
		if got != want {
			t.Fatalf("iteration=%d board=%q word=%q: exist = %t, want %t", iteration, original, word, got, want)
		}
		if !reflect.DeepEqual(board, original) {
			t.Fatalf("iteration=%d exist(%q, %q) 返回后棋盘被修改为 %q", iteration, original, word, board)
		}
	}
}
