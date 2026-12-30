package lc0021

import (
	"math/rand"
	"reflect"
	"sort"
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

var mergeImplementations = []struct {
	name string
	fn   func(*ListNode, *ListNode) *ListNode
}{
	{name: "迭代", fn: mergeTwoLists},
	{name: "递归", fn: mergeTwoListsRecursive},
}

func TestMergeTwoLists(t *testing.T) {
	tests := []struct {
		name string
		a    []int
		b    []int
		want []int
	}{
		{name: "两条空链表", a: []int{}, b: []int{}, want: []int{}},
		{name: "左边为空", a: []int{}, b: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "右边为空", a: []int{4, 5}, b: []int{}, want: []int{4, 5}},
		{name: "各一个节点", a: []int{2}, b: []int{1}, want: []int{1, 2}},
		{name: "交错合并", a: []int{1, 2, 4}, b: []int{1, 3, 4}, want: []int{1, 1, 2, 3, 4, 4}},
		{name: "左边全部更小", a: []int{-5, -3, 0}, b: []int{1, 10}, want: []int{-5, -3, 0, 1, 10}},
		{name: "左边全部更大", a: []int{5, 8}, b: []int{1, 2, 9}, want: []int{1, 2, 5, 8, 9}},
		{name: "大量重复值", a: []int{1, 1, 1}, b: []int{1, 1}, want: []int{1, 1, 1, 1, 1}},
	}
	for _, impl := range mergeImplementations {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				// 每次传入深拷贝，避免一个实现改坏输入后影响另一个实现。
				baseA := buildList(tt.a)
				baseB := buildList(tt.b)
				got := impl.fn(cloneList(baseA), cloneList(baseB))
				if gotVals := listToSlice(got); !reflect.DeepEqual(gotVals, tt.want) {
					t.Fatalf("输入 a=%v b=%v：实际 %v，期望 %v", tt.a, tt.b, gotVals, tt.want)
				}
			})
		}
	}
}

func TestMergeTwoListsRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	for round := 0; round < 300; round++ {
		a := randomSortedList(rng, rng.Intn(12))
		b := randomSortedList(rng, rng.Intn(12))
		want := mergeSortedSlices(a, b)
		for _, impl := range mergeImplementations {
			got := listToSlice(impl.fn(buildList(a), buildList(b)))
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round=%d 输入 a=%v b=%v，实现 %s：实际 %v，期望 %v", round, a, b, impl.name, got, want)
			}
		}
	}
}

func randomSortedList(rng *rand.Rand, n int) []int {
	vals := make([]int, n)
	for i := range vals {
		vals[i] = rng.Intn(21) - 10
	}
	sort.Ints(vals)
	return vals
}

func mergeSortedSlices(a, b []int) []int {
	out := append(append([]int{}, a...), b...)
	sort.Ints(out)
	return out
}
