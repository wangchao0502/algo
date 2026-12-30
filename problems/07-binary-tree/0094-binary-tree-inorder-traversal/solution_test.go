package lc0094

import (
	"reflect"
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

func TestInorderTraversal(t *testing.T) {
	tests := []struct {
		name   string
		values []any
		want   []int
	}{
		{name: "空树", values: nil, want: []int{}},
		{name: "单节点", values: []any{7}, want: []int{7}},
		{name: "右斜树", values: []any{1, nil, 2, nil, 3}, want: []int{1, 2, 3}},
		{name: "左斜树", values: []any{3, 2, nil, 1}, want: []int{1, 2, 3}},
		{name: "只有左孩子的链", values: []any{2, 1, nil, 0}, want: []int{0, 1, 2}},
		{name: "根节点无左孩子", values: []any{1, nil, 2, 3}, want: []int{1, 3, 2}},
		{name: "完全二叉树", values: []any{1, 2, 3, 4, 5, 6, 7}, want: []int{4, 2, 5, 1, 6, 3, 7}},
		{name: "不完全二叉树", values: []any{1, 2, 3, 4, 5, nil, 6}, want: []int{4, 2, 5, 1, 3, 6}},
		{name: "重复值", values: []any{1, 1, 1}, want: []int{1, 1, 1}},
	}
	algorithms := []struct {
		name string
		fn   func(*TreeNode) []int
	}{
		{name: "递归", fn: inorderTraversal},
		{name: "显式栈", fn: inorderTraversalIterative},
		{name: "Morris", fn: inorderTraversalMorris},
	}
	for _, tc := range tests {
		for _, algo := range algorithms {
			t.Run(tc.name+"/"+algo.name, func(t *testing.T) {
				got := algo.fn(levelTree(tc.values))
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("inorder(%v) = %v, want %v", tc.values, got, tc.want)
				}
			})
		}
	}
}
