package lc0025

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

var reverseKGroupImplementations = []struct {
	name string
	fn   func(*ListNode, int) *ListNode
}{
	{name: "迭代分组", fn: reverseKGroup},
	{name: "递归", fn: reverseKGroupRecursive},
}

func TestReverseKGroup(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		k    int
		want []int
	}{
		{name: "空链表", vals: []int{}, k: 2, want: []int{}},
		{name: "空链表且 k=1", vals: []int{}, k: 1, want: []int{}},
		{name: "单节点 k=1", vals: []int{1}, k: 1, want: []int{1}},
		{name: "单节点 k 大于长度", vals: []int{1}, k: 2, want: []int{1}},
		{name: "k=1 原样返回", vals: []int{1, 2, 3, 4}, k: 1, want: []int{1, 2, 3, 4}},
		{name: "示例 k=2", vals: []int{1, 2, 3, 4, 5}, k: 2, want: []int{2, 1, 4, 3, 5}},
		{name: "k=3 且余 2 个", vals: []int{1, 2, 3, 4, 5}, k: 3, want: []int{3, 2, 1, 4, 5}},
		{name: "k 等于长度", vals: []int{1, 2, 3, 4, 5}, k: 5, want: []int{5, 4, 3, 2, 1}},
		{name: "k 大于长度", vals: []int{1, 2, 3, 4, 5}, k: 6, want: []int{1, 2, 3, 4, 5}},
		{name: "恰好两组", vals: []int{1, 2, 3, 4}, k: 2, want: []int{2, 1, 4, 3}},
		{name: "恰好一组", vals: []int{1, 2, 3, 4}, k: 4, want: []int{4, 3, 2, 1}},
		{name: "多组余一个", vals: []int{1, 2, 3, 4, 5, 6, 7}, k: 3, want: []int{3, 2, 1, 6, 5, 4, 7}},
		{name: "含重复值", vals: []int{1, 1, 2, 2, 2}, k: 2, want: []int{1, 1, 2, 2, 2}},
	}
	for _, impl := range reverseKGroupImplementations {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				base := buildList(tt.vals)
				got := impl.fn(cloneList(base), tt.k)
				if gotVals := listToSlice(got); !reflect.DeepEqual(gotVals, tt.want) {
					t.Fatalf("输入 %v，k=%d：实际 %v，期望 %v", tt.vals, tt.k, gotVals, tt.want)
				}
			})
		}
	}
}

func TestReverseKGroupRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(25))
	for n := 0; n <= 12; n++ {
		for k := 1; k <= n+2; k++ {
			for round := 0; round < 4; round++ {
				vals := make([]int, n)
				for i := range vals {
					vals[i] = rng.Intn(10) - 5
				}
				want := reverseGroupsBySlice(vals, k)
				for _, impl := range reverseKGroupImplementations {
					got := listToSlice(impl.fn(buildList(vals), k))
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("输入 %v，k=%d，实现 %s：实际 %v，期望 %v", vals, k, impl.name, got, want)
					}
				}
			}
		}
	}
}

// reverseGroupsBySlice 是独立的切片模型，用作随机差分测试的参照。
func reverseGroupsBySlice(vals []int, k int) []int {
	out := append([]int{}, vals...)
	if k <= 1 {
		return out
	}
	for start := 0; start+k <= len(out); start += k {
		for i, j := start, start+k-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out
}
