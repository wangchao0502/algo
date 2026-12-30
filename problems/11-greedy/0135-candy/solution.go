package lc0135

// candy 两次扫描：先从左边满足“比左邻分数高”的约束，再从右边补上“比右邻分数高”的约束。
// 每个孩子至少 1 颗，取两次扫描结果的最大值即可同时满足两侧。
func candy(ratings []int) int {
	n := len(ratings)
	if n == 0 {
		return 0
	}
	left := make([]int, n)
	for i := range left {
		left[i] = 1
	}
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			left[i] = left[i-1] + 1
		}
	}
	total := 0
	right := 1
	for i := n - 1; i >= 0; i-- {
		if i < n-1 && ratings[i] > ratings[i+1] {
			right++
		} else {
			right = 1
		}
		total += max(left[i], right)
	}
	return total
}

// candyByRuns 只用常数额外空间：把序列看成由“上升段 + 下降段”组成的山峰。
// 每座山从谷底（1 颗）出发，上升段形成等差 1,2,...，下降段需要从右往左递推；
// 若下降段比上升段长，峰值还要再补 down-up 颗，最后对相邻山峰共享的谷底去重。
func candyByRuns(ratings []int) int {
	n := len(ratings)
	if n == 0 {
		return 0
	}
	total := 0
	i := 0
	sharedValley := false // 当前起点是否已在上一座山的下降段中计入
	for i < n {
		up, down := 0, 0
		for i+1 < n && ratings[i] < ratings[i+1] {
			up++
			i++
		}
		for i+1 < n && ratings[i] > ratings[i+1] {
			down++
			i++
		}
		// 谷底 1 + 上升段 2..up+1 + 下降段 down..1，再补峰值不足的部分。
		add := (up+1)*(up+2)/2 + down*(down+1)/2
		if down > up {
			add += down - up
		}
		if sharedValley {
			add-- // 谷底已经算过一次 1 颗
		}
		total += add
		sharedValley = false
		if i+1 < n && ratings[i] == ratings[i+1] {
			i++ // 相等处无需约束，下一段从新节点重新开始计 1 颗
			continue
		} else if i+1 < n {
			// 此时 ratings[i] < ratings[i+1]，i 是下一座山的谷底，
			// 它已在本轮下降段中计过 1 颗，下一轮不能再重复计入。
			sharedValley = true
			continue
		}
		// i == n-1 且已经在本次迭代中计数，结束。
		break
	}
	return total
}
