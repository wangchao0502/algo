package lc0128

import (
	"math/rand"
	"slices"
	"testing"
)

var longestConsecutiveImpls = []struct {
	name string
	fn   func([]int) int
}{
	{"longestConsecutive", longestConsecutive},
	{"longestConsecutiveSort", longestConsecutiveSort},
}

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"示例一", []int{100, 4, 200, 1, 3, 2}, 4},
		{"示例二带重复零", []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, 9},
		{"空数组", []int{}, 0},
		{"单元素", []int{5}, 1},
		{"含重复", []int{1, 2, 0, 1}, 3},
		{"全相同", []int{0, 0}, 1},
		{"本身连续", []int{1, 2, 3, 4}, 4},
		{"互不相邻", []int{10, 5, 12, 3}, 1},
		{"乱序连续", []int{1, 3, 5, 2, 4}, 5},
		{"负连续", []int{-3, -2, -1, 0}, 4},
		{"负零相邻", []int{0, -1}, 2},
		{"两个段", []int{1, 2, 100, 101, 102}, 3},
		{"重复值连续", []int{1, 2, 2, 3}, 3},
	}
	for _, impl := range longestConsecutiveImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]int(nil), tc.nums...)
				if got := impl.fn(tc.nums); got != tc.want {
					t.Fatalf("nums=%v: got %d, want %d", tc.nums, got, tc.want)
				}
				if !slices.Equal(tc.nums, original) {
					t.Fatalf("nums=%v: 输入被修改为 %v", original, tc.nums)
				}
			})
		}
	}
}

// TestLongestConsecutiveRandomized 用固定随机种子比较哈希与排序两种实现。
func TestLongestConsecutiveRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(128))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(13)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
		}
		want := longestConsecutiveSort(nums)
		for _, impl := range longestConsecutiveImpls {
			if got := impl.fn(nums); got != want {
				t.Fatalf("%s: nums=%v: got %d, want %d", impl.name, nums, got, want)
			}
		}
	}
}
