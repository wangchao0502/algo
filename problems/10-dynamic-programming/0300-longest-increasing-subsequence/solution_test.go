package lc0300

import (
	"math/rand"
	"testing"
)

// lisBrute 枚举所有下标子集，判断是否为严格递增子序列，仅用于小规模校验。
func lisBrute(nums []int) int {
	n := len(nums)
	best := 0
	for mask := 1; mask < 1<<n; mask++ {
		length := 0
		hasLast := false
		last := 0
		ok := true
		for i := range nums {
			if mask&(1<<i) == 0 {
				continue
			}
			if hasLast && nums[i] <= last {
				ok = false
				break
			}
			last = nums[i]
			hasLast = true
			length++
		}
		if ok && length > best {
			best = length
		}
	}
	return best
}

func TestLengthOfLIS(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{"another", []int{0, 1, 0, 3, 2, 3}, 4},
		{"all-equal", []int{7, 7, 7, 7}, 1},
		{"empty", nil, 0},
		{"single", []int{1}, 1},
		{"increasing", []int{1, 2, 3, 4}, 4},
		{"decreasing", []int{4, 3, 2, 1}, 1},
		{"negative", []int{-2, -1, -3}, 2},
		{"duplicates", []int{1, 2, 2, 3}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lengthOfLIS(tc.nums); got != tc.want {
				t.Errorf("lengthOfLIS(%v) = %d, want %d", tc.nums, got, tc.want)
			}
			if got := lengthOfLISBinarySearch(tc.nums); got != tc.want {
				t.Errorf("lengthOfLISBinarySearch(%v) = %d, want %d", tc.nums, got, tc.want)
			}
		})
	}
}

func TestLengthOfLISDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024300))
	for iter := 0; iter < 250; iter++ {
		n := rng.Intn(13) // 保证 2^n 子集枚举可行
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		want := lisBrute(nums)
		if got := lengthOfLIS(nums); got != want {
			t.Fatalf("iter %d: lengthOfLIS(%v) = %d, want %d", iter, nums, got, want)
		}
		if got := lengthOfLISBinarySearch(nums); got != want {
			t.Fatalf("iter %d: lengthOfLISBinarySearch(%v) = %d, want %d", iter, nums, got, want)
		}
	}
}
