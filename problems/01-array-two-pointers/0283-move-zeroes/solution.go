// Package lc0283 提供移动零的多种原地实现。
package lc0283

// moveZeroes 快慢双指针：慢指针 write 指向下一个非零元素的落位，快指针扫描原数组。
// 第一遍按原顺序写入所有非零元素，第二遍把尾部补零。
// 非零元素之间的相对顺序保持不变，且每个位置至多被写一次。
func moveZeroes(nums []int) {
	write := 0
	for fast := range nums {
		if nums[fast] != 0 {
			nums[write] = nums[fast]
			write++
		}
	}
	for write < len(nums) {
		nums[write] = 0
		write++
	}
}

// moveZeroesSwap 同样维护“已处理区间”，但遇到非零元素时与 write 处交换。
// 由于 fast 之前未处理位置上的零不会被提前移动，非零元素的相对顺序仍然保持。
func moveZeroesSwap(nums []int) {
	write := 0
	for fast := range nums {
		if nums[fast] != 0 {
			nums[write], nums[fast] = nums[fast], nums[write]
			write++
		}
	}
}
