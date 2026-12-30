// LeetCode 136. 只出现一次的数字
package lc0136

// singleNumber 把所有元素异或起来。出现两次的数会两两抵消，
// 留下的就是只出现一次的数。时间 O(n)，额外空间 O(1)。
func singleNumber(nums []int) int {
	result := 0
	for _, num := range nums {
		result ^= num
	}
	return result
}

// singleNumberHash 用集合记录当前出现奇数次的元素：
// 第一次遇到就加入，第二次遇到就删除。时间 O(n)，空间 O(n)。
func singleNumberHash(nums []int) int {
	odd := make(map[int]bool)
	for _, num := range nums {
		if odd[num] {
			delete(odd, num)
		} else {
			odd[num] = true
		}
	}
	for num := range odd {
		return num
	}
	return 0 // 题目保证恰好有一个只出现一次的数，正常不会走到这里。
}
