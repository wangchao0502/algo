// LeetCode 215. 数组中的第 K 个最大元素
package lc0215

import "container/heap"

// intMinHeap 是小根堆，用于保留最大的 k 个元素。
type intMinHeap []int

func (h intMinHeap) Len() int { return len(h) }

func (h intMinHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h intMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *intMinHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *intMinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// findKthLargest 维护一个大小不超过 k 的小根堆，堆里始终是已扫描元素中
// 最大的 k 个；扫描结束后堆顶就是第 k 大。时间 O(n log k)，空间 O(k)。
func findKthLargest(nums []int, k int) int {
	h := make(intMinHeap, 0, k)
	for _, num := range nums {
		heap.Push(&h, num)
		if h.Len() > k {
			// 弹出堆顶（当前候选中最小的一个），保持堆中只有最大的 k 个。
			heap.Pop(&h)
		}
	}
	return h[0]
}

// findKthLargestQuickSelect 使用三路划分快速选择，平均时间 O(n)，
// 最坏 O(n²)。它会在原地重排 nums；调用方若需要保留原数组，请先复制。
func findKthLargestQuickSelect(nums []int, k int) int {
	// 第 k 大等价于升序排序后下标为 n-k 的元素。
	target := len(nums) - k
	lo, hi := 0, len(nums)-1
	for {
		lt, gt := partition3(nums, lo, hi)
		switch {
		case target < lt:
			hi = lt - 1
		case target > gt:
			lo = gt + 1
		default:
			return nums[lt]
		}
	}
}

// partition3 把 nums[lo..hi] 分成小于、等于、大于 pivot 的三段，
// 返回等于 pivot 的区间 [lt, gt]。三路划分能避免大量重复元素导致退化。
func partition3(nums []int, lo, hi int) (lt, gt int) {
	mid := lo + (hi-lo)/2
	// 取首、中、尾三个数的中位数作为 pivot，降低极端输入退化的概率。
	if nums[mid] < nums[lo] {
		nums[mid], nums[lo] = nums[lo], nums[mid]
	}
	if nums[hi] < nums[lo] {
		nums[hi], nums[lo] = nums[lo], nums[hi]
	}
	if nums[hi] < nums[mid] {
		nums[hi], nums[mid] = nums[mid], nums[hi]
	}
	pivot := nums[mid]

	lt, gt = lo, hi
	i := lo
	for i <= gt {
		switch {
		case nums[i] < pivot:
			nums[lt], nums[i] = nums[i], nums[lt]
			lt++
			i++
		case nums[i] > pivot:
			nums[i], nums[gt] = nums[gt], nums[i]
			gt--
		default:
			i++
		}
	}
	return lt, gt
}
