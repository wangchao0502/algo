# 347. 前 K 个高频元素

> 难度：中等 ｜ 模块：堆与 Top K ｜ 标签：哈希表、堆、桶排序 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/top-k-frequent-elements/)

## 题目描述（意译）

给定整数数组 `nums` 和整数 `k`，返回出现次数最多的 `k` 个元素。答案可以按任意顺序输出；如果两个元素出现次数相同而恰好卡在边界上，题目保证不会出现这种无法唯一确定的测试数据，但在工程实现里仍应想清楚并列时怎么处理。要求时间复杂度优于"按频率完整排序"。

**示例 1**

输入：`nums = [1,1,1,2,2,3], k = 2`，输出可以是 `[1,2]`。

**示例 2**

输入：`nums = [1], k = 1`，输出 `[1]`。

**关键约束**

- `1 <= k <= 不同元素的个数`，元素为任意整数（可为负数）。
- 可以按任意顺序返回答案。
- 常见进阶：时间复杂度必须优于 O(n log n)，即争取 O(n)。
- 重复元素和全相同数组是必须覆盖的边界。

## 算法知识

这道题可以拆成两个独立步骤：

1. **统计频率**：哈希表/计数映射，时间 O(n)，空间 O(d)（d 为不同元素个数）。
2. **按频率选前 k 个**：
   - **小根堆**：堆中存（值，频率），比较频率；堆大小限制为 k，堆顶是"当前保留元素中频率最低的"，一旦超过 k 就淘汰它。时间 O(d log k)。
   - **桶排序**：频率的取值范围是 `[1, n]`，以频率为下标建桶，把相同频率的元素放进同一个桶，再从高频率往低频率收集。时间 O(n)，空间 O(n)。

两种方法体现了同一原则：**当键的范围有界且较小时，可以用数组桶代替比较排序**。

## 解题思路

**第一步：统计频率**

遍历 `nums`，用 `map[int]int` 记录每个值出现的次数。这一步不可省略，因为后续所有选择都是按"频率"而不是按"值"比较。

**第二步（解法一）：哈希 + 小根堆**

1. 遍历频率表，把（值，频率）压入小根堆。
2. 只要堆大小超过 k，就弹出堆顶——它代表当前保留集合中频率最低的元素。
3. 遍历结束后堆中就是 k 个高频元素。弹出顺序不一定是答案顺序，收集后直接返回即可。

为了让结果可复现，堆的比较规则在频率相同时继续比较值：`freq` 小者优先被淘汰；`freq` 相同时 `val` 大者优先被淘汰，也就是保留较小的值。题目不要求并列时的选择，这只是工程上的确定性。

**正确性依据**：维护不变量"扫描频率表的前缀后，堆中保存该前缀里频率最高的 k 个条目"。新条目入堆后，若大小超过 k，被弹出的条目频率最低（并列时按约定淘汰值较大的），它不可能属于前缀的最高 k 个，因此不变量保持。遍历结束即得答案。

**第二步（解法二）：桶排序**

1. 统计频率后，创建 `n+1` 个桶，桶 `f` 存放所有恰出现 `f` 次的元素。
2. 从 `f = n` 递减到 1 扫描桶，把桶中的元素依次加入结果。
3. 结果数量达到 k 就立即停止；当某个桶会把结果"填过 k"时，在桶内截断。

**正确性依据**：所有元素按其频率被放入唯一一个桶；从高频率向低频率扫描，保证了收集顺序的频率非递增。前 k 个收集到的元素就是频率最高的 k 个；并列频率的元素整体在同一桶里，取其中任意 k 个都合法。

## 解法一：哈希表 + 小根堆

```go
import "container/heap"

// freqEntry 是"值 + 出现次数"的堆元素。
type freqEntry struct {
	val  int
	freq int
}

// freqMinHeap 按频率为第一关键字的小根堆：频率越低越接近堆顶；
// 频率相同时值越大越接近堆顶，这样超出容量时优先淘汰值较大的元素，
// 使结果确定（题目本身允许并列时返回任意一个合法集合）。
type freqMinHeap []freqEntry

func (h freqMinHeap) Len() int { return len(h) }

func (h freqMinHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq
	}
	return h[i].val > h[j].val
}

func (h freqMinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *freqMinHeap) Push(x any) { *h = append(*h, x.(freqEntry)) }

func (h *freqMinHeap) Pop() any {
	old := *h
	n := len(old)
	entry := old[n-1]
	*h = old[:n-1]
	return entry
}

// topKFrequent 先用哈希表统计频率，再用大小为 k 的小根堆保留频率最高的 k 个元素。
// 时间 O(n + d log k)，空间 O(d + k)，其中 d 为不同元素个数。
func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))
	for _, num := range nums {
		freq[num]++
	}

	h := make(freqMinHeap, 0, k)
	for val, count := range freq {
		heap.Push(&h, freqEntry{val: val, freq: count})
		if h.Len() > k {
			heap.Pop(&h)
		}
	}

	result := make([]int, 0, k)
	for _, entry := range h {
		result = append(result, entry.val)
	}
	return result
}
```

