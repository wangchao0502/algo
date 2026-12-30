package lc0322

import (
	"math/rand"
	"testing"
)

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
			if got := coinChangeMemo(tc.coins, tc.amount); got != tc.want {
				t.Errorf("coinChangeMemo(%v, %d) = %d, want %d", tc.coins, tc.amount, got, tc.want)
			}
		})
	}
}

func TestCoinChangeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024322))
	for iter := 0; iter < 500; iter++ {
		coinCount := 1 + rng.Intn(4)
		coins := make([]int, coinCount)
		for i := range coins {
			coins[i] = 1 + rng.Intn(15)
		}
		amount := rng.Intn(81)
		want := coinChange(coins, amount)
		if got := coinChangeMemo(coins, amount); got != want {
			t.Fatalf("iter %d: coinChangeMemo(%v, %d) = %d, want %d", iter, coins, amount, got, want)
		}
	}
}
