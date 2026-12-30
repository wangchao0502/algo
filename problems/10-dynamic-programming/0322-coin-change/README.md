# 322. 零钱兑换

> 难度：中等 ｜ 模块：[10 · 动态规划](../README.md) ｜ 标签：数组、动态规划 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/coin-change/)

## 题目描述（意译）

给定不同面额的硬币 `coins` 和一个总金额 `amount`。每种硬币数量无限，求凑出该金额所需的最少硬币个数；如果任何组合都凑不出，返回 -1。

示例 1：`coins = [1, 2, 5]`，`amount = 11`，最少需要 3 枚（5 + 5 + 1）。
示例 2：`coins = [2]`，`amount = 3`，无法凑出，返回 -1。

关键约束：`1 <= coins.length <= 12`，`1 <= coins[i] <= 2^31 - 1`，`0 <= amount <= 10^4`；硬币面额均为正整数。本仓库约定 `amount = 0` 返回 0，空硬币数组且金额大于 0 时返回 -1。

## 算法知识

这是**完全背包**的最经典形式：每种物品（硬币）可以无限次选择，目标是最小化物品数量。状态 `dp[i]` 表示凑出金额 `i` 的最少硬币数。它与 0-1 背包的区别在于：金额从小到大枚举时，`dp[i-c]` 已经考虑了硬币 `c` 的多次使用，因此天然允许无限取用。

## 解题思路

**为什么不能贪心**：面额 `[1, 3, 4]`、金额 6，贪心先取 4 得 4 + 1 + 1 共 3 枚，而最优是 3 + 3 共 2 枚。所以必须枚举所有「最后一枚硬币」的可能。

**自底向上**：`dp[0] = 0`，其余 `dp[i]` 初始为无穷大。对每个金额 `i` 从 1 到 `amount`，枚举硬币 `c`：

- 若 `c <= i` 且 `dp[i-c]` 可达，则 `dp[i] = min(dp[i], dp[i-c] + 1)`。

最后 `dp[amount]` 为无穷大则无解，返回 -1。

**自顶向下**：定义 `dfs(rem)` 为凑出剩余金额 `rem` 的最少硬币数。`rem = 0` 返回 0；否则枚举所有不超过 `rem` 的硬币，取 `1 + dfs(rem-c)` 的最小值，并用 `memo[rem]` 缓存。

**无穷大的选取**：`1<<30` 足够大，远大于最大可能的答案 `amount`（至多 10^4），同时 `dp + 1` 也不会溢出 32 位有符号整数。使用无穷大时，只有 `dp[i-c] != inf` 才参与更新，避免 `inf + 1`。

**正确性依据**：对金额做归纳。凑出金额 `i` 的任一方案，去掉其中一枚硬币 `c` 后，剩下金额 `i-c` 的方案至少需要 `dp[i-c]` 枚，故总枚数至少 `dp[i-c] + 1`；反过来，任取最优的 `i-c` 方案再加一枚 `c` 都是合法方案。枚举所有 `c` 取最小即得最优。

## 解法一：自底向上 DP

```go
const inf322 = 1 << 30

func coinChange(coins []int, amount int) int {
	if amount < 0 {
		return -1
	}
	if amount == 0 {
		return 0
	}
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = inf322
	}
	for i := 1; i <= amount; i++ {
		for _, c := range coins {
			if c > 0 && c <= i && dp[i-c] != inf322 && dp[i-c]+1 < dp[i] {
				dp[i] = dp[i-c] + 1
			}
		}
	}
	if dp[amount] == inf322 {
		return -1
	}
	return dp[amount]
}
```

- 时间复杂度：O(amount × n)，其中 n 为硬币种类数。
- 空间复杂度：O(amount)，`dp` 数组。
- 正确性依据：金额从小到大计算，`dp[i-c]` 在计算 `dp[i]` 时已完成；枚举最后使用的硬币覆盖所有方案。

## 解法二：记忆化搜索

```go
func coinChangeMemo(coins []int, amount int) int {
	if amount < 0 {
		return -1
	}
	memo := make([]int, amount+1)
	for i := range memo {
		memo[i] = -1
	}
	var dfs func(int) int
	dfs = func(rem int) int {
		if rem == 0 {
			return 0
		}
		if memo[rem] != -1 {
			return memo[rem]
		}
		best := inf322
		for _, c := range coins {
			if c > 0 && c <= rem {
				if sub := dfs(rem - c); sub != inf322 && sub+1 < best {
					best = sub + 1
				}
			}
		}
		memo[rem] = best
		return best
	}
	res := dfs(amount)
	if res == inf322 {
		return -1
	}
	return res
}
```

- 时间复杂度：O(amount × n)，每个剩余金额只被真正计算一次，每次枚举 n 种硬币。
- 空间复杂度：O(amount)，`memo` 数组和递归栈深度最多 O(amount)。
- 正确性依据：`dfs(rem)` 与定义一致；`memo` 用 -1 标记未计算，递归边界 `rem = 0` 返回 0；不可达金额在 `memo` 中保存 `inf`，最终统一转换为 -1。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 自底向上 DP | O(amount × n) | O(amount) | 简单 | 面试首选，状态表清晰 |
| 记忆化搜索 | O(amount × n) | O(amount) | 简单 | 更贴近「枚举最后一枚」的递归思路 |

## 易错点与边界

1. 不要用贪心：`[1, 3, 4]`、金额 6 是经典反例。
2. `amount = 0` 必须返回 0，空数组也能凑出 0；金额大于 0 且没有可用硬币时返回 -1。
3. 无穷大的值不能取 `int` 最大值，否则 `dp[i-c] + 1` 会溢出成负数；本实现用 `1<<30`，并在更新前检查 `dp[i-c] != inf`。
4. `memo` 的 -1 只能表示「未计算」；无解状态要存 `inf`（正整数），否则会被反复重算甚至误判。
5. 硬币面额可能重复或无序，也可能大于 `amount`；代码中的 `c > 0 && c <= i` 同时屏蔽了这些情况。
6. 记忆化递归深度最坏可达 `amount`（如只有面额 1 时），`amount <= 10^4` 在 Go 的动态栈下安全，但迁移到栈空间很小的环境需注意。

## 同型变体

- [70. 爬楼梯](../0070-climbing-stairs/README.md)：如果每次只能走 1 或 2 级，就是只有两种「硬币」、且求方案数的 DP；本题求最少硬币数，是同一状态框架下的最优化版本。
- [198. 打家劫舍](../0198-house-robber/README.md)：同为一维 DP，但转移只来自固定前驱；本题需要对每种硬币枚举转移。
- [300. 最长递增子序列](../0300-longest-increasing-subsequence/README.md)：同属「最值 DP」，可从本文学会先定义状态、再枚举所有转移来源的套路。

## 自测清单

- [ ] 能写出 `dp[i]` 的定义和 `dp[i] = min(dp[i-c] + 1)` 的转移。
- [ ] 能说明为什么金额从小到大枚举时硬币可以无限使用。
- [ ] 能解释贪心为什么对任意面额不成立，并给出反例。
- [ ] 能正确处理 `amount = 0`、无解、硬币大于金额等边界。
- [ ] 能说明 `INF` 的选取为什么会影响溢出和正确性。

## 参考资料

- [力扣 322. 零钱兑换](https://leetcode.cn/problems/coin-change/)
