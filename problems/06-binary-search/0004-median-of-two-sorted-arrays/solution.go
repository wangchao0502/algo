package lc0004

// findMedianSortedArrays 在较短数组上二分切分点，使左右两部分元素个数相等（或左多一个），
// 且左边所有元素不大于右边所有元素，从而直接得到中位数。
// 时间复杂度 O(log(min(m, n)))，空间复杂度 O(1)。
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	total := m + n
	if total == 0 {
		return 0
	}
	half := (total + 1) / 2 // 左半部分应有的元素个数
	lo, hi := 0, m
	for lo <= hi {
		i := lo + (hi-lo)/2 // nums1 的左半部分取 i 个
		j := half - i       // nums2 的左半部分取 j 个
		// 切分过大：nums1 左边最大的元素大于 nums2 右边最小的元素，i 需要减小。
		if i > 0 && j < n && nums1[i-1] > nums2[j] {
			hi = i - 1
			continue
		}
		// 切分过小：nums2 左边最大的元素大于 nums1 右边最小的元素，i 需要增大。
		if j > 0 && i < m && nums2[j-1] > nums1[i] {
			lo = i + 1
			continue
		}
		// 合法切分：左半部分至少有一个元素（half >= 1）。
		var maxLeft int
		switch {
		case i == 0:
			maxLeft = nums2[j-1]
		case j == 0:
			maxLeft = nums1[i-1]
		case nums1[i-1] > nums2[j-1]:
			maxLeft = nums1[i-1]
		default:
			maxLeft = nums2[j-1]
		}
		if total%2 == 1 {
			return float64(maxLeft)
		}
		var minRight int
		switch {
		case i == m:
			minRight = nums2[j]
		case j == n:
			minRight = nums1[i]
		case nums1[i] < nums2[j]:
			minRight = nums1[i]
		default:
			minRight = nums2[j]
		}
		return (float64(maxLeft) + float64(minRight)) / 2
	}
	return 0 // 合法切分必然存在，循环一定在内部返回。
}

// findMedianSortedArraysKth 把中位数转化为「求第 k 小」：
// 总长度为奇数时取第 total/2+1 小；为偶数时取第 total/2 小与第 total/2+1 小的平均值。
// 时间 O(log(m+n))，递归栈空间 O(log(m+n))。
func findMedianSortedArraysKth(nums1 []int, nums2 []int) float64 {
	total := len(nums1) + len(nums2)
	if total == 0 {
		return 0
	}
	if total%2 == 1 {
		return float64(kthSmallest(nums1, nums2, total/2+1))
	}
	return (float64(kthSmallest(nums1, nums2, total/2)) + float64(kthSmallest(nums1, nums2, total/2+1))) / 2
}

// kthSmallest 返回两个升序数组中第 k 小的数，k 从 1 开始。
// 每次比较两个数组第 k/2 个元素，较小一侧的前 k/2 个元素可以整体排除。
func kthSmallest(nums1, nums2 []int, k int) int {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	if len(nums1) == 0 {
		return nums2[k-1]
	}
	if k == 1 {
		if nums1[0] < nums2[0] {
			return nums1[0]
		}
		return nums2[0]
	}
	i := k / 2
	if i > len(nums1) {
		i = len(nums1)
	}
	j := k / 2
	if j > len(nums2) {
		j = len(nums2)
	}
	if nums1[i-1] <= nums2[j-1] {
		// nums1 的前 i 个元素都小于等于 nums2[j-1]，不可能是第 k 小，安全排除。
		return kthSmallest(nums1[i:], nums2, k-i)
	}
	return kthSmallest(nums1, nums2[j:], k-j)
}

// findMedianSortedArraysMerge 用双指针按序合并，只取到中位数所在的位置。
// 仅用于对照教学：时间 O(m+n)，空间 O(1)，不是面试首选。
func findMedianSortedArraysMerge(nums1, nums2 []int) float64 {
	total := len(nums1) + len(nums2)
	if total == 0 {
		return 0
	}
	need := (total + 1) / 2 // 从左半部分依次取出的元素个数
	i, j := 0, 0
	cur := 0
	for count := 0; count < need; count++ {
		if i < len(nums1) && (j >= len(nums2) || nums1[i] <= nums2[j]) {
			cur = nums1[i]
			i++
		} else {
			cur = nums2[j]
			j++
		}
	}
	if total%2 == 1 {
		return float64(cur)
	}
	next := 0
	if i < len(nums1) && (j >= len(nums2) || nums1[i] <= nums2[j]) {
		next = nums1[i]
	} else {
		next = nums2[j]
	}
	return (float64(cur) + float64(next)) / 2
}
