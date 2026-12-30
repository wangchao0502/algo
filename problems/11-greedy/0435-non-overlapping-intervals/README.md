# 435. 无重叠区间

> 难度：中等 ｜ 模块：[11 · 贪心算法](../README.md) ｜ 标签：数组、贪心、排序 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/non-overlapping-intervals/)

## 题目描述（意译）

给定一组区间 `intervals`，其中每个区间为 `[start, end]`。请移除尽量少的区间，使剩下的区间两两不重叠；返回需要移除的区间数量。两个区间只要端点相接但内部不相交（例如 `[1, 2]` 和 `[2, 3]`）视为不重叠。

示例 1：`intervals = [[1,2],[2,3],[3,4],[1,3]]`，移除 `[1,3]` 即可，返回 1。
示例 2：`intervals = [[1,2],[1,2],[1,2]]`，必须移除 2 个，返回 2。

关键约束：`1 <= intervals.length <= 10^5`，`intervals[i].length == 2`，`-5 * 10^4 <= start < end <= 5 * 10^4`。本仓库约定空数组返回 0；函数会先复制外层切片，不修改调用方传入的数组。

## 算法知识

这是**区间调度**的标准贪心：按右端点升序排序，每次选择结束最早的区间，能留下最多的互不重叠区间。本质上是交换论证（exchange argument）：最早结束的区间不会比任何其他区间更差。若用 DP，按右端点排序后可以写出 `dp[i]` 表示以第 `i` 个区间结尾时的最大保留数量，复杂度 O(n²)，适合用来验证贪心。

## 解题思路

把「移除最少」转化为「保留最多」：`移除数 = n - 最多可保留的不重叠区间数`。因此只需解决区间调度问题。

**贪心**：按右端点升序排序（右端点相同按左端点升序）。维护最后一个保留区间的右端点 `end`，初始取第一个区间的右端点。依次考察后续区间：

- 若当前区间左端点 `start < end`，它与最后保留的区间重叠，必须删除，`removed++`；
- 否则 `start >= end`，可以保留，更新 `end` 为它的右端点。

为什么选最早结束的区间：假设最优解的第一个区间是 `A`，而贪心选择结束最早的区间 `G`。`G` 的右端点不晚于 `A` 的右端点，并且 `G` 的右端点不晚于最优解后续区间中任何一个，所以把 `A` 换成 `G` 不会减少后续可选区间数量。反复交换即得贪心不劣于最优解。

**DP**：按右端点排序后，`dp[i]` 为以第 `i` 个区间结尾时最多保留的区间数。枚举前驱 `j < i` 且 `end_j <= start_i`，则 `dp[i] = max(dp[j] + 1)`，初值为 1。答案为 `n - max(dp)`。

## 解法一：按右端点排序贪心

```go
import "sort"

func eraseOverlapIntervals(intervals [][]int) int {
	n := len(intervals)
	if n <= 1 {
		return 0
	}
	sorted := make([][]int, n)
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][1] != sorted[j][1] {
			return sorted[i][1] < sorted[j][1]
		}
		return sorted[i][0] < sorted[j][0]
	})
	removed := 0
	end := sorted[0][1]
	for i := 1; i < n; i++ {
		if sorted[i][0] < end {
			removed++
			continue
		}
		end = sorted[i][1]
	}
	return removed
}
```

- 时间复杂度：O(n log n)，排序占主导，扫描为 O(n)。
- 空间复杂度：O(n)，复制了一份外层切片用于排序。
- 正确性依据：交换论证见上；每个被删除的区间确实与当前保留区间重叠，而保留区间按右端点单调递增。

## 解法二：排序后区间调度 DP

```go
func eraseOverlapIntervalsDP(intervals [][]int) int {
	n := len(intervals)
	if n <= 1 {
		return 0
	}
	sorted := make([][]int, n)
	copy(sorted, intervals)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][1] != sorted[j][1] {
			return sorted[i][1] < sorted[j][1]
		}
		return sorted[i][0] < sorted[j][0]
	})
	dp := make([]int, n)
	best := 1
	for i := range sorted {
		dp[i] = 1
		for j := 0; j < i; j++ {
			if sorted[j][1] <= sorted[i][0] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
			}
		}
		if dp[i] > best {
			best = dp[i]
		}
	}
	return n - best
}
```

- 时间复杂度：O(n²)，两重循环；排序为 O(n log n)。
- 空间复杂度：O(n)，排序副本与 `dp` 数组。
- 正确性依据：按右端点排序后，任何能接在区间 `i` 前面的区间 `j` 都满足 `end_j <= start_i < end_i`，故 `j < i`。`dp[i]` 枚举所有合法前驱，保存以 `i` 结尾的最长链，全局最大即为最多保留数。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 右端点排序贪心 | O(n log n) | O(n) | 简单 | 面试首选，n 很大时仍高效 |
| 区间调度 DP | O(n²) | O(n) | 中等 | 需要验证贪心、或带权区间的铺垫 |

## 易错点与边界

1. 重叠判断是 `start < end`：端点相接（`start == end`）不重叠，若写成 `<=` 会把合法的 `[1,2]` 和 `[2,3]` 误判为重叠。
2. 排序键必须是右端点；按左端点排序贪心会选择开始最早的区间，但可能结束很晚，从而覆盖大量本可保留的区间，结果出错。
3. 不要忘记返回「移除数 = n - 保留数」；贪心实现中应在遇到重叠时累加 `removed`，保留时更新 `end`。
4. 排序会改变切片顺序，因此先复制外层切片，避免修改调用方输入；复制是浅拷贝，但本题只读区间元素，已足够。
5. 空数组、单区间返回 0；右端点相同时的次序不影响结果，但仍应保证比较函数是严格弱序（这里按左端点再比较一次）。

## 同型变体

- [45. 跳跃游戏 II](../0045-jump-game-ii/README.md)：同样用「到达最远 / 结束最早」的贪心边界，但对象是跳跃范围而不是区间。
- [55. 跳跃游戏](../0055-jump-game/README.md)：覆盖范围贪心，可与本题的区间调度交换论证对照。
- [763. 划分字母区间](../0763-partition-labels/README.md)：本质上也是把相交的区间合并，与该题的「区间合并」解法互为镜像。

## 自测清单

- [ ] 能独立写出按右端点排序的贪心和删除计数。
- [ ] 能用交换论证解释为什么结束最早的区间最优。
- [ ] 能说明为什么按左端点排序会出错，并给出反例。
- [ ] 能正确处理端点相接、完全重叠、嵌套、空数组等边界。
- [ ] 能写出排序后的 O(n²) DP 并用它验证贪心。

## 参考资料

- [力扣 435. 无重叠区间](https://leetcode.cn/problems/non-overlapping-intervals/)
