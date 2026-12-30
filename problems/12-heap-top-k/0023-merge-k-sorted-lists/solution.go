// LeetCode 23. 合并 K 个升序链表
package lc0023

import "container/heap"

// ListNode 是链表节点，字段名与力扣常用定义保持一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// listHeap 是按节点值比较的小根堆，保存每条未处理链表当前的头节点。
type listHeap []*ListNode

func (h listHeap) Len() int { return len(h) }

func (h listHeap) Less(i, j int) bool { return h[i].Val < h[j].Val }

func (h listHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push 与 Pop 使用指针接收者，heap 包才能修改底层切片。
func (h *listHeap) Push(x any) { *h = append(*h, x.(*ListNode)) }

func (h *listHeap) Pop() any {
	old := *h
	n := len(old)
	node := old[n-1]
	old[n-1] = nil // 让被移除的节点尽早被回收
	*h = old[:n-1]
	return node
}

// mergeKLists 用最小堆做多路归并：每次弹出所有当前头节点中的最小值，
// 再把它的后继放回堆中。节点总数为 N、链表条数为 K 时，时间 O(N log K)。
func mergeKLists(lists []*ListNode) *ListNode {
	h := make(listHeap, 0, len(lists))
	for _, head := range lists {
		if head != nil {
			h = append(h, head)
		}
	}
	heap.Init(&h)

	dummy := &ListNode{}
	tail := dummy
	for h.Len() > 0 {
		node := heap.Pop(&h).(*ListNode)
		tail.Next = node
		tail = node
		if node.Next != nil {
			heap.Push(&h, node.Next)
		}
	}
	return dummy.Next
}

// mergeKListsDivideAndConquer 把链表数组一分为二，递归合并两半，
// 最后用 mergeTwoLists 把两个有序链表拼起来。每层处理 N 个节点、共 log K 层。
func mergeKListsDivideAndConquer(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	if len(lists) == 1 {
		return lists[0]
	}
	mid := len(lists) / 2
	left := mergeKListsDivideAndConquer(lists[:mid])
	right := mergeKListsDivideAndConquer(lists[mid:])
	return mergeTwoLists(left, right)
}

// mergeTwoLists 合并两个有序链表并复用原有节点。
func mergeTwoLists(a, b *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for a != nil && b != nil {
		if a.Val <= b.Val {
			tail.Next = a
			a = a.Next
		} else {
			tail.Next = b
			b = b.Next
		}
		tail = tail.Next
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}
