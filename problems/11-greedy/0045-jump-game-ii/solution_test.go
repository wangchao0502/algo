package lc0045

import (
	"math/rand"
	"testing"
)

// jumpBFS 把所有跳跃方案看成无权图上的最短路，作为独立参考实现。
func jumpBFS(nums []int) int {
	n := len(nums)
	if n <= 1 {
		return 0
	}
	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	queue := []int{0}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for step := 1; step <= nums[cur] && cur+step < n; step++ {
			next := cur + step
			if dist[next] == -1 {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist[n-1]
}

func TestJump(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{2, 3, 1, 1, 4}, 2},
		{"with-zero", []int{2, 3, 0, 1, 4}, 2},
		{"single-zero", []int{0}, 0},
		{"single-one", []int{1}, 0},
		{"empty", nil, 0},
		{"one-jump-covers-all", []int{2, 0, 0}, 1},
		{"one-jump-exact", []int{5, 0, 0, 0, 0, 0}, 1},
		{"all-ones", []int{1, 1, 1, 1}, 3},
		{"unreachable-stuck", []int{1, 0, 5}, -1},
		{"unreachable-gap", []int{2, 0, 0, 1}, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := jump(tc.nums); got != tc.want {
				t.Errorf("jump(%v) = %d, want %d", tc.nums, got, tc.want)
			}
			if got := jumpDP(tc.nums); got != tc.want {
				t.Errorf("jumpDP(%v) = %d, want %d", tc.nums, got, tc.want)
			}
		})
	}
}

func TestJumpDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024045))
	for iter := 0; iter < 600; iter++ {
		n := rng.Intn(11)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(5)
		}
		want := jumpBFS(nums)
		if got := jump(nums); got != want {
			t.Fatalf("iter %d: jump(%v) = %d, want %d", iter, nums, got, want)
		}
		if got := jumpDP(nums); got != want {
			t.Fatalf("iter %d: jumpDP(%v) = %d, want %d", iter, nums, got, want)
		}
	}
}
