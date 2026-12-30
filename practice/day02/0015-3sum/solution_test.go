package practice

import (
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"testing"
)

// canonicalTriples 对每个三元组内部排序，再对所有三元组排序，使比较与输出顺序无关。
func canonicalTriples(triples [][]int) [][]int {
	out := make([][]int, len(triples))
	for i, triple := range triples {
		out[i] = append([]int(nil), triple...)
		sort.Ints(out[i])
	}
	slices.SortFunc(out, func(a, b []int) int { return slices.Compare(a, b) })
	return out
}

// threeSumBrute 枚举所有下标三元组，仅用于测试对拍。
func threeSumBrute(nums []int) [][]int {
	n := len(nums)
	found := make(map[[3]int]struct{})
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				if nums[i]+nums[j]+nums[k] != 0 {
					continue
				}
				triple := [3]int{nums[i], nums[j], nums[k]}
				slices.Sort(triple[:])
				found[triple] = struct{}{}
			}
		}
	}
	result := make([][]int, 0, len(found))
	for triple := range found {
		result = append(result, []int{triple[0], triple[1], triple[2]})
	}
	return result
}

func TestThreeSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"示例", []int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{"全零三个", []int{0, 0, 0}, [][]int{{0, 0, 0}}},
		{"全零四个", []int{0, 0, 0, 0}, [][]int{{0, 0, 0}}},
		{"重复解", []int{-1, -1, 2}, [][]int{{-1, -1, 2}}},
		{"多重重复", []int{-2, 0, 1, 1, 2}, [][]int{{-2, 0, 2}, {-2, 1, 1}}},
		{"无解", []int{1, 2, 3}, [][]int{}},
		{"空数组", []int{}, [][]int{}},
		{"单元素", []int{0}, [][]int{}},
		{"两个元素", []int{-1, 1}, [][]int{}},
		{"含正负但无解", []int{-2, 1, 5, 6}, [][]int{}},
		{"只有两个零", []int{0, 0}, [][]int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := append([]int(nil), tc.nums...)
			got := threeSum(tc.nums)
			if !reflect.DeepEqual(canonicalTriples(got), canonicalTriples(tc.want)) {
				t.Fatalf("nums=%v: got %v, want %v", tc.nums, got, tc.want)
			}
			if !slices.Equal(tc.nums, original) {
				t.Fatalf("nums=%v: 输入被修改为 %v", original, tc.nums)
			}
		})
	}
}

// canForm 检查三元组的每个值是否都能由 nums 中不重复的下标提供。
func canForm(nums, triple []int) bool {
	counts := make(map[int]int, len(nums))
	for _, v := range nums {
		counts[v]++
	}
	for _, v := range triple {
		if counts[v] == 0 {
			return false
		}
		counts[v]--
	}
	return true
}

// TestThreeSumRandomized 用固定随机种子与暴力枚举对拍，并校验每个三元组：
// 长度为 3、和为 0、下标可满足、整体不重复。
func TestThreeSumRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(15))
	for range 400 {
		n := rng.Intn(10)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(9) - 4
		}
		original := append([]int(nil), nums...)
		want := canonicalTriples(threeSumBrute(nums))
		got := canonicalTriples(threeSum(nums))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("nums=%v: got %v, want %v", nums, got, want)
		}
		if !slices.Equal(nums, original) {
			t.Fatalf("nums=%v: 输入被修改为 %v", original, nums)
		}
		for k, triple := range got {
			if len(triple) != 3 {
				t.Fatalf("nums=%v: 三元组 %v 长度不是 3", nums, triple)
			}
			if triple[0]+triple[1]+triple[2] != 0 {
				t.Fatalf("nums=%v: 三元组 %v 之和不为 0", nums, triple)
			}
			if !canForm(nums, triple) {
				t.Fatalf("nums=%v: 三元组 %v 无法由不重复下标组成", nums, triple)
			}
			if k > 0 && slices.Equal(got[k-1], triple) {
				t.Fatalf("nums=%v: 出现重复三元组 %v", nums, triple)
			}
		}
	}
}
