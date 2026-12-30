package lc0078

// subsets 用“选 / 不选”的二叉决策树枚举所有子集。
func subsets(nums []int) [][]int {
	result := make([][]int, 0)
	path := make([]int, 0, len(nums))
	var dfs func(index int)
	dfs = func(index int) {
		if index == len(nums) {
			subset := make([]int, len(path))
			copy(subset, path)
			result = append(result, subset)
			return
		}
		dfs(index + 1) // 不选 nums[index]
		path = append(path, nums[index])
		dfs(index + 1) // 选 nums[index]
		path = path[:len(path)-1]
	}
	dfs(0)
	return result
}

// subsetsIterative 从空集开始，每处理一个元素就把已有子集都追加该元素。
func subsetsIterative(nums []int) [][]int {
	result := [][]int{{}}
	for _, num := range nums {
		size := len(result)
		for i := 0; i < size; i++ {
			subset := make([]int, len(result[i])+1)
			copy(subset, result[i])
			subset[len(result[i])] = num
			result = append(result, subset)
		}
	}
	return result
}
