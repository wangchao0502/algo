package lc0303

import (
	"math/rand"
	"testing"
)

type rangeSummer interface {
	SumRange(left, right int) int
}

type rangeQuery struct {
	left  int
	right int
}

func TestNumArray(t *testing.T) {
	tests := []struct {
		name    string
		nums    []int
		queries []rangeQuery
		want    []int
	}{
		{
			name:    "示例",
			nums:    []int{-2, 0, 3, -5, 2, -1},
			queries: []rangeQuery{{0, 2}, {2, 5}, {0, 5}},
			want:    []int{1, -1, -3},
		},
		{name: "单元素", nums: []int{7}, queries: []rangeQuery{{0, 0}}, want: []int{7}},
		{name: "全范围", nums: []int{1, 2, 3, 4}, queries: []rangeQuery{{0, 3}}, want: []int{10}},
		{name: "单点查询在两端", nums: []int{-5, 2, 9}, queries: []rangeQuery{{0, 0}, {2, 2}}, want: []int{-5, 9}},
		{name: "全零", nums: []int{0, 0, 0, 0}, queries: []rangeQuery{{0, 2}, {1, 3}}, want: []int{0, 0}},
		{name: "全负数", nums: []int{-1, -2, -3, -4}, queries: []rangeQuery{{0, 0}, {1, 3}, {0, 3}}, want: []int{-1, -9, -10}},
		{name: "重复元素", nums: []int{5, 5, 5, 5}, queries: []rangeQuery{{0, 1}, {2, 3}, {1, 2}}, want: []int{10, 10, 10}},
		{name: "正负混合", nums: []int{3, -1, 4, -1, 5, -9, 2}, queries: []rangeQuery{{0, 6}, {1, 4}, {5, 6}, {2, 2}}, want: []int{3, 7, -7, 4}},
	}

	impls := []struct {
		name string
		new  func([]int) rangeSummer
	}{
		{name: "NumArray(前缀和)", new: func(nums []int) rangeSummer { na := Constructor(nums); return &na }},
		{name: "BruteNumArray(逐次求和)", new: func(nums []int) rangeSummer { b := ConstructorBrute(nums); return &b }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				na := impl.new(append([]int(nil), tt.nums...))
				for i, q := range tt.queries {
					if got := na.SumRange(q.left, q.right); got != tt.want[i] {
						t.Errorf("%s: nums=%v, SumRange(%d,%d), 期望 %d, 实际 %d", impl.name, tt.nums, q.left, q.right, tt.want[i], got)
					}
				}
			}
		})
	}
}

func TestNumArrayInputIsolation(t *testing.T) {
	nums := []int{1, 2, 3, 4}
	prefix := Constructor(nums)
	brute := ConstructorBrute(nums)

	// 构造完成后修改输入切片，不应污染已经建好的结构。
	nums[0] = 100
	nums[3] = 400

	if got := prefix.SumRange(0, 3); got != 10 {
		t.Errorf("构造后修改输入不应影响 NumArray: 期望 10, 实际 %d", got)
	}
	if got := brute.SumRange(0, 3); got != 10 {
		t.Errorf("构造后修改输入不应影响 BruteNumArray: 期望 10, 实际 %d", got)
	}
}

func TestNumArrayRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(303))
	for trial := 0; trial < 100; trial++ {
		n := rng.Intn(20) + 1
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		prefix := Constructor(nums)
		brute := ConstructorBrute(nums)

		for q := 0; q < 20; q++ {
			left := rng.Intn(n)
			right := rng.Intn(n)
			if left > right {
				left, right = right, left
			}
			want := 0
			for i := left; i <= right; i++ {
				want += nums[i]
			}
			if got := prefix.SumRange(left, right); got != want {
				t.Errorf("第 %d 轮前缀和: nums=%v, [%d,%d], 期望 %d, 实际 %d", trial, nums, left, right, want, got)
			}
			if got := brute.SumRange(left, right); got != want {
				t.Errorf("第 %d 轮逐次求和: nums=%v, [%d,%d], 期望 %d, 实际 %d", trial, nums, left, right, want, got)
			}
		}
	}
}
