package practice

import (
	"math/rand"
	"sort"
	"testing"
)

func TestSearch(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		want   int
		anyHit bool
	}{
		{name: "目标在中间", nums: []int{-1, 0, 3, 5, 9, 12}, target: 9, want: 4},
		{name: "目标不存在", nums: []int{-1, 0, 3, 5, 9, 12}, target: 2, want: -1},
		{name: "单元素命中", nums: []int{5}, target: 5, want: 0},
		{name: "单元素未命中", nums: []int{5}, target: 4, want: -1},
		{name: "目标在左端", nums: []int{1, 2, 3, 4, 5}, target: 1, want: 0},
		{name: "目标在右端", nums: []int{1, 2, 3, 4, 5}, target: 5, want: 4},
		{name: "小于最小值", nums: []int{1, 2, 3, 4, 5}, target: 0, want: -1},
		{name: "大于最大值", nums: []int{1, 2, 3, 4, 5}, target: 6, want: -1},
		{name: "空数组", nums: []int{}, target: 1, want: -1},
		{name: "负数值", nums: []int{-10, -5, -1, 0}, target: -5, want: 1},
		{name: "重复元素命中任意一个", nums: []int{1, 2, 2, 2, 3}, target: 2, anyHit: true},
		{name: "重复元素未命中", nums: []int{2, 2, 2}, target: 1, want: -1},
	}
	for _, tc := range cases {
		got := search(tc.nums, tc.target)
		if tc.anyHit {
			if got < 0 || got >= len(tc.nums) || tc.nums[got] != tc.target {
				t.Errorf("%s: nums=%v target=%d, got=%d, want an index of target", tc.name, tc.nums, tc.target, got)
			}
			continue
		}
		if got != tc.want {
			t.Errorf("%s: nums=%v target=%d, got=%d, want=%d", tc.name, tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestSearchDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(704))
	for trial := range 500 {
		n := rng.Intn(21)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		sort.Ints(nums)
		target := rng.Intn(25) - 12
		want := bruteSearchIndex(nums, target)
		got := search(nums, target)
		if want == -1 {
			if got != -1 {
				t.Fatalf("trial=%d: nums=%v target=%d, got=%d, want=-1", trial, nums, target, got)
			}
			continue
		}
		if got < 0 || got >= len(nums) || nums[got] != target {
			t.Fatalf("trial=%d: nums=%v target=%d, got=%d, want an index of target", trial, nums, target, got)
		}
	}
}

// bruteSearchIndex 线性扫描返回 target 第一次出现的下标，用于差分对拍。
func bruteSearchIndex(nums []int, target int) int {
	for i, v := range nums {
		if v == target {
			return i
		}
	}
	return -1
}
