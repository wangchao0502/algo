# 55. 跳跃游戏

> 难度：中等 ｜ 模块：[11 · 贪心算法](../README.md) ｜ 标签：数组、贪心 ｜ 建议用时：15 分钟 ｜ [力扣原题](https://leetcode.cn/problems/jump-game/)

## 题目描述（意译）

给定非负整数数组 `nums`，初始位于下标 0，每个位置 `i` 最多可以向右跳 `nums[i]` 步。判断能否到达最后一个下标。注意「最多」意味着可以跳得更少，也可以取消本次跳跃。

示例 1：`nums = [2, 3, 1, 1, 4]`，可以先跳到下标 1，再跳到终点，返回 `true`。
示例 2：`nums = [3, 2, 1, 0, 4]`，无论怎么跳都会卡在下标 3，返回 `false`。

关键约束：`1 <= nums.length <= 10^4`，`0 <= nums[i] <= 10^5`；`n = 1` 时已在终点，返回 `true`。本仓库约定空数组返回 `true`。

## 算法知识

本题是**覆盖范围贪心**的入门题。不需要记录每一处怎么跳，只需要知道「当前所有可达位置能覆盖到的最远下标」。由于位置是连续的、且从可达位置可以跳到区间内任意更远位置（只要不超过 `i + nums[i]`），所有可达位置构成一个前缀。

## 解题思路

维护 `farthest`：从已扫描的可达位置出发，能够到达的最远下标。从左到右扫描：

1. 若 `i > farthest`，说明 `i` 不可达；由于之后的位置必须经过 `i` 或更靠后的不可达位置，必然也无法到达终点，返回 `false`。
2. 更新 `farthest = max(farthest, i + nums[i])`；
3. 若 `farthest >= n-1`，已经能到达终点，立即返回 `true`。

贪心为什么成立：任意可达位置的跳跃范围与已覆盖区间合并后仍然是一个连续区间（从 0 出发，位置无非是「在某个可达点上再走一步」）；`farthest` 精确描述了当前可达前缀的右端点。只要存在一种方案到达终点，其路径上的每一步位置都不会超过扫描时维护的 `farthest`，所以不会被误判为不可达。

还可以用 O(n²) 的 DP 验证：`reachable[i]` 表示下标 `i` 是否可达，枚举 `j < i` 满足 `reachable[j]` 且 `j + nums[j] >= i`。

**正确性依据**：扫描到 `i` 时，`farthest` 是所有满足 `j < i` 且可达的 `j` 的 `j + nums[j]` 的最大值（加上可达性判断）。因此 `i <= farthest` 当且仅当 `i` 能从某个更早的可达位置跳到；若 `i` 不可达，由归纳可知任何更远位置也不可达。

## 解法一：贪心覆盖范围

```go
func canJump(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}
	farthest := 0
	for i := range nums {
		if i > farthest {
			return false
		}
		if i+nums[i] > farthest {
			farthest = i + nums[i]
		}
		if farthest >= len(nums)-1 {
			return true
		}
	}
	return true
}
```

- 时间复杂度：O(n)，每个下标至多扫描一次。
- 空间复杂度：O(1)，只维护 `farthest`。
- 正确性依据：见上文可达前缀的归纳论证。

## 解法二：动态规划

```go
func canJumpDP(nums []int) bool {
	n := len(nums)
	if n <= 1 {
		return true
	}
	reachable := make([]bool, n)
	reachable[0] = true
	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if reachable[j] && j+nums[j] >= i {
				reachable[i] = true
				break
			}
		}
		if !reachable[i] {
			return false
		}
	}
	return reachable[n-1]
}
```

- 时间复杂度：O(n²)，最坏对每个 `i` 枚举所有 `j`。
- 空间复杂度：O(n)，`reachable` 数组。
- 正确性依据：`reachable[i]` 的标准定义；若某个 `i` 不可达，则对任意可达的 `j < i` 都有 `j + nums[j] < i < k`，所以后面任何位置都不可达，可提前返回 `false`。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 贪心覆盖范围 | O(n) | O(1) | 简单 | 面试首选 |
| 动态规划 | O(n²) | O(n) | 简单 | 教学、验证贪心正确性 |

## 易错点与边界

1. `n = 1` 时已经在终点，应返回 `true`，不能因为 `nums[0] = 0` 就判为失败；空数组本仓库也约定返回 `true`。
2. 判断不可达的条件是 `i > farthest`，而不是 `i >= farthest`；`i == farthest` 时恰好能到达。
3. 更新 `farthest` 后要检查是否已覆盖终点，否则可能继续循环并让 `i > farthest` 在终点之后错误触发。
4. DP 中若某个位置 `i` 不可达，后面的位置也不可能可达（可达性只来自更早位置且跳跃不能向左），可以提前返回，不必继续计算。
5. 不要尝试模拟「每次跳最远」：贪心维护的是最远覆盖范围，而不是某一条具体路径；跳得最远未必是最优路径，但一定不会缩小可达前缀。

## 同型变体

- [45. 跳跃游戏 II](../0045-jump-game-ii/README.md)：在本题的基础上求最少跳跃次数，需要按层维护 `end` 与 `farthest` 并计数。
- [435. 无重叠区间](../0435-non-overlapping-intervals/README.md)：同样用贪心维护一个「边界」，但那里需要对区间排序后按最早结束选择。
- [135. 分发糖果](../0135-candy/README.md)：贪心需要同时满足左右两侧约束时改为两次扫描；与本题「一遍扫描维护可达范围」形成对比。

## 自测清单

- [ ] 能说明 `farthest` 的含义以及为什么可达位置一定构成前缀。
- [ ] 能写出 `i > farthest` 的不可达判断并解释与 `>=` 的区别。
- [ ] 能正确处理单元素、空数组、首元素为 0 等边界。
- [ ] 能写出 O(n²) DP 并用它验证贪心。
- [ ] 能区分本题与跳跃游戏 II 的目标差异。

## 参考资料

- [力扣 55. 跳跃游戏](https://leetcode.cn/problems/jump-game/)
