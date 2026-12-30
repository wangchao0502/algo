# 295. 数据流的中位数

> 难度：困难 ｜ 模块：堆与 Top K ｜ 标签：设计、堆、数据流 ｜ 建议用时：35 分钟 ｜ [力扣原题](https://leetcode.cn/problems/find-median-from-data-stream/)

## 题目描述（意译）

设计一个支持两种操作的数据结构：

- `AddNum(num)`：从数据流中接收一个整数；
- `FindMedian()`：返回到目前为止所有数字的中位数。

中位数定义为：元素个数为奇数时，排序后正中间的那个数；元素个数为偶数时，排序后中间两个数的平均值。数字是逐个到来的，查询和插入可以任意交错，所以不能只在最后排一次序。返回类型是浮点数，偶数个元素时可能是 `.5`。

**示例**

依次执行：

1. `AddNum(1)`，此时中位数为 `1.0`；
2. `AddNum(2)`，两个数是 `1, 2`，中位数为 `1.5`；
3. `AddNum(3)`，三个数是 `1, 2, 3`，中位数为 `2.0`。

**关键约束**

- 数字个数上限约 5×10^4，值域约 -10^5 到 10^5。
- `FindMedian` 可以在任意时刻调用，但题目保证调用前至少已加入一个数。
- 要求 `AddNum` 的时间复杂度明显优于每次维护完整有序数组的 O(n)；常见目标是 O(log n)。
- 设计题的 API 以力扣 Go 模板为准：`MedianFinder`、`Constructor() MedianFinder`、`AddNum`、`FindMedian`。

## 算法知识

**对顶堆**是解决动态中位数的经典结构：

- 用一个大根堆 `lower` 保存较小的一半，堆顶是这一半的最大值；
- 用一个小根堆 `upper` 保存较大的一半，堆顶是这一半的最小值；
- 让 `lower` 的元素个数等于 `upper`，或者比 `upper` 多 1。

这样，中位数只与两个堆顶有关，不需要知道完整的排序结果。插入后最多移动一次堆顶就能恢复两个约束：一侧的大小关系和两侧的数值关系。

另一种有教学价值的实现是**有序切片**：始终让切片升序，插入时用二分找位置再整体后移；查询直接取中间元素。它的插入是 O(n)，查询是 O(1)，对比对顶堆能清楚看出"把成本放在插入还是查询"的取舍。

## 解题思路

**对顶堆的不变量**

1. `lower` 中所有元素 ≤ `upper` 中所有元素；
2. `lower.Len()` 等于 `upper.Len()` 或 `upper.Len()+1`。

**插入步骤**

- 如果 `lower` 为空，或新数 `num <= lower[0]`，说明它属于较小的一半，压入 `lower`；否则压入 `upper`。
- 压入后可能破坏大小约束，但最多只差 1，所以只需一次调整：
  - 若 `lower` 比 `upper` 多出 2 个及以上，把 `lower` 堆顶（较小一半的最大值）移到 `upper`；
  - 若 `upper` 比 `lower` 多，把 `upper` 堆顶（较大一半的最小值）移到 `lower`。
- 数值关系在移动后仍然成立：被移动的是边界元素，放入另一半后不会出现"小的放到大的一侧"。

**查询步骤**

- 总数为奇数：`lower` 比 `upper` 多 1，中位数就是 `lower[0]`。
- 总数为偶数：两堆大小相等，中位数是 `(lower[0] + upper[0]) / 2`，注意先转成 `float64` 再相加，避免整数溢出和整除截断。

**正确性依据**：由不变量 1，`lower` 的每个元素都不大于 `upper` 的每个元素；由不变量 2，两堆合起来正好把全部数字分成"较小的一半"和"较大的一半"。因此奇数时中间元素是 `lower` 的最大值，偶数时中间两个元素分别是两堆的堆顶，取平均即得中位数。

**有序切片方案**：每次 `AddNum` 用 `sort.SearchInts` 找到第一个 ≥ num 的位置，把其后元素整体后移一位再写入。查询直接按奇偶取中间位置。插入 O(log n) 查找 + O(n) 移动，查询 O(1)。

## 解法一：对顶堆（container/heap）

```go
import "container/heap"

// maxIntHeap 是大根堆，保存较小的一半数字，堆顶是这一半的最大值。
type maxIntHeap []int

func (h maxIntHeap) Len() int { return len(h) }

func (h maxIntHeap) Less(i, j int) bool { return h[i] > h[j] }

func (h maxIntHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *maxIntHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *maxIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// minIntHeap 是小根堆，保存较大的一半数字，堆顶是这一半的最小值。
type minIntHeap []int

func (h minIntHeap) Len() int { return len(h) }

func (h minIntHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h minIntHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minIntHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *minIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// MedianFinder 用对顶堆维护数据流的中位数。
// 不变量：lower 中所有元素 <= upper 中所有元素，且
// lower.Len() == upper.Len() 或 lower.Len() == upper.Len()+1。
type MedianFinder struct {
	lower maxIntHeap // 较小的一半
	upper minIntHeap // 较大的一半
}

// Constructor 返回空的数据结构。
func Constructor() MedianFinder {
	return MedianFinder{}
}

// AddNum 把新数字放入对应的一半，再用一次移动恢复大小约束。
func (mf *MedianFinder) AddNum(num int) {
	if mf.lower.Len() == 0 || num <= mf.lower[0] {
		heap.Push(&mf.lower, num)
	} else {
		heap.Push(&mf.upper, num)
	}

	if mf.lower.Len() > mf.upper.Len()+1 {
		heap.Push(&mf.upper, heap.Pop(&mf.lower))
	} else if mf.lower.Len() < mf.upper.Len() {
		heap.Push(&mf.lower, heap.Pop(&mf.upper))
	}
}

// FindMedian 在元素个数为奇数时返回 lower 堆顶，偶数时返回两个堆顶的平均值。
func (mf *MedianFinder) FindMedian() float64 {
	if mf.lower.Len() > mf.upper.Len() {
		return float64(mf.lower[0])
	}
	// 先转成 float64 再相加，避免两个接近 MaxInt 的 int 相加溢出。
	return (float64(mf.lower[0]) + float64(mf.upper[0])) / 2
}
```

- 时间复杂度：`AddNum` O(log n)，`FindMedian` O(1)。
- 空间复杂度：O(n)，两堆合计保存全部数字。
- 正确性依据：大小关系与数值关系两条不变量保证了两堆恰好是排序后的前后两半，所以堆顶就是中位数所需的元素。
- 适用场景：数据流、插入与查询交错、要求每次操作接近对数时间。

## 解法二：有序切片插入

```go
import "sort"

// SortedMedianFinder 是第二种实现：始终维护一个升序切片。
type SortedMedianFinder struct {
	nums []int
}

// ConstructorSorted 返回空的有序切片实现。
func ConstructorSorted() SortedMedianFinder {
	return SortedMedianFinder{}
}

// AddNum 用二分找到插入位置，再整体后移。移位是 O(n) 的主要来源。
func (mf *SortedMedianFinder) AddNum(num int) {
	i := sort.SearchInts(mf.nums, num)
	mf.nums = append(mf.nums, 0)
	copy(mf.nums[i+1:], mf.nums[i:])
	mf.nums[i] = num
}

// FindMedian 直接从有序切片中间取值，时间为 O(1)。
func (mf *SortedMedianFinder) FindMedian() float64 {
	n := len(mf.nums)
	if n%2 == 1 {
		return float64(mf.nums[n/2])
	}
	return (float64(mf.nums[n/2-1]) + float64(mf.nums[n/2])) / 2
}
```

- 时间复杂度：`AddNum` O(n)（二分 O(log n) + 移动 O(n)），`FindMedian` O(1)。
- 空间复杂度：O(n)，保存全部有序数字。
- 正确性依据：切片始终升序，奇数个取 `n/2`，偶数个取 `n/2-1` 与 `n/2` 的平均值，正是中位数的定义。
- 适用场景：插入远少于查询、对实现简洁性要求高、数据量不大的场景；作为与对顶堆的复杂度对照。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 解法一：对顶堆 | AddNum O(log n)，FindMedian O(1) | O(n) | 中，需维护两堆不变量 | 插入与查询频繁交错、数据量大 |
| 解法二：有序切片 | AddNum O(n)，FindMedian O(1) | O(n) | 低 | 查询为主、数据量小、追求实现简单 |
| 对照：查询时排序 | 每次 FindMedian O(n log n) | O(n) | 低 | 仅用于理解概念，面试不可取 |

## 易错点与边界

- 堆的朝向容易写反：`lower` 是**大根堆**、`upper` 是**小根堆**；这样 `lower[0]` 是较小一半的最大值，`upper[0]` 是较大一半的最小值。反转后查询结果会错。
- 插入时只与 `lower[0]` 比较，并保证 `lower` 比 `upper` 多、或二者相等；如果允许 `upper` 比 `lower` 多，奇偶判断和中位数取法都要跟着改，容易引入 bug。本实现始终让 `lower` 略大。
- 偶数个元素时 `(lower[0] + upper[0]) / 2` 是整数除法，会截断（如 1 和 2 得到 1）；必须转成 `float64` 再除，且先转再加可避免 int 溢出。
- `AddNum`、`FindMedian` 必须用指针接收者，构造函数返回的是值；常见用法是 `mf := Constructor(); mf.AddNum(1)`，不要对不可寻址的临时值调用指针方法。
- `FindMedian` 依赖堆非空：空流不在题目约束内，调用前至少 `AddNum` 一次；测试时不要对空结构查询，那属于未定义输入。
- 有序切片中 `append` 后要先把元素后移再写入，顺序写反会覆盖数据；`copy(mf.nums[i+1:], mf.nums[i:])` 的源区间和目标区间允许重叠，`copy` 会正确处理。

## 同型变体

- [数组中的第 K 个最大元素](../0215-kth-largest-element-in-an-array/README.md)：离线数组、只需一次第 k 大；中位数相当于在数据流里动态求第 n/2 大，因此必须持续维护结构，而不是事后选择。
- [滑动窗口的中位数](https://leetcode.cn/problems/sliding-window-median/)：不仅要插入还要删除离开窗口的元素。对顶堆需要配合"延迟删除"（用哈希表记录待删元素，查询前清理堆顶），这是本题结构上最大的变化。
- [寻找两个正序数组的中位数](../../06-binary-search/0004-median-of-two-sorted-arrays/README.md)：两个数组都已排序，可以用二分划分做到 O(log(m+n))，不需要堆；对比"已知全量且有序"和"数据逐个到达"两种信息条件。

## 自测清单

- [ ] 能画出对顶堆并说出两条不变量。
- [ ] 能手推奇数个、偶数个元素时中位数的来源。
- [ ] 能解释为什么插入后最多只需移动一次堆顶。
- [ ] 能写出有序切片版本并比较两者的插入/查询复杂度。
- [ ] 能说出整数除法截断与 `float64` 转换的陷阱。

## 参考资料

- [LeetCode 295. 数据流的中位数](https://leetcode.cn/problems/find-median-from-data-stream/)
- [Go 标准库 container/heap](https://pkg.go.dev/container/heap)
