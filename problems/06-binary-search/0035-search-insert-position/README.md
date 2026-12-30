# 35. 搜索插入位置

> 难度：简单 ｜ 模块：06 · 二分查找 ｜ 标签：数组、二分查找 ｜ 建议用时：10 分钟 ｜ [力扣原题](https://leetcode.cn/problems/search-insert-position/)

## 题目描述（意译）

给定一个升序排列且元素互不相同的整数数组 `nums` 和一个目标值 `target`。如果 `target` 在数组里，返回它的下标；否则返回它按顺序插入后所在的下标，使数组仍然有序。要求 `O(log n)` 时间复杂度。

示例 1：`nums = [1, 3, 5, 6]`，`target = 5`，返回 `2`。

示例 2：`nums = [1, 3, 5, 6]`，`target = 2` 返回 `1`；`target = 7` 返回 `4`。

关键约束：

- `1 <= nums.length <= 10^4`
- `-10^4 <= nums[i], target <= 10^4`
- `nums` 严格递增，元素互不相同。

## 算法知识

这道题本质上是 `lower_bound`：在有序数组中找第一个值不小于 `target` 的位置。这个位置有两层含义：若 `target` 存在，它就是 `target` 的下标；若不存在，它就是 `target` 的插入位置。也可以换个角度：插入位置等于严格小于 `target` 的元素个数。

因此可以用标准的二分查找维护「答案候选区间」：

- 闭区间 `[lo, hi]`：未命中时，最终 `lo` 指向第一个大于 `target` 的位置（因为命中会在循环内直接返回）。
- 左闭右开 `[lo, hi)`：把判定条件写成 `nums[mid] >= target`，循环收敛到第一个满足该条件的位置，答案就是 `lo`，其取值可以是 `0` 到 `n`。

## 解题思路

**线性做法**：从左到右找到第一个 `nums[i] >= target`，返回 `i`；扫完都没找到就返回 `n`。时间 `O(n)`，不满足要求。

**闭区间二分**：初始 `lo = 0, hi = n-1`。

- 若 `nums[mid] == target`，直接返回 `mid`。因为数组无重复元素，这个 `mid` 就是唯一的正确位置。
- 若 `nums[mid] < target`，答案不可能在 `mid` 及其左侧，令 `lo = mid + 1`。
- 若 `nums[mid] > target`，答案不可能在 `mid` 及其右侧，令 `hi = mid - 1`。

循环结束时 `lo = hi + 1`，且 `lo` 恰好是第一个大于 `target` 的元素下标；若所有元素都小于 `target`，`lo` 就是 `n`。

**左闭右开二分**：不单独判断相等，只维护判定 `nums[i] >= target`。初始区间 `[0, n)`，每次取 `mid`：若 `nums[mid] < target`，说明 `mid` 及左侧都不满足，令 `lo = mid + 1`；否则令 `hi = mid`。循环结束时 `lo == hi`，它就是第一个满足条件的位置。若没有元素满足，`lo` 停在 `n`，正好表示插到末尾。

**正确性依据**：`nums` 严格递增，所以「`nums[i] >= target`」这个判定在数组上是「先假后真」的单调序列。二分每次都在排除一段不可能包含第一个真值的位置；循环结束时 `lo` 就是分界点，也即 lower_bound。

## 解法一：闭区间二分

```go
package lc0035

// searchInsert 返回 target 在升序数组中的下标；若不存在，返回它保持有序时应插入的位置。
// 采用闭区间 [lo, hi]：若循环中没有命中，结束时 lo 恰好是第一个大于 target 的下标。
func searchInsert(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return lo
}
```

- 时间复杂度：`O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：循环不变量为「若 `target` 存在，则其下标在 `[lo, hi]` 内；若不存在，则插入位置在 `[lo, hi+1]` 内」。命中时返回唯一位置；未命中时按单调性排除一半，两种情况下不变量都保持。循环结束时 `hi = lo - 1`，插入位置只能落在 `[lo, lo]` 中，因此返回 `lo` 正确。

## 解法二：左闭右开 lower_bound

```go
// searchInsertLeftClosedRightOpen 把问题看成 lower_bound：
// 求第一个满足 nums[i] >= target 的下标。在 [lo, hi) 上二分，结束后 lo == hi 即答案。
func searchInsertLeftClosedRightOpen(nums []int, target int) int {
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
```

- 时间复杂度：`O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：循环不变量为「`lo` 左侧的元素都小于 `target`，`hi` 及其右侧的元素都大于等于 `target`」。每次比较都保持该不变量；循环在 `lo == hi` 时结束，该位置即第一个满足 `nums[i] >= target` 的下标，不存在时自然取到 `n`。

## 解法三：递归二分

```go
// searchInsertRecursive 是闭区间写的递归版本。找不到时返回 lo，即插入位置。
func searchInsertRecursive(nums []int, target int) int {
	var rec func(lo, hi int) int
	rec = func(lo, hi int) int {
		if lo > hi {
			return lo
		}
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			return rec(mid+1, hi)
		}
		return rec(lo, mid-1)
	}
	return rec(0, len(nums)-1)
}
```

- 时间复杂度：`O(log n)`，每次递归把区间减半。
- 空间复杂度：`O(log n)`，递归调用栈的深度。
- 正确性依据：与解法一的闭区间迭代完全对应；当 `lo > hi` 时说明目标不存在，而此时 `lo` 正是插入位置，所以返回 `lo` 而不是 `-1`。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 闭区间二分 | `O(log n)` | `O(1)` | 低 | 先判断是否命中，命中即返回；未命中返回 `lo` |
| 左闭右开 lower_bound | `O(log n)` | `O(1)` | 低 | 统一处理命中与未命中，最贴近 lower_bound 的本质 |
| 递归二分 | `O(log n)` | `O(log n)` | 低 | 理解二分的递归结构；实际工程中优先迭代 |

## 易错点与边界

- **`hi` 的初始化**：左闭右开必须写 `hi = len(nums)`。若误写成 `len(nums)-1`，会漏掉「插到末尾」的答案 `n`，还可能漏查最后一个元素。
- **判定条件写反**：lower_bound 里应当是 `nums[mid] < target` 时右移（`lo = mid + 1`）。如果写成 `nums[mid] <= target`，会在命中时继续右移，返回 `target` 之后的位置；有重复元素时更是直接错位。
- **插入位置在两端**：`target` 小于所有元素时答案为 `0`；大于所有元素时答案为 `n`。测试要同时覆盖 `0` 和 `n`，不能只测中间位置。
- **空数组**：题设保证 `n >= 1`，但若代码允许空数组，闭区间 `hi = -1`、循环不进入、返回 `lo = 0`；左闭右开同样返回 `0`。不要在循环前访问 `nums[0]`。
- **重复元素**：本题保证元素互不相同；若允许重复，题目语义变成「第一个可插入的位置」，闭区间版本命中即返回可能落在中间某个重复元素上，需要改成 lower_bound，或者直接采用解法二。

## 同型变体

- [704. 二分查找](../0704-binary-search/README.md)：把「返回插入位置」改回「找不到返回 `-1`」。只需在二分命中时返回下标，其余逻辑相同。
- [34. 在排序数组中查找元素的第一个和最后一个位置](../0034-find-first-and-last-position-of-element-in-sorted-array/README.md)：在允许重复元素的前提下，本题的 lower_bound 正是它求左边界的那一次二分；再写一个 upper_bound（第一个 `> target`）即可求出右边界。
- [33. 搜索旋转排序数组](../0033-search-in-rotated-sorted-array/README.md)：数组被旋转后，`nums[i] >= target` 不再全局单调，不能直接套 lower_bound。需要先判断哪一半有序，再决定排除哪一侧，但循环和边界收缩的写法是相通的。

## 自测清单

- [ ] 能说出插入位置为什么等于「第一个 `nums[i] >= target` 的下标」。
- [ ] 能分别写出闭区间与左闭右开的 lower_bound，并解释 `hi = len(nums)` 的意义。
- [ ] 能手动推演 `target` 为最小值、最大值、不存在于中间这三种情况，得到 `0`、`n` 和中间位置。
- [ ] 能解释为什么 `nums[mid] <= target` 会得到错误结果。
- [ ] 能说明在有重复元素的数组中，本题解法应如何调整。

## 参考资料

- [LeetCode 35. 搜索插入位置](https://leetcode.cn/problems/search-insert-position/)
- [题目内容规范](../../../docs/content-guide.md)
