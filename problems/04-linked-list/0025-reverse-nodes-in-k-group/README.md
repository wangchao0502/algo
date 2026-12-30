# 25. K 个一组翻转链表

| 项目 | 内容 |
| --- | --- |
| 难度 | 困难 |
| 所属模块 | [04 · 链表](../README.md) |
| 标签 | 链表、递归 |
| 建议用时 | 25 分钟 |
| 力扣原题 | [25. K 个一组翻转链表](https://leetcode.cn/problems/reverse-nodes-in-k-group/) |

## 题目描述（意译）

给一个单链表头节点 `head` 和一个正整数 `k`。把链表从头开始每 `k` 个节点分成一组，每组内部翻转，再按原来的组顺序接回去，返回新链表的头节点。如果最后剩下不足 `k` 个节点，这部分保持原来的顺序。要求调整指针，不改变节点值。

**示例 1**

```text
输入：head = [1, 2, 3, 4, 5]，k = 2
输出：[2, 1, 4, 3, 5]
```

**示例 2**

```text
输入：head = [1, 2, 3, 4, 5]，k = 3
输出：[3, 2, 1, 4, 5]
```

**关键约束**

- 节点数 `n` 满足 `0 <= n <= 5000`。
- `k` 是正整数；`k = 1` 时链表不变；`k` 大于剩余长度时，剩余部分保持原顺序。
- 节点值在 `[0, 1000]` 内。

## 算法知识

- **虚拟头结点（dummy）**：第一组就可能翻转，头节点会变；加一个哨兵后，所有组都统一成“把 groupPrev.Next 指向翻转后的组头”。
- **局部反转三指针**：`prev / cur / next`。本题中让 `prev` 从 `groupNext` 出发，反转结束时原来的组头自然接到后缀上。
- **分组计数**：翻转前必须确认当前组真的有 `k` 个节点，否则剩余部分不能动。
- **递归**：先递归处理后面的组，再把当前组反转到处理结果之前。递归深度是组数，约 `n/k`。

## 解题思路

### 为什么不能边数边翻

如果从头开始直接反转，翻了几节点才发现不足 `k` 个，就必须再翻回来。更简单的方法是**先找到当前组的第 k 个节点**，确认存在后再整组翻转；否则剩余部分保持原样并结束。

### 迭代：维护“上一组尾部”

定义 `groupPrev` 为已经处理完的部分的尾节点。第一组之前它指向 dummy，因此 `groupPrev.Next` 总是当前待处理组的头。

每一轮做四件事：

1. 从 `groupPrev` 向后走 `k` 步到 `kth`。如果中途变成 `nil`，说明剩余节点不足 `k` 个，直接结束。
2. 记下 `groupNext := kth.Next`，它是下一组的头。
3. 反转 `groupPrev.Next` 到 `kth` 之间的节点：`prev` 初始为 `groupNext`，`cur` 初始为 `groupPrev.Next`；循环直到 `cur == groupNext`。每步先保存 `cur.Next`，再令 `cur.Next = prev`，然后两个指针一起前进。
4. 反转后 `prev` 是本组的新头，原组头则变成组尾。记 `oldHead := groupPrev.Next`，令 `groupPrev.Next = prev`，再令 `groupPrev = oldHead`，准备处理下一组。

示例推演（`1→2→3→4→5`，`k=2`）：初始 `groupPrev=dummy`。找到 `kth=2`，`groupNext=3`，组 `1,2` 反转为 `2→1→3`，dummy 指向 2，`groupPrev` 指向 1；第二轮找到 `kth=4`，`groupNext=5`，组 `3,4` 反转为 `4→3→5`，1 指向 4，`groupPrev` 指向 3；第三轮从 3 向后走 2 步越界，结束。结果是 `2→1→4→3→5`。

### 正确性

每一轮处理的恰好是从 `groupPrev.Next` 开始的 `k` 个节点；`groupNext` 是这 `k` 个节点之后的后继。反转循环保持“`prev` 之前是已反转部分、`cur` 是未反转部分”的不变式，并把原组头链接到 `groupNext`，因此不会破坏与后缀的连接。拼接后，已处理前缀与新组正确相连。若剩余不足 `k` 个，直接结束，这部分从未被修改。每个节点只被计数和反转常数次，正确且终止。

### 递归：先处理后面，再翻当前组

先检查从 `head` 开始能否数到第 `k` 个节点。若不能，直接返回 `head`。否则 `nextGroup = tail.Next`，先递归得到 `newHead = reverseKGroupRecursive(nextGroup, k)`，它就是后面所有组处理完后的头。然后把当前组反转并接到 `newHead` 前面：令 `prev = newHead`，从 `head` 开始逐个把节点接到 `prev` 前面，直到遇到 `nextGroup`。返回最后停在的 `prev`，即当前组原来的尾节点、新的组头。

对组数归纳即可证明：递归结果保证后缀各组正确，当前组的反转保持组内顺序倒置、组间顺序不变。

## 解法一：迭代（虚拟头结点 + 分组反转）

```go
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
```

- 时间复杂度：`O(n)`。计数阶段每个完整组走 `k` 步、剩余尾部至多走一次；反转阶段每个节点恰好被反转一次，合计线性。
- 空间复杂度：`O(1)`，只使用常数个指针和一个虚拟节点。
- 正确性：见上文“迭代”部分的不变式论证；`k <= 1` 时直接返回原链表（`k = 1` 不改变顺序，`k <= 0` 属于防御性处理）。

## 解法二：递归

先数够 `k` 个再递归处理后面，最后用 `prev = newHead` 的写法把当前组接上。

```go
package lc0025

// ListNode 是单链表节点。
type ListNode struct {
	Val  int
	Next *ListNode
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
```

- 时间复杂度：`O(n)`，每个节点参与一次计数和至多一次反转。
- 空间复杂度：`O(n/k)` 层递归调用，最坏情况下 `k` 较小时约为 `O(n)`；递归栈占额外空间。
- 正确性：对完整组数归纳。若不足以构成一组，原样返回；否则递归结果保证后缀正确，当前组反转后接在后缀之前，得到正确整体。

## 解法对比

| 维度 | 解法一：迭代 | 解法二：递归 |
| --- | --- | --- |
| 时间复杂度 | `O(n)` | `O(n)` |
| 额外空间 | `O(1)` | `O(n/k)` 递归栈 |
| 实现难度 | 中：要维护 `groupPrev`、`kth`、`groupNext` | 中：先计数、再递归、再反向连接 |
| 适用场景 | 面试首选，长链表安全 | 理解递归定义；`k` 较大时递归很浅 |

迭代版本的关键是“先找到组尾再动手”；递归版本把“组间连接”转化为“把当前组反转到 `newHead` 前面”，两者都满足题目要求。若只按测试值判断，交换节点值也能得到相同数组，但那只适用于本题的判别方式，无法保持节点身份和卫星数据；面试应按题意改指针。

## 易错点与边界

1. **不检查第 k 个节点是否存在**：直接反转最后不足 `k` 个的组，会违反“剩余组保持不变”的要求，甚至越界。
2. **没保存 `groupNext`**：反转过程中会覆盖指针，若不提前保存 `kth.Next`，循环没有终止条件，也找不到下一组。
3. **`groupPrev` 更新错**：反转后 `kth` 是新组头，原来的组头才是新组尾。下一轮的 `groupPrev` 必须是旧组头，写成 `kth` 会让下一组从错误位置开始。
4. **`k = 1` 或非法 `k`**：`k = 1` 应原样返回；`k <= 0` 若不拦截，分组循环会陷入死循环或产生错误边界。
5. **递归的不足一组条件**：计数时 `tail` 变 `nil` 必须立即 `return head`，不能继续递归，也不能把不完整的组翻转。
6. **用交换值代替改指针**：本题按值判分时看似能过，但节点身份、节点上的其他数据都失去意义；这是链表题要避免的捷径。
7. **空链表**：`head == nil` 时直接返回 `nil`，不要在空链表上数 `k` 个节点。

## 同型变体

- [206. 反转链表](../0206-reverse-linked-list/README.md)：`k` 无限大或只要求整条反转时，本题退化为 206。25 题里“从 `prev` 出发反转一段”的循环，就是把 206 的三指针循环限定在一组内。
- [92. 反转链表 II](../0092-reverse-linked-list-ii/README.md)：把“每 `k` 个一组”改成“只反转 `[left, right]` 一次”。两者都要定位区间的前驱并保留后缀；92 题用一次头插法，25 题则要反复处理多个区间。

## 自测清单

- [ ] 能不看书说出迭代版每一轮的四步：找组尾、记后继、反转、接回。
- [ ] 能手推 `[1,2,3,4,5]`、`k=2` 与 `k=3` 两种结果。
- [ ] 能解释为什么 `groupPrev` 最后要指向旧组头而不是 `kth`。
- [ ] 能写出递归版并说清递归深度与谁先被处理。
- [ ] 能覆盖空链表、`k=1`、`k` 大于长度、恰好分组、余数个节点五类输入。

## 参考资料

- [力扣原题：25. K 个一组翻转链表](https://leetcode.cn/problems/reverse-nodes-in-k-group/)
- 同模块题单：[04 · 链表](../README.md)
