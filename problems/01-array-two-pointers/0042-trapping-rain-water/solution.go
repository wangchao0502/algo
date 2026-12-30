// Package lc0042 提供接雨水的多种实现。
package lc0042

// trap 双指针：维护左右两侧已扫描柱子的最大高度。
// 当 height[left] < height[right] 时，右侧必然存在一堵比当前左柱高的墙，
// 且由循环不变式 leftMax <= rightMax，左柱上方的水位由 leftMax 决定，可以立即结算。
func trap(height []int) int {
	left, right := 0, len(height)-1
	leftMax, rightMax := 0, 0
	total := 0
	for left < right {
		leftMax = max(leftMax, height[left])
		rightMax = max(rightMax, height[right])
		if height[left] < height[right] {
			total += leftMax - height[left]
			left++
		} else {
			total += rightMax - height[right]
			right--
		}
	}
	return total
}

// trapDP 前后缀最大值：水[i] = min(左侧最高柱, 右侧最高柱) - height[i]。
// 先整体求出每个位置左侧的最高柱，再从右往左维护右侧最高柱并结算。
func trapDP(height []int) int {
	n := len(height)
	if n == 0 {
		return 0
	}
	leftMax := make([]int, n)
	leftMax[0] = height[0]
	for i := 1; i < n; i++ {
		leftMax[i] = max(leftMax[i-1], height[i])
	}
	total, rightMax := 0, 0
	for i := n - 1; i >= 0; i-- {
		rightMax = max(rightMax, height[i])
		total += min(leftMax[i], rightMax) - height[i]
	}
	return total
}

// trapStack 单调栈：维护高度递减的下标栈，按横向分层结算水量。
// 当前柱比栈顶高时，栈顶就是一段凹槽的谷底；弹出后的新栈顶和当前柱分别是
// 这段凹槽左边和右边第一堵更高的墙，二者之间这一层的水量可以直接算出。
func trapStack(height []int) int {
	total := 0
	stack := make([]int, 0, len(height))
	for i, h := range height {
		for len(stack) > 0 && height[stack[len(stack)-1]] < h {
			bottom := height[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				break
			}
			left := stack[len(stack)-1]
			width := i - left - 1
			total += width * (min(height[left], h) - bottom)
		}
		stack = append(stack, i)
	}
	return total
}
