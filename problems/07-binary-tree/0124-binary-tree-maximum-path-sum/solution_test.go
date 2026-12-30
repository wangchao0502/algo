package lc0124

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

func TestMaxPathSum(t *testing.T) {
	tests := []struct {
		name   string
		values []any
		want   int
	}{
		{name: "空树约定返回0", values: nil, want: 0},
		{name: "单节点负数", values: []any{-3}, want: -3},
		{name: "单节点零", values: []any{0}, want: 0},
		{name: "官方示例一", values: []any{1, 2, 3}, want: 6},
		{name: "官方示例二", values: []any{-10, 9, 20, nil, nil, 15, 7}, want: 42},
		{name: "全部为负", values: []any{-3, -4, -5}, want: -3},
		{name: "两个负节点", values: []any{-2, -1}, want: -1},
		{name: "路径不经过根", values: []any{1, 2, 3, 4, 5}, want: 11},
		{name: "零值树", values: []any{0, 0, 0}, want: 0},
		{name: "根为负需舍弃一侧", values: []any{-5, 2, 3}, want: 3},
		{name: "负贡献被舍弃", values: []any{2, -1}, want: 2},
		{name: "右斜正数", values: []any{1, nil, 2, nil, 3}, want: 6},
		{name: "左斜全负", values: []any{-1, -2, nil, -3}, want: -1},
		{name: "两侧都能贡献但只取较大一侧向上", values: []any{2, 1, 3}, want: 6},
		{name: "深层路径优于经过根", values: []any{-100, 2, 3, 1, 1, nil, nil, 100}, want: 104},
	}
	algorithms := []struct {
		name string
		fn   func(*TreeNode) int
	}{
		{name: "后序递归", fn: maxPathSum},
		{name: "显式栈后序", fn: maxPathSumIterative},
	}
	for _, tc := range tests {
		for _, algo := range algorithms {
			t.Run(tc.name+"/"+algo.name, func(t *testing.T) {
				got := algo.fn(levelTree(tc.values))
				if got != tc.want {
					t.Fatalf("maxPathSum(%v) = %d, want %d", tc.values, got, tc.want)
				}
			})
		}
	}
}
