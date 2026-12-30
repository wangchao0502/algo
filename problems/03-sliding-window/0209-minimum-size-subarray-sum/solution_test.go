package lc0209

import (
	"math/rand"
	"testing"
)

func TestMinSubArrayLen(t *testing.T) {
	solvers := []struct {
		name string
		fn   func(int, []int) int
	}{
		{"slidingWindow", minSubArrayLen},
		{"prefixBinary", minSubArrayLenPrefixBinary},
	}
	cases := []struct {
		name   string
		target int
		nums   []int
		want   int
	}{
		{"example1", 7, []int{2, 3, 1, 2, 4, 3}, 2},
		{"example2", 4, []int{1, 4, 4}, 1},
		{"example3", 11, []int{1, 1, 1, 1, 1, 1, 1, 1}, 0},
		{"empty", 5, []int{}, 0},
		{"nil", 5, nil, 0},
		{"single equal", 5, []int{5}, 1},
		{"single too small", 5, []int{4}, 0},
		{"whole array", 15, []int{1, 2, 3, 4, 5}, 5},
		{"prefix and suffix", 11, []int{1, 2, 3, 4, 5}, 3},
		{"all equal pair", 4, []int{2, 2, 2}, 2},
		{"target zero", 0, []int{1, 2, 3}, 0},
		{"target negative", -3, []int{1, 2, 3}, 0},
		{"no solution with big target", 100, []int{3, 1, 4, 1, 5}, 0},
		{"sum exactly at end", 10, []int{1, 2, 3, 4}, 4},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				if got := solver.fn(tc.target, tc.nums); got != tc.want {
					t.Fatalf("minSubArrayLen(%d, %v) = %d, want %d", tc.target, tc.nums, got, tc.want)
				}
			})
		}
	}
}

// TestMinSubArrayLenDifferential 用固定种子生成小规模正整数数组，
// 比较滑动窗口与“前缀和 + 二分”，并用暴力枚举校验最短长度。
func TestMinSubArrayLenDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for iter := 0; iter < 600; iter++ {
		n := r.Intn(15)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = r.Intn(10) + 1
		}
		target := r.Intn(40) + 1

		got1 := minSubArrayLen(target, nums)
		got2 := minSubArrayLenPrefixBinary(target, nums)
		want := bruteMinLen(target, nums)
		if got1 != want || got2 != want {
			t.Fatalf("target=%d nums=%v: slidingWindow=%d, prefixBinary=%d, brute=%d", target, nums, got1, got2, want)
		}
	}
}

func bruteMinLen(target int, nums []int) int {
	best := len(nums) + 1
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum >= target && j-i+1 < best {
				best = j - i + 1
			}
		}
	}
	if best == len(nums)+1 {
		return 0
	}
	return best
}
