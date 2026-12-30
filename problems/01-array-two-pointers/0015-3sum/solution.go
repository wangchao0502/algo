// Package lc0015 提供三数之和的多种实现。
package lc0015

import "sort"

// threeSum 排序 + 对撞双指针：固定一个元素后，在有序后缀中找两数之和等于 -a[i]。
// 先复制输入再排序，避免修改调用方切片。排序让相同值相邻，便于三元组去重。
func threeSum(nums []int) [][]int {
	a := append([]int(nil), nums...)
	sort.Ints(a)
	result := [][]int{}
	n := len(a)
	for i := 0; i < n-2; i++ {
		if i > 0 && a[i] == a[i-1] {
			// 跳过重复的固定值，避免产生重复三元组。
			continue
		}
		if a[i] > 0 {
			// 数组已升序，后面任意三数之和都大于 0。
			break
		}
		left, right := i+1, n-1
		for left < right {
			sum := a[i] + a[left] + a[right]
			switch {
			case sum < 0:
				left++
			case sum > 0:
				right--
			default:
				result = append(result, []int{a[i], a[left], a[right]})
				// 命中后跳过左右两侧的重复值，再同时收缩。
				for left < right && a[left] == a[left+1] {
					left++
				}
				for left < right && a[right] == a[right-1] {
					right--
				}
				left++
				right--
			}
		}
	}
	return result
}

// threeSumHash 固定第一个数后，用哈希集合在剩余后缀中查找两数之和。
// 用有序三元组作为集合键去重，因此不要求输入有序，也不会修改输入。
func threeSumHash(nums []int) [][]int {
	n := len(nums)
	found := make(map[[3]int]struct{})
	for i := 0; i < n-2; i++ {
		seen := make(map[int]struct{}, n-i-1)
		for j := i + 1; j < n; j++ {
			need := -nums[i] - nums[j]
			if _, ok := seen[need]; ok {
				triple := [3]int{nums[i], nums[j], need}
				sortTriple(&triple)
				found[triple] = struct{}{}
			}
			seen[nums[j]] = struct{}{}
		}
	}
	result := make([][]int, 0, len(found))
	for triple := range found {
		result = append(result, []int{triple[0], triple[1], triple[2]})
	}
	return result
}

// sortTriple 用三次比较交换对三个整数排序。
func sortTriple(t *[3]int) {
	if t[0] > t[1] {
		t[0], t[1] = t[1], t[0]
	}
	if t[1] > t[2] {
		t[1], t[2] = t[2], t[1]
	}
	if t[0] > t[1] {
		t[0], t[1] = t[1], t[0]
	}
}
