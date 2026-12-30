// Package lc0141 实现「环形链表」。
package lc0141

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// hasCycle 使用 Floyd 快慢指针判断链表是否有环。
// 无环时快指针先到达表尾；有环时快指针每轮比慢指针多走一步，必然追上慢指针。
func hasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// hasCycleHash 用哈希集合记录访问过的节点，第一次遇到重复节点即有环。
func hasCycleHash(head *ListNode) bool {
	seen := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, ok := seen[node]; ok {
			return true
		}
		seen[node] = struct{}{}
	}
	return false
}
