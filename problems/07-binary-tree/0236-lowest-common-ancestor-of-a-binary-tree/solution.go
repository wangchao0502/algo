package lc0236

// TreeNode 是二叉树节点，字段与力扣模板保持一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// lowestCommonAncestor 后序遍历：在子树中找到 p 或 q 就向上返回，
// 若左右子树分别返回了非空结果，当前节点就是最近公共祖先。
func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || root == p || root == q {
		return root
	}
	left := lowestCommonAncestor(root.Left, p, q)
	right := lowestCommonAncestor(root.Right, p, q)
	if left != nil && right != nil {
		return root
	}
	if left != nil {
		return left
	}
	return right
}

// lowestCommonAncestorWithParent 先记录每个节点的父节点，
// 再沿着 p 的祖先链打标记，最后从 q 向上找第一个被标记的节点。
func lowestCommonAncestorWithParent(root, p, q *TreeNode) *TreeNode {
	if root == nil || p == nil || q == nil {
		return nil
	}
	parent := make(map[*TreeNode]*TreeNode)
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.Left != nil {
			parent[node.Left] = node
			stack = append(stack, node.Left)
		}
		if node.Right != nil {
			parent[node.Right] = node
			stack = append(stack, node.Right)
		}
	}
	ancestors := make(map[*TreeNode]bool)
	for cur := p; cur != nil; cur = parent[cur] {
		ancestors[cur] = true
	}
	for cur := q; cur != nil; cur = parent[cur] {
		if ancestors[cur] {
			return cur
		}
	}
	return nil
}
