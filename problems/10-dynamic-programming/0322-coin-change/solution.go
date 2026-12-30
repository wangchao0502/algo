package lc0322

// inf322 必须足够大，且在 dp[i-coin]+1 时不会溢出；1<<30 远大于任何实际答案。
const inf322 = 1 << 30

// coinChange 是自底向上的完全背包：amount 从小到大枚举，每种硬币可以使用任意多次。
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

// coinChangeMemo 自顶向下枚举“最后用哪枚硬币”，用 memo 记录剩余金额的最少硬币数。
func coinChangeMemo(coins []int, amount int) int {
	if amount < 0 {
		return -1
	}
	memo := make([]int, amount+1)
	for i := range memo {
		memo[i] = -1 // -1 表示尚未计算；剩余金额 > 0 的答案一定非负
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
