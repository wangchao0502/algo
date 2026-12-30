package practice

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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := make([]int, len(tt.nums))
			copy(original, tt.nums)
			got := normalizeSubsets(subsets(tt.nums))
			want := normalizeSubsets(tt.want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("subsets(%v) = %v, want %v", tt.nums, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Fatalf("subsets(%v) 修改了输入为 %v", original, tt.nums)
			}
		})
	}
}

// bruteSubsets 用二进制位掩码枚举每个元素选或不选，作为对拍参照。
func bruteSubsets(nums []int) [][]int {
	n := len(nums)
	result := make([][]int, 0, 1<<n)
	for mask := 0; mask < 1<<n; mask++ {
		subset := make([]int, 0, n)
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				subset = append(subset, nums[i])
			}
		}
		result = append(result, subset)
	}
	return result
}

// TestSubsetsProperties 校验 n=0..10 时结果数为 2^n、无重复、每个子集都是 nums 的子集，并与位掩码暴力解一致。
func TestSubsetsProperties(t *testing.T) {
	for n := 0; n <= 10; n++ {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i
		}
		got := normalizeSubsets(subsets(nums))
		want := normalizeSubsets(bruteSubsets(nums))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("n=%d: subsets = %v, want %v", n, got, want)
		}
		if len(got) != 1<<n {
			t.Fatalf("n=%d: 子集数量 = %d, want %d", n, len(got), 1<<n)
		}
		seen := make(map[string]struct{}, len(got))
		for _, subset := range got {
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
