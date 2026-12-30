# 303. 区域和检索 - 数组不可变

> 难度：简单 ｜ 模块：前缀和、差分与位运算 ｜ 标签：数组、前缀和、设计 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/range-sum-query-immutable/)

## 题目描述（意译）

设计一个类 `NumArray`，用整数数组初始化，并提供方法 `SumRange(left, right)`，返回闭区间 `[left, right]` 内所有元素的和。数组在构造后不会再变化，但查询次数可能很多，而且区间可以任意重叠，所以不能每次都从 `left` 累加到 `right`。

**示例**

```text
输入：
["NumArray", "SumRange", "SumRange", "SumRange"]
[[[-2, 0, 3, -5, 2, -1]], [0, 2], [2, 5], [0, 5]]

输出：
[null, 1, -1, -3]
```

解释：`SumRange(0,2) = -2+0+3 = 1`；`SumRange(2,5) = 3-5+2-1 = -1`；`SumRange(0,5) = -3`。

**关键约束**

- 数组长度至少为 1，元素与查询结果在 32 位整数范围内（元素量级约 10^5）。
- `0 <= left <= right < nums.length`，区间两端都包含。
- 构造一次、查询多次，查询次数可达约 10^4，需要每次查询接近 O(1)。
- 使用力扣 Go 模板的签名：`NumArray`、`Constructor(nums []int) NumArray`、`SumRange(left, right int) int`。

## 算法知识

**前缀和**是最基础的预处理技巧：

```
prefix[0] = 0
prefix[i+1] = prefix[i] + nums[i]
```

于是 `prefix[i]` 表示 `nums` 前 i 个元素之和，闭区间 `[left, right]` 的和为：

```
prefix[right+1] - prefix[left]
```

从"每次查询 O(区间长度)"变为"构造 O(n)、每次查询 O(1)"。这是典型的**用一次 O(n) 预处理换多次 O(1) 查询**。数组不可变是关键前提——如果元素会被修改，前缀和数组需要同步更新，或者改用树状数组/线段树。

## 解题思路

**关键观察**：区间和等于"前 right+1 个元素之和"减去"前 left 个元素之和"。

**解法一（前缀和）**

1. 构造时新建长度为 `n+1` 的 `prefix` 数组，`prefix[0] = 0`，依次累加。
2. 查询时直接返回 `prefix[right+1] - prefix[left]`。

**正确性依据**：`prefix[k] = nums[0] + … + nums[k-1]`。因此 `prefix[right+1] - prefix[left] = (nums[0]+…+nums[right]) - (nums[0]+…+nums[left-1]) = nums[left]+…+nums[right]`，恰好是闭区间和。`left=0` 时减的是 `prefix[0]=0`，不会越界。

**为什么构造函数不保留 `nums`**：`prefix` 是新建的切片，构造后外部再修改 `nums` 不会影响 `prefix`，这一点在测试中专门验证。若直接把 `nums` 存进结构体，而只在查询时求和，或缓存了一个指向原数组的切片，都会受到外部修改的影响。

**解法二（逐次求和，教学对照）**

构造时复制一份数组，查询时用循环累加 `nums[left..right]`。它没有预处理，代码直观，但每次查询是 O(区间长度)，在查询次数多、区间长时会明显慢于前缀和。

## 解法一：前缀和

```go
// NumArray 用前缀和数组处理区间求和。
type NumArray struct {
	prefix []int
}

// Constructor 构造长度为 n+1 的前缀和数组：prefix[i] 是 nums 前 i 个元素之和。
// 这里只保存新建的 prefix，不保留 nums 的引用，因此之后修改 nums 不会影响查询。
func Constructor(nums []int) NumArray {
	prefix := make([]int, len(nums)+1)
	for i, num := range nums {
		prefix[i+1] = prefix[i] + num
	}
	return NumArray{prefix: prefix}
}

// SumRange 返回闭区间 [left, right] 的元素和。
func (na *NumArray) SumRange(left int, right int) int {
	return na.prefix[right+1] - na.prefix[left]
}
```

- 时间复杂度：构造 O(n)，每次查询 O(1)。
- 空间复杂度：O(n)，保存前缀和数组。
- 正确性依据：`prefix[right+1]` 减去 `prefix[left]` 正好消去 `[0, left)` 的部分，留下 `[left, right]` 的和。
- 适用场景：数组不可变、查询次数多且区间任意；也是后续二维前缀和与树状数组的基础。

