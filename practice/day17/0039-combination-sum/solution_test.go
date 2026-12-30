package practice

import (
	"math/rand"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func combinationKey(combination []int) string {
	parts := make([]string, len(combination))
	for i, value := range combination {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

// normalizeCombinations 把每组内部升序排列，再按字符串键排序，消除枚举顺序的影响。
func normalizeCombinations(groups [][]int) [][]int {
	out := make([][]int, 0, len(groups))
	for _, group := range groups {
		normalized := make([]int, len(group))
		copy(normalized, group)
		sort.Ints(normalized)
		out = append(out, normalized)
	}
	sort.Slice(out, func(i, j int) bool {
		return combinationKey(out[i]) < combinationKey(out[j])
	})
	return out
}

func TestCombinationSum(t *testing.T) {
	tests := []struct {
		name       string
		candidates []int
		target     int
		want       [][]int
	}{
		{"示例一", []int{2, 3, 6, 7}, 7, [][]int{{2, 2, 3}, {7}}},
		{"示例二", []int{2, 3, 5}, 8, [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}}},
		{"无解_目标小于最小候选", []int{2}, 1, [][]int{}},
		{"单个元素恰好等于目标", []int{2}, 2, [][]int{{2}}},
		{"只用一个数重复", []int{1}, 2, [][]int{{1, 1}}},
		{"候选无序", []int{7, 3, 2}, 7, [][]int{{2, 2, 3}, {7}}},
		{"目标为零的空组合", []int{2, 3}, 0, [][]int{{}}},
		{"负目标无解", []int{2, 3}, -1, [][]int{}},
		{"恰好一个候选等于目标", []int{5}, 5, [][]int{{5}}},
		{"多组解", []int{3, 4, 5}, 9, [][]int{{3, 3, 3}, {4, 5}}},
		{"重复选用多次", []int{2, 4, 6}, 8, [][]int{{2, 2, 2, 2}, {2, 2, 4}, {2, 6}, {4, 4}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidates := append([]int(nil), tt.candidates...)
			got := normalizeCombinations(combinationSum(candidates, tt.target))
			want := normalizeCombinations(tt.want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("combinationSum(%v, %d) = %v, want %v", tt.candidates, tt.target, got, tt.want)
			}
			if !reflect.DeepEqual(candidates, tt.candidates) {
				t.Fatalf("combinationSum(%v, %d) 修改了输入为 %v", tt.candidates, tt.target, candidates)
			}
		})
	}
}

// bruteCombinationSum 不排序，直接枚举所有下标不减、可重复选取的组合。
func bruteCombinationSum(candidates []int, target int) [][]int {
	result := make([][]int, 0)
	if target < 0 {
		return result
	}
	path := make([]int, 0)
	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			result = append(result, append([]int(nil), path...))
			return
		}
		for i := start; i < len(candidates); i++ {
			if candidates[i] > remain {
				continue
			}
			path = append(path, candidates[i])
			dfs(i, remain-candidates[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return result
}

// TestCombinationSumRandomized 用固定种子生成互异候选数与目标，与暴力枚举对拍并检查输入未被修改。
func TestCombinationSumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(20251230))
	for iteration := range 200 {
		permutation := rng.Perm(8)
		count := 1 + rng.Intn(4)
		candidates := make([]int, 0, count)
		for _, value := range permutation[:count] {
			candidates = append(candidates, value+2)
		}
		target := rng.Intn(13)
		want := normalizeCombinations(bruteCombinationSum(candidates, target))
		input := append([]int(nil), candidates...)
		got := normalizeCombinations(combinationSum(input, target))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("iteration=%d combinationSum(%v, %d) = %v, want %v", iteration, candidates, target, got, want)
		}
		if !reflect.DeepEqual(input, candidates) {
			t.Fatalf("iteration=%d combinationSum(%v, %d) 修改了输入为 %v", iteration, candidates, target, input)
		}
	}
}
