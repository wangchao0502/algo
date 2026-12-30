package lc0198

import (
	"math/rand"
	"testing"
)

// robBrute 枚举所有不相邻房屋的子集，仅用于小规模差分校验。
func robBrute(nums []int) int {
	n := len(nums)
	best := 0
	for mask := 0; mask < 1<<n; mask++ {
		if mask&(mask<<1) != 0 {
			continue
		}
		sum := 0
		for i := range nums {
			if mask&(1<<i) != 0 {
				sum += nums[i]
			}
		}
		if sum > best {
			best = sum
		}
	}
	return best
}

func TestRob(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want int
	}{
		{"classic-one", []int{1, 2, 3, 1}, 4},
		{"classic-two", []int{2, 7, 9, 3, 1}, 12},
		{"empty", nil, 0},
		{"one-house", []int{5}, 5},
		{"two-houses", []int{2, 2}, 2},
		{"all-zero", []int{0, 0, 0}, 0},
		{"take-both-ends", []int{2, 1, 1, 2}, 4},
		{"strictly-increasing", []int{1, 2, 3, 4, 5}, 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rob(tc.nums); got != tc.want {
				t.Errorf("rob(%v) = %d, want %d", tc.nums, got, tc.want)
			}
			if got := robDP(tc.nums); got != tc.want {
				t.Errorf("robDP(%v) = %d, want %d", tc.nums, got, tc.want)
			}
		})
	}
}

func TestRobDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024198))
	for iter := 0; iter < 400; iter++ {
		n := rng.Intn(13) // 保证 2^n 枚举可行
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(50)
		}
		want := robBrute(nums)
		if got := rob(nums); got != want {
			t.Fatalf("iter %d: rob(%v) = %d, want %d", iter, nums, got, want)
		}
		if got := robDP(nums); got != want {
			t.Fatalf("iter %d: robDP(%v) = %d, want %d", iter, nums, got, want)
		}
	}
}
