package lc0135

import (
	"math/rand"
	"testing"
)

// candyBrute 直接枚举每个孩子的糖果数（1..n），只用于小规模独立校验。
func candyBrute(ratings []int) int {
	n := len(ratings)
	if n == 0 {
		return 0
	}
	best := 1 << 30
	cur := make([]int, n)
	var dfs func(idx, sum int)
	dfs = func(idx, sum int) {
		if sum >= best {
			return
		}
		if idx == n {
			best = sum
			return
		}
		for v := 1; v <= n; v++ {
			if idx > 0 {
				if ratings[idx] > ratings[idx-1] && v <= cur[idx-1] {
					continue
				}
				if ratings[idx] < ratings[idx-1] && v >= cur[idx-1] {
					continue
				}
			}
			cur[idx] = v
			dfs(idx+1, sum+v)
		}
	}
	dfs(0, 0)
	return best
}

func TestCandy(t *testing.T) {
	cases := []struct {
		name    string
		ratings []int
		want    int
	}{
		{"classic-one", []int{1, 0, 2}, 5},
		{"classic-two", []int{1, 2, 2}, 4},
		{"single", []int{1}, 1},
		{"empty", nil, 0},
		{"all-equal", []int{1, 1, 1}, 3},
		{"increasing", []int{1, 2, 3}, 6},
		{"decreasing", []int{3, 2, 1}, 6},
		{"long-decreasing", []int{5, 4, 3, 2, 1}, 15},
		{"mountain", []int{1, 3, 2, 1}, 7},
		{"valley-left", []int{1, 3, 2, 4, 1}, 7},
		{"two-valleys", []int{2, 1, 2, 1, 2}, 8},
		{"valley-right", []int{3, 2, 1, 2, 3}, 11},
		{"equal-groups", []int{2, 2, 2}, 3},
		{"equal-in-middle", []int{1, 2, 2, 1}, 6},
		{"equal-then-descend", []int{1, 3, 2, 2, 1}, 7},
		{"plateau", []int{1, 3, 2, 2, 2, 1}, 8},
		{"valley-inside", []int{3, 2, 1, 2}, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := candy(tc.ratings); got != tc.want {
				t.Errorf("candy(%v) = %d, want %d", tc.ratings, got, tc.want)
			}
			if got := candyByRuns(tc.ratings); got != tc.want {
				t.Errorf("candyByRuns(%v) = %d, want %d", tc.ratings, got, tc.want)
			}
		})
	}
}

func TestCandyDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024135))
	// 小规模与暴力枚举对照，捕获“下降段比上升段长”等边界。
	for iter := 0; iter < 80; iter++ {
		n := 1 + rng.Intn(6)
		ratings := make([]int, n)
		for i := range ratings {
			ratings[i] = 1 + rng.Intn(3)
		}
		want := candyBrute(ratings)
		if got := candy(ratings); got != want {
			t.Fatalf("iter %d: candy(%v) = %d, want brute %d", iter, ratings, got, want)
		}
		if got := candyByRuns(ratings); got != want {
			t.Fatalf("iter %d: candyByRuns(%v) = %d, want brute %d", iter, ratings, got, want)
		}
	}
	// 较大规模下两种 O(n) 实现互相校验。
	for iter := 0; iter < 1000; iter++ {
		n := rng.Intn(40)
		ratings := make([]int, n)
		for i := range ratings {
			ratings[i] = rng.Intn(6)
		}
		want := candy(ratings)
		if got := candyByRuns(ratings); got != want {
			t.Fatalf("iter %d: candyByRuns(%v) = %d, want %d", iter, ratings, got, want)
		}
	}
}
