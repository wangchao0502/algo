package practice

import (
	"math/rand"
	"sort"
	"testing"
)

func TestSearchInsert(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "目标存在", nums: []int{1, 3, 5, 6}, target: 5, want: 2},
		{name: "插入中间", nums: []int{1, 3, 5, 6}, target: 2, want: 1},
		{name: "插入末尾", nums: []int{1, 3, 5, 6}, target: 7, want: 4},
		{name: "插入开头", nums: []int{1, 3, 5, 6}, target: 0, want: 0},
		{name: "单元素相等", nums: []int{1}, target: 1, want: 0},
		{name: "单元素插到前面", nums: []int{1}, target: 0, want: 0},
		{name: "单元素插到后面", nums: []int{1}, target: 2, want: 1},
		{name: "空数组", nums: []int{}, target: 3, want: 0},
		{name: "负数", nums: []int{-5, -2, 0, 3}, target: -3, want: 1},
		{name: "目标是最大值", nums: []int{1, 3, 5, 6}, target: 6, want: 3},
		{name: "目标是最小值", nums: []int{1, 3, 5, 6}, target: 1, want: 0},
	}
	for _, tc := range cases {
		got := searchInsert(tc.nums, tc.target)
		if got != tc.want {
			t.Errorf("%s: nums=%v target=%d, got=%d, want=%d", tc.name, tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestSearchInsertDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	for trial := range 500 {
		n := rng.Intn(31)
		// 35 题保证元素互不相同，差分测试也生成严格递增的随机数组。
		set := make(map[int]bool, n)
		nums := make([]int, 0, n)
		for len(nums) < n {
			v := rng.Intn(61) - 30
			if set[v] {
				continue
			}
			set[v] = true
			nums = append(nums, v)
		}
		sort.Ints(nums)
		target := rng.Intn(81) - 40
		want := bruteSearchInsert(nums, target)
		got := searchInsert(nums, target)
		if got != want {
			t.Fatalf("trial=%d: nums=%v target=%d, got=%d, want=%d", trial, nums, target, got, want)
		}
	}
}

// bruteSearchInsert 统计严格小于 target 的元素个数，即其插入位置。
func bruteSearchInsert(nums []int, target int) int {
	count := 0
	for _, v := range nums {
		if v < target {
			count++
		}
	}
	return count
}
