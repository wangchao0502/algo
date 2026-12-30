# 215. 数组中的第 K 个最大元素

> 难度：中等 ｜ 模块：堆与 Top K ｜ 标签：数组、堆、分治、快速选择 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/kth-largest-element-in-an-array/)

## 题目描述（意译）

给定一个整数数组 `nums` 和整数 `k`，返回数组中第 `k` 大的元素。注意这里说的是"按数值大小排序后的第 k 大"，出现重复的元素也各占一个位置；不是"第 k 种不同的值"。要求尽量不把整个数组排序。

**示例 1**

输入：`nums = [3,2,1,5,6,4], k = 2`，输出：`5`（降序排列为 6、5、4、3、2、1）。

**示例 2**

输入：`nums = [3,2,3,1,2,4,5,5,6], k = 4`，输出：`4`。

**关键约束**

- `1 <= k <= nums.length`，数组非空。
- 元素可为负数，重复元素很常见。
- 期望在线性时间内解决；如果使用排序，需要能说清 O(n log n) 与更优解之间的取舍。
- 允许修改输入数组（快速选择实现依赖这一点）。

## 算法知识

这是"选择问题"（selection problem），目标是找第 k 大而不是完整排序。两种典型工具：

- **大小为 k 的小根堆**：维持当前扫描过的元素中最大的 k 个，堆顶就是其中最小的一个，也就是第 k 大。时间 O(n log k)，空间 O(k)。当 k 远小于 n 或数据持续流入时非常合适。
- **快速选择（quickselect）**：借用快速排序的划分思想，但每次只递归/迭代进入包含目标下标的那一侧，另一侧直接丢弃。平均时间 O(n)，最坏 O(n²)。三路划分（小于、等于、大于 pivot）能优雅处理大量重复元素。
- **排序**是最直观的对照：O(n log n)，代码最短，适合作为正确性基准。

## 解题思路

**思路一：小根堆**

1. 维护一个最多放 k 个元素的小根堆。
2. 依次把 `nums` 中的元素压入堆；一旦堆大小超过 k，就弹出堆顶（候选中最小的那个）。
3. 扫描结束后，堆里正好是全体元素中最大的 k 个，堆顶就是第 k 大。

**正确性依据**：扫描到任意前缀时，维护不变量"堆中是该前缀里最大的 k 个元素"。新元素入堆后若超过 k 个，被弹出的只能是这 k+1 个候选里最小的那个，它不可能属于前缀中最大的 k 个，因此不变量保持。扫描结束时结论成立。

**思路二：快速选择**

第 k 大等价于升序排序后的下标 `n-k`。对 `nums[lo..hi]` 做一次三路划分后：

- 区间被分成 `[lo, lt)`（小于 pivot）、`[lt, gt]`（等于 pivot）、`(gt, hi]`（大于 pivot）三段。
- 如果目标下标落在 `[lt, gt]`，答案就是 pivot；落在左边就令 `hi = lt-1`，落在右边就令 `lo = gt+1`。
- 每次只保留一侧，问题规模平均按比例缩小，直到命中。

**pivot 选择**：这里取首、中、尾三个数的中位数，避免输入有序时固定取端点造成退化。工程上也可以用随机 pivot；无论哪种写法，最坏情况都仍可能是 O(n²)，只是发生概率很低。

## 解法一：小根堆维护 Top K

```go
import "container/heap"

// intMinHeap 是小根堆，用于保留最大的 k 个元素。
type intMinHeap []int

func (h intMinHeap) Len() int { return len(h) }

func (h intMinHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h intMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *intMinHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *intMinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// findKthLargest 维护一个大小不超过 k 的小根堆，堆里始终是已扫描元素中
// 最大的 k 个；扫描结束后堆顶就是第 k 大。时间 O(n log k)，空间 O(k)。
func findKthLargest(nums []int, k int) int {
	h := make(intMinHeap, 0, k)
	for _, num := range nums {
		heap.Push(&h, num)
		if h.Len() > k {
			// 弹出堆顶（当前候选中最小的一个），保持堆中只有最大的 k 个。
			heap.Pop(&h)
		}
	}
	return h[0]
}
```

- 时间复杂度：O(n log k)。每个元素一次入堆，堆大小超过 k 时一次出堆，单次 O(log k)。
- 空间复杂度：O(k)，堆中最多同时有 k+1 个元素。
- 正确性依据：扫描每个前缀后，堆中保存该前缀最大的 k 个；结束时堆顶即全体第 k 大。
- 适用场景：k 远小于 n、数据流式到达、或不能修改输入数组时。本实现不修改输入。

## 解法二：三路划分快速选择

