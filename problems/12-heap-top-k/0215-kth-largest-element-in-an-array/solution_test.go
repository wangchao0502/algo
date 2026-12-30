package lc0215

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestFindKthLargest(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{name: "示例", nums: []int{3, 2, 1, 5, 6, 4}, k: 2, want: 5},
		{name: "示例含重复", nums: []int{3, 2, 3, 1, 2, 4, 5, 5, 6}, k: 4, want: 4},
		{name: "k=1 最大值", nums: []int{-3, -1, -2}, k: 1, want: -1},
		{name: "k=长度 最小值", nums: []int{-3, -1, -2}, k: 3, want: -3},
		{name: "单元素", nums: []int{7}, k: 1, want: 7},
		{name: "两个元素", nums: []int{1, 2}, k: 2, want: 1},
		{name: "全相同", nums: []int{5, 5, 5, 5, 5}, k: 3, want: 5},
		{name: "全负数", nums: []int{-9, -4, -7, -2, -5}, k: 2, want: -4},
		{name: "已升序", nums: []int{1, 2, 3, 4, 5, 6}, k: 3, want: 4},
		{name: "已降序", nums: []int{6, 5, 4, 3, 2, 1}, k: 3, want: 4},
		{name: "大量重复", nums: []int{2, 2, 2, 1, 1, 3, 3, 3, 3}, k: 5, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 小根堆不修改输入，顺便检查这一点。
			heapInput := append([]int(nil), tt.nums...)
			if got := findKthLargest(heapInput, tt.k); got != tt.want {
				t.Errorf("findKthLargest: nums=%v, k=%d, 期望 %d, 实际 %d", tt.nums, tt.k, tt.want, got)
			}
			if !reflect.DeepEqual(heapInput, tt.nums) {
				t.Errorf("findKthLargest 不应修改输入: 原数组 %v, 调用后 %v", tt.nums, heapInput)
			}

			// 快速选择会原地重排，因此每次都传入副本。
			quickInput := append([]int(nil), tt.nums...)
			if got := findKthLargestQuickSelect(quickInput, tt.k); got != tt.want {
				t.Errorf("findKthLargestQuickSelect: nums=%v, k=%d, 期望 %d, 实际 %d", tt.nums, tt.k, tt.want, got)
			}
		})
	}
}

func TestFindKthLargestRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(215))
	for trial := 0; trial < 200; trial++ {
		n := rng.Intn(30) + 1
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		k := rng.Intn(n) + 1

		sorted := append([]int(nil), nums...)
		sort.Ints(sorted)
		want := sorted[n-k]

		if got := findKthLargest(append([]int(nil), nums...), k); got != want {
			t.Errorf("findKthLargest: 第 %d 轮 nums=%v, k=%d, 期望 %d, 实际 %d", trial, nums, k, want, got)
		}
		if got := findKthLargestQuickSelect(append([]int(nil), nums...), k); got != want {
			t.Errorf("findKthLargestQuickSelect: 第 %d 轮 nums=%v, k=%d, 期望 %d, 实际 %d", trial, nums, k, want, got)
		}
	}
}
