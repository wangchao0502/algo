package lc0045

// jump 按“层”做贪心：end 是当前这一跳能覆盖的最右边界，
// farthest 是扫描 [0, end] 时发现的下一跳最远位置。扫到 end 时必须再跳一次。
// 题目保证一定可以到达终点；对不可达输入返回 -1 作为防御性约定。
func jump(nums []int) int {
	n := len(nums)
	if n <= 1 {
		return 0
	}
	jumps, end, farthest := 0, 0, 0
	for i := 0; i < n-1; i++ {
		if i > farthest {
			return -1 // 当前位置不可能是任何一步的落点
		}
		farthest = max(farthest, i+nums[i])
		if i == end {
			if farthest == end {
				return -1 // 已无新位置可以扩展
			}
			jumps++
			end = farthest
			if end >= n-1 {
				break
			}
		}
	}
	if end < n-1 {
		return -1
	}
	return jumps
}

// jumpDP 用 O(n^2) 的 DP 求每个位置的最少步数，适合用来验证贪心结论。
func jumpDP(nums []int) int {
	n := len(nums)
	if n <= 1 {
		return 0
	}
	const inf = 1 << 30
	dp := make([]int, n)
	for i := 1; i < n; i++ {
		dp[i] = inf
	}
	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if dp[j] != inf && j+nums[j] >= i && dp[j]+1 < dp[i] {
				dp[i] = dp[j] + 1
			}
		}
	}
	if dp[n-1] == inf {
		return -1
	}
	return dp[n-1]
}
