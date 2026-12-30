package practice

import (
	"math/rand"
	"testing"
)

func TestLargestRectangleArea(t *testing.T) {
	cases := []struct {
		name    string
		heights []int
		want    int
	}{
		{"example", []int{2, 1, 5, 6, 2, 3}, 10},
		{"two", []int{2, 4}, 4},
		{"single", []int{1}, 1},
		{"empty", []int{}, 0},
		{"nil", nil, 0},
		{"zero height", []int{0}, 0},
		{"all zero", []int{0, 0, 0}, 0},
		{"all equal", []int{2, 2, 2, 2}, 8},
		{"decreasing", []int{5, 4, 3, 2, 1}, 9},
		{"increasing", []int{1, 2, 3, 4, 5}, 9},
		{"valley", []int{4, 2, 4}, 6},
		{"zero breaks rectangle", []int{2, 0, 2}, 2},
		{"single tall in middle", []int{1, 100, 1}, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := largestRectangleArea(tc.heights); got != tc.want {
				t.Fatalf("largestRectangleArea(%v) = %d, want %d", tc.heights, got, tc.want)
			}
		})
	}
}

// TestLargestRectangleAreaDifferential 用固定种子生成小数组，与暴力枚举对拍。
func TestLargestRectangleAreaDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for range 600 {
		n := r.Intn(12)
		heights := make([]int, n)
		for i := range heights {
			heights[i] = r.Intn(6)
		}
		got := largestRectangleArea(heights)
		want := bruteLargestRectangle(heights)
		if got != want {
			t.Fatalf("largestRectangleArea(%v) = %d, want %d", heights, got, want)
		}
	}
}

func bruteLargestRectangle(heights []int) int {
	best := 0
	for i := range heights {
		minH := heights[i]
		for j := i; j < len(heights); j++ {
			if heights[j] < minH {
				minH = heights[j]
			}
			if area := minH * (j - i + 1); area > best {
				best = area
			}
		}
	}
	return best
}

// TestLargestRectangleAreaLarge 用严格递增数组验证大规模输入下的正确性与耗时。
func TestLargestRectangleAreaLarge(t *testing.T) {
	n := 20000
	heights := make([]int, n)
	for i := range heights {
		heights[i] = i + 1
	}
	// 高度严格递增时，以第 i 根柱子为最矮柱子的矩形只能向右延伸，
	// 面积为 (i+1)*(n-i)；取所有 i 的最大值作为期望。
	want := 0
	for i := range n {
		if area := (i + 1) * (n - i); area > want {
			want = area
		}
	}
	if got := largestRectangleArea(heights); got != want {
		t.Fatalf("largestRectangleArea(large increasing) = %d, want %d", got, want)
	}
}
