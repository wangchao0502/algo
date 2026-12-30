package practice

import (
	"math/rand"
	"slices"
	"testing"
)

// longestConsecutiveBrute 排序后扫描，仅用于测试对拍。
func longestConsecutiveBrute(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	sorted := append([]int(nil), nums...)
	slices.Sort(sorted)
	best, current := 1, 1
	for i := 1; i < len(sorted); i++ {
		switch {
		case sorted[i] == sorted[i-1]+1:
			current++
			if current > best {
				best = current
			}
		case sorted[i] == sorted[i-1]:
			// 重复值既不计入长度，也不打断当前连续段。
		default:
			current = 1
		}
	}
	return best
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
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := append([]int(nil), tc.nums...)
			if got := longestConsecutive(tc.nums); got != tc.want {
				t.Fatalf("nums=%v: got %d, want %d", tc.nums, got, tc.want)
			}
			if !slices.Equal(tc.nums, original) {
				t.Fatalf("nums=%v: 输入被修改为 %v", original, tc.nums)
			}
		})
	}
}

// TestLongestConsecutiveRandomized 用固定随机种子把哈希实现与排序参照逐一对照。
func TestLongestConsecutiveRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(128))
	for range 500 {
		n := rng.Intn(13)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(11) - 5
		}
		if got, want := longestConsecutive(nums), longestConsecutiveBrute(nums); got != want {
			t.Fatalf("nums=%v: got %d, want %d", nums, got, want)
		}
	}
}
