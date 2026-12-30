// Package lc0025 实现「K 个一组翻转链表」。
package lc0025

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// reverseKGroup 使用虚拟头结点分组，组内原地反转后再接回。
// 不足 k 个的尾部保持原有顺序。
func reverseKGroup(head *ListNode, k int) *ListNode {
	if head == nil || k <= 1 {
		return head
	}
	dummy := &ListNode{Next: head}
	groupPrev := dummy // 上一组的尾节点（处理第一组时是虚拟头结点）
	for {
		// 找到当前组的第 k 个节点；找不到说明剩余不足 k 个。
		kth := groupPrev
		for i := 0; i < k && kth != nil; i++ {
			kth = kth.Next
		}
		if kth == nil {
			break
		}
		groupNext := kth.Next
		// 从 groupPrev.Next 到 kth 逐个反转，prev 最终停在 kth。
		prev, cur := groupNext, groupPrev.Next
		for cur != groupNext {
			next := cur.Next
			cur.Next = prev
			prev = cur
			cur = next
		}
		// 反转后原来的组头变成组尾，把它作为下一轮的 groupPrev。
		oldHead := groupPrev.Next
		groupPrev.Next = prev
		groupPrev = oldHead
	}
	return dummy.Next
}

// reverseKGroupRecursive 先递归处理后面的组，再反转当前组并接到递归结果之前。
func reverseKGroupRecursive(head *ListNode, k int) *ListNode {
	if head == nil || k <= 1 {
		return head
	}
	// head 作为当前组第一个节点，向后走 k-1 步到达组尾。
	tail := head
	for i := 1; i < k; i++ {
		tail = tail.Next
		if tail == nil {
			return head // 不足 k 个，本组不再翻转
		}
	}
	nextGroup := tail.Next
	newHead := reverseKGroupRecursive(nextGroup, k)
	// 把当前组反转后接在 newHead 前面：prev 初始指向后续组的新头。
	var prev *ListNode = newHead
	cur := head
	for cur != nextGroup {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}
