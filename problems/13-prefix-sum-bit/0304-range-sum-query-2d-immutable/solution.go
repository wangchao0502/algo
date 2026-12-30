// LeetCode 304. 二维区域和检索 - 矩阵不可变
package lc0304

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
