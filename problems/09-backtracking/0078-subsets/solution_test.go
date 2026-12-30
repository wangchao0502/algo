package lc0078

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func subsetKey(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

// normalizeSubsets 复制每组、在组内升序，再按字符串键排序，消除枚举顺序的影响。
func normalizeSubsets(groups [][]int) [][]int {
	out := make([][]int, 0, len(groups))
	for _, group := range groups {
		normalized := make([]int, len(group))
		copy(normalized, group)
		sort.Ints(normalized)
		out = append(out, normalized)
	}
	sort.Slice(out, func(i, j int) bool {
		return subsetKey(out[i]) < subsetKey(out[j])
	})
	return out
}

func TestSubsets(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"三个元素", []int{1, 2, 3}, [][]int{{}, {1}, {2}, {3}, {1, 2}, {1, 3}, {2, 3}, {1, 2, 3}}},
		{"单个元素", []int{1}, [][]int{{}, {1}}},
		{"空数组", []int{}, [][]int{{}}},
		{"包含零", []int{0}, [][]int{{}, {0}}},
		{"两个元素", []int{1, 2}, [][]int{{}, {1}, {2}, {1, 2}}},
		{"包含负数且无序", []int{-1, 5}, [][]int{{}, {-1}, {5}, {-1, 5}}},
	}
	impls := []struct {
		name string
		fn   func([]int) [][]int
	}{
		{"subsets", subsets},
		{"subsetsIterative", subsetsIterative},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				original := make([]int, len(tt.nums))
				copy(original, tt.nums)
				got := normalizeSubsets(impl.fn(tt.nums))
				want := normalizeSubsets(tt.want)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s(%v) = %v, want %v", impl.name, tt.nums, got, tt.want)
				}
				if !reflect.DeepEqual(tt.nums, original) {
					t.Fatalf("%s(%v) 修改了输入为 %v", impl.name, original, tt.nums)
				}
			})
		}
	}
}

// TestSubsetsProperties 校验 n=0..10 时结果数为 2^n、无重复、每个子集都是 nums 的子集，且两种实现一致。
func TestSubsetsProperties(t *testing.T) {
	for n := 0; n <= 10; n++ {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i
		}
		first := normalizeSubsets(subsets(nums))
		second := normalizeSubsets(subsetsIterative(nums))
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("n=%d: subsets 与 subsetsIterative 结果不同", n)
		}
		if len(first) != 1<<n {
			t.Fatalf("n=%d: 子集数量 = %d, want %d", n, len(first), 1<<n)
		}
		seen := make(map[string]struct{}, len(first))
		for _, subset := range first {
			key := subsetKey(subset)
			if _, ok := seen[key]; ok {
				t.Fatalf("n=%d: 子集重复 %v", n, subset)
			}
			seen[key] = struct{}{}
			for i, value := range subset {
				if value < 0 || value >= n || (i > 0 && value <= subset[i-1]) {
					t.Fatalf("n=%d: %v 不是 0..n-1 的有效子集", n, subset)
				}
			}
		}
	}
}
