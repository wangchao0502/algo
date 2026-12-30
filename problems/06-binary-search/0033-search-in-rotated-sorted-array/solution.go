package lc0033

// search 在旋转后的严格递增数组中查找 target。
// 每次取 mid 后，[lo, mid] 与 [mid, hi] 中至少有一段严格递增；
// 先判断哪一段有序，再检查 target 是否落在该段内，从而稳定排除一半。
func search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[lo] <= nums[mid] {
			// 左半段 [lo, mid] 递增。
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			// 右半段 [mid, hi] 递增（nums[mid] 已检查过）。
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1
}

// searchFindPivot 先二分找到旋转点（最小值下标），再在目标所在的有序段上做一次普通二分。
func searchFindPivot(nums []int, target int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}
	pivot := findMinIndex(nums)
	// 旋转点及其右侧整体递增，且所有元素都小于左侧；先判断 target 是否在这一段。
	if target >= nums[pivot] && target <= nums[n-1] {
		return searchRangeInSorted(nums, pivot, n-1, target)
	}
	return searchRangeInSorted(nums, 0, pivot-1, target)
}

// findMinIndex 返回严格递增数组旋转后最小值所在的下标；未旋转时返回 0。
func findMinIndex(nums []int) int {
	lo, hi := 0, len(nums)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			// mid 落在左侧较大的一段，最小值一定在 mid 右边。
			lo = mid + 1
		} else {
			// mid 落在右侧较小的一段（或数组未旋转），最小值在 mid 或其左边。
			hi = mid
		}
	}
	return lo
}

// searchRangeInSorted 在升序区间 [lo, hi] 上做标准闭区间二分；lo > hi 时立即返回 -1。
func searchRangeInSorted(nums []int, lo, hi, target int) int {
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
	return -1
}
