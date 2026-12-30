package lc0127

// ladderLength 从 beginWord 出发做按层 BFS，返回最短转换序列的单词数。
func ladderLength(beginWord string, endWord string, wordList []string) int {
	if beginWord == endWord {
		return 1
	}
	dict := make(map[string]struct{}, len(wordList))
	for _, word := range wordList {
		dict[word] = struct{}{}
	}
	if _, ok := dict[endWord]; !ok {
		return 0
	}
	delete(dict, beginWord)
	queue := []string{beginWord}
	steps := 1
	for len(queue) > 0 {
		steps++
		for size := len(queue); size > 0; size-- {
			word := queue[0]
			queue = queue[1:]
			for i := range word {
				for c := byte('a'); c <= 'z'; c++ {
					if c == word[i] {
						continue
					}
					next := word[:i] + string(c) + word[i+1:]
					if _, ok := dict[next]; !ok {
						continue
					}
					if next == endWord {
						return steps
					}
					delete(dict, next)
					queue = append(queue, next)
				}
			}
		}
	}
	return 0
}

// ladderLengthBidirectional 同时从起点和终点做 BFS，每次扩展较小的一侧。
func ladderLengthBidirectional(beginWord string, endWord string, wordList []string) int {
	if beginWord == endWord {
		return 1
	}
	dict := make(map[string]struct{}, len(wordList))
	for _, word := range wordList {
		dict[word] = struct{}{}
	}
	if _, ok := dict[endWord]; !ok {
		return 0
	}
	delete(dict, beginWord)
	front := map[string]struct{}{beginWord: {}}
	back := map[string]struct{}{endWord: {}}
	steps := 1
	for len(front) > 0 && len(back) > 0 {
		if len(front) > len(back) {
			front, back = back, front
		}
		nextFront := make(map[string]struct{})
		for word := range front {
			for i := range word {
				for c := byte('a'); c <= 'z'; c++ {
					if c == word[i] {
						continue
					}
					next := word[:i] + string(c) + word[i+1:]
					if _, ok := back[next]; ok {
						return steps + 1
					}
					if _, ok := dict[next]; ok {
						nextFront[next] = struct{}{}
						delete(dict, next)
					}
				}
			}
		}
		front = nextFront
		steps++
	}
	return 0
}
