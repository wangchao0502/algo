package practice

import (
	"math/rand"
	"slices"
	"testing"
)

// maxAreaBrute 枚举所有左右端点，仅用于测试对拍。
func maxAreaBrute(height []int) int {
	best := 0
	for i := range height {
		for j := i + 1; j < len(height); j++ {
			area := min(height[i], height[j]) * (j - i)
			if area > best {
				best = area
			}
		}
	}
	return best
}

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{"示例", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{"两根柱子", []int{1, 1}, 1},
		{"全部同高", []int{4, 4, 4, 4}, 12},
		{"两端最高", []int{4, 3, 2, 1, 4}, 16},
		{"中间最高", []int{1, 2, 1}, 2},
		{"递增序列", []int{1, 2, 3, 4, 5}, 6},
		{"中间为零", []int{2, 0, 2}, 4},
		{"目标与短侧无关", []int{2, 1, 2, 1}, 4},
		{"全零", []int{0, 0, 0}, 0},
		{"空数组", []int{}, 0},
		{"单元素", []int{9}, 0},
		{"两元素", []int{1, 2}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := append([]int(nil), tc.height...)
			if got := maxArea(tc.height); got != tc.want {
				t.Fatalf("height=%v: got %d, want %d", tc.height, got, tc.want)
			}
			if !slices.Equal(tc.height, original) {
				t.Fatalf("height=%v: 输入被修改为 %v", original, tc.height)
			}
		})
	}
}

// TestMaxAreaRandomized 用固定随机种子把双指针与暴力枚举逐一对照，确保贪心舍弃不会漏掉更优解。
func TestMaxAreaRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	for range 500 {
		n := rng.Intn(16)
		height := make([]int, n)
		for i := range height {
			height[i] = rng.Intn(11)
		}
		if got, want := maxArea(height), maxAreaBrute(height); got != want {
			t.Fatalf("height=%v: got %d, want %d", height, got, want)
		}
	}
}
