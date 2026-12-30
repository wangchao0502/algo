// LeetCode 239. 滑动窗口最大值
package lc0239

import "container/heap"

// maxSlidingWindow 单调双端队列存下标：队首始终是当前窗口最大值的下标。
func maxSlidingWindow(nums []int, k int) []int {
	n := len(nums)
	if n == 0 || k <= 0 || k > n {
		return nil
	}
	result := make([]int, 0, n-k+1)
	q := make([]int, 0, n) // 存下标，head 之前的元素视为已出队
	head := 0
	for i, v := range nums {
		// 队尾比当前值小的下标不可能再成为最大值，直接淘汰。
		for len(q) > head && nums[q[len(q)-1]] <= v {
			q = q[:len(q)-1]
		}
		q = append(q, i)
		// 队首滑出窗口就出队。
		for q[head] <= i-k {
			head++
		}
		if i >= k-1 {
			result = append(result, nums[q[head]])
		}
	}
	return result
}

// maxHeapItem 是最大堆的元素：按值排序，同时携带下标用于判断是否过期。
type maxHeapItem struct {
	value int
	index int
}

type maxHeap []maxHeapItem

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i].value > h[j].value }
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(maxHeapItem))
}

func (h *maxHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// maxSlidingWindowHeap 用最大堆 + 懒删除：堆顶若已滑出窗口就弹出，直到堆顶属于当前窗口。
func maxSlidingWindowHeap(nums []int, k int) []int {
	n := len(nums)
	if n == 0 || k <= 0 || k > n {
		return nil
	}
	result := make([]int, 0, n-k+1)
	h := &maxHeap{}
	heap.Init(h)
	for i, v := range nums {
		heap.Push(h, maxHeapItem{value: v, index: i})
		for (*h)[0].index <= i-k {
			heap.Pop(h)
		}
		if i >= k-1 {
			result = append(result, (*h)[0].value)
		}
	}
	return result
}
