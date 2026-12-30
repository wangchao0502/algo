package practice

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestMaxSlidingWindow(t *testing.T) {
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := maxSlidingWindow(tc.nums, tc.k)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("maxSlidingWindow(%v, %d) = %v, want %v", tc.nums, tc.k, got, tc.want)
			}
		})
	}
}

// TestMaxSlidingWindowDifferential 用固定种子随机数组与暴力解对拍。
func TestMaxSlidingWindowDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for range 600 {
		n := r.Intn(25) + 1
		nums := make([]int, n)
		for i := range nums {
			nums[i] = r.Intn(21) - 10
		}
		k := r.Intn(n) + 1

		got := maxSlidingWindow(nums, k)
		want := bruteSlidingMax(nums, k)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("maxSlidingWindow(%v, %d) = %v, want %v", nums, k, got, want)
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
