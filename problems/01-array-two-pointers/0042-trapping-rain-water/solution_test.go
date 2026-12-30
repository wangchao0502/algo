package lc0042

import (
	"math/rand"
	"slices"
	"testing"
)

var trapImpls = []struct {
	name string
	fn   func([]int) int
}{
	{"trap", trap},
	{"trapDP", trapDP},
	{"trapStack", trapStack},
}

// trapBrute 按列暴力计算：对每一列分别向左右扫描最高柱，作为差分测试的独立参照。
func trapBrute(height []int) int {
	total := 0
	for i := range height {
		leftMax, rightMax := 0, 0
		for j := 0; j <= i; j++ {
			leftMax = max(leftMax, height[j])
		}
		for j := i; j < len(height); j++ {
			rightMax = max(rightMax, height[j])
		}
		total += min(leftMax, rightMax) - height[i]
	}
	return total
}

func TestTrap(t *testing.T) {
	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{"示例一", []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{"示例二", []int{4, 2, 0, 3, 2, 5}, 9},
		{"空数组", []int{}, 0},
		{"单元素", []int{5}, 0},
		{"两根平柱", []int{2, 2}, 0},
		{"单个凹槽", []int{3, 0, 3}, 3},
		{"多个凹槽", []int{1, 0, 1, 0, 1}, 2},
		{"全零", []int{0, 0, 0, 0}, 0},
		{"单调递减", []int{5, 4, 3, 2, 1}, 0},
		{"单调递增", []int{1, 2, 3, 4, 5}, 0},
		{"多峰", []int{2, 0, 2, 0, 2}, 4},
		{"宽凹槽", []int{5, 0, 0, 0, 5}, 15},
		{"等高平台", []int{3, 3, 0, 3, 3}, 3},
		{"只有两端为墙", []int{9, 0, 0, 0, 0, 9}, 36},
	}
	for _, impl := range trapImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]int(nil), tc.height...)
				if got := impl.fn(tc.height); got != tc.want {
					t.Fatalf("height=%v: got %d, want %d", tc.height, got, tc.want)
				}
				if !slices.Equal(tc.height, original) {
					t.Fatalf("height=%v: 输入被修改为 %v", original, tc.height)
				}
			})
		}
	}
}

// TestTrapRandomized 用固定随机种子把三种实现与按列暴力算法逐一对照。
func TestTrapRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(16)
		height := make([]int, n)
		for i := range height {
			height[i] = rng.Intn(7)
		}
		want := trapBrute(height)
		for _, impl := range trapImpls {
			if got := impl.fn(height); got != want {
				t.Fatalf("%s: height=%v: got %d, want %d", impl.name, height, got, want)
			}
		}
	}
}
