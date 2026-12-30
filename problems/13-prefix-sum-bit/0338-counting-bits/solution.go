// LeetCode 338. 比特位计数
package lc0338

// countBits 使用 dp[i] = dp[i>>1] + (i&1)：
// 去掉最低位后，1 的个数只比原来少最低位本身。
func countBits(n int) []int {
	dp := make([]int, n+1)
	for i := 1; i <= n; i++ {
		dp[i] = dp[i>>1] + (i & 1)
	}
	return dp
}

// countBitsLowbit 使用 dp[i] = dp[i&(i-1)] + 1：
// i&(i-1) 会清除 i 的最低位的 1，所以 1 的个数恰好少一个。
func countBitsLowbit(n int) []int {
	dp := make([]int, n+1)
	for i := 1; i <= n; i++ {
		dp[i] = dp[i&(i-1)] + 1
	}
	return dp
}
