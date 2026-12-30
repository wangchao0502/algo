package lc0034

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

type rangeImpl struct {
	name string
	fn   func([]int, int) []int
}

func rangeImpls() []rangeImpl {
	return []rangeImpl{
		{"searchRange", searchRange},
		{"searchRangeExpand", searchRangeExpand},
	}
}

func TestSearchRange(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{name: "示例目标重复出现", nums: []int{5, 7, 7, 8, 8, 10}, target: 8, want: []int{3, 4}},
		{name: "示例目标不存在", nums: []int{5, 7, 7, 8, 8, 10}, target: 6, want: []int{-1, -1}},
		{name: "空数组", nums: []int{}, target: 0, want: []int{-1, -1}},
		{name: "单元素命中", nums: []int{1}, target: 1, want: []int{0, 0}},
		{name: "单元素未命中", nums: []int{1}, target: 0, want: []int{-1, -1}},
		{name: "全部相同", nums: []int{2, 2, 2, 2}, target: 2, want: []int{0, 3}},
		{name: "目标在左端", nums: []int{1, 2, 3}, target: 1, want: []int{0, 0}},
		{name: "目标在右端", nums: []int{1, 2, 3}, target: 3, want: []int{2, 2}},
		{name: "大于所有元素", nums: []int{1, 2, 3}, target: 4, want: []int{-1, -1}},
		{name: "小于所有元素", nums: []int{1, 2, 3}, target: 0, want: []int{-1, -1}},
		{name: "多段重复", nums: []int{1, 1, 2, 2, 2, 3}, target: 2, want: []int{2, 4}},
		{name: "负数", nums: []int{-5, -5, -2, 0}, target: -5, want: []int{0, 1}},
	}
	for _, tc := range cases {
		for _, impl := range rangeImpls() {
			got := impl.fn(tc.nums, tc.target)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%s/%s: nums=%v target=%d, got=%v, want=%v", tc.name, impl.name, tc.nums, tc.target, got, tc.want)
			}
		}
	}
}

func TestSearchRangeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(34))
	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(25)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
		}
		sort.Ints(nums)
		target := rng.Intn(15) - 7
		want := []int{-1, -1}
		for i, v := range nums {
			if v == target {
				if want[0] == -1 {
					want[0] = i
				}
				want[1] = i
			}
		}
		for _, impl := range rangeImpls() {
			if got := impl.fn(nums, target); !reflect.DeepEqual(got, want) {
				t.Fatalf("trial=%d/%s: nums=%v target=%d, got=%v, want=%v", trial, impl.name, nums, target, got, want)
			}
		}
	}
}
