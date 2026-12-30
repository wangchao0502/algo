# 34. 在排序数组中查找元素的第一个和最后一个位置

> 难度：中等 ｜ 模块：06 · 二分查找 ｜ 标签：数组、二分查找 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/find-first-and-last-position-of-element-in-sorted-array/)

## 题目描述（意译）

给定一个按非递减顺序排列的整数数组 `nums`（允许重复元素）和一个整数 `target`。请找出 `target` 在数组中第一次和最后一次出现的下标，以长度为 2 的数组返回；如果数组中不存在 `target`，返回 `[-1, -1]`。要求时间复杂度为 `O(log n)`。

示例 1：`nums = [5, 7, 7, 8, 8, 10]`，`target = 8`，返回 `[3, 4]`。

示例 2：`nums = [5, 7, 7, 8, 8, 10]`，`target = 6`，返回 `[-1, -1]`。

关键约束：

- `0 <= nums.length <= 10^5`
- `-10^9 <= nums[i], target <= 10^9`
- `nums` 非递减，可能有大量重复元素。

## 算法知识

本题是 `lower_bound` / `upper_bound` 的直接应用。

- `lower_bound(target)`：第一个满足 `nums[i] >= target` 的下标。
- `upper_bound(target)`：第一个满足 `nums[i] > target` 的下标。

这两个判定在有序数组上都是「先假后真」的单调谓词，所以都能用二分在 `O(log n)` 内找到分界点。目标区间就是 `[lower_bound(target), upper_bound(target) - 1]`；若 `lower_bound` 处不是 `target`，说明目标不存在。

另外，也可以先用普通二分找到任意一个等于 `target` 的位置，再向两边线性扩展。这是「一次二分 + 线性扫描」的折中方案，复杂度取决于重复元素的个数。

## 解题思路

**线性扫描**：从左到右记录 `target` 第一次和最后一次出现的位置，时间 `O(n)`。思路简单，但重复元素很多时仍要扫完整段，不满足题目的对数要求。

**两次二分**：把求左右边界拆成两个独立的 lower_bound 问题。

1. `left = lowerBound(nums, target)`。若 `left == n` 或 `nums[left] != target`，说明不存在，返回 `[-1, -1]`。
2. `right = upperBound(nums, target) - 1`。因为 `upperBound` 是第一个大于 `target` 的位置，它前一个位置就是最后一个等于 `target` 的位置。
3. 返回 `[left, right]`。

**为什么两次二分正确**：

- `lowerBound` 的循环不变量是「`[0, lo)` 内的元素都小于 `target`，`[hi, n)` 内的元素都大于等于 `target`」。当 `lo == hi` 时，`lo` 就是第一个不小于 `target` 的位置。若 `lo == n` 或 `nums[lo] > target`，说明没有等于 `target` 的元素。
- `upperBound` 同理，只是把判定改为 `nums[i] > target`：`nums[mid] <= target` 时 `lo = mid + 1`，否则 `hi = mid`。

**一次二分 + 向两侧扩展**：先按第 704 题的标准二分找到任意一个命中位置 `hit`，然后向左走到第一个不等于 `target` 的前一个位置，向右走到最后一个等于 `target` 的位置。若 `target` 共出现 `k` 次，扩展需要 `O(k)`，总时间是 `O(log n + k)`；当全数组都是 `target` 时退化为 `O(n)`。它只在「重复元素很少」的场景下有优势，并且实现简单，适合作为验证或面试追问的备用答案，而不是本题的首选。

## 解法一：两次二分求左右边界

```go
package lc0034

// searchRange 用两次独立二分分别求出第一个和最后一个等于 target 的位置。
// lowerBound 找第一个 >= target 的下标，upperBound 找第一个 > target 的下标。
func searchRange(nums []int, target int) []int {
	left := lowerBound(nums, target)
	if left == len(nums) || nums[left] != target {
		return []int{-1, -1}
	}
	right := upperBound(nums, target) - 1
	return []int{left, right}
}

// lowerBound 返回有序数组中第一个满足 nums[i] >= target 的下标；不存在时返回 len(nums)。
func lowerBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// upperBound 返回有序数组中第一个满足 nums[i] > target 的下标；不存在时返回 len(nums)。
func upperBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] <= target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
```

