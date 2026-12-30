package lc0035

// searchInsert 返回 target 在升序数组中的下标；若不存在，返回它保持有序时应插入的位置。
// 采用闭区间 [lo, hi]：若循环中没有命中，结束时 lo 恰好是第一个大于 target 的下标。
func searchInsert(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// searchInsertLeftClosedRightOpen 把问题看成 lower_bound：
// 求第一个满足 nums[i] >= target 的下标。在 [lo, hi) 上二分，结束后 lo == hi 即答案。
func searchInsertLeftClosedRightOpen(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// searchInsertRecursive 是闭区间写的递归版本。找不到时返回 lo，即插入位置。
func searchInsertRecursive(nums []int, target int) int {
	var rec func(lo, hi int) int
	rec = func(lo, hi int) int {
		if lo > hi {
			return lo
		}
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			return rec(mid+1, hi)
		}
		return rec(lo, mid-1)
	}
	return rec(0, len(nums)-1)
}
