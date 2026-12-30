package lc0704

import (
	"math/rand"
	"sort"
	"testing"
)

type searchImpl struct {
	name string
	fn   func([]int, int) int
}

func searchImpls() []searchImpl {
	return []searchImpl{
		{"search", search},
		{"searchLeftClosedRightOpen", searchLeftClosedRightOpen},
		{"searchRecursive", searchRecursive},
	}
}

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
		for _, impl := range searchImpls() {
			got := impl.fn(tc.nums, tc.target)
			if tc.anyHit {
				if got < 0 || got >= len(tc.nums) || tc.nums[got] != tc.target {
					t.Errorf("%s/%s: nums=%v target=%d, got=%d, want an index of target", tc.name, impl.name, tc.nums, tc.target, got)
				}
				continue
			}
			if got != tc.want {
				t.Errorf("%s/%s: nums=%v target=%d, got=%d, want=%d", tc.name, impl.name, tc.nums, tc.target, got, tc.want)
			}
		}
	}
}

func TestSearchDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(704))
	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(21)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		sort.Ints(nums)
		target := rng.Intn(25) - 12
		present := false
		for _, v := range nums {
			if v == target {
				present = true
				break
			}
		}
		for _, impl := range searchImpls() {
			got := impl.fn(nums, target)
			if !present {
				if got != -1 {
					t.Fatalf("trial=%d/%s: nums=%v target=%d, got=%d, want=-1", trial, impl.name, nums, target, got)
				}
				continue
			}
			if got < 0 || got >= len(nums) || nums[got] != target {
				t.Fatalf("trial=%d/%s: nums=%v target=%d, got=%d, want an index of target", trial, impl.name, nums, target, got)
			}
		}
	}
}
