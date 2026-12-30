package lc0094

// TreeNode 是二叉树节点，字段与力扣模板保持一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// inorderTraversal 用递归实现中序遍历：左子树、当前节点、右子树。
func inorderTraversal(root *TreeNode) []int {
	res := []int{}
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		dfs(node.Left)
		res = append(res, node.Val)
		dfs(node.Right)
	}
	dfs(root)
	return res
}

// inorderTraversalIterative 用显式栈模拟递归，栈中保存尚未访问的祖先。
func inorderTraversalIterative(root *TreeNode) []int {
	res := []int{}
	stack := []*TreeNode{}
	cur := root
	for cur != nil || len(stack) > 0 {
		// 一路向左，把路径上的节点压栈。
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		// 弹出栈顶，它就是当前最左侧尚未访问的节点。
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		res = append(res, cur.Val)
		cur = cur.Right
	}
	return res
}

// inorderTraversalMorris 利用 Morris 线索化，在 O(1) 额外空间内完成中序遍历。
// 它会临时改写叶子节点的 Right 指针，遍历结束前全部恢复。
func inorderTraversalMorris(root *TreeNode) []int {
	res := []int{}
	cur := root
	for cur != nil {
		if cur.Left == nil {
			res = append(res, cur.Val)
			cur = cur.Right
			continue
		}
		// 找到左子树的最右节点，把 cur 临时挂到它的右指针上作为线索。
		predecessor := cur.Left
		for predecessor.Right != nil && predecessor.Right != cur {
			predecessor = predecessor.Right
		}
		if predecessor.Right == nil {
			predecessor.Right = cur
			cur = cur.Left
			continue
		}
		// 线索已经用过，说明左子树访问完毕：恢复指针，再访问当前节点。
		predecessor.Right = nil
		res = append(res, cur.Val)
		cur = cur.Right
	}
	return res
}
