package lc0098

// TreeNode 是二叉树节点，字段与力扣模板保持一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// isValidBST 自顶向下传递开区间 (low, high)。
// low 为 nil 表示没有下界，high 为 nil 表示没有上界，从而避免整数哨兵溢出。
func isValidBST(root *TreeNode) bool {
	var valid func(node *TreeNode, low, high *int) bool
	valid = func(node *TreeNode, low, high *int) bool {
		if node == nil {
			return true
		}
		if low != nil && node.Val <= *low {
			return false
		}
		if high != nil && node.Val >= *high {
			return false
		}
		// 左子树的值必须小于当前节点，右子树的值必须大于当前节点。
		return valid(node.Left, low, &node.Val) && valid(node.Right, &node.Val, high)
	}
	return valid(root, nil, nil)
}

// isValidBSTInorder 利用性质：二叉搜索树的中序遍历序列严格递增。
func isValidBSTInorder(root *TreeNode) bool {
	stack := []*TreeNode{}
	cur := root
	var prev int
	hasPrev := false
	for cur != nil || len(stack) > 0 {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if hasPrev && cur.Val <= prev {
			return false
		}
		prev = cur.Val
		hasPrev = true
		cur = cur.Right
	}
	return true
}
