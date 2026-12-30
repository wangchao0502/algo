// LeetCode 303. 区域和检索 - 数组不可变
package lc0303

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