## 解法二：逐次求和（教学对照）

```go
// BruteNumArray 是教学对照：每次查询都从头累加。
type BruteNumArray struct {
	nums []int
}

// ConstructorBrute 复制一份输入，避免外部修改影响后续查询。
func ConstructorBrute(nums []int) BruteNumArray {
	copied := make([]int, len(nums))
	copy(copied, nums)
	return BruteNumArray{nums: copied}
}

// SumRange 逐个累加闭区间 [left, right]，单次查询 O(right-left+1)。
func (b *BruteNumArray) SumRange(left int, right int) int {
	sum := 0
	for i := left; i <= right; i++ {
		sum += b.nums[i]
	}
	return sum
}
```

- 时间复杂度：构造 O(n)（复制），每次查询 O(right-left+1)，最坏 O(n)。
- 空间复杂度：O(n)，保存输入数组的副本。
- 正确性依据：按定义逐个累加区间内元素，结果显然等于区间和。
- 适用场景：理解题意、作为小数据量的正确性基准；不适合大量查询。

## 解法对比

| 解法 | 构造时间 | 单次查询 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- | --- |
| 解法一：前缀和 | O(n) | O(1) | O(n) | 低 | 数组不可变、查询密集 |
| 解法二：逐次求和 | O(n) | O(区间长度)，最坏 O(n) | O(n) | 低 | 查询很少或作为教学对照 |

## 易错点与边界

- 前缀和数组长度是 `n+1` 而不是 n：`prefix[0]=0` 对应空前缀，查询要用 `prefix[right+1] - prefix[left]`。写成 n 长度并在 `right=n-1` 时访问 `prefix[right+1]` 会越界。
- 查询是**闭区间** `[left, right]`，不要减成 `prefix[right] - prefix[left-1]` 这种容易在 `left=0` 时越界的写法。
- 构造函数保存的是新建的 `prefix`，不要直接把 `nums` 存进结构体再在查询时累加——这既失去 O(1) 查询，又会让外部修改"污染"结果。测试要断言构造后修改输入切片不影响查询。
- 方法签名与力扣模板一致：`SumRange(left, right int) int`，`left`、`right` 都包含；`Constructor` 返回 `NumArray` 值，方法用指针接收者。
- 若对不可寻址的临时值调用指针方法（如 `Constructor(nums).SumRange(0, 1)`），Go 不允许；标准用法是先赋给变量。
- 空数组和非法区间（`left > right` 或越界）不在题目约束内；实现可以不做额外判断，但面试时要主动说明假设。
- 前缀和会随着 n 增长而变大；本题元素与 n 的量级使和落在 32 位内，若换成大数或更大输入，要说明可能溢出的风险。

## 同型变体

- [二维区域和检索 - 矩阵不可变](../0304-range-sum-query-2d-immutable/README.md)：从一维区间和扩展到二维矩形，需要二维前缀和与容斥公式；这是一个自然的升级。
- [除自身以外数组的乘积](../0238-product-of-array-except-self/README.md)：把"求和"换成"求积"且要排除自身，用左右两侧乘积分解；由于 0 的存在不能简单用"前缀相除"。
- [和为 K 的子数组](../../02-hash-table/0560-subarray-sum-equals-k/README.md)：同样基于前缀和，但查询变成"有多少对前缀之差等于 k"，用哈希表统计之前出现过的前缀和。
- [长度最小的子数组](../../03-sliding-window/0209-minimum-size-subarray-sum/README.md)：前缀和配合二分查找或双指针，求满足和至少为 target 的最短区间；从"给定区间求和"变成"搜索区间"。

## 自测清单

- [ ] 能写出前缀和的定义并说明 `prefix` 为什么要多开一位。
- [ ] 能手推示例中三次查询的 `prefix` 变化。
- [ ] 能解释构造后修改输入切片为什么不应影响结果。
- [ ] 能比较 O(1) 查询与 O(n) 逐次求和的取舍。
- [ ] 能说出数组可变时前缀和面临的更新问题。

## 参考资料

- [LeetCode 303. 区域和检索 - 数组不可变](https://leetcode.cn/problems/range-sum-query-immutable/)
