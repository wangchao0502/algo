package lc0023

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
	var out []int
	for head != nil {
		out = append(out, head.Val)
		head = head.Next
	}
	return out
}

func TestMergeKLists(t *testing.T) {
	tests := []struct {
		name  string
		lists [][]int
		want  []int
	}{
		{name: "空输入", lists: nil, want: nil},
		{name: "全是空链表", lists: [][]int{{}, {}, {}}, want: nil},
		{name: "单个链表", lists: [][]int{{1, 4, 5}}, want: []int{1, 4, 5}},
		{name: "三个链表", lists: [][]int{{1, 4, 5}, {1, 3, 4}, {2, 6}}, want: []int{1, 1, 2, 3, 4, 4, 5, 6}},
		{name: "k=1", lists: [][]int{{-2, -1, 0, 2}}, want: []int{-2, -1, 0, 2}},
		{name: "每个链表一个节点", lists: [][]int{{5}, {1}, {3}, {2}, {4}}, want: []int{1, 2, 3, 4, 5}},
		{name: "全相同", lists: [][]int{{2, 2}, {2, 2, 2}, {2}}, want: []int{2, 2, 2, 2, 2, 2}},
		{name: "全负数", lists: [][]int{{-9, -5, -1}, {-8, -2}, {-7, -6, -3}}, want: []int{-9, -8, -7, -6, -5, -3, -2, -1}},
		{name: "混合空链表", lists: [][]int{{}, {1, 3}, {}, {2}, {}}, want: []int{1, 2, 3}},
		{name: "长度差异大", lists: [][]int{{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, {0}, {5}}, want: []int{0, 1, 2, 3, 4, 5, 5, 6, 7, 8, 9, 10}},
		{name: "重复元素分散在多个链表", lists: [][]int{{1, 1, 1}, {1, 1}, {2, 2}}, want: []int{1, 1, 1, 1, 1, 2, 2}},
	}

	impls := []struct {
		name string
		fn   func([]*ListNode) *ListNode
	}{
		{name: "mergeKLists(最小堆)", fn: mergeKLists},
		{name: "mergeKListsDivideAndConquer(分治)", fn: mergeKListsDivideAndConquer},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				lists := make([]*ListNode, len(tt.lists))
				for i, vals := range tt.lists {
					lists[i] = buildList(vals)
				}
				got := listToSlice(impl.fn(lists))
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("%s: 输入 lists=%v, 期望 %v, 实际 %v", impl.name, tt.lists, tt.want, got)
				}
			}
		})
	}
}

func TestMergeKListsRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(23))
	impls := []struct {
		name string
		fn   func([]*ListNode) *ListNode
	}{
		{name: "mergeKLists(最小堆)", fn: mergeKLists},
		{name: "mergeKListsDivideAndConquer(分治)", fn: mergeKListsDivideAndConquer},
	}

	for trial := 0; trial < 100; trial++ {
		k := rng.Intn(6) + 1
		lists := make([][]int, k)
		var all []int
		for i := range lists {
			n := rng.Intn(7)
			vals := make([]int, n)
			for j := range vals {
				vals[j] = rng.Intn(11) - 5
			}
			sort.Ints(vals)
			lists[i] = vals
			all = append(all, vals...)
		}
		sort.Ints(all)

		for _, impl := range impls {
			heads := make([]*ListNode, len(lists))
			for i, vals := range lists {
				heads[i] = buildList(vals)
			}
			got := listToSlice(impl.fn(heads))
			if !reflect.DeepEqual(got, all) {
				t.Errorf("第 %d 轮 %s: lists=%v, 期望 %v, 实际 %v", trial, impl.name, lists, all, got)
			}
		}
	}
}
