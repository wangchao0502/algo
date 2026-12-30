# 23. 合并 K 个升序链表

> 难度：困难 ｜ 模块：堆与 Top K ｜ 标签：链表、堆、分治 ｜ 建议用时：35 分钟 ｜ [力扣原题](https://leetcode.cn/problems/merge-k-sorted-lists/)

## 题目描述（意译）

给出 k 条已经按非降序排列的单链表，请把它们合并成一条新的升序链表并返回头节点。面试里通常期望复用原有节点、只调整指针；即便允许新建节点，也需要解释为什么你的合并过程没有把每个节点的值重新排序。核心问题是：每一轮如何快速从 k 条链表的"当前候选"里找出最小者。

**示例 1**

输入：`lists = [[1,4,5],[1,3,4],[2,6]]`

输出：`[1,1,2,3,4,4,5,6]`

**示例 2**

输入：`lists = []`，输出：`[]`；输入 `lists = [[]]`，输出同样是 `[]`。

**关键约束**

- 链表条数 k 可能为 0，链表本身也可能为空。
- 单条链表内部非降序，节点值可正可负，重复值很常见。
- k 与总节点数 N 都可能达到 10^4 量级，因此 O(N·k) 的顺序合并会超时。
- 进阶要求：用尽可能小的额外数据结构完成合并。

## 算法知识

这是**多路归并**的标准模型，核心数据结构是堆（优先队列）或分治。

- k 条有序链表的未合并部分，其最小值一定出现在某条链表的当前头节点上。因此只需在"大小不超过 k 的候选集合"里反复取最小值，再把被取走节点的后继补进来。
- **最小堆**：插入、删除堆顶都是 O(log k)，正好对应"弹出最小节点、压入其后继"这一动作。总时间 O(N log k)。
- **分治合并**：把 k 条链表两两配对，规模逐层减半，共 log k 层；每层合并所有链表的总代价是 O(N)。总时间 O(N log k)，不需要堆。
- **顺序合并**只适合作为对照：每次把当前结果与下一条链表合并，最坏要做 k 次长度为 O(N) 的合并，即 O(N·k)。

## 解题思路

**关键观察**：所有未合并节点中的最小值，必然是某条链表当前的头节点。

**最小堆流程**

1. 把所有非空链表的头节点放入最小堆，按 `Val` 比较。
2. 循环弹出堆顶——它是当前所有候选中最小的节点——把它接到结果链表尾部。
3. 如果被弹出的节点还有后继，把后继压入堆；这保证了该链表仍有候选参与比较。
4. 堆为空时所有节点都已输出，返回虚拟头节点的 `Next`。

**正确性依据**：维持不变量"堆中恰好是每条未处理链表当前的头节点"。由于单条链表有序，未处理部分的最小值一定是某个头节点，所以堆顶就是全局最小值；弹出并追加到尾部后不会破坏有序性。补入后继恰好恢复不变量。每轮输出一个节点，共 N 轮，故最终输出全部节点且全局有序。

**分治流程**：把 `lists` 从中间切开，递归合并左右两半，再调用"合并两个有序链表"的线性过程。设 k 条链表的总节点数为 N，递推式 `T(k) = 2T(k/2) + O(N)`，由主定理得 O(N log k)。递归深度为 O(log k)。

## 解法一：最小堆多路归并

```go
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
```

- 时间复杂度：O(N log k)。建堆 O(k)，每个节点入堆、出堆各一次，每次 O(log k)。
- 空间复杂度：O(k)，堆最多同时保存 k 个头节点；输出复用原节点，不计额外链表。
- 正确性依据：堆中始终保存每条未完成链表的当前头节点，堆顶即全部未合并节点的最小值；逐个弹出并补入后继，输出有序且覆盖全部节点。
- 适用场景：k 很大、链表以流式到达，或希望"边读边合并"时最自然。

## 解法二：分治两两合并

```go
// ListNode 是链表节点，字段名与力扣常用定义保持一致。
type ListNode struct {
	Val  int
	Next *ListNode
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
```

- 时间复杂度：O(N log k)。递归共 log k 层，每层所有节点恰好参与一次两两合并。
- 空间复杂度：O(log k) 的递归栈（不计输出与输入）。
- 正确性依据：对 k 归纳。两个有序链表双指针合并的结果有序且包含两边全部节点；分治把原问题拆成两个互不相交的子问题，左右各自正确后，再由 `mergeTwoLists` 得到整体有序序列。
- 适用场景：静态链表数组、不想手写堆，或 k=2 的退化场景（此时就是"合并两个有序链表"）。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 解法一：最小堆 | O(N log k) | O(k) | 中，需要正确实现 `heap.Interface` | k 大、流式合并、希望每轮只处理一个节点 |
| 解法二：分治合并 | O(N log k) | O(log k) 递归栈 | 中，重点是写好合并两个链表 | 静态数组、k 较小时更短更直观 |
| 对照：顺序合并 | O(N·k) | O(1) | 低 | 只适合 k 很小的教学对照 |

## 易错点与边界

- `heap.Interface` 的 `Push`、`Pop` 必须用**指针接收者**，否则 `heap.Push` 修改的是副本，堆不会增长；方法签名要严格是 `Push(x any)`、`Pop() any`。
- `Pop` 的约定是"移除并返回切片的最后一个元素"，不是"删除堆顶"；`container/heap` 会先把堆顶换到末尾再调用它。自己按删除堆顶去写会破坏接口语义。
- 只把非空头节点入堆：`lists` 为 nil、空切片、`[[]]` 都应返回 nil；不要对 nil 节点访问 `Next`。
- 弹出节点后先接 `tail.Next`、更新 `tail`，再把后继入堆；漏接会丢节点，忘记推进 `tail` 会覆盖结果。
- 分治必须处理 `len(lists)==0` 与 `len(lists)==1`；用 `mid := len(lists)/2` 保证两半非空，否则会无限递归。
- 堆版本不要额外复制节点值来排序，否则空间变成 O(N) 且违背"链表归并"的考察意图。

## 同型变体

- [合并两个有序链表](../../04-linked-list/0021-merge-two-sorted-lists/README.md)：k=2 的特例，去掉堆，直接用双指针线性合并；它就是解法二里的 `mergeTwoLists`，也是分治的递归基。
- [查找和最小的 K 对数字](https://leetcode.cn/problems/find-k-pairs-with-smallest-sums/)：输入是两个有序数组，和下标的组合构成隐式有序流；把每个下标对看成"链表节点"，用同一套"弹出最小、压入下一个候选"的堆模板。
- [有序矩阵中第 K 小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-sorted-matrix/)：每行有序，可把每行看作一个链表，用最小堆做 k 次多路归并；也可以改用值域二分。
- [数组中的第 K 个最大元素](../0215-kth-largest-element-in-an-array/README.md)：从"取最小并推进指针"变成"维护大小为 k 的候选堆"，可以对比堆中存什么、何时弹出。

## 自测清单

- [ ] 能说清为什么堆里只需保存每条链表的当前头节点。
- [ ] 能独立实现 `heap.Interface` 的五个方法，并解释 Push/Pop 为什么用指针接收者。
- [ ] 能写出分治版本并推导出 O(N log k) 的复杂度。
- [ ] 能手推空输入、全空链表、全相同值三种边界的执行过程。
- [ ] 能解释顺序合并为什么最坏是 O(N·k)。

## 参考资料

- [LeetCode 23. 合并 K 个升序链表](https://leetcode.cn/problems/merge-k-sorted-lists/)
- [Go 标准库 container/heap](https://pkg.go.dev/container/heap)
