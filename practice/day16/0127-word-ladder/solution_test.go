package practice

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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wordList := append([]string(nil), tt.wordList...)
			got := ladderLength(tt.beginWord, tt.endWord, wordList)
			if got != tt.want {
				t.Fatalf("ladderLength(%q, %q, %v) = %d, want %d", tt.beginWord, tt.endWord, tt.wordList, got, tt.want)
			}
		})
	}
}

// bruteLadderLength 直接在词表上逐词比较并做 BFS，作为对拍参照。
func bruteLadderLength(beginWord, endWord string, wordList []string) int {
	if beginWord == endWord {
		return 1
	}
	reachesEnd := false
	for _, word := range wordList {
		if word == endWord {
			reachesEnd = true
			break
		}
	}
	if !reachesEnd {
		return 0
	}
	type state struct {
		word  string
		steps int
	}
	visited := map[string]bool{beginWord: true}
	queue := []state{{beginWord, 1}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range wordList {
			if visited[next] || len(next) != len(current.word) {
				continue
			}
			differences := 0
			for i := 0; i < len(current.word); i++ {
				if current.word[i] != next[i] {
					differences++
					if differences > 1 {
						break
					}
				}
			}
			if differences != 1 {
				continue
			}
			if next == endWord {
				return current.steps + 1
			}
			visited[next] = true
			queue = append(queue, state{next, current.steps + 1})
		}
	}
	return 0
}

// TestLadderLengthRandomized 用固定种子生成小规模单词图，与暴力 BFS 对拍。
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
	for iteration := range 500 {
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
		want := bruteLadderLength(beginWord, endWord, wordList)
		got := ladderLength(beginWord, endWord, append([]string(nil), wordList...))
		if got != want {
			t.Fatalf("iteration=%d begin=%q end=%q wordList=%v: ladderLength = %d, want %d", iteration, beginWord, endWord, wordList, got, want)
		}
	}
}
