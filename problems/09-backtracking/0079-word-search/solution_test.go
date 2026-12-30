package lc0079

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
	impls := []struct {
		name string
		fn   func([][]byte, string) bool
	}{
		{"exist", exist},
		{"existVisited", existVisited},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				original := boardFromStrings(tt.board)
				board := cloneBoard(original)
				got := impl.fn(board, tt.word)
				if got != tt.want {
					t.Fatalf("%s(%v, %q) = %t, want %t", impl.name, tt.board, tt.word, got, tt.want)
				}
				if !reflect.DeepEqual(board, original) {
					t.Fatalf("%s(%v, %q) 返回后棋盘被修改为 %v", impl.name, tt.board, tt.word, board)
				}
			})
		}
	}
}

// TestExistRandomized 用固定种子生成小写字母棋盘与单词，比较两种实现并校验棋盘不被破坏。
func TestExistRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	letters := []byte{'A', 'B', 'C'}
	for iteration := 0; iteration < 500; iteration++ {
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
			word[i] = []byte{'A', 'B', 'C', 'D'}[rng.Intn(4)]
		}
		first := exist(cloneBoard(original), string(word))
		second := existVisited(cloneBoard(original), string(word))
		if first != second {
			t.Fatalf("board=%q word=%q: exist = %t, existVisited = %t", original, word, first, second)
		}
	}
}
