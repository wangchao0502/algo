package lc1143

// longestCommonSubsequence 用二维 DP：dp[i][j] 是 text1 前 i 个字符与 text2 前 j 个字符的 LCS 长度。
func longestCommonSubsequence(text1, text2 string) int {
	a, b := []rune(text1), []rune(text2)
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}
	return dp[m][n]
}

// longestCommonSubsequenceRolling 用一行滚动数组。diag 保存上一行左上角的值，
// dp[j] 更新前是上一行同列的值，dp[j-1] 更新后是当前行左边一列的值。
// 交换两个字符串使较短者作为列，空间降到 O(min(m, n))。
func longestCommonSubsequenceRolling(text1, text2 string) int {
	a, b := []rune(text1), []rune(text2)
	if len(a) < len(b) {
		a, b = b, a
	}
	n := len(b)
	dp := make([]int, n+1)
	for i := 1; i <= len(a); i++ {
		diag := 0 // 旧的 dp[i-1][j-1]，即 dp[0]
		for j := 1; j <= n; j++ {
			up := dp[j] // 旧的 dp[i-1][j]
			if a[i-1] == b[j-1] {
				dp[j] = diag + 1
			} else {
				dp[j] = max(dp[j], dp[j-1])
			}
			diag = up
		}
	}
	return dp[n]
}
