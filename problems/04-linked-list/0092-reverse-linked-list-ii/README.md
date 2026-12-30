# 92. 反转链表 II

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 所属模块 | [04 · 链表](../README.md) |
| 标签 | 链表 |
| 建议用时 | 20 分钟 |
| 力扣原题 | [92. 反转链表 II](https://leetcode.cn/problems/reverse-linked-list-ii/) |

## 题目描述（意译）

给一个单链表的头节点 `head` 和两个整数 `left`、`right`，其中位置从 1 开始计数，且 `1 <= left <= right <= 链表长度`。请只反转从第 `left` 个节点到第 `right` 个节点的这一段，其余节点保持相对顺序，返回反转后的头节点。要求改指针，不新建节点。

**示例 1**

```text
输入：head = [1, 2, 3, 4, 5]，left = 2，right = 4
输出：[1, 4, 3, 2, 5]
```

**示例 2**

```text
输入：head = [1, 2, 3, 4, 5]，left = 1，right = 5
输出：[5, 4, 3, 2, 1]
```

**关键约束**

- 节点数在 `[1, 500]` 内。
- `1 <= left <= right <= n`。
- 节点值在 `[-500, 500]` 内。

## 算法知识

- **虚拟头结点**：当 `left = 1` 时，头节点本身会被换掉。加一个 dummy，让“区间前驱”始终存在，统一处理所有 `left`。
- **区间前驱**：反转区间的前一个节点记为 `prev`，区间头是 `prev.Next`。只反转区间，必须同时保住前驱和后缀。
- **头插法**：把区间内后续节点一个个摘下来，插到 `prev` 后面。每插一个，已反转部分就向前延长一个节点。
- **递归**：先沿链表走到 `left`，再解决“反转从当前节点开始的前 `right-left+1` 个节点”的子问题。

## 解题思路

### 一次遍历的头插法

先走 `left-1` 步找到区间前驱 `prev`（`left=1` 时它是 dummy）。设 `cur = prev.Next`，它一开始是区间第一个节点。在接下来的 `right-left` 轮里：

1. `next := cur.Next`，这是当前要往前提的节点；
2. `cur.Next = next.Next`，把 `next` 从 `cur` 后面摘下来；
3. `next.Next = prev.Next`，让它指向已反转部分当前的第一个节点；
4. `prev.Next = next`，把它插到 `prev` 正后方。

这样每轮把区间里的下一个节点搬到最前面，`cur` 始终留在原地，最终成为反转后区间的尾节点。最后一轮结束时，`cur.Next` 仍指向原来的后缀，所以后缀不会被破坏。

以示例 1 推演（dummy→1→2→3→4→5，`left=2`，`right=4`）：`prev=1`，`cur=2`。第一轮 `next=3`：2 指向 4，3 指向 2，1 指向 3，得到 `1→3→2→4→5`；第二轮 `next=4`：2 指向 5，4 指向 3，1 指向 4，得到 `1→4→3→2→5`。正好两轮，结束。

### 正确性

不变式：每轮开始时，`prev` 是区间前驱；`prev.Next` 到 `cur` 之间是已反转的节点（初始为空）；`cur` 是尚未搬动的区间首节点；`cur.Next` 指向剩余未处理节点。一轮操作把 `next` 从 `cur` 后面摘下并插到 `prev` 后面，正好扩展了已反转部分，同时不丢失剩余节点。`right-left` 轮后，区间内所有节点都按逆序排列，`cur` 与其后缀相连。dummy 保证 `left=1` 时也能得到新的头节点 `dummy.Next`。

### 递归：化归为“反转前 n 个节点”

如果 `left > 1`，当前头节点不在反转区间内，递归处理 `head.Next` 上的 `[left-1, right-1]` 即可。如果 `left == 1`，问题变成“反转从 `head` 开始的前 `right` 个节点，并保留后面的链表”，记作 `reverseFirstN(head, right)`。

`reverseFirstN` 的递归写法是：先用同样函数反转从 `head.Next` 开始的前 `n-1` 个节点，得到 `newHead`；此时原来的 `head.Next` 节点成为已反转前缀的尾节点，而它的 `Next` 正指向原链表的第 `n+1` 个节点（后缀）。保存这个后缀，把尾节点的 `Next` 指向 `head`，再让 `head.Next` 指回后缀，最后返回 `newHead`。

这个写法的坑在于：直接套用整表反转的递归形式会把后缀切断，必须显式记录 `suffix` 再恢复。

## 解法一：虚拟头结点 + 头插法（一次遍历）

```go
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
```

- 时间复杂度：`O(n)`。找前驱最多走 `left-1` 步，插入最多做 `right-left` 次，合计 `O(right) <= O(n)`。
- 额外空间：`O(1)`，只额外使用 dummy 与若干指针。
- 正确性：见上文头插法的不变式；`left == right` 时返回原链表（包含 `head == nil` 的防御判断）。

## 解法二：递归

把问题拆成“跳过区间前的节点”和“反转当前头开始的前 n 个节点”两个子问题。

```go
package lc0092

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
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
```

- 时间复杂度：`O(n)`，每个节点最多被访问常数次。
- 空间复杂度：`O(right)`，即 `left-1` 层外层递归加上 `right-left+1` 层 `reverseFirstN` 递归；最坏为 `O(n)`。
- 正确性：`reverseBetweenRecursive` 对 `left` 归纳；`reverseFirstN` 对 `n` 归纳——反转前 `n-1` 个节点后，把 `head` 接到其尾部，并恢复原来的后缀，得到前 `n` 个节点的逆序且后缀不变。

## 解法对比

| 维度 | 解法一：头插法（迭代） | 解法二：递归 |
| --- | --- | --- |
| 时间复杂度 | `O(n)` | `O(n)` |
| 额外空间 | `O(1)` | `O(right)` 递归栈，最坏 `O(n)` |
| 实现难度 | 中：四条赋值语句的顺序要记清 | 中高：`reverseFirstN` 需保留后缀 |
| 适用场景 | 面试首选，一次遍历、不改后缀 | 体会递归拆分；节点数不大时 |

## 易错点与边界

1. **找前驱时步数错一位**：循环应为 `for i := 1; i < left; i++`，结束时 `prev` 在 `left-1` 位置。写成 `i <= left` 会多走一步，反转位置整体右移。
2. **忘记虚拟头结点**：`left = 1` 时区间前驱不存在，直接写 `prev := head` 无法更新头节点。dummy 让 `dummy.Next` 承接所有情况。
3. **赋值顺序写错**：必须先 `cur.Next = next.Next` 把 `next` 摘下来，再改 `next.Next`；顺序反了会丢失 `next` 之后的那段链表。
4. **`left == right` 没有短路**：此时循环次数为 0，头插法本身也能正确返回；显式 `left >= right` 可以避免空链表等防御路径出错，并减少不必要的工作。
5. **递归版本切断后缀**：`reverseFirstN` 若照搬“整表反转”的 `head.Next.Next = head; head.Next = nil`，会把第 `right+1` 个节点之后的部分丢掉。必须像示例代码那样先保存 `suffix` 再恢复。
6. **`right` 恰好等于链表长度**：此时后缀为 `nil`，代码应自然处理；要确保 `tail.Next = head` 和 `head.Next = suffix` 的顺序不会形成环。
7. **空链表**：题目约束链表中至少有一个节点，但实现里加 `head == nil` 保护可以避免边界用例崩溃。

## 同型变体

- [206. 反转链表](../0206-reverse-linked-list/README.md)：`left = 1, right = n` 时本题退化为 206。区别是本题必须记录区间的前驱与后缀，而 206 可以直接把整条链表反转。
- [25. K 个一组翻转链表](../0025-reverse-nodes-in-k-group/README.md)：把“任意区间”换成“每 k 个一组”的多个区间。两题都在 `dummy` 后用 `prev` 定位区间前驱；25 题需要先数够 `k` 个，并让 `groupPrev` 在每组之后前进。
- [21. 合并两个有序链表](../0021-merge-two-sorted-lists/README.md)：同样使用 dummy + 维护已处理部分的尾指针。合并题用 `tail` 指向结果尾部，本题的 `prev` 指向区间前驱，本质都是“用哨兵统一边界、用已处理部分的边界指针拼接”。

## 自测清单

- [ ] 能写出 `prev` 的定位循环，并解释为什么是 `left-1` 步。
- [ ] 能手推 `[1,2,3,4,5]`、`left=2,right=4` 的头插过程。
- [ ] 能说清四条赋值语句为什么不能交换顺序。
- [ ] 能解释递归版中 `reverseFirstN` 为什么要保存 `suffix`。
- [ ] 能覆盖 `left=1`、`left=right`、`right=n`、空链表四类边界。

## 参考资料

- [力扣原题：92. 反转链表 II](https://leetcode.cn/problems/reverse-linked-list-ii/)
- 同模块题单：[04 · 链表](../README.md)
