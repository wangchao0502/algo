package lc0295

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

type medianFinder interface {
	AddNum(num int)
	FindMedian() float64
}

type medianOp struct {
	add  bool
	val  int
	want float64
}

func TestMedianFinderSequences(t *testing.T) {
	tests := []struct {
		name string
		ops  []medianOp
	}{
		{
			name: "示例 1",
			ops: []medianOp{
				{add: true, val: 1},
				{want: 1},
				{add: true, val: 2},
				{want: 1.5},
				{add: true, val: 3},
				{want: 2},
			},
		},
		{
			name: "单元素",
			ops:  []medianOp{{add: true, val: 5}, {want: 5}},
		},
		{
			name: "两个元素（偶数）",
			ops:  []medianOp{{add: true, val: 1}, {add: true, val: 2}, {want: 1.5}},
		},
		{
			name: "全相同",
			ops: []medianOp{
				{add: true, val: 7}, {want: 7},
				{add: true, val: 7}, {want: 7},
				{add: true, val: 7}, {want: 7},
			},
		},
		{
			name: "全负数",
			ops: []medianOp{
				{add: true, val: -1}, {want: -1},
				{add: true, val: -2}, {want: -1.5},
				{add: true, val: -3}, {want: -2},
				{add: true, val: -4}, {want: -2.5},
			},
		},
		{
			name: "多次交错查询",
			ops: []medianOp{
				{add: true, val: 6}, {want: 6},
				{add: true, val: 10}, {want: 8},
				{add: true, val: 2}, {want: 6},
				{add: true, val: 6}, {want: 6},
				{add: true, val: 5}, {want: 6},
				{add: true, val: 0}, {want: 5.5},
				{add: true, val: 4}, {want: 5},
			},
		},
	}

	impls := []struct {
		name      string
		newFinder func() medianFinder
	}{
		{name: "MedianFinder(对顶堆)", newFinder: func() medianFinder { f := Constructor(); return &f }},
		{name: "SortedMedianFinder(有序切片)", newFinder: func() medianFinder { f := ConstructorSorted(); return &f }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				mf := impl.newFinder()
				for i, op := range tt.ops {
					if op.add {
						mf.AddNum(op.val)
						continue
					}
					got := mf.FindMedian()
					if math.Abs(got-op.want) > 1e-9 {
						t.Errorf("%s: 第 %d 步 FindMedian, 期望 %v, 实际 %v", impl.name, i, op.want, got)
					}
				}
			}
		})
	}
}

func medianOfSorted(nums []int) float64 {
	sorted := append([]int(nil), nums...)
	sort.Ints(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return float64(sorted[n/2])
	}
	return (float64(sorted[n/2-1]) + float64(sorted[n/2])) / 2
}

func TestMedianFinderRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(295))
	for trial := 0; trial < 50; trial++ {
		finders := []medianFinder{
			func() medianFinder { f := Constructor(); return &f }(),
			func() medianFinder { f := ConstructorSorted(); return &f }(),
		}
		var all []int
		for step := 0; step < 60; step++ {
			if len(all) == 0 || rng.Intn(3) != 0 {
				v := rng.Intn(41) - 20
				all = append(all, v)
				for _, f := range finders {
					f.AddNum(v)
				}
				continue
			}
			want := medianOfSorted(all)
			for i, f := range finders {
				if got := f.FindMedian(); math.Abs(got-want) > 1e-9 {
					t.Errorf("第 %d 轮 %d 号实现: nums=%v, 期望 %v, 实际 %v", trial, i, all, want, got)
				}
			}
		}

		// 每轮最后至少查询一次，确保 AddNum 后的最终状态也被验证。
		want := medianOfSorted(all)
		for i, f := range finders {
			if got := f.FindMedian(); math.Abs(got-want) > 1e-9 {
				t.Errorf("第 %d 轮收尾 %d 号实现: nums=%v, 期望 %v, 实际 %v", trial, i, all, want, got)
			}
		}
	}
}