```go
// findKthLargestQuickSelect 使用三路划分快速选择，平均时间 O(n)，
// 最坏 O(n²)。它会在原地重排 nums；调用方若需要保留原数组，请先复制。
func findKthLargestQuickSelect(nums []int, k int) int {
	// 第 k 大等价于升序排序后下标为 n-k 的元素。
	target := len(nums) - k
	lo, hi := 0, len(nums)-1
	for {
		lt, gt := partition3(nums, lo, hi)
		switch {
		case target < lt:
			hi = lt - 1
		case target > gt:
			lo = gt + 1
		default:
			return nums[lt]
		}
	}
}

// partition3 把 nums[lo..hi] 分成小于、等于、大于 pivot 的三段，
// 返回等于 pivot 的区间 [lt, gt]。三路划分能避免大量重复元素导致退化。
func partition3(nums []int, lo, hi int) (lt, gt int) {
	mid := lo + (hi-lo)/2
	// 取首、中、尾三个数的中位数作为 pivot，降低极端输入退化的概率。
	if nums[mid] < nums[lo] {
		nums[mid], nums[lo] = nums[lo], nums[mid]
	}
	if nums[hi] < nums[lo] {
		nums[hi], nums[lo] = nums[lo], nums[hi]
	}
	if nums[hi] < nums[mid] {
		nums[hi], nums[mid] = nums[mid], nums[hi]
	}
	pivot := nums[mid]

	lt, gt = lo, hi
	i := lo
	for i <= gt {
		switch {
		case nums[i] < pivot:
			nums[lt], nums[i] = nums[i], nums[lt]
			lt++
			i++
		case nums[i] > pivot:
			nums[i], nums[gt] = nums[gt], nums[i]
			gt--
		default:
			i++
		}
	}
	return lt, gt
}
```

- 时间复杂度：平均 O(n)；最坏 O(n²)，例如 pivot 每次都极不均衡时。三路划分保证"全相同"输入一次划分就能直接命中，不会像两路划分那样退化。
- 空间复杂度：O(1) 额外空间（迭代写法没有递归栈），但会原地重排输入。
- 正确性依据：划分后 `[lo, lt)` 全部小于 pivot、`[lt, gt]` 全部等于 pivot、`(gt, hi]` 全部大于 pivot。若目标下标在等于区间，答案就是 pivot；否则目标必在某一侧，更新边界后不变量"目标下标仍在 `[lo, hi]`"成立，区间严格缩小，最终必然命中。
- 适用场景：静态数组、允许修改输入、希望获得平均线性的性能。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 解法一：小根堆 | O(n log k) | O(k) | 低，标准 `container/heap` | k 远小于 n、流式数据、不能改输入 |
| 解法二：快速选择 | 平均 O(n)，最坏 O(n²) | O(1) 额外空间（原地） | 中，边界与 pivot 处理易出错 | 静态数组、允许原地重排 |
| 对照：直接排序 | O(n log n) | O(1)～O(n) 取决于排序实现 | 低 | 追求代码最短或作为正确性基准 |

## 易错点与边界

- 第 k 大对应升序下标 `n-k`，不是 `k-1`（`k-1` 是第 k 小）；堆解法则是"保留最大的 k 个，堆顶最小"，方向不要反。
- 小根堆里不能改成"大根堆保留 k 个"——那保留的是最小的 k 个，堆顶是第 k 小。选择哪种堆取决于想保留的是最大还是最小的一侧。
- 大量重复元素时要特别小心划分方式：只分成"小于 pivot"与"其余"的两路划分，在全相同数组上每轮只能确定一个元素的位置，会退化成 O(n²)；三路划分把等于 pivot 的元素一次全部固定。三数取中 pivot 则降低其他极端输入退化的概率。
- 快速选择每轮只进入包含目标的一侧；如果两边都递归，就变成快速排序 O(n log n)，失去意义。
- 如果先 `target := len(nums) - k` 再误写成 `for lo < hi`，单元素或命中时的返回条件容易漏；用 `for {}` 并在等于区间直接返回更稳。
- 堆版本需要指针接收者；忘记 `heap.Init` 或对 nil 切片调用 `heap.Pop` 会导致结果错误或 panic。
- 快速选择会修改输入，若测试/调用方需要原数组，必须提前复制；堆版本不修改输入。

## 同型变体

- [前 K 个高频元素](../0347-top-k-frequent-elements/README.md)：目标从"按值选第 k 大"变成"按频率选前 k 个"，堆里存（值，频率），比较键换成频率；桶排序把 O(n log k) 进一步降到 O(n)。
- [合并 K 个升序链表](../0023-merge-k-sorted-lists/README.md)：同样是堆，但堆维护的是"每条链表的当前最小"，每次弹出后补入后继；可以用来对照"堆的容量"与"何时弹出"。
- [数据流中的第 K 大元素](https://leetcode.cn/problems/kth-largest-element-in-a-stream/)：数据不断到来、每次询问第 k 大，无法像本题那样事后快速选择，只能固定维护大小为 k 的小根堆。
- [最接近原点的 K 个点](https://leetcode.cn/problems/k-closest-points-to-origin/)：比较键改为到原点的平方距离，选最小的 k 个；可用大小为 k 的大根堆，也可用快速选择。

## 自测清单

- [ ] 能说清第 k 大为什么是升序下标 `n-k`。
- [ ] 能解释为什么小根堆里保留的是"最大的 k 个"。
- [ ] 能独立写出三路划分并说明 `[lt, gt]` 的含义。
- [ ] 能说出快速选择平均 O(n)、最坏 O(n²) 的原因及缓解手段。
- [ ] 能手算全相同、已排序、全负数三个边界并验证两种实现。

## 参考资料

- [LeetCode 215. 数组中的第 K 个最大元素](https://leetcode.cn/problems/kth-largest-element-in-an-array/)
- [Go 标准库 container/heap](https://pkg.go.dev/container/heap)
