package lc0105

// TreeNode 是二叉树节点，字段与力扣模板保持一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// buildTree 用哈希表记录每个值在中序序列中的下标，把定位根节点的开销降到 O(1)。
// 题目保证节点的值互不相同，且两个序列一定对应同一棵二叉树。
func buildTree(preorder []int, inorder []int) *TreeNode {
	index := make(map[int]int, len(inorder))
	for i, v := range inorder {
		index[v] = i
	}
	var build func(preL, preR, inL, inR int) *TreeNode
	build = func(preL, preR, inL, inR int) *TreeNode {
		if preL > preR {
			return nil
		}
		rootVal := preorder[preL]
		root := &TreeNode{Val: rootVal}
		mid := index[rootVal]
		leftSize := mid - inL
		// 前序中根之后连续 leftSize 个元素属于左子树，其余属于右子树。
		root.Left = build(preL+1, preL+leftSize, inL, mid-1)
		root.Right = build(preL+leftSize+1, preR, mid+1, inR)
		return root
	}
	return build(0, len(preorder)-1, 0, len(inorder)-1)
}

// buildTreeBySlices 用切片传入子树区间，每次线性扫描中序序列定位根节点。
// 不需要哈希表，但最坏时间复杂度为 O(n^2)。
func buildTreeBySlices(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}
	rootVal := preorder[0]
	mid := 0
	for mid < len(inorder) && inorder[mid] != rootVal {
		mid++
	}
	if mid == len(inorder) {
		// 两个序列不匹配时返回 nil；合法输入不会走到这里。
		return nil
	}
	root := &TreeNode{Val: rootVal}
	root.Left = buildTreeBySlices(preorder[1:1+mid], inorder[:mid])
	root.Right = buildTreeBySlices(preorder[1+mid:], inorder[mid+1:])
	return root
}
