package lc0004

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

type medianImpl struct {
	name string
	fn   func([]int, []int) float64
}

func medianImpls() []medianImpl {
	return []medianImpl{
		{"findMedianSortedArrays", findMedianSortedArrays},
		{"findMedianSortedArraysKth", findMedianSortedArraysKth},
		{"findMedianSortedArraysMerge", findMedianSortedArraysMerge},
	}
}

func TestFindMedianSortedArrays(t *testing.T) {
	cases := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  float64
	}{
		{name: "总长度为奇数", nums1: []int{1, 3}, nums2: []int{2}, want: 2},
		{name: "总长度为偶数", nums1: []int{1, 2}, nums2: []int{3, 4}, want: 2.5},
		{name: "第一个数组为空", nums1: []int{}, nums2: []int{1}, want: 1},
		{name: "第二个数组为空", nums1: []int{2}, nums2: []int{}, want: 2},
		{name: "一长一短", nums1: []int{1}, nums2: []int{2, 3, 4}, want: 2.5},
		{name: "全部相同", nums1: []int{0, 0}, nums2: []int{0, 0}, want: 0},
		{name: "奇数总长度且第二个数组更长", nums1: []int{1, 2, 3, 4, 5}, nums2: []int{6, 7, 8, 9, 10, 11}, want: 6},
		{name: "只有第一个数组且总长度为偶数", nums1: []int{1, 2}, nums2: []int{}, want: 1.5},
		{name: "负数", nums1: []int{-5, -3}, nums2: []int{-4, -2}, want: -3.5},
		{name: "边界交叉", nums1: []int{2}, nums2: []int{1, 3, 4}, want: 2.5},
		{name: "重复元素", nums1: []int{1, 1, 1}, nums2: []int{1, 1, 1}, want: 1},
		{name: "两个数组均为空", nums1: []int{}, nums2: []int{}, want: 0},
		{name: "较大但可精确表示的取值", nums1: []int{1 << 40}, nums2: []int{1<<40 + 2}, want: 1<<40 + 1},
	}
	for _, tc := range cases {
		for _, impl := range medianImpls() {
			got := impl.fn(tc.nums1, tc.nums2)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("%s/%s: nums1=%v nums2=%v, got=%v, want=%v", tc.name, impl.name, tc.nums1, tc.nums2, got, tc.want)
			}
		}
	}
}

func TestFindMedianSortedArraysDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for trial := 0; trial < 1000; trial++ {
		m := rng.Intn(11)
		n := rng.Intn(11)
		if m+n == 0 {
			n = 1 // 题目保证 m+n >= 1
		}
		nums1 := randomSorted(rng, m)
		nums2 := randomSorted(rng, n)
		want := bruteMedian(nums1, nums2)
		for _, impl := range medianImpls() {
			got := impl.fn(nums1, nums2)
			if math.Abs(got-want) > 1e-9 {
				t.Fatalf("trial=%d/%s: nums1=%v nums2=%v, got=%v, want=%v", trial, impl.name, nums1, nums2, got, want)
			}
		}
	}
}

func randomSorted(rng *rand.Rand, n int) []int {
	nums := make([]int, n)
	for i := range nums {
		nums[i] = rng.Intn(41) - 20
	}
	sort.Ints(nums)
	return nums
}

func bruteMedian(nums1, nums2 []int) float64 {
	merged := append(append([]int{}, nums1...), nums2...)
	sort.Ints(merged)
	total := len(merged)
	if total%2 == 1 {
		return float64(merged[total/2])
	}
	return (float64(merged[total/2-1]) + float64(merged[total/2])) / 2
}