- 时间复杂度：O(n + d log k)，d 为不同元素个数；最坏 d=n 时为 O(n log k)。
- 空间复杂度：O(d + k)，主要是频率哈希表与堆。
- 正确性依据：堆中始终保留当前已处理条目中频率最高的 k 个，遍历完频率表即得全体前 k 个。
- 适用场景：k 较小、数据流式到达、或内存足以容纳频率表时。

## 解法二：桶排序

```go
// topKFrequentBucket 用桶排序：下标是频率，桶里放所有出现该次数的元素。
// 从高频率向低频率扫描，先取到的 k 个就是答案。时间 O(n)，空间 O(n)。
func topKFrequentBucket(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))
	for _, num := range nums {
		freq[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for val, count := range freq {
		buckets[count] = append(buckets[count], val)
	}

	result := make([]int, 0, k)
	for count := len(nums); count >= 1 && len(result) < k; count-- {
		for _, val := range buckets[count] {
			result = append(result, val)
			if len(result) == k {
				break
			}
		}
	}
	return result
}
```

- 时间复杂度：O(n)。统计频率 O(n)，建桶与扫描桶的总体开销与 n 同阶。
- 空间复杂度：O(n)，频率表与 `n+1` 个桶的切片头；桶内元素总数等于不同元素个数 d。
- 正确性依据：值为 x 的元素被放进下标为 `freq[x]` 的唯一桶中；从高频到低频扫描，前 k 个收集到的元素频率最高。桶内并列元素顺序任意，截断后仍满足题目要求。
- 适用场景：追求线性时间、n 有界、允许 O(n) 额外空间。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 解法一：哈希 + 小根堆 | O(n + d log k) | O(d + k) | 中，需自定义堆比较规则 | k 较小、流式或在线统计 |
| 解法二：桶排序 | O(n) | O(n) | 低，注意桶的截断 | 有线性时间要求、n 有界 |
| 对照：哈希 + 排序 | O(n + d log d) | O(d) | 低 | 需要完整频率排序或作为基准 |

## 易错点与边界

- 堆比较的主键是**频率**而不是元素值；只按 `val` 比较会得到完全错误的结果。并列时最好再定义一个次级比较规则，否则结果依赖 map 遍历顺序。
- Go 的 map 遍历顺序是随机的；如果直接收集堆/桶结果并断言固定顺序，测试会不稳定。输出顺序或并列选择不确定时，必须先排序或用"频率轮廓"归一化再比较。
- 桶数组要开 `len(nums)+1`，因为某个元素最多出现 n 次，下标需要到 n；从 `n` 往下扫，不要从 `n-1` 开始。
- 桶内元素可能让结果超过 k（同一个频率桶里有多个元素），必须逐元素追加并判断，或最后截断；直接整桶 append 会返回多于 k 个元素。
- `k` 合法范围是 1 到不同元素个数；若 k 大于不同元素个数，`result[:k]` 或依赖恰好取满的循环会出问题。题目保证合法，但实现时不要假设"桶里一定够数"之外的东西。
- 哈希 + 堆的写法是"先压入，再在大小超过 k 时弹出"，不要写成只在堆满时比较堆顶；两种写法都对，但混用容易漏掉候选或越界访问 `h[0]`。
- 负数元素作为 map 的键没有问题，不要因为"值域"误用数组下标计数。

## 同型变体

- [数组中的第 K 个最大元素](../0215-kth-largest-element-in-an-array/README.md)：同样用大小为 k 的堆，但比较键是元素值；本题先统计频率，比较键变成频率，堆中元素也需要携带原值。
- [前 K 个高频单词](https://leetcode.cn/problems/top-k-frequent-words/)：并列时要求按字典序输出，不能随意选择。堆的比较规则要改成"频率升序、单词字典序降序"的组合，确保淘汰最不符合要求的元素。
- [根据字符出现频率排序](https://leetcode.cn/problems/sort-characters-by-frequency/)：要把全部字符按频率降序排列，而不是选前 k 个；可以用桶收集后拼接，也可以用排序。桶的处理从"收集到 k 个就停"变成"遍历全部桶"。
- [最接近原点的 K 个点](https://leetcode.cn/problems/k-closest-points-to-origin/)：比较键换成到原点的平方距离，目标是保留最小的 k 个，因此要用大小为 k 的大根堆（或快速选择）；与本题的"小根堆保留最大"方向相反。

## 自测清单

- [ ] 能说出为什么统计频率必须用哈希表，以及 d 的含义。
- [ ] 能独立写出 `heap.Interface` 的比较函数并解释并列时的处理。
- [ ] 能解释桶排序为什么能把时间降到 O(n)。
- [ ] 能举出并列频率、全相同、k=1、k=不同元素个数四类边界。
- [ ] 能说明为什么测试要对结果排序或校验频率轮廓。

## 参考资料

- [LeetCode 347. 前 K 个高频元素](https://leetcode.cn/problems/top-k-frequent-elements/)
- [Go 标准库 container/heap](https://pkg.go.dev/container/heap)
