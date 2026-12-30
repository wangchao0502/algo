// Package lc0092 实现「反转链表 II」。
package lc0092

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// reverseBetween 使用虚拟头结点和头插法，一次遍历完成区间反转。
// left 和 right 是 1 开始的下标，且 1 <= left <= right <= 链表长度。
func reverseBetween(head *ListNode, left int, right int) *ListNode {
	if head == nil || left >= right {
		return head
	}
	dummy := &ListNode{Next: head}
	// prev 停在 left 的前驱，即待反转区间的前一个节点。
	prev := dummy
	for i := 1; i < left; i++ {
		prev = prev.Next
	}
	cur := prev.Next // cur 始终是当前已处理部分的第一个节点（原区间头）
	// 每轮把 cur 的后继 next 摘下来，插到 prev 后面。
	for i := 0; i < right-left; i++ {
		next := cur.Next
		cur.Next = next.Next
		next.Next = prev.Next
		prev.Next = next
	}
	return dummy.Next
}

// reverseBetweenRecursive 递归地把区间问题缩小为「反转从当前头开始的前 n 个节点」。
func reverseBetweenRecursive(head *ListNode, left int, right int) *ListNode {
	if head == nil || left >= right {
		return head
	}
	if left == 1 {
		return reverseFirstN(head, right)
	}
	// 当前头不在区间内，保留它，只在后缀上反转 [left-1, right-1]。
	head.Next = reverseBetweenRecursive(head.Next, left-1, right-1)
	return head
}

// reverseFirstN 反转从 head 开始的前 n 个节点，并保留第 n 个节点之后的链表。
// 递归返回后，原 head.Next 所在的节点正是已反转前缀的尾节点。
func reverseFirstN(head *ListNode, n int) *ListNode {
	if head == nil || n <= 1 {
		return head
	}
	newHead := reverseFirstN(head.Next, n-1)
	tail := head.Next
	suffix := tail.Next
	tail.Next = head
	head.Next = suffix
	return newHead
}
