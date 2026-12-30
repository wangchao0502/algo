// LeetCode 347. 前 K 个高频元素
package lc0347

import "container/heap"

// freqEntry 是"值 + 出现次数"的堆元素。
type freqEntry struct {
	val  int
	freq int
}

// freqMinHeap 按频率为第一关键字的小根堆：频率越低越接近堆顶；
// 频率相同时值越大越接近堆顶，这样超出容量时优先淘汰值较大的元素，
// 使结果确定（题目本身允许并列时返回任意一个合法集合）。
type freqMinHeap []freqEntry

func (h freqMinHeap) Len() int { return len(h) }

func (h freqMinHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq
	}
	return h[i].val > h[j].val
}

func (h freqMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *freqMinHeap) Push(x any) { *h = append(*h, x.(freqEntry)) }

func (h *freqMinHeap) Pop() any {
	old := *h
	n := len(old)
	entry := old[n-1]
	*h = old[:n-1]
	return entry
}

// topKFrequent 先用哈希表统计频率，再用大小为 k 的小根堆保留频率最高的 k 个元素。
// 时间 O(n + d log k)，空间 O(d + k)，其中 d 为不同元素个数。
func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))
	for _, num := range nums {
		freq[num]++
	}

	h := make(freqMinHeap, 0, k)
	for val, count := range freq {
		heap.Push(&h, freqEntry{val: val, freq: count})
		if h.Len() > k {
			heap.Pop(&h)
		}
	}

	result := make([]int, 0, k)
	for _, entry := range h {
		result = append(result, entry.val)
	}
	return result
}

// topKFrequentBucket 用桶排序：下标是频率，桶里放所有出现该次数的元素。
// 从高频率向低频率扫描，先取到的 k 个就是答案。时间 O(n)，空间 O(n)。
func topKFrequentBucket(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))
	for _, num := range nums {
		freq[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for val, count := range freq {
		buckets[count] = append(buckets[count], val)
	}

	result := make([]int, 0, k)
	for count := len(nums); count >= 1 && len(result) < k; count-- {
		for _, val := range buckets[count] {
			result = append(result, val)
			if len(result) == k {
				break
			}
		}
	}
	return result
}
