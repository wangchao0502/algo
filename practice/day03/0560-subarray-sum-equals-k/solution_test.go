package practice

import (
	"math/rand"
	"slices"
	"testing"
)

// subarraySumBrute 枚举所有子数组，仅用于测试对拍。
func subarraySumBrute(nums []int, k int) int {
	answer := 0
	for left := range nums {
		sum := 0
		for right := left; right < len(nums); right++ {
			sum += nums[right]
			if sum == k {
				answer++
			}
		}
	}
	return answer
}

func TestSubarraySum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"示例一", []int{1, 1, 1}, 2, 2},
		{"示例二", []int{1, 2, 3}, 3, 2},
		{"k 为零无解", []int{1, 2, 3}, 0, 0},
		{"空数组", []int{}, 0, 0},
		{"空数组非零 k", []int{}, 3, 0},
		{"全零 k 为零", []int{0, 0, 0}, 0, 6},
		{"全零 k 非零", []int{0, 0, 0}, 1, 0},
		{"单元素命中", []int{1}, 1, 1},
		{"单元素不命中", []int{1}, 0, 0},
		{"负数构成零和", []int{-1, -1, 1}, 0, 1},
		{"零与正负混合", []int{1, -1, 0}, 0, 3},
		{"以零开头的零和", []int{0, 1, -1}, 0, 3},
		{"多组负数前缀", []int{3, 4, 7, 2, -3, 1, 4, 2}, 7, 4},
		{"交替正负", []int{1, -1, 1, -1}, 0, 4},
		{"k 为负数", []int{-1, -2, -3}, -3, 2},
		{"子数组从零开始", []int{2, 3, 4}, 5, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := append([]int(nil), tc.nums...)
			if got := subarraySum(tc.nums, tc.k); got != tc.want {
				t.Fatalf("nums=%v k=%d: got %d, want %d", tc.nums, tc.k, got, tc.want)
			}
			if !slices.Equal(tc.nums, original) {
				t.Fatalf("nums=%v: 输入被修改为 %v", original, tc.nums)
			}
		})
	}
}

// TestSubarraySumRandomized 用固定随机种子让前缀和哈希与暴力枚举在一组小数组上逐一对照。
func TestSubarraySumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(560))
	for range 600 {
		n := rng.Intn(11)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(9) - 4
		}
		k := rng.Intn(13) - 6
		if got, want := subarraySum(nums, k), subarraySumBrute(nums, k); got != want {
			t.Fatalf("nums=%v k=%d: got %d, want %d", nums, k, got, want)
		}
	}
}
