# 33. 搜索旋转排序数组

> 难度：中等 ｜ 模块：06 · 二分查找 ｜ 标签：数组、二分查找 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/search-in-rotated-sorted-array/)

## 题目描述（意译）

原本严格递增的整数数组 `nums` 在某个未知下标 `k` 处被「旋转」：旋转后数组形如 `nums[k], nums[k+1], ..., nums[n-1], nums[0], ..., nums[k-1]`。数组中的值互不相同。给定整数 `target`，若它在旋转后的数组中，返回其下标，否则返回 `-1`。要求时间复杂度 `O(log n)`。

示例 1：`nums = [4, 5, 6, 7, 0, 1, 2]`，`target = 0`，返回 `4`。

示例 2：`nums = [4, 5, 6, 7, 0, 1, 2]`，`target = 3`，返回 `-1`。

示例 3：`nums = [1]`，`target = 0`，返回 `-1`。

关键约束：

- `1 <= nums.length <= 5000`
- `-10^4 <= nums[i], target <= 10^4`
- `nums` 中所有值互不相同，旋转可以是 0 次（数组未变化）到 `n-1` 次。

## 算法知识

旋转数组由两段各自严格递增的序列拼接而成，且前一段的所有值都大于后一段的所有值。整体不再单调，所以不能直接比较 `nums[mid]` 与 `target` 来决定方向。

但「二分的本质不是数组整体有序，而是每次能确定地排除一部分候选」。对任意 `mid`，区间 `[lo, hi]` 被分成 `[lo, mid]` 与 `[mid, hi]` 两段，其中至少有一段是严格递增的：

- 若 `nums[lo] <= nums[mid]`，则 `[lo, mid]` 递增（`mid` 落在上升段）；
- 否则 `[mid, hi]` 递增（`mid` 落在下降段后的右侧上升段）。

确定有序的那一半后，就能用端点判断 `target` 是否在其中，从而决定保留哪一半。

## 解题思路

**线性扫描**：遍历一遍找 `target`，时间 `O(n)`，虽然能通过较松的数据，但不满足题目对 `O(log n)` 的要求。

**关键观察**：上面已经说明，`[lo, mid]` 和 `[mid, hi]` 中总有一段有序。假设当前 `nums[mid] != target`：

1. 若 `nums[lo] <= nums[mid]`，左半段 `[lo, mid]` 递增。
   - 若 `nums[lo] <= target < nums[mid]`，`target` 若存在只能在这段里，令 `hi = mid - 1`；
   - 否则左半段不可能有答案，且 `mid` 也已排除，令 `lo = mid + 1`。
2. 否则右半段 `[mid, hi]` 递增。
   - 若 `nums[mid] < target <= nums[hi]`，`target` 若存在只能在这段里，令 `lo = mid + 1`；
   - 否则右半段不可能有答案，令 `hi = mid - 1`。

以 `nums = [4, 5, 6, 7, 0, 1, 2]`、`target = 0` 为例：

- `lo = 0, hi = 6, mid = 3`，`nums[3] = 7`；`nums[0] = 4 <= 7`，左半段有序，但 `0` 不在 `[4, 7)` 中，令 `lo = 4`。
- `lo = 4, hi = 6, mid = 5`，`nums[5] = 1`；`nums[4] = 0 <= 1`，左半段有序，`0` 落在 `[0, 1)` 中，令 `hi = 4`。
- `lo = hi = 4`，`nums[4] = 0`，返回 `4`。

**另一条思路：先找旋转点**。旋转点就是最小值所在的下标，可以用与第 153 题相同的二分求出（比较 `nums[mid]` 与 `nums[hi]`）。旋转点右侧（含旋转点）整体递增，且所有值都小于左侧；于是：

- 若 `nums[pivot] <= target <= nums[n-1]`，在 `[pivot, n-1]` 中做普通二分；
- 否则在 `[0, pivot-1]` 中做普通二分。

**正确性依据**：解法一的不变量是「若 `target` 存在，则它的下标位于 `[lo, hi]` 内」。每次迭代要么命中，要么把不包含 `target` 的一半整体排除，因此不变量保持；区间为空时即可断言不存在。解法二先准确定位唯一的分段点（最小值），把数组还原成两段有序区间，再对确定包含目标的那一段做标准二分，结论显然成立。

## 解法一：判断有序半边（迭代）

```go
package lc0033

// search 在旋转后的严格递增数组中查找 target。
// 每次取 mid 后，[lo, mid] 与 [mid, hi] 中至少有一段严格递增；
// 先判断哪一段有序，再检查 target 是否落在该段内，从而稳定排除一半。
func search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[lo] <= nums[mid] {
			// 左半段 [lo, mid] 递增。
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			// 右半段 [mid, hi] 递增（nums[mid] 已检查过）。
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1
}
```

- 时间复杂度：每轮把区间缩小一半，`O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：每轮都确认一段有序区间，并用端点值判断目标是否可能在其中；被舍弃的一半（连同已检查的 `mid`）都不含目标，循环结束时返回 `-1` 正确。

## 解法二：先找旋转点，再在有序段中二分

```go
// searchFindPivot 先二分找到旋转点（最小值下标），再在目标所在的有序段上做一次普通二分。
func searchFindPivot(nums []int, target int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}
	pivot := findMinIndex(nums)
	// 旋转点及其右侧整体递增，且所有元素都小于左侧；先判断 target 是否在这一段。
	if target >= nums[pivot] && target <= nums[n-1] {
		return searchRangeInSorted(nums, pivot, n-1, target)
	}
	return searchRangeInSorted(nums, 0, pivot-1, target)
}

