// LeetCode 76. 最小覆盖子串
package lc0076

// minWindow 用数组计数 + 窗口内“已满足所需次数的字符种类数”（formed）维护可变窗口。
func minWindow(s, t string) string {
	if len(t) == 0 || len(t) > len(s) {
		return ""
	}
	var need [128]int
	required := 0
	for i := range t {
		if need[t[i]] == 0 {
			required++
		}
		need[t[i]]++
	}
	var window [128]int
	formed, left := 0, 0
	bestStart, bestLen := 0, len(s)+1
	for right := range s {
		c := s[right]
		window[c]++
		if need[c] > 0 && window[c] == need[c] {
			formed++
		}
		for formed == required {
			if right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			lc := s[left]
			if need[lc] > 0 && window[lc] == need[lc] {
				formed--
			}
			window[lc]--
			left++
		}
	}
	if bestLen == len(s)+1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}

// minWindowHashMap 用哈希表记录需求与窗口计数，是同一窗口骨架的另一种写法。
func minWindowHashMap(s, t string) string {
	if len(t) == 0 || len(t) > len(s) {
		return ""
	}
	need := make(map[byte]int, len(t))
	for i := range t {
		need[t[i]]++
	}
	window := make(map[byte]int, len(need))
	matched, required := 0, len(need)
	left := 0
	bestStart, bestLen := 0, len(s)+1
	for right := range s {
		c := s[right]
		if need[c] > 0 {
			window[c]++
			if window[c] == need[c] {
				matched++
			}
		}
		for matched == required {
			if right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			lc := s[left]
			if need[lc] > 0 {
				if window[lc] == need[lc] {
					matched--
				}
				window[lc]--
			}
			left++
		}
	}
	if bestLen == len(s)+1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
