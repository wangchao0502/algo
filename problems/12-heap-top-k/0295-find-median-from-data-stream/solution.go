// LeetCode 295. 数据流的中位数
package lc0295

import (
	"container/heap"
	"sort"
)

// maxIntHeap 是大根堆，保存较小的一半数字，堆顶是这一半的最大值。
type maxIntHeap []int

func (h maxIntHeap) Len() int { return len(h) }

func (h maxIntHeap) Less(i, j int) bool { return h[i] > h[j] }

func (h maxIntHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *maxIntHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *maxIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// minIntHeap 是小根堆，保存较大的一半数字，堆顶是这一半的最小值。
type minIntHeap []int

func (h minIntHeap) Len() int { return len(h) }

func (h minIntHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h minIntHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minIntHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *minIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// MedianFinder 用对顶堆维护数据流的中位数。
// 不变量：lower 中所有元素 <= upper 中所有元素，且
// lower.Len() == upper.Len() 或 lower.Len() == upper.Len()+1。
type MedianFinder struct {
	lower maxIntHeap // 较小的一半
	upper minIntHeap // 较大的一半
}

// Constructor 返回空的数据结构。
func Constructor() MedianFinder {
	return MedianFinder{}
}

// AddNum 把新数字放入对应的一半，再用一次移动恢复大小约束。
func (mf *MedianFinder) AddNum(num int) {
	if mf.lower.Len() == 0 || num <= mf.lower[0] {
		heap.Push(&mf.lower, num)
	} else {
		heap.Push(&mf.upper, num)
	}

	if mf.lower.Len() > mf.upper.Len()+1 {
		heap.Push(&mf.upper, heap.Pop(&mf.lower))
	} else if mf.lower.Len() < mf.upper.Len() {
		heap.Push(&mf.lower, heap.Pop(&mf.upper))
	}
}

// FindMedian 在元素个数为奇数时返回 lower 堆顶，偶数时返回两个堆顶的平均值。
func (mf *MedianFinder) FindMedian() float64 {
	if mf.lower.Len() > mf.upper.Len() {
		return float64(mf.lower[0])
	}
	// 先转成 float64 再相加，避免两个接近 MaxInt 的 int 相加溢出。
	return (float64(mf.lower[0]) + float64(mf.upper[0])) / 2
}

// SortedMedianFinder 是第二种实现：始终维护一个升序切片。
type SortedMedianFinder struct {
	nums []int
}

// ConstructorSorted 返回空的有序切片实现。
func ConstructorSorted() SortedMedianFinder {
	return SortedMedianFinder{}
}

// AddNum 用二分找到插入位置，再整体后移。移位是 O(n) 的主要来源。
func (mf *SortedMedianFinder) AddNum(num int) {
	i := sort.SearchInts(mf.nums, num)
	mf.nums = append(mf.nums, 0)
	copy(mf.nums[i+1:], mf.nums[i:])
	mf.nums[i] = num
}

// FindMedian 直接从有序切片中间取值，时间为 O(1)。
func (mf *SortedMedianFinder) FindMedian() float64 {
	n := len(mf.nums)
	if n%2 == 1 {
		return float64(mf.nums[n/2])
	}
	return (float64(mf.nums[n/2-1]) + float64(mf.nums[n/2])) / 2
}
