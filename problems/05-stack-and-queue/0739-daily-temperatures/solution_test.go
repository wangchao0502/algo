package lc0739

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestDailyTemperatures(t *testing.T) {
	solvers := []struct {
		name string
		fn   func([]int) []int
	}{
		{"monotonicStack", dailyTemperatures},
		{"bruteForce", dailyTemperaturesBruteForce},
	}
	cases := []struct {
		name string
		temp []int
		want []int
	}{
		{"example", []int{73, 74, 75, 71, 69, 72, 76, 73}, []int{1, 1, 4, 2, 1, 1, 0, 0}},
		{"strictly increasing", []int{30, 40, 50, 60}, []int{1, 1, 1, 0}},
		{"strictly decreasing", []int{90, 60, 30}, []int{0, 0, 0}},
		{"all equal", []int{40, 40, 40, 40}, []int{0, 0, 0, 0}},
		{"equal then higher", []int{50, 50, 51}, []int{2, 1, 0}},
		{"three equal then higher", []int{30, 30, 30, 31}, []int{3, 2, 1, 0}},
		{"single", []int{50}, []int{0}},
		{"empty", []int{}, []int{}},
		{"nil", nil, []int{}},
		{"valley then peak", []int{60, 50, 60, 70}, []int{3, 1, 1, 0}},
		{"last is max", []int{34, 33, 32, 35}, []int{3, 2, 1, 0}},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				got := solver.fn(tc.temp)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("dailyTemperatures(%v) = %v, want %v", tc.temp, got, tc.want)
				}
			})
		}
	}
}

// TestDailyTemperaturesDifferential 用固定种子随机温度序列比较单调栈、暴力与 O(n^2) 标准解。
func TestDailyTemperaturesDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for iter := 0; iter < 600; iter++ {
		n := r.Intn(30)
		temps := make([]int, n)
		for i := range temps {
			temps[i] = 30 + r.Intn(71)
		}
		got1 := dailyTemperatures(temps)
		got2 := dailyTemperaturesBruteForce(temps)
		if !reflect.DeepEqual(got1, got2) {
			t.Fatalf("temperatures=%v: stack=%v, brute=%v", temps, got1, got2)
		}
	}
}
