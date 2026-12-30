# 206. 反转链表

| 项目 | 内容 |
| --- | --- |
| 难度 | 简单 |
| 所属模块 | [04 · 链表](../README.md) |
| 标签 | 链表、递归 |
| 建议用时 | 15 分钟 |
| 力扣原题 | [206. 反转链表](https://leetcode.cn/problems/reverse-linked-list/) |

## 题目描述（意译）

给一个单链表的头节点 `head`，把整条链表反转，返回反转后的头节点。反转的意思是：原来每个节点指向后继，现在改为指向前驱；原来的尾节点成为新的头节点。

**示例 1**

```text
输入：head = [1, 2, 3, 4, 5]
输出：[5, 4, 3, 2, 1]
```

**示例 2**

```text
输入：head = [1, 2]
输出：[2, 1]
```

**示例 3**

```text
输入：head = []
输出：[]
```

**关键约束**

- 节点数在 `[0, 5000]` 内。
- 节点值在 `[-5000, 5000]` 内。
- 要求原地修改指针，返回新的头节点。

## 算法知识

- **三指针迭代**：`prev` 指向已反转部分的头，`cur` 指向尚未处理的头，`next` 暂存 `cur` 的后继。这是链表原地改写最常用的模板。
- **递归**：把“反转整条链表”拆成“反转 `head` 之后的后缀”，再把 `head` 接到反转后的尾部。
- **指针改写顺序**：改 `cur.Next` 之前必须先保存 `next`；在递归里给 `head.Next.Next` 赋值之前必须保证 `head.Next` 非空。

## 解题思路

### 迭代：维护“已反转前缀”

初始令 `prev = nil`，`cur = head`。每一步做三件事：

1. `next := cur.Next`：先把还没处理的剩余链表头存起来；
2. `cur.Next = prev`：把当前节点接到已反转部分的头部；
3. `prev = cur; cur = next`：已反转部分扩大一个节点，未处理部分缩小一个节点。

循环直到 `cur == nil`，此时 `prev` 就是整条反转后的头节点。

示例推演（`1→2→3→4→5`）：

| 步骤 | 处理节点 | 已反转部分 | 未处理部分 |
| --- | --- | --- | --- |
| 初始 | — | `nil` | `1→2→3→4→5` |
| 1 | 1 | `1→nil` | `2→3→4→5` |
| 2 | 2 | `2→1→nil` | `3→4→5` |
| 3 | 3 | `3→2→1→nil` | `4→5` |
| 4 | 4 | `4→3→2→1→nil` | `5` |
| 5 | 5 | `5→4→3→2→1→nil` | `nil` |

### 正确性

循环不变式：`prev` 是以 `nil` 结尾的已反转链表的头；`cur` 是尚未处理的链表头；从 `cur` 出发的未处理部分与已反转部分不共享节点。每轮把 `cur` 接到 `prev` 前，正好把已反转部分扩展一个节点，且不丢失 `next` 之后的节点。循环结束时未处理部分为空，`prev` 覆盖了全部节点，方向全部相反，因此是正确答案。

### 递归：先反转后缀

递归基：`head == nil`（空链表）或 `head.Next == nil`（单节点），此时反转结果就是 `head` 本身。

设 `head` 后面至少有节点。先递归反转 `head.Next` 开始的子链表，得到新头 `newHead`。递归返回后，`head.Next` 是反转后子链表的尾节点，让它的 `Next` 指回 `head`，再把 `head.Next` 置为 `nil`，就完成了整条链表的反转，最后返回 `newHead`。

例如 `1→2→3`：递归 `reverse(2→3)` 返回 `3→2`，此时 `head=1`，`head.Next=2`，而 2 现在是尾部；令 `2.Next = 1`，再令 `1.Next = nil`，得到 `3→2→1`。

## 解法一：迭代三指针

```go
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
```

- 时间复杂度：`O(n)`，每个节点恰好处理一次。
- 空间复杂度：`O(1)`，只使用三个指针。
- 正确性：见上文循环不变式；结束时 `prev` 指向原尾节点，即新头节点。

## 解法二：递归

```go
package lc0206

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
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
```

- 时间复杂度：`O(n)`，每个节点恰好参与一次递归调用。
- 空间复杂度：`O(n)`，递归调用栈的深度为节点数；Go 的栈会自动扩容，但节点很多时仍应优先选择迭代版。
- 正确性：对节点数归纳。单节点时返回自身；节点数大于 1 时，递归保证后缀正确反转，`head` 被接到后缀尾部且其后继被清空，因此整体反转正确。

## 解法对比

| 维度 | 解法一：迭代三指针 | 解法二：递归 |
| --- | --- | --- |
| 时间复杂度 | `O(n)` | `O(n)` |
| 额外空间 | `O(1)` | `O(n)` 递归栈 |
| 实现难度 | 低，模板固定 | 低，但两行赋值顺序容易写错 |
| 适用场景 | 面试首选；长链表安全 | 体会递归拆分；节点数不大时 |

## 易错点与边界

1. **不先保存 `next`**：直接 `cur.Next = prev` 会丢掉 `cur.Next` 原来指向的后缀，循环要么提前结束、要么走回头路。
2. **返回 `cur` 而不是 `prev`**：循环结束时 `cur` 为 `nil`，新头节点保存在 `prev` 中。
3. **递归基只写 `head == nil`**：单节点时 `head.Next == nil`，继续递归会在 `head.Next.Next` 处解引用 `nil` 而 panic。
4. **递归中两条赋值顺序颠倒**：必须先 `head.Next.Next = head`，再 `head.Next = nil`；反过来先清空 `head.Next` 就找不到尾节点了。
5. **递归忘记清空 `head.Next`**：原头节点与第二节点会互相指向，形成环，链表不再是合法单链表。
6. **空链表**：`head == nil` 时迭代返回 `nil`，递归基也返回 `nil`，都要正确覆盖。

## 同型变体

- [92. 反转链表 II](../0092-reverse-linked-list-ii/README.md)：只反转区间 `[left, right]`。整表反转的模板不变，但要用 dummy 找到区间前驱，并在反转后把前驱、后缀重新接好。
- [25. K 个一组翻转链表](../0025-reverse-nodes-in-k-group/README.md)：每 `k` 个节点做一次“反转固定长度的一段”。本题的三指针循环被放进分组框架；25 题还要先确认组内够 `k` 个节点。
- [21. 合并两个有序链表](../0021-merge-two-sorted-lists/README.md)：同样是在遍历中重连 `Next`。合并是“不断把较小节点接到结果尾部”，反转是“不断把当前节点挂到已反转部分头部”；前者用 `tail`，后者用 `prev`，都要求修改指针前保存后继。

## 自测清单

- [ ] 能默写三指针迭代模板并解释三个指针各自的含义。
- [ ] 能手推 `1→2→3→4→5` 每一步的 `prev`、`cur`、`next`。
- [ ] 能写出递归版并说清两个递归基。
- [ ] 能解释为什么递归里必须先执行 `head.Next.Next = head` 再执行 `head.Next = nil`。
- [ ] 能覆盖空链表、单节点、两节点、五节点四类输入，并保证不产生环。

## 参考资料

- [力扣原题：206. 反转链表](https://leetcode.cn/problems/reverse-linked-list/)
- 同模块题单：[04 · 链表](../README.md)
