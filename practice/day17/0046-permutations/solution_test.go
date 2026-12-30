package practice

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func permutationKey(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

// normalizePermutations 复制每个排列并按字符串键排序，避免依赖枚举顺序。
func normalizePermutations(groups [][]int) [][]int {
	out := make([][]int, 0, len(groups))
	for _, group := range groups {
		out = append(out, append([]int(nil), group...))
	}
	sort.Slice(out, func(i, j int) bool {
		return permutationKey(out[i]) < permutationKey(out[j])
	})
	return out
}

func TestPermute(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"三个元素", []int{1, 2, 3}, [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}}},
		{"两个元素", []int{0, 1}, [][]int{{0, 1}, {1, 0}}},
		{"单个元素", []int{1}, [][]int{{1}}},
		{"空数组", []int{}, [][]int{{}}},
		{"包含负数", []int{-1, 0, 1}, [][]int{
			{-1, 0, 1}, {-1, 1, 0}, {0, -1, 1}, {0, 1, -1}, {1, -1, 0}, {1, 0, -1},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := make([]int, len(tt.nums))
			copy(original, tt.nums)
			got := normalizePermutations(permute(tt.nums))
			want := normalizePermutations(tt.want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("permute(%v) = %v, want %v", tt.nums, got, tt.want)
			}
			if !reflect.DeepEqual(tt.nums, original) {
				t.Fatalf("permute(%v) 修改了输入为 %v", original, tt.nums)
			}
		})
	}
}

// brutePermute 逐个把新元素插入已有排列的每个位置，独立枚举全部排列。
func brutePermute(nums []int) [][]int {
	permutations := [][]int{{}}
	for _, value := range nums {
		next := make([][]int, 0, len(permutations)*(len(nums)+1))
		for _, permutation := range permutations {
			for i := 0; i <= len(permutation); i++ {
				candidate := make([]int, 0, len(permutation)+1)
				candidate = append(candidate, permutation[:i]...)
				candidate = append(candidate, value)
				candidate = append(candidate, permutation[i:]...)
				next = append(next, candidate)
			}
		}
		permutations = next
	}
	return permutations
}

// TestPermuteProperties 用插入法暴力解对拍，并校验 n! 个排列、互不重复、每个都是原数组的置换。
func TestPermuteProperties(t *testing.T) {
	factorial := 1
	for n := 0; n <= 6; n++ {
		if n > 0 {
			factorial *= n
		}
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i
		}
		got := normalizePermutations(permute(nums))
		want := normalizePermutations(brutePermute(nums))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("n=%d: permute = %v, want %v", n, got, want)
		}
		if len(got) != factorial {
			t.Fatalf("n=%d: 排列数 = %d, want %d", n, len(got), factorial)
		}
		seen := make(map[string]struct{}, len(got))
		for _, permutation := range got {
			key := permutationKey(permutation)
			if _, ok := seen[key]; ok {
				t.Fatalf("n=%d: 排列重复 %v", n, permutation)
			}
			seen[key] = struct{}{}
			if len(permutation) != n {
				t.Fatalf("n=%d: 排列长度错误 %v", n, permutation)
			}
			present := make([]bool, n)
			for _, value := range permutation {
				if value < 0 || value >= n || present[value] {
					t.Fatalf("n=%d: %v 不是 0..n-1 的置换", n, permutation)
				}
				present[value] = true
			}
		}
	}
}
