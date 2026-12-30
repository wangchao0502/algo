package lc0236

import (
	"strconv"
	"testing"
)

// levelTree 按力扣层序数组构造一棵全新的树，nil 表示空节点。
func levelTree(values []any) *TreeNode {
	if len(values) == 0 || values[0] == nil {
		return nil
	}
	root := &TreeNode{Val: values[0].(int)}
	queue := []*TreeNode{root}
	i := 1
	for i < len(values) && len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if i < len(values) {
			if v, ok := values[i].(int); ok {
				node.Left = &TreeNode{Val: v}
				queue = append(queue, node.Left)
			}
			i++
		}
		if i < len(values) {
			if v, ok := values[i].(int); ok {
				node.Right = &TreeNode{Val: v}
				queue = append(queue, node.Right)
			}
			i++
		}
	}
	return root
}

// findNode 返回树中值为 val 的节点，测试数据保证值唯一。
func findNode(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Val == val {
		return root
	}
	if node := findNode(root.Left, val); node != nil {
		return node
	}
	return findNode(root.Right, val)
}

func TestLowestCommonAncestor(t *testing.T) {
	official := []any{3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4}
	tests := []struct {
		name   string
		values []any
		p, q   int
		want   int
	}{
		{name: "官方示例跨左右子树", values: official, p: 5, q: 1, want: 3},
		{name: "父节点自身是LCA", values: official, p: 5, q: 4, want: 5},
		{name: "左子树内部分叉", values: official, p: 7, q: 4, want: 2},
		{name: "同一条链上父节点是LCA", values: official, p: 5, q: 6, want: 5},
		{name: "根节点是LCA", values: official, p: 3, q: 4, want: 3},
		{name: "根节点本身是目标节点", values: official, p: 3, q: 8, want: 3},
		{name: "两个目标相同", values: official, p: 7, q: 7, want: 7},
		{name: "右子树内部分叉", values: official, p: 0, q: 8, want: 1},
		{name: "左子树中的兄弟节点", values: official, p: 6, q: 2, want: 5},
		{name: "左斜树", values: []any{1, 2, nil, 3}, p: 2, q: 3, want: 2},
		{name: "右斜树", values: []any{1, nil, 2, nil, 3}, p: 1, q: 3, want: 1},
		{name: "满二叉树跨左右", values: []any{1, 2, 3, 4, 5, 6, 7}, p: 4, q: 6, want: 1},
		{name: "满二叉树同子树", values: []any{1, 2, 3, 4, 5, 6, 7}, p: 4, q: 5, want: 2},
		{name: "目标节点之一是叶子", values: []any{1, 2, 3, 4, 5, 6, 7}, p: 7, q: 5, want: 1},
	}
	algorithms := []struct {
		name string
		fn   func(*TreeNode, *TreeNode, *TreeNode) *TreeNode
	}{
		{name: "后序递归", fn: lowestCommonAncestor},
		{name: "父节点哈希回溯", fn: lowestCommonAncestorWithParent},
	}
	for _, tc := range tests {
		for _, algo := range algorithms {
			t.Run(tc.name+"/"+algo.name, func(t *testing.T) {
				root := levelTree(tc.values)
				p := findNode(root, tc.p)
				q := findNode(root, tc.q)
				if p == nil || q == nil {
					t.Fatalf("测试数据错误：树 %v 中找不到 p=%d 或 q=%d", tc.values, tc.p, tc.q)
				}
				got := algo.fn(root, p, q)
				want := findNode(root, tc.want)
				if got != want {
					gotVal := "nil"
					if got != nil {
						gotVal = strconv.Itoa(got.Val)
					}
					t.Fatalf("lowestCommonAncestor(p=%d, q=%d) = %s, want %d", tc.p, tc.q, gotVal, tc.want)
				}
			})
		}
	}
}
