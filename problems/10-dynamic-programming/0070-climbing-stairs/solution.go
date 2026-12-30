package lc0070

// climbStairs 用滚动变量自底向上递推：到达第 i 级的方法数只依赖前两级。
func climbStairs(n int) int {
	if n <= 0 {
		return 0
	}
	if n <= 2 {
		return n
	}
	prev2, prev1 := 1, 2
	for i := 3; i <= n; i++ {
		prev2, prev1 = prev1, prev2+prev1
	}
	return prev1
}

// climbStairsMemo 自顶向下记忆化，缓存已经算过的子问题，避免递归树指数膨胀。
func climbStairsMemo(n int) int {
	if n <= 0 {
		return 0
	}
	memo := make([]int, n+1)
	var dfs func(int) int
	dfs = func(i int) int {
		if i <= 2 {
			return i
		}
		if memo[i] != 0 {
			return memo[i]
		}
		memo[i] = dfs(i-1) + dfs(i-2)
		return memo[i]
	}
	return dfs(n)
}

// climbStairsDP 把每个状态显式存进数组，转移方程一眼可见，便于对照理解。
func climbStairsDP(n int) int {
	if n <= 0 {
		return 0
	}
	if n <= 2 {
		return n
	}
	dp := make([]int, n+1)
	dp[1], dp[2] = 1, 2
	for i := 3; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}
	return dp[n]
}
