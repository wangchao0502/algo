package lc0046

// permute 用 used 数组标记已经选过的位置，按位置逐层构造排列。
func permute(nums []int) [][]int {
	n := len(nums)
	result := make([][]int, 0)
	path := make([]int, 0, n)
	used := make([]bool, n)
	var dfs func()
	dfs = func() {
		if len(path) == n {
			permutation := make([]int, n)
			copy(permutation, path)
			result = append(result, permutation)
			return
		}
		for i := range nums {
			if used[i] {
				continue
			}
			used[i] = true
			path = append(path, nums[i])
			dfs()
			path = path[:len(path)-1]
			used[i] = false
		}
	}
	dfs()
	return result
}

// permuteSwap 通过原地交换把每个未固定的元素放到当前位置。
func permuteSwap(nums []int) [][]int {
	arr := append([]int(nil), nums...)
	result := make([][]int, 0)
	var dfs func(index int)
	dfs = func(index int) {
		if index == len(arr) {
			permutation := make([]int, len(arr))
			copy(permutation, arr)
			result = append(result, permutation)
			return
		}
		for i := index; i < len(arr); i++ {
			arr[index], arr[i] = arr[i], arr[index]
			dfs(index + 1)
			arr[index], arr[i] = arr[i], arr[index]
		}
	}
	dfs(0)
	return result
}
