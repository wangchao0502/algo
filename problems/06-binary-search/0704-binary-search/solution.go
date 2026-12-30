package lc0704

// search 在严格递增数组 nums 中查找 target，使用闭区间 [lo, hi]。
func search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

// searchLeftClosedRightOpen 使用左闭右开区间 [lo, hi) 完成同样的查找。
// 循环结束时 lo == hi，区间为空，说明 target 不存在。
func searchLeftClosedRightOpen(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return -1
}

// searchRecursive 是闭区间二分的递归写法：mid 命中即返回，否则只进入可能包含 target 的一侧。
func searchRecursive(nums []int, target int) int {
	var rec func(lo, hi int) int
	rec = func(lo, hi int) int {
		if lo > hi {
			return -1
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
