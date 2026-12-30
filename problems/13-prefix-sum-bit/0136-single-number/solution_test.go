package lc0136

import (
	"math/rand"
	"testing"
)

func TestSingleNumber(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{name: "示例 1", nums: []int{2, 2, 1}, want: 1},
		{name: "示例 2", nums: []int{4, 1, 2, 1, 2}, want: 4},
		{name: "单元素", nums: []int{1}, want: 1},
		{name: "唯一的零", nums: []int{0, 5, 5}, want: 0},
		{name: "全负数", nums: []int{-8, -8, -9}, want: -9},
		{name: "负数与正数混合", nums: []int{-3, 4, -3, 7, 4}, want: 7},
		{name: "唯一值在开头", nums: []int{2, 1, 1, 3, 3}, want: 2},
		{name: "唯一值在末尾", nums: []int{1, 1, 3, 3, 2}, want: 2},
		{name: "多组重复与唯一值", nums: []int{1, 1, 2, 2, 3, 3, 4, 4, 5}, want: 5},
		{name: "较大整数", nums: []int{100000, -100000, 100000}, want: -100000},
	}

	impls := []struct {
		name string
		fn   func([]int) int
	}{
		{name: "singleNumber(异或)", fn: singleNumber},
		{name: "singleNumberHash(哈希集合)", fn: singleNumberHash},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				if got := impl.fn(append([]int(nil), tt.nums...)); got != tt.want {
					t.Errorf("%s: nums=%v, 期望 %d, 实际 %d", impl.name, tt.nums, tt.want, got)
				}
			}
		})
	}
}

func TestSingleNumberRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(136))
	for trial := 0; trial < 200; trial++ {
		pairs := rng.Intn(30)
		unique := rng.Intn(41) - 20
		used := map[int]bool{unique: true}

		nums := make([]int, 0, 2*pairs+1)
		nums = append(nums, unique)
		for i := 0; i < pairs; i++ {
			for {
				v := rng.Intn(41) - 20
				if used[v] {
					continue
				}
				used[v] = true
				nums = append(nums, v, v)
				break
			}
		}
		rng.Shuffle(len(nums), func(i, j int) {
			nums[i], nums[j] = nums[j], nums[i]
		})

		if got := singleNumber(nums); got != unique {
			t.Errorf("singleNumber: 第 %d 轮 nums=%v, 期望 %d, 实际 %d", trial, nums, unique, got)
		}
		if got := singleNumberHash(nums); got != unique {
			t.Errorf("singleNumberHash: 第 %d 轮 nums=%v, 期望 %d, 实际 %d", trial, nums, unique, got)
		}
	}
}
