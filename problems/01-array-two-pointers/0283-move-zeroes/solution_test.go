package lc0283

import (
	"math/rand"
	"slices"
	"testing"
)

var moveZeroesImpls = []struct {
	name string
	fn   func([]int)
}{
	{"moveZeroes", moveZeroes},
	{"moveZeroesSwap", moveZeroesSwap},
}

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"示例", []int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0}},
		{"空数组", []int{}, []int{}},
		{"单元素零", []int{0}, []int{0}},
		{"单元素非零", []int{1}, []int{1}},
		{"全零", []int{0, 0, 0}, []int{0, 0, 0}},
		{"全非零", []int{1, 2, 3}, []int{1, 2, 3}},
		{"零在末尾", []int{1, 2, 0}, []int{1, 2, 0}},
		{"前导零", []int{0, 0, 1}, []int{1, 0, 0}},
		{"交替", []int{0, 1, 0, 2, 0, 3}, []int{1, 2, 3, 0, 0, 0}},
		{"负数", []int{-1, 0, -2, 0, 3}, []int{-1, -2, 3, 0, 0}},
		{"重复值", []int{0, 2, 2, 0, 2}, []int{2, 2, 2, 0, 0}},
		{"零集中在中间", []int{1, 0, 0, 0, 2}, []int{1, 2, 0, 0, 0}},
		{"零与非零各半", []int{0, 1, 0, 2}, []int{1, 2, 0, 0}},
	}
	for _, impl := range moveZeroesImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]int(nil), tc.input...)
				nums := append([]int(nil), tc.input...)
				impl.fn(nums)
				if !slices.Equal(nums, tc.want) {
					t.Fatalf("input=%v: got %v, want %v", original, nums, tc.want)
				}
				if !slices.Equal(tc.input, original) {
					t.Fatalf("input=%v: 测试用例数据被意外修改为 %v", original, tc.input)
				}
			})
		}
	}
}

// TestMoveZeroesRandomized 用固定随机种子同时检查两种原地实现：
// 结果一致、非零元素相对顺序不变、所有零都位于尾部。
func TestMoveZeroesRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(283))
	for iter := 0; iter < 500; iter++ {
		n := rng.Intn(12)
		input := make([]int, n)
		for i := range input {
			input[i] = rng.Intn(5) - 2
		}

		a := append([]int(nil), input...)
		b := append([]int(nil), input...)
		moveZeroes(a)
		moveZeroesSwap(b)
		if !slices.Equal(a, b) {
			t.Fatalf("input=%v: moveZeroes=%v, moveZeroesSwap=%v", input, a, b)
		}

		var wantNonZero []int
		for _, v := range input {
			if v != 0 {
				wantNonZero = append(wantNonZero, v)
			}
		}
		var gotNonZero []int
		seenZero := false
		for _, v := range a {
			if v == 0 {
				seenZero = true
				continue
			}
			if seenZero {
				t.Fatalf("input=%v: 非零元素 %d 出现在零之后，结果 %v", input, v, a)
			}
			gotNonZero = append(gotNonZero, v)
		}
		if !slices.Equal(gotNonZero, wantNonZero) {
			t.Fatalf("input=%v: 非零元素顺序为 %v，期望 %v", input, gotNonZero, wantNonZero)
		}
	}
}
