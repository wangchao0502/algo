// LeetCode 739. 每日温度
package lc0739

// dailyTemperatures 单调栈存下标：栈中等待答案的天数，温度从栈底到栈顶不增（相等温度保留在前）。
func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	answer := make([]int, n)
	stack := make([]int, 0, n)
	for i := range temperatures {
		for len(stack) > 0 && temperatures[i] > temperatures[stack[len(stack)-1]] {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			answer[top] = i - top
		}
		stack = append(stack, i)
	}
	return answer
}

// dailyTemperaturesBruteForce 从每一天向后扫描，直到找到更高的温度。
func dailyTemperaturesBruteForce(temperatures []int) []int {
	n := len(temperatures)
	answer := make([]int, n)
	for i := range temperatures {
		for j := i + 1; j < n; j++ {
			if temperatures[j] > temperatures[i] {
				answer[i] = j - i
				break
			}
		}
	}
	return answer
}
