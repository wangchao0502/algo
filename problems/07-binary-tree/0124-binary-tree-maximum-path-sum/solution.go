package lc0124

// TreeNode 是二叉树节点，字段与力扣模板保持一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// maxPathSum 后序遍历：walk 返回以 node 为起点向下的最大贡献（负数则舍弃），
// 同时用 best 记录以每个节点为最高点、连接左右两侧的路径和。
func maxPathSum(root *TreeNode) int {
	if root == nil {
		return 0
	}
	// 路径至少要包含一个节点，答案可能是负数，不能把初值设为 0。
	best := root.Val
	var walk func(node *TreeNode) int
	walk = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		left := walk(node.Left)
		right := walk(node.Right)
		if left < 0 {
			left = 0
		}
		if right < 0 {
			right = 0
		}
		// 当前节点作为路径最高点，可以同时连接左右两个孩子。
		if candidate := node.Val + left + right; candidate > best {
			best = candidate
		}
		// 向上返回时只能选一侧，否则路径会在父节点处分叉。
		gain := node.Val + left
		if right > left {
			gain = node.Val + right
		}
		if gain < 0 {
			return 0
		}
		return gain
	}
	walk(root)
	return best
}

// maxPathSumIterative 用显式栈得到后序处理顺序，并用 map 记录每个节点的最大贡献。
func maxPathSumIterative(root *TreeNode) int {
	if root == nil {
		return 0
	}
	// 先收集一种“根-右-左”的遍历顺序，再倒序处理，保证孩子先于父亲。
	order := []*TreeNode{}
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		order = append(order, node)
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
	}
	gain := make(map[*TreeNode]int, len(order))
	best := root.Val
	for i := len(order) - 1; i >= 0; i-- {
		node := order[i]
		// 未计算的空节点取 map 的零值 0，恰好符合“负贡献舍弃”的语义。
		left := gain[node.Left]
		right := gain[node.Right]
		if candidate := node.Val + left + right; candidate > best {
			best = candidate
		}
		g := node.Val + left
		if right > left {
			g = node.Val + right
		}
		if g < 0 {
			g = 0
		}
		gain[node] = g
	}
	return best
}
