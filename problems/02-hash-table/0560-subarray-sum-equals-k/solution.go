// Package lc0560 提供和为 K 的子数组的多种实现。
package lc0560

// subarraySum 前缀和 + 哈希计数。
// 记 P[i] 为前 i 个元素之和，则以 i 结尾、和为 k 的子数组个数等于
// 历史前缀和中等于 P[i]-k 的位置个数。初始 {0: 1} 代表空前缀 P[0]。
// 必须先查询 counts[sum-k] 再把当前 sum 的频次加一，否则 k == 0 时
// 会把当前前缀自己算进去，统计到长度为 0 的空子数组。
func subarraySum(nums []int, k int) int {
	counts := map[int]int{0: 1}
	sum, answer := 0, 0
	for _, v := range nums {
		sum += v
		answer += counts[sum-k]
		counts[sum]++
	}
	return answer
}

// subarraySumBruteForce 枚举左端点并向右累加，O(n^2) 时间、O(1) 额外空间。
// 因为元素可能为负数，前缀和并不单调，不能直接用滑动窗口。
func subarraySumBruteForce(nums []int, k int) int {
	answer := 0
	for left := range nums {
		sum := 0
		for right := left; right < len(nums); right++ {
			sum += nums[right]
			if sum == k {
				answer++
			}
		}
	}
	return answer
}
