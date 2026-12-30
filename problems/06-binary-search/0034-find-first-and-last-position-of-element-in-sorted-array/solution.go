package lc0034

// searchRange 用两次独立二分分别求出第一个和最后一个等于 target 的位置。
// lowerBound 找第一个 >= target 的下标，upperBound 找第一个 > target 的下标。
func searchRange(nums []int, target int) []int {
	left := lowerBound(nums, target)
	if left == len(nums) || nums[left] != target {
		return []int{-1, -1}
	}
	right := upperBound(nums, target) - 1
	return []int{left, right}
}

// lowerBound 返回有序数组中第一个满足 nums[i] >= target 的下标；不存在时返回 len(nums)。
func lowerBound(nums []int, target int) int {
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

// upperBound 返回有序数组中第一个满足 nums[i] > target 的下标；不存在时返回 len(nums)。
func upperBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] <= target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// searchRangeExpand 先用一次二分找到任意一个 target，再向左右线性扩展。
// 当 target 出现 k 次时，时间复杂度为 O(log n + k)，最坏为 O(n)。
func searchRangeExpand(nums []int, target int) []int {
	lo, hi := 0, len(nums)-1
	hit := -1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			hit = mid
			break
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if hit == -1 {
		return []int{-1, -1}
	}
	left, right := hit, hit
	for left > 0 && nums[left-1] == target {
		left--
	}
	for right+1 < len(nums) && nums[right+1] == target {
		right++
	}
	return []int{left, right}
}
