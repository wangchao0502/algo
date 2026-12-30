// Package lc0049 提供字母异位词分组的多种实现。
package lc0049

import (
	"sort"
	"strconv"
	"strings"
)

// groupAnagrams 用排序后的字符串作键：互为字母异位词的字符串排序后一定完全相同。
// 返回的组内顺序和组间顺序取决于 map 遍历与输入顺序，调用方不应依赖。
func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string, len(strs))
	for _, s := range strs {
		key := sortedKey(s)
		groups[key] = append(groups[key], s)
	}
	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}

// sortedKey 按字节排序构造键；题目保证输入只含小写英文字母。
func sortedKey(s string) string {
	b := []byte(s)
	sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
	return string(b)
}

// groupAnagramsByCount 用 26 个小写字母的出现次数构造键，单次建键为 O(k + 26)。
// 每个计数后面写一个分隔符，避免 [1, 11] 与 [11, 1] 拼出同一个字符串。
func groupAnagramsByCount(strs []string) [][]string {
	groups := make(map[string][]string, len(strs))
	for _, s := range strs {
		var counts [26]int
		for i := range s {
			counts[s[i]-'a']++
		}
		var b strings.Builder
		for _, c := range counts {
			b.WriteString(strconv.Itoa(c))
			b.WriteByte(',')
		}
		key := b.String()
		groups[key] = append(groups[key], s)
	}
	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}
