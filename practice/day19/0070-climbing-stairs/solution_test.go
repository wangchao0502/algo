package practice

import (
	"math/rand"
	"testing"
)

// climbStairsBrute 是最直接的递归定义，只用于小 n 的独立校验。
func climbStairsBrute(n int) int {
	if n <= 0 {
		return 0
	}
	if n <= 2 {
		return n
	}
	return climbStairsBrute(n-1) + climbStairsBrute(n-2)
}

func TestClimbStairs(t *testing.T) {
	cases := []struct {
		name string
		n    int
		want int
	}{
		{"zero", 0, 0},
		{"one", 1, 1},
		{"two", 2, 2},
		{"three", 3, 3},
		{"four", 4, 5},
		{"five", 5, 8},
		{"ten", 10, 89},
		{"upper-bound", 45, 1836311903},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := climbStairs(tc.n); got != tc.want {
				t.Errorf("climbStairs(%d) = %d, want %d", tc.n, got, tc.want)
			}
		})
	}
}

func TestClimbStairsDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024070))
	// 小 n 与指数级暴力递归对照。
	for iter := range 80 {
		n := rng.Intn(21)
		want := climbStairsBrute(n)
		if got := climbStairs(n); got != want {
			t.Fatalf("iter %d: climbStairs(%d) = %d, want %d", iter, n, got, want)
		}
	}
}
