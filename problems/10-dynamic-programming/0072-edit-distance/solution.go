package lc0072

// minDistance 用二维 DP：dp[i][j] 表示把 word1 前 i 个字符变成 word2 前 j 个字符的最少操作数。
func minDistance(word1, word2 string) int {
	a, b := []rune(word1), []rune(word2)
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
		dp[i][0] = i // 删除 i 个字符
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j // 插入 j 个字符
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1]
				continue
			}
			// 删除、插入、替换三种操作各对应一个相邻状态。
			dp[i][j] = 1 + min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])
		}
	}
	return dp[m][n]
}

// minDistanceRolling 把二维表格压成一行。diag 保存上一行左上角的值，
// 因为 dp[j-1] 在本轮已被更新成当前行的值，必须单独记住旧值。
func minDistanceRolling(word1, word2 string) int {
	a, b := []rune(word1), []rune(word2)
	m, n := len(a), len(b)
	dp := make([]int, n+1)
	for j := 1; j <= n; j++ {
		dp[j] = j
	}
	for i := 1; i <= m; i++ {
		diag := dp[0] // 旧的 dp[i-1][0]
		dp[0] = i
		for j := 1; j <= n; j++ {
			up := dp[j] // 旧的 dp[i-1][j]
			if a[i-1] == b[j-1] {
				dp[j] = diag
			} else {
				dp[j] = 1 + min(up, dp[j-1], diag)
			}
			diag = up
		}
	}
	return dp[n]
}
