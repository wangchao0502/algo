// Package lc0206 实现「反转链表」。
package lc0206

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// reverseList 使用 prev / cur / next 三指针迭代反转整条链表。
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	cur := head
	for cur != nil {
		next := cur.Next // 先保存后继，否则改完指针就找不到它了
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}

// reverseListRecursive 递归反转：先反转 head 之后的后缀，再把 head 接到新链表的末尾。
func reverseListRecursive(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	newHead := reverseListRecursive(head.Next)
	// 此时 head.Next 是反转后后缀的尾节点，让它指回 head。
	head.Next.Next = head
	head.Next = nil
	return newHead
}
