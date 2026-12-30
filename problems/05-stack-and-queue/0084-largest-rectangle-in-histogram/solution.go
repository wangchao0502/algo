// LeetCode 84. 柱状图中最大的矩形
package lc0084

// largestRectangleArea 单调递增栈（存下标）：出栈时确定以该柱高为高的矩形左右边界。
func largestRectangleArea(heights []int) int {
	n := len(heights)
	if n == 0 {
		return 0
	}
	best := 0
	stack := make([]int, 0, n+1)
	for i := 0; i <= n; i++ {
		cur := 0 // 在下标 n 处追加高度为 0 的哨兵，迫使栈中所有柱子在最后结算
		if i < n {
			cur = heights[i]
		}
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= cur {
			h := heights[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]
			width := i // 栈空说明左侧没有更矮的柱子，宽度扩展到 0
			if len(stack) > 0 {
				width = i - stack[len(stack)-1] - 1
			}
			if h*width > best {
				best = h * width
			}
		}
		if i < n {
			stack = append(stack, i)
		}
	}
	return best
}

// largestRectangleAreaDivideConquer 分治：以区间最小值所在位置为分界，
// 最大矩形要么横跨整个区间（高度为该最小值），要么完全落在分界的一侧。
func largestRectangleAreaDivideConquer(heights []int) int {
	return divideRect(heights, 0, len(heights)-1)
}

func divideRect(heights []int, lo, hi int) int {
	if lo > hi {
		return 0
	}
	minIdx := lo
	for i := lo + 1; i <= hi; i++ {
		if heights[i] < heights[minIdx] {
			minIdx = i
		}
	}
	best := heights[minIdx] * (hi - lo + 1)
	if left := divideRect(heights, lo, minIdx-1); left > best {
		best = left
	}
	if right := divideRect(heights, minIdx+1, hi); right > best {
		best = right
	}
	return best
}
