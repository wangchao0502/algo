package practice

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

func TestReverseBetween(t *testing.T) {
	tests := []struct {
		name  string
		vals  []int
		left  int
		right int
		want  []int
	}{
		{name: "空链表", vals: []int{}, left: 1, right: 1, want: []int{}},
		{name: "单节点", vals: []int{1}, left: 1, right: 1, want: []int{1}},
		{name: "反转中间一段", vals: []int{1, 2, 3, 4, 5}, left: 2, right: 4, want: []int{1, 4, 3, 2, 5}},
		{name: "反转整条链表", vals: []int{1, 2, 3, 4, 5}, left: 1, right: 5, want: []int{5, 4, 3, 2, 1}},
		{name: "left 等于 right 在中间", vals: []int{1, 2, 3, 4, 5}, left: 3, right: 3, want: []int{1, 2, 3, 4, 5}},
		{name: "left 等于 right 在尾部", vals: []int{1, 2, 3, 4, 5}, left: 5, right: 5, want: []int{1, 2, 3, 4, 5}},
		{name: "区间从头开始", vals: []int{1, 2, 3, 4, 5}, left: 1, right: 2, want: []int{2, 1, 3, 4, 5}},
		{name: "区间到尾结束", vals: []int{1, 2, 3, 4, 5}, left: 4, right: 5, want: []int{1, 2, 3, 5, 4}},
		{name: "长为 6 的中间区间", vals: []int{1, 2, 3, 4, 5, 6}, left: 2, right: 5, want: []int{1, 5, 4, 3, 2, 6}},
		{name: "含重复值", vals: []int{1, 2, 1, 3, 1}, left: 2, right: 4, want: []int{1, 3, 1, 2, 1}},
		{name: "全部相同", vals: []int{1, 1, 1, 1}, left: 2, right: 3, want: []int{1, 1, 1, 1}},
		{name: "含负数", vals: []int{-1, 0, 1, 2}, left: 1, right: 3, want: []int{1, 0, -1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 每个用例都重新建链表，避免修改指针后污染其他用例。
			got := listToSlice(reverseBetween(buildList(tt.vals), tt.left, tt.right))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("输入 %v，left=%d right=%d：实际 %v，期望 %v", tt.vals, tt.left, tt.right, got, tt.want)
			}
		})
	}
}

func TestReverseBetweenRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(92))
	for round := range 300 {
		n := rng.Intn(12) + 1
		vals := make([]int, n)
		for i := range vals {
			vals[i] = rng.Intn(21) - 10
		}
		left := rng.Intn(n) + 1
		right := rng.Intn(n-left+1) + left
		want := reverseSegmentBySlice(vals, left, right)
		got := listToSlice(reverseBetween(buildList(vals), left, right))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round=%d 输入 %v，left=%d right=%d：实际 %v，期望 %v", round, vals, left, right, got, want)
		}
	}
}

// reverseSegmentBySlice 是独立的切片模型，用作随机差分测试的参照。
func reverseSegmentBySlice(vals []int, left, right int) []int {
	out := append([]int{}, vals...)
	for i, j := left-1, right-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
