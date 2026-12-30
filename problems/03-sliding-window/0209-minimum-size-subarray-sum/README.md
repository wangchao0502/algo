# 209. 长度最小的子数组

> 难度：中等 ｜ 模块：滑动窗口与单调队列 ｜ 标签：数组、滑动窗口、前缀和 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/minimum-size-subarray-sum/)

## 题目描述（意译）

给定一个正整数数组 `nums` 和目标值 `target`，找出和**大于等于** `target` 的长度最小的连续子数组，返回它的长度；如果不存在这样的子数组，返回 `0`。

**示例 1**：`target = 7`，`nums = [2,3,1,2,4,3]`，输出 `2`，因为子数组 `[4,3]` 的和为 7，长度最短。

**示例 2**：`target = 4`，`nums = [1,4,4]`，输出 `1`，单个 `4` 就满足条件。

**示例 3**：`target = 11`，`nums = [1,1,1,1,1,1,1,1]`，输出 `0`，所有元素之和只有 8。

关键约束：`1 <= nums.length <= 10^5`，`1 <= nums[i] <= 10^4`，`1 <= target <= 10^9`。**所有元素都是正数**，这是滑动窗口成立的前提。

## 算法知识

这是**变长滑动窗口求最短**的标准题。因为数组元素全为正数，窗口和具有单调性：

- 右指针右移、加入元素，窗口和只增不减；
- 左指针右移、移出元素，窗口和只减不增。

因此一旦当前窗口的和已经达到 `target`，继续扩大右端点没有意义，应该先尽量收缩左端点，并记录最小长度。另一条路线是**前缀和 + 二分**：定义 `prefix[i]` 为前 `i` 个元素之和，因为元素为正，`prefix` 严格递增；对每个右端点二分查找最靠右的合法左端点，时间 `O(n log n)`。

## 解题思路

**暴力**：枚举左右端点并累加，`O(n²)`；用前缀和可以 `O(1)` 求区间和，但仍需 `O(n²)` 枚举。

**滑动窗口**：维护窗口 `[left, right]` 的和 `sum`。`right` 每向右一格就加上 `nums[right]`；只要 `sum >= target`，当前窗口合法，用它的长度更新答案，然后把 `nums[left]` 移出、`left++`，继续尝试更短的窗口。当 `sum < target` 时停止收缩，恢复向右扩展。

正确性：固定右端点 `right` 时，满足“和 ≥ target”的左端点越靠右，窗口越短。收缩循环结束前记录的最后一个合法窗口，就是所有以 `right` 结尾的合法窗口中最短的那个；随后和已经小于 `target`，再收缩只会更不合法。所有最优解的右端点都会被扫描到，因此答案最优。每个元素最多被加入一次、移出一次，时间 `O(n)`。

**前缀和 + 二分**：`prefix[0] = 0`，`prefix[i] = nums[0] + ... + nums[i-1]`。对于右端点 `i`（对应区间左端点 `j`），条件为 `prefix[i] - prefix[j] >= target`，即 `prefix[j] <= prefix[i] - target`。由于 `prefix` 严格递增，满足条件的最大 `j`（且 `j < i`）就给出最短窗口。用 `sort.Search` 找到第一个 `prefix[j] > target 阈值` 的位置，再减一即可。注意二分范围是 `[0, i)`，不能包含 `prefix[i]` 自身，否则会得到长度为 0 的“空窗口”。

## 解法一：滑动窗口

```go
// minSubArrayLen 滑动窗口：元素全为正数，右扩左缩都只会让窗口和单调变化。
func minSubArrayLen(target int, nums []int) int {
	if target <= 0 {
		return 0
	}
	best, sum, left := len(nums)+1, 0, 0
	for right, v := range nums {
		sum += v
		for sum >= target {
			if right-left+1 < best {
				best = right - left + 1
			}
			sum -= nums[left]
			left++
		}
	}
	if best == len(nums)+1 {
		return 0
	}
	return best
}
```

- 时间复杂度：`O(n)`，`left` 与 `right` 都只向右移动。
- 空间复杂度：`O(1)`，只用了常数个变量。
- 正确性依据：当 `sum >= target` 时记录当前窗口，再移出左端点；循环退出时窗口和 `< target`，任何以 `right` 结尾、左端点更靠右的窗口更不可能是合法候选。因此每个右端点下最短的合法窗口都被记录。

