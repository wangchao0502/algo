package lc0198

// rob 用两个滚动变量保存前两个状态，空间为 O(1)。
// 到第 i 个房屋时的最大收益 = max(不抢第 i 个, 抢第 i 个并加上第 i-2 个之前的最优值)。
func rob(nums []int) int {
	prev2, prev1 := 0, 0
	for _, v := range nums {
		prev2, prev1 = prev1, max(prev1, prev2+v)
	}
	return prev1
}

// robDP 把 dp[i] 定义为考虑前 i 个房屋能获得的最大金额，便于对照转移方程。
func robDP(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	dp := make([]int, n+1)
	dp[1] = nums[0]
	for i := 2; i <= n; i++ {
		dp[i] = max(dp[i-1], dp[i-2]+nums[i-1])
	}
	return dp[n]
}
