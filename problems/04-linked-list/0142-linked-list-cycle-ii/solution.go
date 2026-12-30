// Package lc0142 实现「环形链表 II」。
package lc0142

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
}

// detectCycle 使用 Floyd 快慢指针找到入环的第一个节点，无环时返回 nil。
func detectCycle(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			// 相遇后，一个指针从头出发，另一个从相遇点出发，同速前进，
			// 再次相遇的节点就是入环点。
			entry := head
			for entry != slow {
				entry = entry.Next
				slow = slow.Next
			}
			return entry
		}
	}
	return nil
}

// detectCycleHash 用哈希集合记录访问过的节点，第一个重复出现的节点就是入环点。
func detectCycleHash(head *ListNode) *ListNode {
	seen := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, ok := seen[node]; ok {
			return node
		}
		seen[node] = struct{}{}
	}
	return nil
}
