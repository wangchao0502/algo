# 42. 接雨水

> 难度：困难 ｜ 模块：[01 · 数组与双指针](../README.md) ｜ 标签：数组、双指针、单调栈 ｜ 建议用时：30 分钟 ｜ [力扣原题](https://leetcode.cn/problems/trapping-rain-water/)

## 题目描述（意译）

给定 `n` 个非负整数表示一排宽度均为 1 的柱子高度，下雨后柱子之间的凹槽会积水。请计算一共能接多少单位的雨水。

示例 1：`height = [0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1]`，答案 `6`。例如下标 2 的柱子高度为 0，左右两侧最高的墙都是 1，所以它能积 1 单位水。
示例 2：`height = [4, 2, 0, 3, 2, 5]`，答案 `9`。

关键约束：`1 <= height.length <= 2 * 10^4`，`0 <= height[i] <= 10^5`。本仓库约定空数组返回 `0`。水量只能积在柱子上方，柱子本身占据的空间不算水，水也不会从两侧流出边界。

## 算法知识

**按列拆贡献**是本题的核心观察。下标 `i` 处能积的水只取决于两件事：它左边最高的柱子 `leftMax[i]` 和右边最高的柱子 `rightMax[i]`。水面高度不可能超过两侧较低的那堵墙，所以

```text
water[i] = min(leftMax[i], rightMax[i]) - height[i]
```

总量就是所有列之和。围绕这个公式有三种常见实现：

1. **前后缀最大值（动态规划思想）**：先预处理出每个位置的左右最高柱，再逐列结算。
2. **双指针**：从左到右、从右到左同时扫描，边走边维护左右最高柱，把预处理的空间省掉。
3. **单调栈**：换一个视角，按“横向的层”而不是“竖向的列”来结算水量。

## 解题思路

先看公式法。若直接对每一列向左右扫描，时间是 O(n²)。把“每个位置左侧的最高柱”存进数组，只需从左到右递推 `leftMax[i] = max(leftMax[i-1], height[i])`；右侧同理可以从右往左递推。一次预处理 + 一次结算，时间 O(n)，空间 O(n)。

双指针是空间优化。令 `left`、`right` 指向当前区间两端，`leftMax` 是 `[0, left]` 的最大值，`rightMax` 是 `[right, n-1]` 的最大值。每轮先更新这两个最大值，然后比较 `height[left]` 与 `height[right]`：

- 若 `height[left] < height[right]`，说明右侧存在比当前左柱高的墙，并且由循环不变式可知 `leftMax <= rightMax`。因此左柱上方的水面只由 `leftMax` 决定，直接累加 `leftMax - height[left]`，然后 `left++`。
- 否则对称地结算右柱：累加 `rightMax - height[right]`，然后 `right--`。

**不变量**：在任何时刻，已结算的列满足公式；未结算的区间内部，左侧最大值不超过当前 `rightMax`（或右侧最大值不超过当前 `leftMax`）。每次移动前，被移动一侧的当前柱高严格小于另一侧当前柱高，因此更新后的该侧最大值仍不超过另一侧最大值，不变量保持。这就是“为什么可以直接结算”的严格理由。

单调栈则把视角放平：栈中保存高度递减的下标。遇到比栈顶更高的柱子 `i` 时，说明栈顶是一段凹槽的谷底。弹出谷底 `bottom` 后，新的栈顶 `left` 和 `i` 是这段凹槽右侧和左侧第一堵更高的墙，二者之间这一层水的截面积是 `(i - left - 1) * (min(height[left], height[i]) - height[bottom])`。每个下标只入栈、出栈一次，所以整个算法线性。

## 解法一：双指针

```go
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
```

- 时间复杂度：O(n)，两个指针一共移动 `n - 1` 次。
- 空间复杂度：O(1)。
- 正确性依据：上述循环不变式；每次结算的列，其水位都已由已扫描到的一侧最高柱和另一侧当前柱高共同确定，不会多算也不会少算。

## 解法二：前后缀最大值

```go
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
```

- 时间复杂度：O(n)，两趟线性扫描。
- 空间复杂度：O(n)，保存每个位置左侧最高柱的数组；右侧最高柱用滚动变量维护。
- 正确性依据：直接实现逐列公式 `min(leftMax[i], rightMax[i]) - height[i]`；左右最大值都包含当前柱自身，因此差值一定非负。

## 解法三：单调栈（按层结算）

```go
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
```

- 时间复杂度：O(n)，每个下标至多入栈一次、出栈一次。
- 空间复杂度：O(n)，栈最坏保存全部下标（高度递减时）。
- 正确性依据：每弹出一个谷底，就把“夹在它左右第一堵更高墙之间、高度从谷底到较矮墙”这一横条区域的水量计入；不同弹出操作结算的区域互不重叠，合起来恰好覆盖所有可积水区域。相等高度不会造成问题：它们会形成高度差为 0 的层。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 双指针 | O(n) | O(1) | 中，需要不变量证明 | 面试首选，追求空间最优 |
| 前后缀最大值 | O(n) | O(n) | 低，最直观 | 先写对再优化，或需要输出每列水量 |
| 单调栈 | O(n) | O(n) | 较高，边界多 | 想复用“下一个更大元素”模板，或按层处理 |

## 易错点与边界

- 双指针中必须**先更新** `leftMax` / `rightMax` 再累加；如果用“包含当前柱之前”的最大值去减当前柱高，差值会是负数。
- 比较的是 `height[left]` 与 `height[right]`，不是 `leftMax` 与 `rightMax`。后者虽然也能写成正确版本，但移动规则与结算公式必须配套，混用会算错。
- 前后缀数组必须包含当前柱本身：`leftMax[0] = height[0]`，右侧循环也要先更新 `rightMax` 再计算。否则遇到单调序列时结果会偏高或出现负数。
- 单调栈弹出后若栈为空，说明左边没有更高的墙，这段水无法积存，必须立即 `break`；并且要先记录 `bottom` 再 `pop`，宽度是 `i - left - 1`。
- 空数组在 DP 解法中会访问 `leftMax[0]`；必须在建数组前返回 `0`。双指针和解法三天然能处理空数组。
- 结果上界约为 `n * maxHeight = 2 * 10^9`，接近 32 位有符号整数上限。Go 在常见 64 位平台使用 64 位 `int` 没问题；移植到 32 位环境或扩大数据范围时应改用 `int64`。

## 同型变体

- [11. 盛最多水的容器](../0011-container-with-most-water/README.md)：同样用对撞双指针，但目标是“一对柱子围成的最大矩形”，双指针每次移动较短的一侧；本题则把每列的水量逐项累加，是“每列贡献之和”的思路。
- [84. 柱状图中最大的矩形](../../05-stack-and-queue/0084-largest-rectangle-in-histogram/README.md)：同样用单调栈，但求的是最大矩形面积，需要分别找到每根柱左右两边第一个更矮的位置。对比本题的“左右第一个更高”，可以看清栈的单调方向由目标决定。
- [739. 每日温度](../../05-stack-and-queue/0739-daily-temperatures/README.md)：单调栈求每个元素右侧第一个更大值的经典题；本题的栈在弹出时多了一步“弹出后新栈顶是左墙”的宽度计算，可以当作它的进阶练习。

## 自测清单

- [ ] 能写出逐列公式并解释为什么取左右最大值的较小者
- [ ] 能手写双指针解法，并说清循环不变式和先更新最大值的原因
- [ ] 能用前后缀数组解法快速验证小数据上的答案
- [ ] 能写出单调栈解法，正确处理空栈、相等高度和宽度计算
- [ ] 能处理空数组、单元素、全零、单调序列和宽凹槽等边界

## 参考资料

- [力扣原题：接雨水](https://leetcode.cn/problems/trapping-rain-water/)
- [本仓库内容规范](../../../docs/content-guide.md)