// findMinIndex 返回严格递增数组旋转后最小值所在的下标；未旋转时返回 0。
func findMinIndex(nums []int) int {
	lo, hi := 0, len(nums)-1
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			// mid 落在左侧较大的一段，最小值一定在 mid 右边。
			lo = mid + 1
		} else {
			// mid 落在右侧较小的一段（或数组未旋转），最小值在 mid 或其左边。
			hi = mid
		}
	}
	return lo
}

// searchRangeInSorted 在升序区间 [lo, hi] 上做标准闭区间二分；lo > hi 时立即返回 -1。
func searchRangeInSorted(nums []int, lo, hi, target int) int {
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
	return -1
}
```

- 时间复杂度：`findMinIndex` 与 `searchRangeInSorted` 都是 `O(log n)`，总计仍是 `O(log n)`。
- 空间复杂度：`O(1)`。
- 正确性依据：`findMinIndex` 每轮比较 `nums[mid]` 与 `nums[hi]`。若 `nums[mid] > nums[hi]`，说明 `mid` 位于左侧较大段，最小值必在其右侧；否则 `[mid, hi]` 递增，最小值在 `mid` 或其左侧。循环收敛后 `lo` 就是最小值下标。旋转点确定后，数组分成两段严格递增区间，按端点判断目标属于哪一段，再用标准二分即可。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 判断有序半边 | `O(log n)` | `O(1)` | 中 | 一次遍历完成，面试首选；需要细致处理端点比较 |
| 先找旋转点再二分 | `O(log n)` | `O(1)` | 中 | 需要同时求最小值/旋转点，或想让逻辑分成两步时 |

## 易错点与边界

- **有序半边的判断必须用 `<=`**：写成 `nums[lo] < nums[mid]` 在 `mid == lo`（例如 `[3, 1]`、`target = 1`）时会误判右半段有序，进而错误地返回 `-1`。只要 `nums[lo] <= nums[mid]`，`[lo, mid]` 就是递增的。
- **端点比较要包含等号**：左半段判断中，`target == nums[lo]` 必须被视为在左半段内，所以写 `nums[lo] <= target && target < nums[mid]`；若写成 `nums[lo] < target`，目标恰为 `nums[lo]` 时会被错误地排除。右半段同理需要 `target <= nums[hi]`。
- **旋转点边界**：旋转点可能为 `0`（没有旋转）或 `n-1`（最小值在末尾）。旋转点为 `0` 时左侧区间 `[0, pivot-1]` 为空，`searchRangeInSorted` 必须能正确处理 `lo > hi`；旋转点为 `n-1` 时右侧区间只有最后一个元素。
- **目标可能落在两段之外**：如 `target > nums[n-1]` 或 `target < nums[pivot]`。按解法二会去左侧区间查找并得到 `-1`，不要因为「目标一定在旋转点的右侧段」而漏掉左侧。
- **重复元素**：本题保证值互不相同。若允许重复（力扣第 81 题），`nums[lo] == nums[mid]` 时无法判断哪一半有序，需要额外收缩端点，最坏复杂度会退化。
- **空数组**：题设保证 `n >= 1`，但解法二已对空数组返回 `-1`；解法一在空数组上 `hi = -1`，循环不进入，同样返回 `-1`。

## 同型变体

- [153. 寻找旋转排序数组中的最小值](../0153-find-minimum-in-rotated-sorted-array/README.md)：本题解法二中的 `findMinIndex` 就是 153 的核心。把「查找 target」改成「直接返回最小值」，比较对象从 target 换成端点，其他不变。
- [704. 二分查找](../0704-binary-search/README.md)：数组不旋转时的退化版本。去掉「判断哪一半有序」的分支，直接比较 `nums[mid]` 与 `target` 即可。
- [34. 在排序数组中查找元素的第一个和最后一个位置](../0034-find-first-and-last-position-of-element-in-sorted-array/README.md)：另一类二分变体。数组仍有序，但要找的是边界而不是任意命中；条件从「哪一半有序」变成「`nums[mid]` 与 target 的大小关系」，并用 `lo = mid + 1` 或 `hi = mid` 继续逼近。

## 自测清单

- [ ] 能解释为什么旋转数组中 `[lo, mid]` 与 `[mid, hi]` 至少有一段有序。
- [ ] 能独立写出「判断有序半边」的分支，并说明两个端点比较各自为什么带等号。
- [ ] 能用 `[4,5,6,7,0,1,2]` 手动推演查找 `0`、`4`、`3` 的全过程。
- [ ] 能写出 `findMinIndex`，并正确处理未旋转与旋转点在末尾的情况。
- [ ] 能说出有重复元素时该算法为什么会失效。

## 参考资料

- [LeetCode 33. 搜索旋转排序数组](https://leetcode.cn/problems/search-in-rotated-sorted-array/)
- [题目内容规范](../../../docs/content-guide.md)
