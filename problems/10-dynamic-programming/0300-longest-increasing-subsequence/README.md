# 300. 最长递增子序列

> 难度：中等 ｜ 模块：[10 · 动态规划](../README.md) ｜ 标签：数组、动态规划、二分查找 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/longest-increasing-subsequence/)

## 题目描述（意译）

给定整数数组 `nums`，求最长严格递增子序列的长度。子序列不要求连续，但必须保持原数组中的相对顺序；严格递增要求后一个元素严格大于前一个。

示例 1：`nums = [10, 9, 2, 5, 3, 7, 101, 18]`，最长递增子序列如 `[2, 3, 7, 18]`，长度为 4。
示例 2：`nums = [0, 1, 0, 3, 2, 3]`，最长递增子序列如 `[0, 1, 2, 3]`，长度为 4。

关键约束：`1 <= nums.length <= 2500`，`-10^4 <= nums[i] <= 10^4`；本仓库约定空数组返回 0。

## 算法知识

核心是**子序列 DP**：以「以第 `i` 个元素结尾」定义状态，避免子序列不连续带来的干扰。朴素做法 O(n²)；进一步用**贪心 + 二分**维护 `tails` 数组，把状态只保留「最小结尾值」，可优化到 O(n log n)。

## 解题思路

**O(n²) DP**：设 `dp[i]` 为以 `nums[i]` 结尾的最长严格递增子序列长度。枚举 `j < i`，若 `nums[j] < nums[i]`，则可把 `nums[i]` 接在 `j` 的序列后面：`dp[i] = max(dp[i], dp[j] + 1)`。答案为所有 `dp[i]` 的最大值。`dp[i]` 至少为 1。

**O(n log n) 贪心 + 二分**：维护数组 `tails`，其中 `tails[k]` 表示「长度为 `k+1` 的递增子序列」的最小可能结尾。处理新元素 `x` 时，在 `tails` 中找第一个 `>= x` 的位置：

- 若找不到，说明 `x` 可以接在最长序列后面，追加 `x`；
- 否则把该位置替换为 `x`，让这一长度的结尾尽可能小，给后续元素留下更大空间。

由于 `tails` 有序，可用 `sort.SearchInts`（lower_bound）。答案是 `tails` 的长度。**注意 `tails` 本身不一定是一个合法的子序列**（例如 `[3, 4, 5, 1]` 处理到 1 后会变成 `[1, 4, 5]`），它只用于记录每个长度的最优结尾。

严格递增必须用 lower_bound（第一个 `>= x`），若用 upper_bound 会允许相等元素，变成「最长非递减子序列」。

**正确性依据**：对 O(n²) 版，按结尾分类，每个合法递增子序列都由某个前缀的最优结尾转移而来；对贪心版，用归纳法证明「处理完前 i 个元素后，`tails` 的长度是以这些元素结尾的 LIS 长度，且 `tails[k]` 是所有长度为 k+1 的递增子序列结尾的最小值」。替换与追加均保持该不变量。

## 解法一：O(n²) 动态规划

```go
func lengthOfLIS(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	dp := make([]int, n)
	best := 1
	for i := range nums {
		dp[i] = 1
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
			}
		}
		if dp[i] > best {
			best = dp[i]
		}
	}
	return best
}
```

- 时间复杂度：O(n²)，两重循环枚举结尾对。
- 空间复杂度：O(n)，`dp` 数组。
- 正确性依据：`dp[i]` 枚举所有可能的倒数第二个元素 `j`，并贪心使用以 `j` 结尾的最长序列，覆盖了所有以 `i` 结尾的递增子序列。

## 解法二：贪心 + 二分

```go
import "sort"

func lengthOfLISBinarySearch(nums []int) int {
	tails := make([]int, 0, len(nums))
	for _, x := range nums {
		pos := sort.SearchInts(tails, x)
		if pos == len(tails) {
			tails = append(tails, x)
		} else {
			tails[pos] = x
		}
	}
	return len(tails)
}
```

- 时间复杂度：O(n log n)，每个元素做一次二分查找，查找范围不超过 n。
- 空间复杂度：O(n)，`tails` 数组。
- 正确性依据：见上文对 `tails` 不变量的归纳；严格递增对应 lower_bound。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| O(n²) DP | O(n²) | O(n) | 简单 | 需要还原序列、数据规模小 |
| 贪心 + 二分 | O(n log n) | O(n) | 中等 | 只要长度、数据规模大 |

## 易错点与边界

1. 严格递增与「非递减」只差一个边界：必须用 lower_bound（第一个 `>= x`）；用 upper_bound 会把相等元素也算进长度。
2. `tails` 不是实际的最长子序列，只保存每个长度的最小结尾；不要试图直接输出它。
3. `dp[i]` 的初值必须是 1（每个元素自身构成长度 1），答案取所有 `dp[i]` 的最大值，而不是 `dp[n-1]`。
4. 空数组应返回 0；单元素返回 1；二分查找作用在有序列上，`sort.SearchInts` 的返回值范围是 `[0, len(tails)]`。
5. 负数、重复值都是正常输入，比较直接用整数即可，不需要额外处理。

## 同型变体

- [1143. 最长公共子序列](../1143-longest-common-subsequence/README.md)：同样求子序列，但有两个字符串，状态扩展为二维前缀。
- [72. 编辑距离](../0072-edit-distance/README.md)：双序列 DP 的另一种目标（最小操作数），状态转移更丰富。
- [198. 打家劫舍](../0198-house-robber/README.md)：单序列 DP 的入门形态，状态以「前 i 个」定义，不涉及子序列约束。

## 自测清单

- [ ] 能写出 `dp[i]` 的定义和 O(n²) 转移。
- [ ] 能解释为什么 `dp[i]` 要「以 i 结尾」而不是「前 i 个」。
- [ ] 能盲写 `tails` 二分版本，并说清 lower_bound 的含义。
- [ ] 能举反例说明 `tails` 不一定是合法子序列。
- [ ] 能区分严格递增与非递减在处理相等元素时的差异。

## 参考资料

- [力扣 300. 最长递增子序列](https://leetcode.cn/problems/longest-increasing-subsequence/)
