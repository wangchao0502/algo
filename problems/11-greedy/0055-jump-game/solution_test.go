package lc0055

import (
	"math/rand"
	"testing"
)

// canJumpBFS 用 BFS 标记所有可达下标，作为独立参考实现。
func canJumpBFS(nums []int) bool {
	n := len(nums)
	if n == 0 {
		return true
	}
	seen := make([]bool, n)
	seen[0] = true
	queue := []int{0}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for step := 1; step <= nums[cur] && cur+step < n; step++ {
			next := cur + step
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return seen[n-1]
}

func TestCanJump(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want bool
	}{
		{"classic-yes", []int{2, 3, 1, 1, 4}, true},
		{"classic-no", []int{3, 2, 1, 0, 4}, false},
		{"single-zero", []int{0}, true},
		{"single-one", []int{1}, true},
		{"empty", nil, true},
		{"zero-then-one", []int{0, 1}, false},
		{"one-then-zero", []int{1, 0}, true},
		{"jump-to-end-with-zero", []int{2, 0, 1}, true},
		{"trapped", []int{1, 0, 0}, false},
		{"all-ones", []int{1, 1, 1, 1}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := canJump(tc.nums); got != tc.want {
				t.Errorf("canJump(%v) = %v, want %v", tc.nums, got, tc.want)
			}
			if got := canJumpDP(tc.nums); got != tc.want {
				t.Errorf("canJumpDP(%v) = %v, want %v", tc.nums, got, tc.want)
			}
		})
	}
}

func TestCanJumpDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024055))
	for iter := 0; iter < 600; iter++ {
		n := rng.Intn(11)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(5)
		}
		want := canJumpBFS(nums)
		if got := canJump(nums); got != want {
			t.Fatalf("iter %d: canJump(%v) = %v, want %v", iter, nums, got, want)
		}
		if got := canJumpDP(nums); got != want {
			t.Fatalf("iter %d: canJumpDP(%v) = %v, want %v", iter, nums, got, want)
		}
	}
}
