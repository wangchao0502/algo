// Package lc0021 实现「合并两个有序链表」。
package lc0021

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// mergeTwoLists 用迭代和虚拟头结点合并两条有序链表。
// 两条链表都按非递减顺序排列，合并后仍保持非递减，并复用原有节点。
func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for list1 != nil && list2 != nil {
		if list1.Val <= list2.Val {
			tail.Next = list1
			list1 = list1.Next
		} else {
			tail.Next = list2
			list2 = list2.Next
		}
		tail = tail.Next
	}
	// 至多有一条链表还有剩余，直接整段接到末尾。
	if list1 != nil {
		tail.Next = list1
	} else {
		tail.Next = list2
	}
	return dummy.Next
}

// mergeTwoListsRecursive 递归地合并两条有序链表。
// 每次比较两个头节点，让较小者作为结果的头，再合并它的后继与另一条链表。
func mergeTwoListsRecursive(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}
	if list1.Val <= list2.Val {
		list1.Next = mergeTwoListsRecursive(list1.Next, list2)
		return list1
	}
	list2.Next = mergeTwoListsRecursive(list1, list2.Next)
	return list2
}
