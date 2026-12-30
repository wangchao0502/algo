// Package lc0128 提供最长连续序列的多种实现。
package lc0128

import "sort"

// longestConsecutive 哈希集合 + 只从区间起点扩展。
// 若 v-1 也在集合中，v 就不是任何连续区间的起点，直接跳过；
// 只有起点才向后数 v+1、v+2……因此每个元素在所有扩展中最多被访问一次。
func longestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, v := range nums {
		set[v] = struct{}{}
	}

	best := 0
	for v := range set {
		if _, ok := set[v-1]; ok {
			continue
		}
		length := 1
		for {
			if _, ok := set[v+length]; !ok {
				break
			}
			length++
		}
		if length > best {
			best = length
		}
	}
	return best
}

// longestConsecutiveSort 排序后线性扫描。先复制输入，避免修改调用方切片。
// 重复值不增加长度，也不打断当前连续段。
func longestConsecutiveSort(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	sorted := append([]int(nil), nums...)
	sort.Ints(sorted)
	best, current := 1, 1
	for i := 1; i < len(sorted); i++ {
		switch {
		case sorted[i] == sorted[i-1]+1:
			current++
			if current > best {
				best = current
			}
		case sorted[i] == sorted[i-1]:
			// 重复值既不计入长度，也不打断当前连续段。
		default:
			current = 1
		}
	}
	return best
}
