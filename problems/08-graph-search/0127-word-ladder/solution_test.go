package lc0127

import (
	"math/rand"
	"testing"
)

func TestLadderLength(t *testing.T) {
	tests := []struct {
		name      string
		beginWord string
		endWord   string
		wordList  []string
		want      int
	}{
		{"经典样例", "hit", "cog", []string{"hot", "dot", "dog", "lot", "log", "cog"}, 5},
		{"终点不在词表", "hit", "cog", []string{"hot", "dot", "dog", "lot", "log"}, 0},
		{"终点孤立", "abc", "xyz", []string{"abc", "abd", "xyz"}, 0},
		{"起点终点无法一步转换", "hot", "dog", []string{"hot", "dog"}, 0},
		{"直接相邻", "hit", "hot", []string{"hot"}, 2},
		{"最短路径需要多层", "abc", "xyz", []string{"abd", "add", "xdd", "xyd", "xyz"}, 6},
		{"空词表", "a", "b", nil, 0},
		{"起点终点相同", "abc", "abc", []string{"abc"}, 1},
		{"起点终点相同且不在词表", "abc", "abc", nil, 1},
	}
	impls := []struct {
		name string
		fn   func(string, string, []string) int
	}{
		{"ladderLength", ladderLength},
		{"ladderLengthBidirectional", ladderLengthBidirectional},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				wordList := append([]string(nil), tt.wordList...)
				got := impl.fn(tt.beginWord, tt.endWord, wordList)
				if got != tt.want {
					t.Fatalf("%s(%q, %q, %v) = %d, want %d", impl.name, tt.beginWord, tt.endWord, tt.wordList, got, tt.want)
				}
			})
		}
	}
}

// TestLadderLengthRandomized 用固定种子生成小规模单词图，差分比较单向与双向 BFS。
func TestLadderLengthRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	allWords := make([]string, 0, 27)
	for a := byte('a'); a <= 'c'; a++ {
		for b := byte('a'); b <= 'c'; b++ {
			for c := byte('a'); c <= 'c'; c++ {
				allWords = append(allWords, string([]byte{a, b, c}))
			}
		}
	}
	for iteration := 0; iteration < 500; iteration++ {
		wordList := make([]string, 0, len(allWords))
		for _, word := range allWords {
			if rng.Intn(2) == 0 {
				wordList = append(wordList, word)
			}
		}
		beginWord := allWords[rng.Intn(len(allWords))]
		endWord := allWords[rng.Intn(len(allWords))]
		if iteration%10 == 0 {
			endWord = beginWord
		}
		if rng.Intn(2) == 0 {
			// 起点有时也在词表中，用于覆盖起点回访与重复词的处理。
			wordList = append(wordList, beginWord)
		}
		want := ladderLength(beginWord, endWord, wordList)
		if got := ladderLengthBidirectional(beginWord, endWord, wordList); got != want {
			t.Fatalf("begin=%q end=%q wordList=%v: bidirectional = %d, single = %d", beginWord, endWord, wordList, got, want)
		}
	}
}
