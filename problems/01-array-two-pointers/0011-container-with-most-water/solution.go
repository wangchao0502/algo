// Package lc0011 提供盛最多水的容器的多种实现。
package lc0011

// maxArea 对撞双指针：当前容器的高度由较短的一侧决定。
// 固定短侧不动时，另一侧无论取哪个更靠内的位置，宽度都更小且高度不可能超过短侧，
// 因此短侧和它之外任何剩余位置的组合都不可能优于当前组合，可以安全地丢弃短侧。
func maxArea(height []int) int {
	left, right := 0, len(height)-1
	best := 0
	for left < right {
		width := right - left
		area := min(height[left], height[right]) * width
		if area > best {
			best = area
		}
		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}
	return best
}

// maxAreaBruteForce 枚举所有左右端点，直接计算面积。
func maxAreaBruteForce(height []int) int {
	best := 0
	for i := range height {
		for j := i + 1; j < len(height); j++ {
			area := min(height[i], height[j]) * (j - i)
			if area > best {
				best = area
			}
		}
	}
	return best
}
