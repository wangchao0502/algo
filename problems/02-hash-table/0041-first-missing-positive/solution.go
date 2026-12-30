// Package lc0041 提供缺失的第一个正数的多种实现。
package lc0041

// firstMissingPositive 原地哈希：值 v ∈ [1, n] 应当放在下标 v-1。
// 扫描每个位置，把合法值不断交换到它自己的桶；越界值和重复值不参与交换。
// 循环结束后，第一个 nums[i] != i+1 的位置说明 i+1 没有出现在数组中；
// 若所有位置都满足 nums[i] == i+1，则 1..n 全部出现，答案为 n+1。
func firstMissingPositive(nums []int) int {
	n := len(nums)
	for i := range nums {
		for nums[i] >= 1 && nums[i] <= n && nums[nums[i]-1] != nums[i] {
			nums[i], nums[nums[i]-1] = nums[nums[i]-1], nums[i]
		}
	}
	for i, v := range nums {
		if v != i+1 {
			return i + 1
		}
	}
	return n + 1
}

// firstMissingPositiveHash 用哈希集合记录所有正整数，再从 1 开始找第一个不在集合中的数。
// 不修改输入；时间 O(n) 平均，空间 O(n)。
func firstMissingPositiveHash(nums []int) int {
	n := len(nums)
	present := make(map[int]struct{}, n)
	for _, v := range nums {
		if v > 0 {
			present[v] = struct{}{}
		}
	}
	for candidate := 1; candidate <= n; candidate++ {
		if _, ok := present[candidate]; !ok {
			return candidate
		}
	}
	return n + 1
}
