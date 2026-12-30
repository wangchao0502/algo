// LeetCode 238. 除自身以外数组的乘积
package lc0238

// productExceptSelf 先求每个位置左侧所有元素的乘积，再从右往左
// 用滚动变量维护右侧乘积。时间 O(n)，空间 O(n)。
func productExceptSelf(nums []int) []int {
	n := len(nums)

	left := make([]int, n)
	left[0] = 1
	for i := 1; i < n; i++ {
		left[i] = left[i-1] * nums[i-1]
	}

	result := make([]int, n)
	right := 1
	for i := n - 1; i >= 0; i-- {
		result[i] = left[i] * right
		right *= nums[i]
	}
	return result
}

// productExceptSelfO1 把结果数组先当作左侧乘积数组使用，
// 第二次遍历时乘上右侧乘积。输出数组不计入额外空间，故额外空间为 O(1)。
func productExceptSelfO1(nums []int) []int {
	n := len(nums)

	result := make([]int, n)
	result[0] = 1
	for i := 1; i < n; i++ {
		result[i] = result[i-1] * nums[i-1]
	}

	right := 1
	for i := n - 1; i >= 0; i-- {
		result[i] *= right
		right *= nums[i]
	}
	return result
}
