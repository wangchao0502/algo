package lc0300

import "sort"

// lengthOfLIS 用 O(n^2) 的 DP：dp[i] 表示以 nums[i] 结尾的最长严格递增子序列长度。
func lengthOfLIS(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	dp := make([]int, n)
	best := 1
	for i := range nums {
		dp[i] = 1
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
			}
		}
		if dp[i] > best {
			best = dp[i]
		}
	}
	return best
}

// lengthOfLISBinarySearch 维护 tails：tails[k] 是长度为 k+1 的递增子序列的最小结尾。
// 对每个 x 找到第一个 >= x 的位置并替换，严格递增用 lower_bound，相等元素不会拉长序列。
func lengthOfLISBinarySearch(nums []int) int {
	tails := make([]int, 0, len(nums))
	for _, x := range nums {
		pos := sort.SearchInts(tails, x)
		if pos == len(tails) {
			tails = append(tails, x)
		} else {
			tails[pos] = x
		}
	}
	return len(tails)
}
