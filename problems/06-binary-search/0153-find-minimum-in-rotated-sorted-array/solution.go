package lc0153

// findMin 通过比较 nums[mid] 与右端点 nums[hi] 判断最小值在哪一侧。
// 数组元素互不相同，所以循环中 nums[mid] 与 nums[hi] 不会相等。
func findMin(nums []int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}
	lo, hi := 0, n-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			// mid 在左侧较大的一段，最小值在 mid 右边。
			lo = mid + 1
		} else {
			// nums[mid] < nums[hi]：右半段递增，最小值在 mid 或它左边。
			hi = mid
		}
	}
	return nums[lo]
}

// findMinCompareLeft 以固定的首元素 nums[0] 为参照比较 nums[mid]。
// 发生旋转时，首元素之后先是一段不小于 nums[0] 的「大值」，再是一段小于 nums[0] 的「小值」，
// 最小值就是第一个小于 nums[0] 的元素；该判断默认数组确实发生了旋转，因此要先单独处理未旋转的情况。
func findMinCompareLeft(nums []int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}
	if nums[0] <= nums[n-1] {
		// 严格递增且首元素不大于尾元素：没有旋转（或只有一个元素），首元素即最小值。
		return nums[0]
	}
	lo, hi := 0, n-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] >= nums[0] {
			// mid 仍落在「大值」区，最小值一定在 mid 右边。
			lo = mid + 1
		} else {
			// mid 落在「小值」区，这已经是该区的最左端，最小值在 mid 或其左边。
			hi = mid
		}
	}
	return nums[lo]
}
