# 304. 二维区域和检索 - 矩阵不可变

> 难度：中等 ｜ 模块：前缀和、差分与位运算 ｜ 标签：数组、矩阵、前缀和、设计 ｜ 建议用时：30 分钟 ｜ [力扣原题](https://leetcode.cn/problems/range-sum-query-2d-immutable/)

## 题目描述（意译）

设计一个类 `NumMatrix`，用二维整数矩阵初始化，并提供方法 `SumRegion(row1, col1, row2, col2)`，返回由左上角 `(row1, col1)` 与右下角 `(row2, col2)` 确定的矩形内所有元素之和（四个边界都包含）。矩阵构造后不再改变，但查询可以有很多次，且矩形大小、位置各异，需要每次查询接近 O(1)。

**示例**

```text
矩阵：
[
  [3, 0, 1, 4, 2],
  [5, 6, 3, 2, 1],
  [1, 2, 0, 1, 5],
  [4, 1, 0, 1, 7],
  [1, 0, 3, 0, 5]
]
SumRegion(2, 1, 4, 3) = 8
SumRegion(1, 1, 2, 2) = 11
SumRegion(1, 2, 2, 4) = 12
```

**关键约束**

- 行数 m、列数 n 都至少为 1；矩阵可能是长条（1×n 或 m×1），不能假设是正方形。
- 元素可为负数，矩形坐标满足 `row1 <= row2`、`col1 <= col2`，且都合法。
- 构造一次、查询多次，查询次数可达约 10^4。
- 力扣 Go 模板的方法名是 `SumRegion`（不是 `SumRange`），签名为 `Constructor(matrix [][]int) NumMatrix` 与 `SumRegion(row1, col1, row2, col2 int) int`。

## 算法知识

**二维前缀和**是一维前缀和在矩阵上的推广。定义：

```
P[i][j] = matrix 前 i 行、前 j 列的元素之和   （1-based，i、j 从 1 开始）
P[0][*] = P[*][0] = 0
```

递推（填表）：

```
P[i][j] = P[i-1][j] + P[i][j-1] - P[i-1][j-1] + matrix[i-1][j-1]
```

查询矩形 `[row1..row2] × [col1..col2]`：

```
P[row2+1][col2+1] - P[row1][col2+1] - P[row2+1][col1] + P[row1][col1]
```

这个公式就是**容斥原理**：大矩形减去上方多出的部分、再减去左方多出的部分，左上角被减了两次，要加回来一次。多开一行一列（把下标整体右移、下移）可以让边界判断消失，是二维前缀和的标准写法。

## 解题思路

**为什么需要二维前缀和**：如果每次查询都遍历矩形内的格子，单次代价是 O(矩形面积)，在最坏情况下（全矩阵查询）是 O(mn)；而查询很多次时总代价不可接受。二维前缀和用 O(mn) 的预处理让每次查询变成常数次加减。

**构造过程**

1. 分配 `(m+1) × (n+1)` 的 `prefix`，第一行与第一列保持 0。
2. 按行、按列遍历原矩阵，把 `matrix[i][j]` 累进 `prefix[i+1][j+1]`：上方 + 左方 - 左上角 + 当前格。
3. 前缀数组是新建的，不保留原矩阵的引用；构造后外部修改矩阵不会影响查询。

**查询过程**：直接套用容斥公式。`row2+1`、`col2+1` 是右下角在 1-based 前缀和中的下标；`row1`、`col1` 正好是"上方/左方需要减掉"的边界。

**正确性依据**：由递推式，`P[i][j]` 等于前 i 行前 j 列所有元素之和（归纳：上方和左方各覆盖一次，左上角覆盖两次，减去一次后加上当前格，恰好覆盖整个矩形且无重复）。查询时，`P[row2+1][col2+1]` 是整体；减去上方的 `P[row1][col2+1]` 和左方的 `P[row2+1][col1]`，左上角 `P[row1][col1]` 被减两次，再加回一次。剩余部分恰好是目标矩形。

**解法二（教学对照）**：构造时深拷贝矩阵，查询时用两层循环逐格累加。它概念最直接，但单次查询 O(矩形面积)。

## 解法一：二维前缀和 + 容斥

```go
// NumMatrix 用 (m+1) x (n+1) 的二维前缀和数组处理矩形区域求和。
type NumMatrix struct {
	prefix [][]int
}

// Constructor 构造二维前缀和：prefix[i][j] 是原矩阵前 i 行、前 j 列的元素之和。
// 前缀数组是新建的，不保留原矩阵引用，因此构造后修改输入矩阵不影响查询。
func Constructor(matrix [][]int) NumMatrix {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return NumMatrix{}
	}

	rows, cols := len(matrix), len(matrix[0])
	prefix := make([][]int, rows+1)
	for i := range prefix {
		prefix[i] = make([]int, cols+1)
	}

	for i := range matrix {
		for j := range matrix[i] {
			prefix[i+1][j+1] = prefix[i][j+1] + prefix[i+1][j] - prefix[i][j] + matrix[i][j]
		}
	}
	return NumMatrix{prefix: prefix}
}

// SumRegion 用容斥原理返回矩形 [row1..row2] x [col1..col2] 的元素和。
func (nm *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	p := nm.prefix
	return p[row2+1][col2+1] - p[row1][col2+1] - p[row2+1][col1] + p[row1][col1]
}
```

- 时间复杂度：构造 O(mn)，每次查询 O(1)。
- 空间复杂度：O(mn)，保存二维前缀和。
- 正确性依据：如上，前缀和的定义与容斥公式保证查询结果恰好是矩形内元素之和。
- 适用场景：矩阵不可变、查询密集、需要常数时间响应的矩形求和。

## 解法二：逐格累加（教学对照）

```go
// BruteNumMatrix 是教学对照：每次查询都遍历矩形内的所有格子。
type BruteNumMatrix struct {
	matrix [][]int
}

// ConstructorBrute 深拷贝矩阵，避免外部修改影响后续查询。
func ConstructorBrute(matrix [][]int) BruteNumMatrix {
	copied := make([][]int, len(matrix))
	for i, row := range matrix {
		copied[i] = append([]int(nil), row...)
	}
	return BruteNumMatrix{matrix: copied}
}

// SumRegion 逐格累加矩形区域，单次查询 O((row2-row1+1) * (col2-col1+1))。
func (b *BruteNumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	sum := 0
	for r := row1; r <= row2; r++ {
		for c := col1; c <= col2; c++ {
			sum += b.matrix[r][c]
		}
	}
	return sum
}
```

- 时间复杂度：构造 O(mn)（深拷贝），单次查询 O((row2-row1+1) × (col2-col1+1))，最坏 O(mn)。
- 空间复杂度：O(mn)，保存矩阵副本。
- 正确性依据：按定义遍历矩形内每个格子并累加，结果就是矩形和。
- 适用场景：理解题意、小数据量的正确性基准；查询多时不可取。

## 解法对比

| 解法 | 构造时间 | 单次查询 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- | --- |
| 解法一：二维前缀和 | O(mn) | O(1) | O(mn) | 中，容斥公式易错 | 矩阵不可变、查询密集 |
| 解法二：逐格累加 | O(mn) | O(矩形面积) | O(mn) | 低 | 查询可忽略、作为对照 |

## 易错点与边界

- 前缀和数组的维度是 `(m+1) × (n+1)`，并且每一行都要单独分配；只写 `make([][]int, m+1)` 会让内层切片为 nil，后续赋值直接 panic。
- 填表公式中右上、左下的减法与左上角的加回一个都不能漏，尤其是 `- prefix[i][j]`；漏掉它会把左上角区域算两次。
- 查询公式是四项：`P[r2+1][c2+1] - P[r1][c2+1] - P[r2+1][c1] + P[r1][c1]`。前两个减号与最后的加号不可弄反，否则会得到负数或重复计数。
- 矩形是闭区间，右下角要写 `row2+1`、`col2+1`；把坐标当作 0-based 直接代入前缀和会整体错一位。
- 题目矩阵是矩形（各行长度相同）；若输入的矩阵是"锯齿形"，`cols := len(matrix[0])` 会导致越界或漏算。面试中应说明对输入形状的假设。
- 方法名是 `SumRegion`，不要与 303 的 `SumRange` 混淆；两者参数个数也不同。
- 构造后修改输入矩阵不应影响前缀和；前缀版本没有保留原矩阵，天然满足，但不要为了"省内存"把原矩阵存进结构体后又在查询时使用。
- 题目保证 m,n ≥ 1；构造函数对空矩阵做了防御性判断，但随后调用 `SumRegion` 仍是非法输入。

## 同型变体

- [区域和检索 - 数组不可变](../0303-range-sum-query-immutable/README.md)：一维前缀和，查询用 `prefix[r+1]-prefix[l]`；升级到二维后需要容斥，边界与公式都更复杂。
- [矩阵区域和](https://leetcode.cn/problems/matrix-block-sum/)：在二维前缀和的基础上，还要把查询矩形向外扩展，并对边界做截断；公式不变，变的是每个格子的查询范围。
- [元素和小于等于阈值的正方形的最大边长](https://leetcode.cn/problems/maximum-side-length-of-a-square-with-sum-less-than-or-equal-to-threshold/)：对边长做二分，用二维前缀和 O(1) 判断某个正方形是否达标；本题的前缀和是"判定函数"的核心。
- [除自身以外数组的乘积](../0238-product-of-array-except-self/README.md)：一维的左右分解思想；二维前缀和则是把"左右"推广到"上下左右"的容斥。

## 自测清单

- [ ] 能写出二维前缀和的递推式并解释每一项的来源。
- [ ] 能徒手对 5×5 示例的某个矩形套用容斥公式得到结果。
- [ ] 能解释为什么前缀数组要开 `(m+1)×(n+1)`。
- [ ] 能说出构造后修改原矩阵为什么不应影响结果。
- [ ] 能比较前缀和与逐格累加的查询复杂度，并说明查询次数多时的差别。

## 参考资料

- [LeetCode 304. 二维区域和检索 - 矩阵不可变](https://leetcode.cn/problems/range-sum-query-2d-immutable/)
