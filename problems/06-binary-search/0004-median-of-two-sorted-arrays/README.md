# 4. 寻找两个正序数组的中位数

> 难度：困难 ｜ 模块：06 · 二分查找 ｜ 标签：数组、二分查找、分治 ｜ 建议用时：35 分钟 ｜ [力扣原题](https://leetcode.cn/problems/median-of-two-sorted-arrays/)

## 题目描述（意译）

给定两个升序排列的整数数组 `nums1` 和 `nums2`，长度分别为 `m` 和 `n`。把两个数组合并成一个升序数组后，返回它的中位数：

- 合并后元素个数为奇数时，中位数是正中间的元素；
- 元素个数为偶数时，中位数是中间两个元素的平均值。

要求返回 `float64`。其中 `m` 或 `n` 可以为 `0`，但两者不会同时为 `0`。题目进阶要求是时间复杂度不超过 `O(log(m+n))`。

示例 1：`nums1 = [1, 3]`，`nums2 = [2]`，合并后为 `[1, 2, 3]`，中位数是 `2.0`。

示例 2：`nums1 = [1, 2]`，`nums2 = [3, 4]`，合并后为 `[1, 2, 3, 4]`，中位数是 `(2 + 3) / 2 = 2.5`。

关键约束：

- `0 <= m, n <= 1000`，且 `1 <= m + n <= 2000`
- `-10^6 <= nums1[i], nums2[j] <= 10^6`
- 两个数组各自非递减，可以有重复元素。

## 算法知识

中位数是顺序统计量：设合并后的长度为 `total`，令 `half = (total + 1) / 2`。则

- `total` 为奇数时，答案是合并后第 `half` 小的数；
- `total` 为偶数时，答案是合并后第 `half` 小与第 `half + 1` 小的平均值。

围绕这个定义有三种典型方法：

1. **双指针合并**：按顺序归并，取到中间位置即停，时间 `O(m+n)`。
2. **二分划分**：把合并后的数组从中间切开，左半部分恰好有 `half` 个元素。分别从两个数组中取一部分放入左半部分，通过调整切分点让「左边最大 ≤ 右边最小」。只需在较短数组上二分切分点，时间 `O(log(min(m, n)))`。
3. **找第 k 小**：每次比较两个数组中第 `k/2` 个元素，较小一侧的前一段可以整体排除，在 `O(log k)` 内得到第 `k` 小，再由它得到中位数。

## 解题思路

**基线做法：双指针合并**。像归并排序那样依次取较小的元素，取到第 `half` 个；偶数时再取下一个求平均。时间 `O(m+n)`、空间 `O(1)`。它在 `m + n` 只有两千时完全够用，甚至很稳，但不满足进阶的最优复杂度，只能作为理解题意与验证其它解的对照；**面试时应优先给出下面的对数解法**。

**方法一：在较短数组上二分划分**。不妨设 `nums1` 是较短的那个数组，长度 `m <= n`。令 `half = (m + n + 1) / 2`，我们需要把两个数组合并后的前 `half` 个元素作为「左半部分」。

设从 `nums1` 取前 `i` 个放入左半部分，从 `nums2` 取前 `j` 个，则 `i + j = half`，即 `j = half - i`。一个切分 `(i, j)` 合法，当且仅当：

- `nums1[i-1] <= nums2[j]`（`nums1` 左半部分的最大值不超过 `nums2` 右半部分的最小值）；
- `nums2[j-1] <= nums1[i]`（`nums2` 左半部分的最大值不超过 `nums1` 右半部分的最小值）。

下标越界时视为没有该项约束（等价于把空侧的边界值看成 `-∞` 或 `+∞`）。满足这两个条件后，左半部分恰好是合并后最小的 `half` 个元素，于是：

- `maxLeft = max(nums1[i-1], nums2[j-1])`，其中越界项忽略；
- 总长度为奇数时，答案就是 `maxLeft`；
- 总长度为偶数时，`minRight = min(nums1[i], nums2[j])`，答案是 `(maxLeft + minRight) / 2`。

怎么找到合法的 `i`？在 `[0, m]` 上二分：

- 若 `i > 0 && j < n && nums1[i-1] > nums2[j]`：说明 `i` 太大了，`nums1` 给了太多元素到左边，令 `hi = i - 1`；
- 否则若 `j > 0 && i < m && nums2[j-1] > nums1[i]`：说明 `i` 太小了，`nums2` 给了太多元素到左边，令 `lo = i + 1`；
- 否则已经找到合法切分，直接计算答案。

**为什么可以二分**：当 `i` 增大时，`j = half - i` 减小，`nums1[i-1]` 不减而 `nums2[j]` 不增，所以第一个条件一旦被违反，在更大的 `i` 处仍然被违反；第二个条件则相反，`i` 太小时才会被违反。因此两条条件把 `i` 的取值划分成「太大」「刚好」「太小」三个连续区间，可以用二分定位「刚好」的位置。

**为什么只搜索较短数组**：`j = half - i` 需要在 `[0, n]` 内。若 `m <= n`，对任意 `i ∈ [0, m]`，有 `half - m >= 0` 且 `half <= n`，因此 `j` 自动合法；同时循环次数是 `O(log m) = O(log(min(m, n)))`。如果硬在较长数组上二分，`j` 可能小于 `0` 或大于 `n`，还要额外写边界分支。

以 `nums1 = [1, 3]`、`nums2 = [2]` 为例：交换后 `nums1 = [2]`、`nums2 = [1, 3]`，`half = 2`。

- `i = 0, j = 2`：`j > 0` 且 `nums2[j-1] = 3 > nums1[0] = 2`，`i` 太小，令 `lo = 1`。
- `i = 1, j = 1`：`nums1[0] = 2 <= nums2[1] = 3`，`nums2[0] = 1 <= nums1[1]`（越界视为 `+∞`），切分合法。`maxLeft = max(2, 1) = 2`，总长度为奇数，返回 `2.0`。

**方法二：求第 k 小**。`kthSmallest(nums1, nums2, k)` 返回第 `k` 小的数（`k` 从 1 开始）。设 `i = min(len(nums1), k/2)`、`j = min(len(nums2), k/2)`，比较 `nums1[i-1]` 与 `nums2[j-1]`：

- 若 `nums1[i-1] <= nums2[j-1]`，则 `nums1` 的前 `i` 个元素都不可能是第 `k` 小，排除它们，问题变为在剩余元素中求第 `k - i` 小；
- 否则对称地排除 `nums2` 的前 `j` 个，问题变为求第 `k - j` 小。

递归的出口是：某个数组为空时，答案就是另一个数组的第 `k` 个；`k == 1` 时，答案是两数组首元素的较小者。得到第 `k` 小之后，奇数长度取第 `half` 小，偶数长度取第 `half` 小与第 `half + 1` 小的平均。

**正确性依据**：

- 划分法：两条不等式保证左半部分任一元素都不大于右半部分任一元素，而左半部分恰好有 `half` 个元素，所以左半部分就是合并后最小的 `half` 个元素；它的最大值与右半部分的最小值正是中位数所需的两个顺序统计量。二分的单调性保证一定能停在合法切分上。
- 第 k 小：若 `nums1[i-1] <= nums2[j-1]`，则 `nums1[i-1]` 之前（含自身）的 `i` 个元素至多有 `(i-1) + (j-1) <= k-2` 个元素严格比它小，所以这 `i` 个元素都不可能是第 `k` 小，排除它们是安全的。每次递归都减小问题规模并保持「求剩余元素的第 k 小」这一语义，出口处显然正确。

## 解法一：在较短数组上二分划分

```go
package lc0004

// findMedianSortedArrays 在较短数组上二分切分点，使左右两部分元素个数相等（或左多一个），
// 且左边所有元素不大于右边所有元素，从而直接得到中位数。
// 时间复杂度 O(log(min(m, n)))，空间复杂度 O(1)。
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	total := m + n
	if total == 0 {
		return 0
	}
	half := (total + 1) / 2 // 左半部分应有的元素个数
	lo, hi := 0, m
	for lo <= hi {
		i := lo + (hi-lo)/2 // nums1 的左半部分取 i 个
		j := half - i       // nums2 的左半部分取 j 个
		// 切分过大：nums1 左边最大的元素大于 nums2 右边最小的元素，i 需要减小。
		if i > 0 && j < n && nums1[i-1] > nums2[j] {
			hi = i - 1
			continue
		}
		// 切分过小：nums2 左边最大的元素大于 nums1 右边最小的元素，i 需要增大。
		if j > 0 && i < m && nums2[j-1] > nums1[i] {
			lo = i + 1
			continue
		}
		// 合法切分：左半部分至少有一个元素（half >= 1）。
		var maxLeft int
		switch {
		case i == 0:
			maxLeft = nums2[j-1]
		case j == 0:
			maxLeft = nums1[i-1]
		case nums1[i-1] > nums2[j-1]:
			maxLeft = nums1[i-1]
		default:
			maxLeft = nums2[j-1]
		}
		if total%2 == 1 {
			return float64(maxLeft)
		}
		var minRight int
		switch {
		case i == m:
			minRight = nums2[j]
		case j == n:
			minRight = nums1[i]
		case nums1[i] < nums2[j]:
			minRight = nums1[i]
		default:
			minRight = nums2[j]
		}
		return (float64(maxLeft) + float64(minRight)) / 2
	}
	return 0 // 合法切分必然存在，循环一定在内部返回。
}
```

- 时间复杂度：在长度为 `min(m, n)` 的尺度上二分，`O(log(min(m, n)))`，比 `O(log(m+n))` 更紧。
- 空间复杂度：`O(1)`。
- 正确性依据：合法切分满足 `nums1[i-1] <= nums2[j]` 与 `nums2[j-1] <= nums1[i]`，保证左半部分所有元素不大于右半部分所有元素，且左半部分元素个数为 `half`。因此 `maxLeft` 是第 `half` 小，偶数时 `minRight` 是第 `half+1` 小；按奇偶取值即得中位数。二分方向由两条条件的单调性保证。

## 解法二：求第 k 小

```go
// findMedianSortedArraysKth 把中位数转化为「求第 k 小」：
// 总长度为奇数时取第 total/2+1 小；为偶数时取第 total/2 小与第 total/2+1 小的平均值。
// 时间 O(log(m+n))，递归栈空间 O(log(m+n))。
func findMedianSortedArraysKth(nums1 []int, nums2 []int) float64 {
	total := len(nums1) + len(nums2)
	if total == 0 {
		return 0
	}
	if total%2 == 1 {
		return float64(kthSmallest(nums1, nums2, total/2+1))
	}
	return (float64(kthSmallest(nums1, nums2, total/2)) + float64(kthSmallest(nums1, nums2, total/2+1))) / 2
}

// kthSmallest 返回两个升序数组中第 k 小的数，k 从 1 开始。
// 每次比较两个数组第 k/2 个元素，较小一侧的前 k/2 个元素可以整体排除。
func kthSmallest(nums1, nums2 []int, k int) int {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	if len(nums1) == 0 {
		return nums2[k-1]
	}
	if k == 1 {
		if nums1[0] < nums2[0] {
			return nums1[0]
		}
		return nums2[0]
	}
	i := k / 2
	if i > len(nums1) {
		i = len(nums1)
	}
	j := k / 2
	if j > len(nums2) {
		j = len(nums2)
	}
	if nums1[i-1] <= nums2[j-1] {
		// nums1 的前 i 个元素都小于等于 nums2[j-1]，不可能是第 k 小，安全排除。
		return kthSmallest(nums1[i:], nums2, k-i)
	}
	return kthSmallest(nums1, nums2[j:], k-j)
}
```

- 时间复杂度：每次递归至少排除 `k/2` 个目标元素，或者排空一个数组，`O(log(m+n))`。
- 空间复杂度：`O(log(m+n))`，递归调用栈深度。
- 正确性依据：比较 `nums1[i-1]` 与 `nums2[j-1]`。若前者不大于后者，则 `nums1[i-1]` 及之前的元素中，严格小于 `nums1[i-1]` 的元素至多来自 `nums1` 的 `i-1` 个和 `nums2` 的前 `j-1` 个，总数不超过 `k-2`，所以 `nums1` 的前 `i` 个不可能是第 `k` 小；排除后原第 `k` 小变为剩余元素的第 `k-i` 小。对称分支同理。出口处只剩一个数组或 `k == 1`，答案直接可得。

## 解法三：双指针合并（对照）

```go
// findMedianSortedArraysMerge 用双指针按序合并，只取到中位数所在的位置。
// 仅用于对照教学：时间 O(m+n)，空间 O(1)，不是面试首选。
func findMedianSortedArraysMerge(nums1, nums2 []int) float64 {
	total := len(nums1) + len(nums2)
	if total == 0 {
		return 0
	}
	need := (total + 1) / 2 // 从左半部分依次取出的元素个数
	i, j := 0, 0
	cur := 0
	for count := 0; count < need; count++ {
		if i < len(nums1) && (j >= len(nums2) || nums1[i] <= nums2[j]) {
			cur = nums1[i]
			i++
		} else {
			cur = nums2[j]
			j++
		}
	}
	if total%2 == 1 {
		return float64(cur)
	}
	next := 0
	if i < len(nums1) && (j >= len(nums2) || nums1[i] <= nums2[j]) {
		next = nums1[i]
	} else {
		next = nums2[j]
	}
	return (float64(cur) + float64(next)) / 2
}
```

- 时间复杂度：`O(m+n)`，只取前 `half` 个元素，常数约为 `(m+n)/2`。
- 空间复杂度：`O(1)`。
- 正确性依据：双指针每次取两个数组剩余部分的最小值，取出的序列正是合并后数组的前缀。`need = (total+1)/2` 次之后 `cur` 是第 `need` 小；总长度为偶数时再取一个 `next`，它就是第 `need+1` 小，按定义取平均即得中位数。
- **注意**：该方法不满足进阶的 `O(log(m+n))` 要求，只能作为对照或快速验证，**不能作为面试首选**；面试应使用解法一（或解法二）。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 二分划分较短数组 | `O(log(min(m, n)))` | `O(1)` | 高 | 面试首选；满足进阶要求且常数小 |
| 求第 k 小 | `O(log(m+n))` | `O(log(m+n))` | 中 | 需要第 `k` 小、或想把问题化归为顺序统计量时 |
| 双指针合并 | `O(m+n)` | `O(1)` | 低 | 仅作对照/暴力验证；不满足进阶要求，不能当作面试首选 |

## 易错点与边界

- **没有保证在较短数组上切分**：若直接在较长数组上二分，`j = half - i` 可能小于 `0` 或大于另一个数组的长度。以 `m = 5, n = 1` 为例，`half = 3`，`i = 0` 时 `j = 3 > n`。先交换使 `nums1` 较短，才能保证 `j` 始终合法，并得到 `O(log(min(m, n)))` 的复杂度。
- **越界访问**：`i == 0` 时不能访问 `nums1[i-1]`，`j == n` 时不能访问 `nums2[j]`，`i == m` 时不能访问 `nums1[i]`，`j == 0` 时不能访问 `nums2[j-1]`。代码里每个比较都带 `i > 0`、`j < n` 等前提，计算 `maxLeft`、`minRight` 时也要分支处理空侧。
- **二分方向写反或更新不推进**：`nums1[i-1] > nums2[j]` 表示 `i` 取多了，应令 `hi = i - 1`；`nums2[j-1] > nums1[i]` 表示 `i` 取少了，应令 `lo = i + 1`。若把 `hi` 更新成 `i`，当 `i == hi` 时可能原地打转；若更新方向相反，会越界或错过唯一解。
- **奇偶处理与整数除法**：`half = (total+1)/2` 在奇数时把正中间元素划入左半部分，所以奇数返回 `maxLeft`；偶数返回 `(maxLeft + minRight) / 2`。直接写整数除法 `(maxLeft + minRight) / 2` 会丢掉 `0.5`（例如 `2.5` 变成 `2`）。代码里先转成 `float64` 再相加，也避免了极端大值求和溢出。
- **`k` 的从 1 开始与排除数量**：`kthSmallest` 中 `k` 是 1-based；排除 `nums1` 的前 `i` 个后要递归 `k - i`，排除 `nums2` 的前 `j` 个后要递归 `k - j`，不能写成 `k - 1` 或 `k/2`。`k == 1` 与某个数组为空必须作为递归出口，否则会越界或死递归。
- **重复元素**：题目允许两个数组内部有重复值，划分时判定「违规」要用严格大于（`>`），相等是合法切分；不要写成 `>=` 把相等边界判成违规。
- **一个数组为空**：题目允许 `m = 0` 或 `n = 0`。先交换后 `nums1` 为空，`i` 只能取 `0`，`maxLeft` 与 `minRight` 都取自 `nums2`；测试要覆盖。两数组同时为空不在题设范围内，本实现为防御性处理返回 `0`。

## 同型变体

- [33. 搜索旋转排序数组](../0033-search-in-rotated-sorted-array/README.md)：同样是「整体不单调但每次能确定排除一部分」的二分。33 的判断依据是有序半边与 `target` 的位置，本题的判断依据是切分点两侧的大小关系；两者都需要在循环里小心处理端点越界与相等情况。
- [34. 在排序数组中查找元素的第一个和最后一个位置](../0034-find-first-and-last-position-of-element-in-sorted-array/README.md)：用单调谓词找边界。本题实际上是找「第 `half` 小」这个顺序统计量的边界位置，`lowerBound` / `upperBound` 的写法可以迁移到划分条件的单调性分析上。
- [153. 寻找旋转排序数组中的最小值](../0153-find-minimum-in-rotated-sorted-array/README.md)：比较 `mid` 与端点决定走向。本题比较的是切分点与另一个数组的边界值，但「先确定不变量、再让每轮排掉一半」的推理方式一致。

## 自测清单

- [ ] 能用自己的话解释「合法切分」的两个不等式，并说明它们为什么能保证左半部分恰好是最小的 `half` 个元素。
- [ ] 能独立写出在较短数组上二分的实现，并说明为什么不能在较长数组上直接二分。
- [ ] 能处理 `i == 0`、`j == 0`、`i == m`、`j == n` 四种边界，不越界。
- [ ] 能推导出 `kthSmallest` 的递归式和 `k == 1`、空数组两个出口的正确性。
- [ ] 能说出双指针合并的复杂度，并明确它为什么不满足进阶要求。

## 参考资料

- [LeetCode 4. 寻找两个正序数组的中位数](https://leetcode.cn/problems/median-of-two-sorted-arrays/)
- [题目内容规范](../../../docs/content-guide.md)
