package lc0105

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

func TestBuildTree(t *testing.T) {
	tests := []struct {
		name     string
		preorder []int
		inorder  []int
		want     []any
	}{
		{name: "空树", preorder: []int{}, inorder: []int{}, want: nil},
		{name: "单节点", preorder: []int{1}, inorder: []int{1}, want: []any{1}},
		{name: "官方示例", preorder: []int{3, 9, 20, 15, 7}, inorder: []int{9, 3, 15, 20, 7}, want: []any{3, 9, 20, nil, nil, 15, 7}},
		{name: "三节点", preorder: []int{1, 2, 3}, inorder: []int{2, 1, 3}, want: []any{1, 2, 3}},
		{name: "左斜", preorder: []int{1, 2, 3}, inorder: []int{3, 2, 1}, want: []any{1, 2, nil, 3}},
		{name: "右斜", preorder: []int{1, 2, 3}, inorder: []int{1, 2, 3}, want: []any{1, nil, 2, nil, 3}},
		{name: "满二叉树", preorder: []int{1, 2, 4, 5, 3, 6, 7}, inorder: []int{4, 2, 5, 1, 6, 3, 7}, want: []any{1, 2, 3, 4, 5, 6, 7}},
		{name: "不平衡树", preorder: []int{5, 3, 2, 4, 7, 6, 8}, inorder: []int{2, 3, 4, 5, 6, 7, 8}, want: []any{5, 3, 7, 2, 4, 6, 8}},
		{name: "含负值", preorder: []int{-1, -2, 0}, inorder: []int{-2, -1, 0}, want: []any{-1, -2, 0}},
		{name: "只有右孩子的单边链", preorder: []int{1, 2, 3, 4}, inorder: []int{1, 2, 3, 4}, want: []any{1, nil, 2, nil, 3, nil, 4}},
	}
	algorithms := []struct {
		name string
		fn   func([]int, []int) *TreeNode
	}{
		{name: "哈希索引", fn: buildTree},
		{name: "切片扫描", fn: buildTreeBySlices},
	}
	for _, tc := range tests {
		for _, algo := range algorithms {
			t.Run(tc.name+"/"+algo.name, func(t *testing.T) {
				got := algo.fn(tc.preorder, tc.inorder)
				want := levelTree(tc.want)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("buildTree(preorder=%v, inorder=%v) 与实际树不一致", tc.preorder, tc.inorder)
				}
			})
		}
	}
}
