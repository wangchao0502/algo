package lc0001

import (
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"testing"
)

var twoSumImpls = []struct {
	name string
	fn   func([]int, int) []int
}{
	{"twoSum", twoSum},
	{"twoSumBruteForce", twoSumBruteForce},
}

// normalizePair 把返回的下标对按升序排列，避免测试依赖实现的返回顺序。
func normalizePair(p []int) []int {
	if len(p) != 2 {
		return p
	}
	out := append([]int(nil), p...)
	sort.Ints(out)
	return out
}

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{"示例一", []int{2, 7, 11, 15}, 9, []int{0, 1}},
		{"示例二", []int{3, 2, 4}, 6, []int{1, 2}},
		{"重复值", []int{3, 3}, 6, []int{0, 1}},
		{"负数", []int{-3, 4, 3, 90}, 0, []int{0, 2}},
		{"零", []int{0, 4, 3, 0}, 0, []int{0, 3}},
		{"目标在两端", []int{1, 3, 5, 9}, 10, []int{0, 3}},
		{"无解", []int{1, 2, 3}, 100, nil},
		{"空数组", []int{}, 0, nil},
		{"单元素", []int{5}, 5, nil},
	}
	for _, impl := range twoSumImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]int(nil), tc.nums...)
				got := impl.fn(tc.nums, tc.target)
				if !reflect.DeepEqual(normalizePair(got), normalizePair(tc.want)) {
					t.Fatalf("nums=%v target=%d: got %v, want %v", tc.nums, tc.target, got, tc.want)
				}
				if !slices.Equal(tc.nums, original) {
					t.Fatalf("nums=%v target=%d: 输入被修改为 %v", original, tc.target, tc.nums)
				}
			})
		}
	}
}

// TestTwoSumRandomized 用固定随机种子做差分测试：两种实现都必须返回合法下标对，
// 且“是否无解”必须一致。存在多组答案时只校验合法性，不比较具体下标。
func TestTwoSumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(9)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(21) - 10
		}
		target := rng.Intn(31) - 15

		exists := false
		for i := 0; i < n && !exists; i++ {
			for j := i + 1; j < n; j++ {
				if nums[i]+nums[j] == target {
					exists = true
					break
				}
			}
		}

		for _, impl := range twoSumImpls {
			got := impl.fn(nums, target)
			if got == nil {
				if exists {
					t.Fatalf("%s: nums=%v target=%d 存在答案却返回 nil", impl.name, nums, target)
				}
				continue
			}
			if len(got) != 2 {
				t.Fatalf("%s: nums=%v target=%d 返回长度 %d，期望 2", impl.name, nums, target, len(got))
			}
			i, j := got[0], got[1]
			if i < 0 || i >= n || j < 0 || j >= n || i == j {
				t.Fatalf("%s: nums=%v target=%d 返回非法下标 %v", impl.name, nums, target, got)
			}
			if nums[i]+nums[j] != target {
				t.Fatalf("%s: nums=%v target=%d 返回 %v，元素和为 %d", impl.name, nums, target, got, nums[i]+nums[j])
			}
		}
	}
}