## 解法二：前缀和 + 二分

```go
import "sort"

// minSubArrayLenPrefixBinary 前缀和 + 二分：固定右端点，在前缀和里找满足条件的最大左端点。
func minSubArrayLenPrefixBinary(target int, nums []int) int {
	if target <= 0 {
		return 0
	}
	n := len(nums)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}
	best := n + 1
	for right := 1; right <= n; right++ {
		// 需要 prefix[right]-prefix[j] >= target，即 prefix[j] <= prefix[right]-target。
		// 前缀和严格递增，满足条件的最大 j 就是第一个“大于阈值”的位置减一。
		want := prefix[right] - target
		upper := sort.Search(right, func(i int) bool { return prefix[i] > want })
		j := upper - 1
		if j >= 0 && right-j < best {
			best = right - j
		}
	}
	if best == n+1 {
		return 0
	}
	return best
}
```

- 时间复杂度：`O(n log n)`，每个右端点做一次二分。
- 空间复杂度：`O(n)`，保存前缀和数组。
- 正确性依据：`prefix` 严格递增，`sort.Search` 返回 `[0, right)` 中第一个 `prefix[j] > want` 的下标，其前一个位置就是满足 `prefix[j] <= want` 的最大下标；`right - j` 即为以 `right` 结尾的最短合法长度。枚举所有右端点即覆盖所有候选。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 滑动窗口 | `O(n)` | `O(1)` | 低 | 元素非负、需要最短或最长连续区间 |
| 前缀和 + 二分 | `O(n log n)` | `O(n)` | 中 | 元素为正、前缀和有序；也可推广到“前缀和满足某条件”的问题 |

## 易错点与边界

- **忽略“元素为正”的前提**：如果数组里有负数，窗口和不再随左端点单调变化，滑动窗口会漏解，应改用前缀和或其它方法。
- **先移出再更新答案**：收缩时要在 `sum >= target` 的当下先更新 `best`，再减去 `nums[left]`；顺序反过来会漏掉长度为 1 等最短窗口。
- **收缩条件写成 `if`**：一个右端点可能对应多个合法左端点，必须用 `while`/`for` 一直收缩到和小于 `target`。
- **二分范围包含了 `prefix[right]`**：这样会找到长度为 0 的窗口；必须只在 `[0, right)` 中搜索。
- **二分返回值越界**：当 `prefix[right] < target` 时，`upper` 可能为 0，`j = -1`，必须判断 `j >= 0`。
- **无解与空输入**：没有合法子数组时返回 `0`，不要返回 `n+1`；`target <= 0` 时按约定返回 `0`。

## 同型变体

- [76. 最小覆盖子串](../0076-minimum-window-substring/README.md)：同样是“求最短窗口”，但合法条件由“窗口和 ≥ target”变成“窗口频次覆盖 `t`”，收缩条件改为 `formed == required`。
- [3. 无重复字符的最长子串](../0003-longest-substring-without-repeating-characters/README.md)：目标改成“求最长”，收缩时机也从“满足条件时”变成“条件被破坏时”，但左右指针都单调前进。
- [713. 乘积小于 K 的子数组](https://leetcode.cn/problems/subarray-product-less-than-k/)（仓库外）：合法条件改为“窗口乘积 < k”，求满足条件的子数组**个数**；滑动窗口收缩后，以右端点结尾的合法子数组个数为 `right-left+1`。

## 自测清单

- [ ] 能解释“元素全为正”如何保证窗口和的单调性。
- [ ] 能不看书写出滑动窗口版本，并说明为什么内层循环总计是 `O(n)`。
- [ ] 能独立推导前缀和 + 二分的下标边界，并写出 `sort.Search` 的判定条件。
- [ ] 能说出至少 4 个边界：空数组、单元素、无解、`target` 为 0。
- [ ] 能在 5 分钟内口述两种解法的正确性依据与复杂度。

## 参考资料

- [LeetCode 209. 长度最小的子数组](https://leetcode.cn/problems/minimum-size-subarray-sum/)
