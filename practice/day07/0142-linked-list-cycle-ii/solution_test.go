package practice

import (
	"math/rand"
	"testing"
)

// buildCyclicList 按 vals 建一条链表，pos >= 0 时让尾节点指回下标为 pos 的节点，
// 并返回这条链表与入环点节点本身（用于指针身份的精确比较）。
func buildCyclicList(vals []int, pos int) (head, entry *ListNode) {
	if len(vals) == 0 {
		return nil, nil
	}
	nodes := make([]*ListNode, len(vals))
	for i, v := range vals {
		nodes[i] = &ListNode{Val: v}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}
	if pos >= 0 && pos < len(nodes) {
		nodes[len(nodes)-1].Next = nodes[pos]
		entry = nodes[pos]
	}
	return nodes[0], entry
}

func TestDetectCycle(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		pos  int
	}{
		{name: "空链表", vals: nil, pos: -1},
		{name: "单节点无环", vals: []int{1}, pos: -1},
		{name: "单节点自环", vals: []int{1}, pos: 0},
		{name: "两节点无环", vals: []int{1, 2}, pos: -1},
		{name: "两节点环在头", vals: []int{1, 2}, pos: 0},
		{name: "两节点环在尾", vals: []int{1, 2}, pos: 1},
		{name: "多节点无环", vals: []int{1, 2, 3, 4, 5}, pos: -1},
		{name: "多节点环在头", vals: []int{1, 2, 3, 4, 5}, pos: 0},
		{name: "多节点环在中间", vals: []int{1, 2, 3, 4, 5}, pos: 2},
		{name: "多节点环在尾", vals: []int{1, 2, 3, 4, 5}, pos: 4},
		{name: "重复值环在第二个 1", vals: []int{1, 2, 1, 2, 1}, pos: 2},
		{name: "相邻两个重复值", vals: []int{7, 7}, pos: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head, want := buildCyclicList(tt.vals, tt.pos)
			got := detectCycle(head)
			if got == want {
				return
			}
			if want == nil {
				t.Fatalf("vals=%v pos=%d：期望 nil（无环），实际返回了 Val=%d 的节点", tt.vals, tt.pos, got.Val)
			}
			if got == nil {
				t.Fatalf("vals=%v pos=%d：实际 nil，期望入环点下标 %d", tt.vals, tt.pos, tt.pos)
			}
			t.Fatalf("vals=%v pos=%d：返回了错误的节点（Val=%d），期望入环点下标 %d", tt.vals, tt.pos, got.Val, tt.pos)
		})
	}
}

func TestDetectCycleRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(142))
	for round := range 300 {
		n := rng.Intn(12)
		vals := make([]int, n)
		for i := range vals {
			vals[i] = rng.Intn(10)
		}
		pos := -1
		if n > 0 && rng.Intn(2) == 0 {
			pos = rng.Intn(n)
		}
		head, want := buildCyclicList(vals, pos)
		if got := detectCycle(head); got != want {
			t.Fatalf("round=%d vals=%v pos=%d：实际返回节点 %p，期望节点 %p", round, vals, pos, got, want)
		}
	}
}
