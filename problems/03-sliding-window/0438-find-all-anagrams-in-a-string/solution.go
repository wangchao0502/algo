// LeetCode 438. 找到字符串中所有字母异位词
package lc0438

// findAnagrams 定长窗口 + 计数数组：matched 记录计数与目标完全一致的字母个数。
func findAnagrams(s, p string) []int {
	result := []int{}
	if len(p) == 0 || len(p) > len(s) {
		return result
	}
	var target, window [26]int
	for i := range p {
		target[p[i]-'a']++
	}
	matched := 0
	for c := 0; c < 26; c++ {
		if target[c] == 0 {
			matched++
		}
	}
	for i := range s {
		in := s[i] - 'a'
		if window[in] == target[in] {
			matched--
		}
		window[in]++
		if window[in] == target[in] {
			matched++
		}
		if i >= len(p) {
			out := s[i-len(p)] - 'a'
			if window[out] == target[out] {
				matched--
			}
			window[out]--
			if window[out] == target[out] {
				matched++
			}
		}
		if i >= len(p)-1 && matched == 26 {
			result = append(result, i-len(p)+1)
		}
	}
	return result
}

// findAnagramsHash 定长窗口 + 哈希表，每一步直接把窗口表与目标表逐项比较。
func findAnagramsHash(s, p string) []int {
	result := []int{}
	if len(p) == 0 || len(p) > len(s) {
		return result
	}
	need := make(map[byte]int, len(p))
	for i := range p {
		need[p[i]]++
	}
	window := make(map[byte]int, len(need))
	for i := range s {
		window[s[i]]++
		if i >= len(p) {
			out := s[i-len(p)]
			window[out]--
			if window[out] == 0 {
				delete(window, out)
			}
		}
		if i >= len(p)-1 && sameCounts(window, need) {
			result = append(result, i-len(p)+1)
		}
	}
	return result
}

func sameCounts(a, b map[byte]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}
