package lc0347

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

// verifyTopKProfile 不依赖返回顺序（以及并列时的具体选择），
// 只校验：结果有 k 个互不相同且来自输入的元素，其频率序列等于全部频率中最大的 k 个。
func verifyTopKProfile(t *testing.T, label string, nums []int, k int, got []int) {
	t.Helper()
	if len(got) != k {
		t.Fatalf("%s: nums=%v, k=%d, 应返回 %d 个元素, 实际返回 %v", label, nums, k, k, got)
	}

	counts := make(map[int]int, len(nums))
	for _, v := range nums {
		counts[v]++
	}

	seen := make(map[int]bool, k)
	gotFreqs := make([]int, 0, k)
	for _, v := range got {
		freq, ok := counts[v]
		if !ok {
			t.Fatalf("%s: nums=%v, 返回值 %d 不在输入中", label, nums, v)
		}
		if seen[v] {
			t.Fatalf("%s: nums=%v, 返回值 %d 重复出现, 结果 %v", label, nums, v, got)
		}
		seen[v] = true
		gotFreqs = append(gotFreqs, freq)
	}

	allFreqs := make([]int, 0, len(counts))
	for _, freq := range counts {
		allFreqs = append(allFreqs, freq)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(allFreqs)))
	sort.Sort(sort.Reverse(sort.IntSlice(gotFreqs)))
	for i := 0; i < k; i++ {
		if gotFreqs[i] != allFreqs[i] {
			t.Fatalf("%s: nums=%v, k=%d, 结果频率序列 %v 不是最大的前 %d 个频率 %v", label, nums, k, gotFreqs, k, allFreqs)
		}
	}
}

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int // nil 表示存在并列，只校验频率轮廓
	}{
		{name: "示例", nums: []int{1, 1, 1, 2, 2, 3}, k: 2, want: []int{1, 2}},
		{name: "k=1", nums: []int{1, 1, 2, 3, 3, 3}, k: 1, want: []int{3}},
		{name: "k=不同元素个数", nums: []int{4, 4, 5, 6, 6, 6}, k: 3, want: []int{4, 5, 6}},
		{name: "单元素", nums: []int{7}, k: 1, want: []int{7}},
		{name: "全相同", nums: []int{2, 2, 2, 2}, k: 1, want: []int{2}},
		{name: "全负数", nums: []int{-1, -1, -2, -2, -2, -3}, k: 2, want: []int{-2, -1}},
		{name: "并列频率任取两个", nums: []int{1, 1, 2, 2, 3, 3}, k: 2, want: nil},
		{name: "阈值处并列", nums: []int{1, 1, 2, 2, 2, 3, 3, 3, 4}, k: 3, want: []int{1, 2, 3}},
		{name: "k 覆盖全部并列元素", nums: []int{5, 5, 5, 5, 6, 6, 7, 7}, k: 3, want: []int{5, 6, 7}},
	}
	impls := []struct {
		name string
		fn   func([]int, int) []int
	}{
		{name: "topKFrequent(哈希+小根堆)", fn: topKFrequent},
		{name: "topKFrequentBucket(桶排序)", fn: topKFrequentBucket},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				got := impl.fn(append([]int(nil), tt.nums...), tt.k)
				verifyTopKProfile(t, impl.name, tt.nums, tt.k, got)
				if tt.want == nil {
					continue
				}
				gotSorted := append([]int(nil), got...)
				sort.Ints(gotSorted)
				wantSorted := append([]int(nil), tt.want...)
				sort.Ints(wantSorted)
				if !reflect.DeepEqual(gotSorted, wantSorted) {
					t.Errorf("%s: nums=%v, k=%d, 期望集合 %v, 实际 %v", impl.name, tt.nums, tt.k, wantSorted, gotSorted)
				}
			}
		})
	}
}

func TestTopKFrequentRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(347))
	impls := []struct {
		name string
		fn   func([]int, int) []int
	}{
		{name: "topKFrequent(哈希+小根堆)", fn: topKFrequent},
		{name: "topKFrequentBucket(桶排序)", fn: topKFrequentBucket},
	}

	for trial := 0; trial < 150; trial++ {
		n := rng.Intn(30) + 1
		nums := make([]int, n)
		distinct := make(map[int]struct{})
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
			distinct[nums[i]] = struct{}{}
		}
		k := rng.Intn(len(distinct)) + 1
		for _, impl := range impls {
			got := impl.fn(append([]int(nil), nums...), k)
			verifyTopKProfile(t, impl.name, nums, k, got)
		}
	}
}
