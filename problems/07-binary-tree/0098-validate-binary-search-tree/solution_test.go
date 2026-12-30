package lc0098

import "testing"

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

func TestIsValidBST(t *testing.T) {
	tests := []struct {
		name   string
		values []any
		want   bool
	}{
		{name: "空树", values: nil, want: true},
		{name: "单节点", values: []any{1}, want: true},
		{name: "两节点有序", values: []any{2, 1}, want: true},
		{name: "两节点逆序", values: []any{1, 2}, want: false},
		{name: "基本合法", values: []any{2, 1, 3}, want: true},
		{name: "完全合法", values: []any{4, 2, 6, 1, 3, 5, 7}, want: true},
		{name: "父子局部合法但右子树越界", values: []any{5, 1, 4, nil, nil, 3, 6}, want: false},
		{name: "父子局部合法但右子树深处越界", values: []any{10, 5, 15, nil, nil, 6, 20}, want: false},
		{name: "父子局部合法但左子树越界", values: []any{10, 5, 15, 3, 12, nil, 20}, want: false},
		{name: "后继节点夹在父节点值域内", values: []any{3, 1, 5, nil, 2, 4, 6}, want: true},
		{name: "左子树重复值", values: []any{2, 2, 3}, want: false},
		{name: "右子树重复值", values: []any{2, 1, 2}, want: false},
		{name: "左孩子与根重复", values: []any{5, 5, nil}, want: false},
		{name: "右斜合法", values: []any{1, nil, 2, nil, 3}, want: true},
		{name: "右子树中出现更小值", values: []any{3, nil, 4, 2}, want: false},
		{name: "左斜合法", values: []any{3, 2, nil, 1}, want: true},
		{name: "左斜非法", values: []any{1, 2, nil, 3}, want: false},
		{name: "int32边界合法", values: []any{-2147483648, nil, 2147483647}, want: true},
	}
	algorithms := []struct {
		name string
		fn   func(*TreeNode) bool
	}{
		{name: "上下界递归", fn: isValidBST},
		{name: "中序迭代", fn: isValidBSTInorder},
	}
	for _, tc := range tests {
		for _, algo := range algorithms {
			t.Run(tc.name+"/"+algo.name, func(t *testing.T) {
				got := algo.fn(levelTree(tc.values))
				if got != tc.want {
					t.Fatalf("isValidBST(%v) = %v, want %v", tc.values, got, tc.want)
				}
			})
		}
	}
}