- 时间复杂度：两次二分各 `O(log n)`，总计 `O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：`lowerBound` 返回第一个不小于 `target` 的位置，`upperBound` 返回第一个大于 `target` 的位置。两者若相同，说明区间为空（不存在 `target`）；否则闭区间 `[lowerBound, upperBound-1]` 内的元素都等于 `target`，且两端的相邻元素都不等于 `target`，恰好是最左和最右出现位置。

## 解法二：一次二分加向两侧扩展

```go
// searchRangeExpand 先用一次二分找到任意一个 target，再向左右线性扩展。
// 当 target 出现 k 次时，时间复杂度为 O(log n + k)，最坏为 O(n)。
func searchRangeExpand(nums []int, target int) []int {
	lo, hi := 0, len(nums)-1
	hit := -1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			hit = mid
			break
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if hit == -1 {
		return []int{-1, -1}
	}
	left, right := hit, hit
	for left > 0 && nums[left-1] == target {
		left--
	}
	for right+1 < len(nums) && nums[right+1] == target {
		right++
	}
	return []int{left, right}
}
```

- 时间复杂度：二分 `O(log n)`，向两侧扩展 `O(k)`（`k` 为 `target` 出现次数），总时间 `O(log n + k)`，最坏 `O(n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：二分命中位置 `hit` 处一定是 `target`；`nums` 非递减，所以所有等于 `target` 的元素必然连成一段并包含 `hit`。向左走到第一个不与前一个元素相等的位置、向右走到最后一个与后一个元素不等的位置，得到的就是这段的左右端点。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 两次二分求边界 | `O(log n)` | `O(1)` | 中 | 面试首选；重复元素很多时仍保持对数复杂度 |
| 一次二分加扩展 | `O(log n + k)`，最坏 `O(n)` | `O(1)` | 低 | 重复元素很少、实现求稳或快速验证；不满足本题最坏情况要求 |

## 易错点与边界

- **空数组与 `left == n`**：`lowerBound` 返回 `n` 时，必须先判断 `left == len(nums)` 再访问 `nums[left]`，否则会越界 panic。空数组时 `left == 0 == n`，同样走这个分支。
- **两个边界不能混用**：`left` 必须用 `lowerBound`（第一个 `>= target`），`right` 必须用 `upperBound - 1`（最后一个 `<= target`）。把 `upperBound` 直接当作左边界会跳过所有等于 `target` 的元素；把 `lowerBound` 当作右边界会得到第一个出现位置减一。
- **用 `target+1` 求右边界**：在某些语言里可以用 `lowerBound(target+1) - 1` 代替 `upperBound`，但当 `target` 是 `int` 最大值时会溢出。用 `nums[mid] > target` 的写法更安全，也不依赖额外假设。
- **全部元素相同**：例如 `[2,2,2,2]` 查 `2`，两次二分得到 `[0, 3]`；解法二要扫描 4 个元素，最坏情况下是 `O(n)`，不要误把它的复杂度当成 `O(log n)`。
- **目标不存在时 `upperBound - 1` 没有意义**：例如 `[1,2,3]` 查 `4`，`lowerBound` 返回 `3`，必须先判定不存在再直接返回 `[-1,-1]`，不能先算右边界。
- **返回 `nil` 还是 `[-1,-1]`**：题目要求返回长度为 2 的数组，所有失败分支都应返回 `[]int{-1, -1}`，不要返回 `nil`。

## 同型变体

- [35. 搜索插入位置](../0035-search-insert-position/README.md)：本题的 `lowerBound` 就是「找不到时返回插入位置」的答案。把「验证 `nums[left] == target`」去掉，直接返回 `left` 即可。
- [704. 二分查找](../0704-binary-search/README.md)：只要求返回任意一个命中位置，不要求边界。命中即返回即可，不适用于有大量重复元素时找边界。
- [33. 搜索旋转排序数组](../0033-search-in-rotated-sorted-array/README.md)：数组的单调性被旋转破坏（本题仍是全局非递减）。条件从「判定 `nums[mid]` 与 `target` 的大小」改为「先判断哪一半有序」，但「不断缩小候选区间」的二分思想一致。

## 自测清单

- [ ] 能分别写出 `lowerBound` 与 `upperBound`，并说明两者判定条件的唯一区别。
- [ ] 能解释为什么 `right = upperBound(target) - 1`，以及目标不存在时为什么要单独判断。
- [ ] 能手动推演 `[5,7,7,8,8,10]` 查 `8` 和查 `6` 的两个二分过程。
- [ ] 能说出「一次二分 + 扩展」的最坏复杂度，以及它为何不是本题首选。
- [ ] 能处理空数组、全部相同、目标在两端、目标不存在等边界而不越界。

## 参考资料

- [LeetCode 34. 在排序数组中查找元素的第一个和最后一个位置](https://leetcode.cn/problems/find-first-and-last-position-of-element-in-sorted-array/)
- [题目内容规范](../../../docs/content-guide.md)
