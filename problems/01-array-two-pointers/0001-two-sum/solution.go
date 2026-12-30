// Package lc0001 提供两数之和的多种实现。
package lc0001

// twoSum 一次遍历哈希表：在扫描过程中先查补数，再把当前值与其下标写入表。
// 先查后写保证同一个元素不会被使用两次。题目保证至多一组答案；无解时返回 nil。
func twoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, v := range nums {
		if j, ok := seen[target-v]; ok {
			return []int{j, i}
		}
		seen[v] = i
	}
	return nil
}

// twoSumBruteForce 枚举所有下标对 (i, j)，其中 j > i，返回第一组满足条件的下标。
func twoSumBruteForce(nums []int, target int) []int {
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}
