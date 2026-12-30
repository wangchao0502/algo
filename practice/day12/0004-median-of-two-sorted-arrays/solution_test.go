package practice

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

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
		got := findMedianSortedArrays(tc.nums1, tc.nums2)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: nums1=%v nums2=%v, got=%v, want=%v", tc.name, tc.nums1, tc.nums2, got, tc.want)
		}
	}
}

func TestFindMedianSortedArraysDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for trial := range 1000 {
		m := rng.Intn(11)
		n := rng.Intn(11)
		if m+n == 0 {
			n = 1 // 题目保证 m+n >= 1
		}
		nums1 := randomSorted(rng, m)
		nums2 := randomSorted(rng, n)
		want := bruteMedian(nums1, nums2)
		got := findMedianSortedArrays(nums1, nums2)
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("trial=%d: nums1=%v nums2=%v, got=%v, want=%v", trial, nums1, nums2, got, want)
		}
	}
}

// randomSorted 生成指定长度的升序随机数组，取值范围内允许重复。
func randomSorted(rng *rand.Rand, n int) []int {
	nums := make([]int, n)
	for i := range nums {
		nums[i] = rng.Intn(41) - 20
	}
	sort.Ints(nums)
	return nums
}

// bruteMedian 合并并排序两个数组后直接取中位数，用于差分对拍。
func bruteMedian(nums1, nums2 []int) float64 {
	merged := append(append([]int{}, nums1...), nums2...)
	sort.Ints(merged)
	total := len(merged)
	if total%2 == 1 {
		return float64(merged[total/2])
	}
	return (float64(merged[total/2-1]) + float64(merged[total/2])) / 2
}
