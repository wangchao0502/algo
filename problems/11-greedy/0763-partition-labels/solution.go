package lc0763

import "sort"

// partitionLabels 先记录每个字符最后出现的位置。
// 从左到右扫描，当前片段的右边界 end 是所有已扫描字符最后出现位置的最大值；
// 当 i 追上 end 时，说明当前片段里没有字符会出现在后面，可以立即切分。
func partitionLabels(s string) []int {
	runes := []rune(s)
	last := make(map[rune]int, len(runes))
	for i, r := range runes {
		last[r] = i
	}
	parts := make([]int, 0)
	start, end := 0, 0
	for i, r := range runes {
		if last[r] > end {
			end = last[r]
		}
		if i == end {
			parts = append(parts, end-start+1)
			start = i + 1
		}
	}
	return parts
}

// partitionLabelsMerge 把每个字符的出现范围看成区间 [首次出现, 最后出现]，
// 按左端点排序后合并相交区间，合并后每个区间的长度就是一个片段长度。
func partitionLabelsMerge(s string) []int {
	runes := []rune(s)
	if len(runes) == 0 {
		return []int{}
	}
	first := make(map[rune]int, len(runes))
	last := make(map[rune]int, len(runes))
	for i, r := range runes {
		if _, ok := first[r]; !ok {
			first[r] = i
		}
		last[r] = i
	}
	intervals := make([][2]int, 0, len(first))
	for r, l := range first {
		intervals = append(intervals, [2]int{l, last[r]})
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	merged := make([][2]int, 0, len(intervals))
	for _, iv := range intervals {
		if len(merged) == 0 || iv[0] > merged[len(merged)-1][1] {
			merged = append(merged, iv)
			continue
		}
		if iv[1] > merged[len(merged)-1][1] {
			merged[len(merged)-1][1] = iv[1]
		}
	}
	parts := make([]int, len(merged))
	for i, iv := range merged {
		parts[i] = iv[1] - iv[0] + 1
	}
	return parts
}
