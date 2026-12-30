package lc0033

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
		{"searchFindPivot", searchFindPivot},
	}
}

func TestSearch(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{name: "示例一目标在右半段", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 0, want: 4},
		{name: "示例一目标不存在", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 3, want: -1},
		{name: "目标为旋转前首元素", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 4, want: 0},
		{name: "目标为旋转后末元素", nums: []int{4, 5, 6, 7, 0, 1, 2}, target: 2, want: 6},
		{name: "单元素命中", nums: []int{1}, target: 1, want: 0},
		{name: "单元素未命中", nums: []int{1}, target: 0, want: -1},
		{name: "两元素旋转查找末元素", nums: []int{3, 1}, target: 1, want: 1},
		{name: "两元素旋转查找首元素", nums: []int{3, 1}, target: 3, want: 0},
		{name: "两元素未旋转", nums: []int{1, 2}, target: 2, want: 1},
		{name: "未旋转数组", nums: []int{1, 2, 3, 4, 5}, target: 4, want: 3},
		{name: "旋转点在末尾时查找最小值", nums: []int{2, 3, 4, 5, 1}, target: 1, want: 4},
		{name: "旋转点在末尾时查找其他值", nums: []int{2, 3, 4, 5, 1}, target: 5, want: 3},
		{name: "中间旋转", nums: []int{5, 1, 3}, target: 3, want: 2},
		{name: "负数", nums: []int{-1, -3, -2}, target: -3, want: 1},
		{name: "空数组", nums: []int{}, target: 1, want: -1},
	}
	for _, tc := range cases {
		for _, impl := range searchImpls() {
			if got := impl.fn(tc.nums, tc.target); got != tc.want {
				t.Errorf("%s/%s: nums=%v target=%d, got=%d, want=%d", tc.name, impl.name, tc.nums, tc.target, got, tc.want)
			}
		}
	}
}

func TestSearchDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(33))
	for trial := 0; trial < 500; trial++ {
		n := rng.Intn(31)
		sorted := make([]int, 0, n)
		seen := make(map[int]bool, n)
		for len(sorted) < n {
			v := rng.Intn(101) - 50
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
		target := rng.Intn(121) - 60
		want := -1
		for i, v := range nums {
			if v == target {
				want = i
				break
			}
		}
		for _, impl := range searchImpls() {
			if got := impl.fn(nums, target); got != want {
				t.Fatalf("trial=%d/%s: nums=%v target=%d, got=%d, want=%d", trial, impl.name, nums, target, got, want)
			}
		}
	}
}
