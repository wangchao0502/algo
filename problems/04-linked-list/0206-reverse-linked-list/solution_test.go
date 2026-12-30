package lc0206

import (
	"math/rand"
	"reflect"
	"testing"
)

func buildList(vals []int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, v := range vals {
		tail.Next = &ListNode{Val: v}
		tail = tail.Next
	}
	return dummy.Next
}

func listToSlice(head *ListNode) []int {
	vals := []int{}
	seen := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, ok := seen[node]; ok {
			panic("listToSlice: 链表出现环")
		}
		seen[node] = struct{}{}
		vals = append(vals, node.Val)
	}
	return vals
}

func cloneList(head *ListNode) *ListNode {
	return buildList(listToSlice(head))
}

var reverseListImplementations = []struct {
	name string
	fn   func(*ListNode) *ListNode
}{
	{name: "迭代三指针", fn: reverseList},
	{name: "递归", fn: reverseListRecursive},
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		want []int
	}{
		{name: "空链表", vals: []int{}, want: []int{}},
		{name: "单节点", vals: []int{7}, want: []int{7}},
		{name: "两节点", vals: []int{1, 2}, want: []int{2, 1}},
		{name: "五节点", vals: []int{1, 2, 3, 4, 5}, want: []int{5, 4, 3, 2, 1}},
		{name: "含重复值", vals: []int{1, 1, 2, 2, 1}, want: []int{1, 2, 2, 1, 1}},
		{name: "含负数", vals: []int{-3, 0, 5}, want: []int{5, 0, -3}},
	}
	for _, impl := range reverseListImplementations {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				base := buildList(tt.vals)
				got := impl.fn(cloneList(base))
				if gotVals := listToSlice(got); !reflect.DeepEqual(gotVals, tt.want) {
					t.Fatalf("输入 %v：实际 %v，期望 %v", tt.vals, gotVals, tt.want)
				}
			})
		}
	}
}

func TestReverseListRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(206))
	for round := 0; round < 300; round++ {
		vals := make([]int, rng.Intn(13))
		for i := range vals {
			vals[i] = rng.Intn(41) - 20
		}
		want := reverseBySlice(vals)
		for _, impl := range reverseListImplementations {
			got := listToSlice(impl.fn(buildList(vals)))
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round=%d 输入 %v，实现 %s：实际 %v，期望 %v", round, vals, impl.name, got, want)
			}
		}
	}
}

// reverseBySlice 是独立的切片模型，用作随机差分测试的参照。
func reverseBySlice(vals []int) []int {
	out := make([]int, len(vals))
	for i, v := range vals {
		out[len(vals)-1-i] = v
	}
	return out
}
