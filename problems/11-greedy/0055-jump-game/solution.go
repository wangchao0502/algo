package lc0055

// canJump 维护当前能到达的最远下标 farthest。
// 若扫描到某个下标 i 时 i > farthest，说明 i 及其后面都不可达，立即返回 false。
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

// canJumpDP 用 reachable[i] 表示下标 i 是否可达，转移枚举所有能跳到 i 的前驱，复杂度 O(n^2)。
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
			// 若某个前缀位置不可达，那么任何更靠后的位置也不可能从更早的可达点跨过来。
			return false
		}
	}
	return reachable[n-1]
}
