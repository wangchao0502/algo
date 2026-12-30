package lc0239

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestMaxSlidingWindow(t *testing.T) {
	solvers := []struct {
		name string
		fn   func([]int, int) []int
	}{
		{"monotonicDeque", maxSlidingWindow},
		{"maxHeap", maxSlidingWindowHeap},
	}
	cases := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{"example", []int{1, 3, -1, -3, 5, 3, 6, 7}, 3, []int{3, 3, 5, 5, 6, 7}},
		{"single window k=1", []int{1, -1}, 1, []int{1, -1}},
		{"single element", []int{1}, 1, []int{1}},
		{"k equals n", []int{9, 11}, 2, []int{11}},
		{"decreasing", []int{4, 3, 2, 1}, 2, []int{4, 3, 2}},
		{"increasing", []int{1, 2, 3, 4}, 2, []int{2, 3, 4}},
		{"all equal", []int{5, 5, 5, 5}, 2, []int{5, 5, 5}},
		{"negatives", []int{-5, -2, -8, -1}, 2, []int{-2, -2, -1}},
		{"k zero", []int{1, 2, 3}, 0, nil},
		{"k negative", []int{1, 2, 3}, -1, nil},
		{"k larger than n", []int{1, 2, 3}, 4, nil},
		{"empty", []int{}, 2, nil},
		{"nil", nil, 2, nil},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				got := solver.fn(tc.nums, tc.k)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("maxSlidingWindow(%v, %d) = %v, want %v", tc.nums, tc.k, got, tc.want)
				}
			})
		}
	}
}

// TestMaxSlidingWindowDifferential 用固定种子随机数组比较单调队列、最大堆与暴力解。
func TestMaxSlidingWindowDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for iter := 0; iter < 600; iter++ {
		n := r.Intn(25) + 1
		nums := make([]int, n)
		for i := range nums {
			nums[i] = r.Intn(21) - 10
		}
		k := r.Intn(n) + 1

		got1 := maxSlidingWindow(nums, k)
		got2 := maxSlidingWindowHeap(nums, k)
		want := bruteSlidingMax(nums, k)
		if !reflect.DeepEqual(got1, want) || !reflect.DeepEqual(got2, want) {
			t.Fatalf("nums=%v k=%d: deque=%v heap=%v brute=%v", nums, k, got1, got2, want)
		}
	}
}

func bruteSlidingMax(nums []int, k int) []int {
	result := make([]int, 0, len(nums)-k+1)
	for i := 0; i+k <= len(nums); i++ {
		mx := nums[i]
		for j := i + 1; j < i+k; j++ {
			if nums[j] > mx {
				mx = nums[j]
			}
		}
		result = append(result, mx)
	}
	return result
}
