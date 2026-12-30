package lc0121

import (
	"math/rand"
	"testing"
)

// maxProfitBrute 枚举所有买卖日对，仅用于差分校验。
func maxProfitBrute(prices []int) int {
	best := 0
	for i := range prices {
		for j := i + 1; j < len(prices); j++ {
			if profit := prices[j] - prices[i]; profit > best {
				best = profit
			}
		}
	}
	return best
}

func TestMaxProfit(t *testing.T) {
	cases := []struct {
		name   string
		prices []int
		want   int
	}{
		{"classic", []int{7, 1, 5, 3, 6, 4}, 5},
		{"decreasing", []int{7, 6, 4, 3, 1}, 0},
		{"empty", nil, 0},
		{"one-day", []int{5}, 0},
		{"two-days-up", []int{1, 2}, 1},
		{"two-days-down", []int{2, 1}, 0},
		{"all-equal", []int{3, 3, 3}, 0},
		{"buy-at-start", []int{1, 5, 3, 4}, 4},
		{"buy-at-end", []int{5, 4, 3, 1, 9}, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maxProfit(tc.prices); got != tc.want {
				t.Errorf("maxProfit(%v) = %d, want %d", tc.prices, got, tc.want)
			}
			if got := maxProfitDP(tc.prices); got != tc.want {
				t.Errorf("maxProfitDP(%v) = %d, want %d", tc.prices, got, tc.want)
			}
		})
	}
}

func TestMaxProfitDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024121))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(25)
		prices := make([]int, n)
		for i := range prices {
			prices[i] = rng.Intn(1000)
		}
		want := maxProfitBrute(prices)
		if got := maxProfit(prices); got != want {
			t.Fatalf("iter %d: maxProfit(%v) = %d, want %d", iter, prices, got, want)
		}
		if got := maxProfitDP(prices); got != want {
			t.Fatalf("iter %d: maxProfitDP(%v) = %d, want %d", iter, prices, got, want)
		}
	}
}
