// LeetCode 3. 无重复字符的最长子串
package lc0003

// lengthOfLongestSubstring 用“字符最后出现位置”数组维护滑动窗口。
// 左边界只会向右移动：遇到重复字符时，左边界跳到该字符上次出现位置的下一位。
func lengthOfLongestSubstring(s string) int {
	var last [256]int
	for i := range last {
		last[i] = -1
	}
	best, left := 0, 0
	for right := range s {
		c := s[right]
		if last[c] >= left {
			left = last[c] + 1
		}
		last[c] = right
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}

// lengthOfLongestSubstringWindow 用频次表显式收缩左边界，是更通用的“变长窗口”模板。
func lengthOfLongestSubstringWindow(s string) int {
	var freq [256]int
	best, left := 0, 0
	for right := range s {
		c := s[right]
		freq[c]++
		for freq[c] > 1 {
			freq[s[left]]--
			left++
		}
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}
