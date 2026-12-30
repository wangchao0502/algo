# 704. 二分查找

> 难度：简单 ｜ 模块：06 · 二分查找 ｜ 标签：数组、二分查找 ｜ 建议用时：10 分钟 ｜ [力扣原题](https://leetcode.cn/problems/binary-search/)

## 题目描述（意译）

给定一个严格递增的整数数组 `nums`（元素互不相同）和一个整数 `target`。如果 `target` 在数组中出现，返回它的下标；否则返回 `-1`。要求写出时间复杂度为 `O(log n)` 的算法。

示例 1：`nums = [-1, 0, 3, 5, 9, 12]`，`target = 9`，返回 `4`。

示例 2：`nums = [-1, 0, 3, 5, 9, 12]`，`target = 2`，返回 `-1`。

关键约束：

- `1 <= nums.length <= 10^4`
- `-10^4 <= nums[i], target <= 10^4`
- `nums` 严格递增，所有元素互不相同。

## 算法知识

二分查找利用有序性带来的「可排除性」：比较 `nums[mid]` 与 `target` 之后，无论结果如何，都能确定目标只可能出现在剩余区间的一侧，于是每次把候选区间缩小一半。

写二分时真正重要的是维护循环不变量。常见有两种区间约定：

- 闭区间 `[lo, hi]`：循环继续的条件是 `lo <= hi`，排除 `mid` 后使用 `lo = mid + 1` 或 `hi = mid - 1`。
- 左闭右开区间 `[lo, hi)`：循环继续的条件是 `lo < hi`，排除 `mid` 后使用 `lo = mid + 1` 或 `hi = mid`。

## 解题思路

最直接的做法是从左到右扫描，时间复杂度 `O(n)`。题目要求 `O(log n)`，就必须利用「数组有序」这一信息。

**闭区间做法**：设 `target` 若存在，其下标一定在 `[lo, hi]` 内。取 `mid = lo + (hi-lo)/2`：

- 若 `nums[mid] == target`，返回 `mid`；
- 若 `nums[mid] < target`，由于数组递增，`mid` 及其左侧都不可能是答案，令 `lo = mid + 1`；
- 若 `nums[mid] > target`，`mid` 及其右侧都不可能是答案，令 `hi = mid - 1`。

当 `lo > hi` 时区间为空，返回 `-1`。不变量保证不会漏掉答案。

**左闭右开做法**：把候选区间表示为 `[lo, hi)`，初始为 `[0, n)`。`hi` 可以取 `n`，所以循环里永远只访问 `[0, n-1]` 内的元素。若 `nums[mid] < target` 则 `lo = mid + 1`；否则 `hi = mid`。循环在 `lo == hi` 时结束，此时区间为空，返回 `-1`。该模板与「找第一个满足条件的位置」的写法一致，后面第 35、34 题都会复用它。

**正确性依据**：每次比较后，被舍弃的那一半中所有元素要么都小于 `target`（不可能等于 `target`），要么都大于 `target`；而 `mid` 本身也已检查。因此目标若存在只会在保留区间内，循环结束时答案必然已找到或确实不存在。

## 解法一：闭区间迭代

```go
package lc0704

// search 在严格递增数组 nums 中查找 target，使用闭区间 [lo, hi]。
func search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}
```

- 时间复杂度：每次循环区间长度至少减半，`O(log n)`。
- 空间复杂度：只使用常数个变量，`O(1)`。
- 正确性依据：循环不变量为「`target` 若存在，其下标在 `[lo, hi]` 内」；命中即返回，未命中时依据单调性排除一半，循环结束时区间为空，返回 `-1`。

## 解法二：左闭右开迭代

```go
// searchLeftClosedRightOpen 使用左闭右开区间 [lo, hi) 完成同样的查找。
// 循环结束时 lo == hi，区间为空，说明 target 不存在。
func searchLeftClosedRightOpen(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return -1
}
```

- 时间复杂度：`O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：循环不变量为「`target` 若存在，其下标在 `[lo, hi)` 内」；当 `nums[mid] < target` 时 `mid` 及左侧可排除，令 `lo = mid + 1`；否则 `nums[mid] >= target`，`mid` 及右侧可排除，令 `hi = mid`。循环在 `lo == hi` 时结束，区间为空。

## 解法三：递归二分

```go
// searchRecursive 是闭区间二分的递归写法：mid 命中即返回，否则只进入可能包含 target 的一侧。
func searchRecursive(nums []int, target int) int {
	var rec func(lo, hi int) int
	rec = func(lo, hi int) int {
		if lo > hi {
			return -1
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

- 时间复杂度：`O(log n)`，每层只递归一次。
- 空间复杂度：`O(log n)`，递归调用栈的深度。
- 正确性依据：与闭区间迭代相同，只是把 while 循环改写为「区间为空时返回 `-1`」的递归定义。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 闭区间迭代 | `O(log n)` | `O(1)` | 低 | 默认选择，命中即返回的查找题 |
| 左闭右开迭代 | `O(log n)` | `O(1)` | 低 | 需要继续靠拢边界的变体（lower_bound） |
| 递归二分 | `O(log n)` | `O(log n)` | 低 | 理解分治结构；工程中通常不如迭代 |

## 易错点与边界

- **`mid` 的计算**：写成 `(lo + hi) / 2` 在极端大的区间下可能溢出；改成 `lo + (hi-lo)/2` 更稳妥。若写成 `(lo+hi+1)/2` 却未同步调整更新规则，还可能死循环。
- **两套模板混用**：闭区间必须配 `lo <= hi` 和 `hi = mid - 1`；左闭右开必须配 `lo < hi` 和 `hi = mid`。例如在左闭右开模板里写 `hi = mid - 1` 会漏掉元素，写 `lo = mid` 会死循环。
- **空数组**：`lo = 0, hi = len(nums)-1 = -1`，`lo <= hi` 不成立，直接返回 `-1`；左闭右开里 `lo = hi = 0`，同样不进入循环。不要在循环前访问 `nums[0]`。
- **目标在两端或不存在**：目标等于首元素、尾元素，或小于最小值、大于最大值，测试都应覆盖。答案下标是 `0` 或 `n-1` 时，不能用「返回值是否为 0」判断是否失败。
- **重复元素**：本题保证元素互不相同。若数组允许重复，模板可能返回任意一个命中位置，并不保证第一个；此时应改用第 34 题的 lower_bound 写法。

## 同型变体

- [35. 搜索插入位置](../0035-search-insert-position/README.md)：把「找到就返回下标」改成「找不到就返回应插入的位置」。闭区间模板结束时 `lo` 恰好是第一个大于 `target` 的下标，直接返回 `lo` 即可。
- [34. 在排序数组中查找元素的第一个和最后一个位置](../0034-find-first-and-last-position-of-element-in-sorted-array/README.md)：把「命中任意一个就返回」改成「找左右边界」。把命中即返回改成 `hi = mid`（或 `lo = mid + 1`）继续逼近，就是 lower_bound / upper_bound。
- [153. 寻找旋转排序数组中的最小值](../0153-find-minimum-in-rotated-sorted-array/README.md)：数组不再整体有序，不能直接比较 `nums[mid]` 与 `target`，而是比较 `mid` 与端点来判断最小值在哪一半。二分的形式不变，变化的只是「排除哪一半」的依据。

## 自测清单

- [ ] 能不看代码写出闭区间模板，并说明 `lo <= hi`、`lo = mid + 1`、`hi = mid - 1` 各自为什么这样写。
- [ ] 能写出左闭右开模板，并说出它与闭区间模板在初始范围和更新方式上的对应关系。
- [ ] 能手动推演「目标在左端」「目标在右端」「目标不存在」「空数组」四个用例。
- [ ] 能解释 `mid = lo + (hi-lo)/2` 相对 `(lo+hi)/2` 的好处。
- [ ] 能说出为什么 `O(n)` 的线性扫描不满足本题要求。

## 参考资料

- [LeetCode 704. 二分查找](https://leetcode.cn/problems/binary-search/)
- [题目内容规范](../../../docs/content-guide.md)
