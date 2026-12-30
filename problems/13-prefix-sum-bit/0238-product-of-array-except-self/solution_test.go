package lc0238

import (
	"math/rand"
	"reflect"
	"testing"
)

func bruteProductExceptSelf(nums []int) []int {
	result := make([]int, len(nums))
	for i := range nums {
		product := 1
		for j := range nums {
			if i != j {
				product *= nums[j]
			}
		}
		result[i] = product
	}
	return result
}

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{name: "示例 1", nums: []int{1, 2, 3, 4}, want: []int{24, 12, 8, 6}},
		{name: "示例 2 含零", nums: []int{-1, 1, 0, -3, 3}, want: []int{0, 0, 9, 0, 0}},
		{name: "单元素", nums: []int{5}, want: []int{1}},
		{name: "两个元素", nums: []int{2, 3}, want: []int{3, 2}},
		{name: "两个零", nums: []int{0, 0}, want: []int{0, 0}},
		{name: "一个零", nums: []int{0, 2, 3}, want: []int{6, 0, 0}},
		{name: "全负数偶数个", nums: []int{-1, -2, -3, -4}, want: []int{-24, -12, -8, -6}},
		{name: "含 1 和 -1", nums: []int{1, -1, 1, -1, 1}, want: []int{1, -1, 1, -1, 1}},
		{name: "重复元素", nums: []int{2, 2, 3, 3}, want: []int{18, 18, 12, 12}},
		{name: "全 1", nums: []int{1, 1, 1, 1}, want: []int{1, 1, 1, 1}},
		{name: "负零混合", nums: []int{-1, 0, -3}, want: []int{0, 3, 0}},
		{name: "较大值", nums: []int{10, 20, 30}, want: []int{600, 300, 200}},
	}

	impls := []struct {
		name string
		fn   func([]int) []int
	}{
		{name: "productExceptSelf(前后缀数组)", fn: productExceptSelf},
		{name: "productExceptSelfO1(两次遍历)", fn: productExceptSelfO1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				input := append([]int(nil), tt.nums...)
				got := impl.fn(input)
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("%s: nums=%v, 期望 %v, 实际 %v", impl.name, tt.nums, tt.want, got)
				}
				if !reflect.DeepEqual(input, tt.nums) {
					t.Errorf("%s 不应修改输入: 原数组 %v, 调用后 %v", impl.name, tt.nums, input)
				}
			}
		})
	}
}

func TestProductExceptSelfRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(238))
	impls := []struct {
		name string
		fn   func([]int) []int
	}{
		{name: "productExceptSelf", fn: productExceptSelf},
		{name: "productExceptSelfO1", fn: productExceptSelfO1},
	}

	for trial := 0; trial < 200; trial++ {
		n := rng.Intn(9) + 1 // 1..9
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(7) - 3
		}
		want := bruteProductExceptSelf(nums)
		for _, impl := range impls {
			got := impl.fn(append([]int(nil), nums...))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: 第 %d 轮 nums=%v, 期望 %v, 实际 %v", impl.name, trial, nums, want, got)
			}
		}
	}
}
