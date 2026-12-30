package lc0039

import "sort"

// combinationSum 先排序再回溯，利用“候选大于剩余目标就停止”剪枝。
func combinationSum(candidates []int, target int) [][]int {
	if target < 0 {
		return [][]int{}
	}
	nums := append([]int(nil), candidates...)
	sort.Ints(nums)
	result := make([][]int, 0)
	path := make([]int, 0)
	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			combination := make([]int, len(path))
			copy(combination, path)
			result = append(result, combination)
			return
		}
		for i := start; i < len(nums); i++ {
			if nums[i] > remain {
				break
			}
			path = append(path, nums[i])
			dfs(i, remain-nums[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return result
}

// combinationSumDP 把问题看作完全背包：按候选值依次处理，累加每个和的全部组合。
func combinationSumDP(candidates []int, target int) [][]int {
	if target < 0 {
		return [][]int{}
	}
	nums := append([]int(nil), candidates...)
	sort.Ints(nums)
	dp := make([][][]int, target+1)
	dp[0] = [][]int{{}}
	for _, candidate := range nums {
		for sum := candidate; sum <= target; sum++ {
			for _, previous := range dp[sum-candidate] {
				combination := make([]int, len(previous)+1)
				copy(combination, previous)
				combination[len(previous)] = candidate
				dp[sum] = append(dp[sum], combination)
			}
		}
	}
	if dp[target] == nil {
		return [][]int{}
	}
	return dp[target]
}
