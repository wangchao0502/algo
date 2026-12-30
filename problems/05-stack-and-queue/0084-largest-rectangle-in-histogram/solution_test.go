package lc0084

import (
	"math/rand"
	"testing"
)

func TestLargestRectangleArea(t *testing.T) {
	solvers := []struct {
		name string
		fn   func([]int) int
	}{
		{"monotonicStack", largestRectangleArea},
		{"divideConquer", largestRectangleAreaDivideConquer},
	}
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
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				if got := solver.fn(tc.heights); got != tc.want {
					t.Fatalf("largestRectangleArea(%v) = %d, want %d", tc.heights, got, tc.want)
				}
			})
		}
	}
}

// TestLargestRectangleAreaDifferential 用固定种子生成小数组，比较单调栈、分治与暴力枚举。
func TestLargestRectangleAreaDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for iter := 0; iter < 600; iter++ {
		n := r.Intn(12)
		heights := make([]int, n)
		for i := range heights {
			heights[i] = r.Intn(6)
		}
		got1 := largestRectangleArea(heights)
		got2 := largestRectangleAreaDivideConquer(heights)
		want := bruteLargestRectangle(heights)
		if got1 != want || got2 != want {
			t.Fatalf("heights=%v: stack=%d, divide=%d, brute=%d", heights, got1, got2, want)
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

// TestLargestRectangleAreaLarge 用严格递增数组验证单调栈在 O(n) 下的表现。
// 分治在极端有序输入上会退化到 O(n^2)，所以大用例只跑单调栈。
func TestLargestRectangleAreaLarge(t *testing.T) {
	n := 20000
	heights := make([]int, n)
	for i := range heights {
		heights[i] = i + 1
	}
	// 高度严格递增时，以第 i 根柱子为最矮柱子的矩形只能向右延伸，
	// 面积为 (i+1)*(n-i)；取所有 i 的最大值作为期望。
	want := 0
	for i := 0; i < n; i++ {
		if area := (i + 1) * (n - i); area > want {
			want = area
		}
	}
	if got := largestRectangleArea(heights); got != want {
		t.Fatalf("largestRectangleArea(large increasing) = %d, want %d", got, want)
	}
}
