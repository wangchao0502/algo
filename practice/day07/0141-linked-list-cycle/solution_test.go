package practice

import (
	"math/rand"
	"testing"
)

// buildCyclicList 按 vals 建一条链表；pos >= 0 时让尾节点指回下标为 pos 的节点。
func buildCyclicList(vals []int, pos int) *ListNode {
	if len(vals) == 0 {
		return nil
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
	}
	return nodes[0]
}

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		pos  int
		want bool
	}{
		{name: "空链表", vals: nil, pos: -1, want: false},
		{name: "单节点无环", vals: []int{1}, pos: -1, want: false},
		{name: "单节点自环", vals: []int{1}, pos: 0, want: true},
		{name: "两节点无环", vals: []int{1, 2}, pos: -1, want: false},
		{name: "两节点环在头", vals: []int{1, 2}, pos: 0, want: true},
		{name: "两节点环在尾", vals: []int{1, 2}, pos: 1, want: true},
		{name: "多节点无环", vals: []int{1, 2, 3, 4, 5}, pos: -1, want: false},
		{name: "多节点环在头", vals: []int{1, 2, 3, 4, 5}, pos: 0, want: true},
		{name: "多节点环在中间", vals: []int{1, 2, 3, 4, 5}, pos: 2, want: true},
		{name: "多节点环在尾", vals: []int{1, 2, 3, 4, 5}, pos: 4, want: true},
		{name: "重复值无环", vals: []int{1, 1, 1}, pos: -1, want: false},
		{name: "重复值有环", vals: []int{1, 1, 1}, pos: 1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasCycle(buildCyclicList(tt.vals, tt.pos)); got != tt.want {
				t.Fatalf("vals=%v pos=%d：实际 %v，期望 %v", tt.vals, tt.pos, got, tt.want)
			}
		})
	}
}

func TestHasCycleRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(141))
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
		want := pos >= 0
		if got := hasCycle(buildCyclicList(vals, pos)); got != want {
			t.Fatalf("round=%d vals=%v pos=%d：实际 %v，期望 %v", round, vals, pos, got, want)
		}
	}
}
