package lc0041

import (
	"math/rand"
	"slices"
	"testing"
)

var firstMissingPositiveImpls = []struct {
	name    string
	inPlace bool
	fn      func([]int) int
}{
	{"firstMissingPositive", true, firstMissingPositive},
	{"firstMissingPositiveHash", false, firstMissingPositiveHash},
}

func TestFirstMissingPositive(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"示例一", []int{1, 2, 0}, 3},
		{"示例二", []int{3, 4, -1, 1}, 2},
		{"示例三", []int{7, 8, 9, 11, 12}, 1},
		{"空数组", []int{}, 1},
		{"单元素一", []int{1}, 2},
		{"单元素二", []int{2}, 1},
		{"单元素零", []int{0}, 1},
		{"单元素负数", []int{-1}, 1},
		{"重复值", []int{1, 1}, 2},
		{"全同二", []int{2, 2, 2}, 1},
		{"完整连续", []int{1, 2, 3, 4, 5}, 6},
		{"乱序完整", []int{3, 1, 2}, 4},
		{"缺一", []int{2, 3, 4}, 1},
		{"缺五", []int{1, 2, 3, 4, 6}, 5},
		{"含负数", []int{3, -1, 1, 2}, 4},
		{"全负数", []int{-1, -2, -3}, 1},
		{"缺三", []int{2, 1, 4}, 3},
		{"大值越界", []int{100000, 1, 2}, 3},
	}
	for _, impl := range firstMissingPositiveImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]int(nil), tc.nums...)
				nums := append([]int(nil), tc.nums...)
				got := impl.fn(nums)
				if got != tc.want {
					t.Fatalf("nums=%v: got %d, want %d", original, got, tc.want)
				}
				if impl.inPlace {
					assertInPlaceState(t, original, nums)
				} else if !slices.Equal(nums, original) {
					t.Fatalf("nums=%v: 哈希实现不应修改输入，实际变为 %v", original, nums)
				}
			})
		}
	}
}

// assertInPlaceState 检查原地交换的两个后置条件：
// 1. 元素多重集合不变（只发生了交换）；
// 2. 每个位置上的值要么已归位，要么越界，要么是某个已归位值的重复副本。
func assertInPlaceState(t *testing.T, input, got []int) {
	t.Helper()
	n := len(input)
	sortedInput := append([]int(nil), input...)
	sortedGot := append([]int(nil), got...)
	slices.Sort(sortedInput)
	slices.Sort(sortedGot)
	if !slices.Equal(sortedInput, sortedGot) {
		t.Fatalf("input=%v: 原地操作改变了元素多重集合，得到 %v", input, got)
	}
	for i, v := range got {
		if v == i+1 {
			continue
		}
		if v < 1 || v > n {
			continue
		}
		if got[v-1] == v {
			continue // 重复值：它的某个副本已经归位。
		}
		t.Fatalf("input=%v: 结果 %v 中下标 %d 的合法值 %d 既未归位也没有已归位的同值副本", input, got, i, v)
	}
}

// TestFirstMissingPositiveRandomized 用固定随机种子比较两种实现，并验证原地实现的数组状态。
func TestFirstMissingPositiveRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(41))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(13)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = rng.Intn(16) - 5
		}
		want := firstMissingPositiveHash(nums)
		for _, impl := range firstMissingPositiveImpls {
			gotNums := append([]int(nil), nums...)
			got := impl.fn(gotNums)
			if got != want {
				t.Fatalf("%s: nums=%v: got %d, want %d", impl.name, nums, got, want)
			}
			if impl.inPlace {
				assertInPlaceState(t, nums, gotNums)
			} else if !slices.Equal(gotNums, nums) {
				t.Fatalf("%s: nums=%v: 不应修改输入，实际变为 %v", impl.name, nums, gotNums)
			}
		}
	}
}
