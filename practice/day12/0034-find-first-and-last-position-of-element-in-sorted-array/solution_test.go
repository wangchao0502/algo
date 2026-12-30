package practice

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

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
		got := searchRange(tc.nums, tc.target)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: nums=%v target=%d, got=%v, want=%v", tc.name, tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestSearchRangeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(34))
	for trial := range 500 {
		n := rng.Intn(25)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
		}
		sort.Ints(nums)
		target := rng.Intn(15) - 7
		want := bruteSearchRange(nums, target)
		got := searchRange(nums, target)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("trial=%d: nums=%v target=%d, got=%v, want=%v", trial, nums, target, got, want)
		}
	}
}

// bruteSearchRange 扫描整个有序数组，记录 target 第一次与最后一次出现的下标。
func bruteSearchRange(nums []int, target int) []int {
	first, last := -1, -1
	for i, v := range nums {
		if v == target {
			if first == -1 {
				first = i
			}
			last = i
		}
	}
	return []int{first, last}
}
