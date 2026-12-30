// LeetCode 209. 长度最小的子数组
package lc0209

import "sort"

// minSubArrayLen 滑动窗口：元素全为正数，右扩左缩都只会让窗口和单调变化。
func minSubArrayLen(target int, nums []int) int {
	if target <= 0 {
		return 0
	}
	best, sum, left := len(nums)+1, 0, 0
	for right, v := range nums {
		sum += v
		for sum >= target {
			if right-left+1 < best {
				best = right - left + 1
			}
			sum -= nums[left]
			left++
		}
	}
	if best == len(nums)+1 {
		return 0
	}
	return best
}

// minSubArrayLenPrefixBinary 前缀和 + 二分：固定右端点，在前缀和里找满足条件的最大左端点。
func minSubArrayLenPrefixBinary(target int, nums []int) int {
	if target <= 0 {
		return 0
	}
	n := len(nums)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}
	best := n + 1
	for right := 1; right <= n; right++ {
		// 需要 prefix[right]-prefix[j] >= target，即 prefix[j] <= prefix[right]-target。
		// 前缀和严格递增，满足条件的最大 j 就是第一个“大于阈值”的位置减一。
		want := prefix[right] - target
		upper := sort.Search(right, func(i int) bool { return prefix[i] > want })
		j := upper - 1
		if j >= 0 && right-j < best {
			best = right - j
		}
	}
	if best == n+1 {
		return 0
	}
	return best
}
