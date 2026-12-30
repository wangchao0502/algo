package practice

import (
	"math/rand"
	"testing"
)

// coinChangeBrute 在金额上做 BFS，作为独立参考实现。
func coinChangeBrute(coins []int, amount int) int {
	if amount < 0 {
		return -1
	}
	dist := make([]int, amount+1)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	queue := []int{0}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, c := range coins {
			if c <= 0 {
				continue
			}
			next := cur + c
			if next <= amount && dist[next] == -1 {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist[amount]
}

func TestCoinChange(t *testing.T) {
	cases := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{"classic", []int{1, 2, 5}, 11, 3},
		{"impossible", []int{2}, 3, -1},
		{"zero-amount", []int{1}, 0, 0},
		{"zero-amount-no-coins", nil, 0, 0},
		{"no-coins-positive", nil, 5, -1},
		{"one-coin", []int{1}, 1, 1},
		{"greedy-fails", []int{1, 3, 4}, 6, 2},
		{"classic-large", []int{186, 419, 83, 408}, 6249, 20},
		{"cannot-make-7", []int{3, 5}, 7, -1},
		{"make-8", []int{3, 5}, 8, 2},
		{"duplicate-coins", []int{2, 2}, 4, 2},
		{"many-ones", []int{1}, 100, 100},
		{"unsorted-coins", []int{5, 2, 1}, 11, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := coinChange(tc.coins, tc.amount); got != tc.want {
				t.Errorf("coinChange(%v, %d) = %d, want %d", tc.coins, tc.amount, got, tc.want)
			}
		})
	}
}

func TestCoinChangeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024322))
	for iter := range 500 {
		coinCount := 1 + rng.Intn(4)
		coins := make([]int, coinCount)
		for i := range coins {
			coins[i] = 1 + rng.Intn(15)
		}
		amount := rng.Intn(81)
		want := coinChangeBrute(coins, amount)
		if got := coinChange(coins, amount); got != want {
			t.Fatalf("iter %d: coinChange(%v, %d) = %d, want %d", iter, coins, amount, got, want)
		}
	}
}
