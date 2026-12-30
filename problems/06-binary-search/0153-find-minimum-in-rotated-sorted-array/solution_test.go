package lc0153

import (
	"math/rand"
	"sort"
	"testing"
)

type minImpl struct {
	name string
	fn   func([]int) int
}

func minImpls() []minImpl {
	return []minImpl{
		{"findMin", findMin},
		{"findMinCompareLeft", findMinCompareLeft},
	}
}

func TestFindMin(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want int
	}{
		{name: "旋转后", nums: []int{3, 4, 5, 1, 2}, want: 1},
		{name: "旋转后较长", nums: []int{4, 5, 6, 7, 0, 1, 2}, want: 0},
		{name: "未旋转", nums: []int{11, 13, 15, 17}, want: 11},
		{name: "单元素", nums: []int{1}, want: 1},
		{name: "两元素旋转", nums: []int{2, 1}, want: 1},
		{name: "两元素未旋转", nums: []int{1, 2}, want: 1},
		{name: "最小值在末尾", nums: []int{2, 3, 4, 5, 1}, want: 1},
		{name: "最小值在第二个位置", nums: []int{5, 1, 2, 3, 4}, want: 1},
		{name: "负数", nums: []int{1, -1, 0}, want: -1},
		{name: "空数组", nums: []int{}, want: -1},
	}
	for _, tc := range cases {
		for _, impl := range minImpls() {
			if got := impl.fn(tc.nums); got != tc.want {
				t.Errorf("%s/%s: nums=%v, got=%d, want=%d", tc.name, impl.name, tc.nums, got, tc.want)
			}
		}
	}
}

func TestFindMinDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(153))
	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(30)
		sorted := make([]int, 0, n)
		seen := make(map[int]bool, n)
		for len(sorted) < n {
			v := rng.Intn(201) - 100
			if seen[v] {
				continue
			}
			seen[v] = true
			sorted = append(sorted, v)
		}
		sort.Ints(sorted)
		rot := 0
		if n > 0 {
			rot = rng.Intn(n)
		}
		nums := append(append([]int{}, sorted[rot:]...), sorted[:rot]...)
		want := -1
		if n > 0 {
			want = sorted[0]
		}
		for _, impl := range minImpls() {
			if got := impl.fn(nums); got != want {
				t.Fatalf("trial=%d/%s: nums=%v, got=%d, want=%d", trial, impl.name, nums, got, want)
			}
		}
	}
}
