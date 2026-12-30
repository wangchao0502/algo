package lc0435

import "sort"

// eraseOverlapIntervals 按右端点升序排序，每次保留最早结束的区间。
// 结束越早，给后面留下的空间越大；与当前已保留区间重叠的区间必须删除。
// 函数先复制外层切片，不修改调用方传入的区间数组。
func eraseOverlapIntervals(intervals [][]int) int {
	n := len(intervals)
	if n <= 1 {
		return 0
	}
	sorted := make([][]int, n)
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][1] != sorted[j][1] {
			return sorted[i][1] < sorted[j][1]
		}
		return sorted[i][0] < sorted[j][0]
	})
	removed := 0
	end := sorted[0][1]
	for i := 1; i < n; i++ {
		if sorted[i][0] < end {
			removed++ // 与最后一个保留区间重叠
			continue
		}
		end = sorted[i][1]
	}
	return removed
}

// eraseOverlapIntervalsDP 按右端点排序后做 O(n^2) 的区间调度 DP：
// dp[i] 表示以第 i 个区间结尾时最多能保留多少个互不重叠区间。
func eraseOverlapIntervalsDP(intervals [][]int) int {
	n := len(intervals)
	if n <= 1 {
		return 0
	}
	sorted := make([][]int, n)
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][1] != sorted[j][1] {
			return sorted[i][1] < sorted[j][1]
		}
		return sorted[i][0] < sorted[j][0]
	})
	dp := make([]int, n)
	best := 1
	for i := range sorted {
		dp[i] = 1
		for j := 0; j < i; j++ {
			// 排序后 end_j <= end_i，所以所有能接在 i 前面的区间都满足 j < i。
			if sorted[j][1] <= sorted[i][0] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
			}
		}
		if dp[i] > best {
			best = dp[i]
		}
	}
	return n - best
}
