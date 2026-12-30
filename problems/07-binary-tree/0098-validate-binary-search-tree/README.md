# 98. 验证二叉搜索树

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、深度优先搜索、二叉搜索树 |
| 建议用时 | 25 分钟 |
| 力扣原题 | [98. Validate Binary Search Tree](https://leetcode.cn/problems/validate-binary-search-tree/) |

## 题目描述（意译）

给出一棵二叉树的根节点 `root`，判断它是否是一棵二叉搜索树。二叉搜索树要求：任意节点的左子树中所有节点的值都严格小于该节点的值，右子树中所有节点的值都严格大于该节点的值，并且左右子树也各自是二叉搜索树。

示例 1：`root = [2, 1, 3]`，返回 `true`。

示例 2：`root = [5, 1, 4, null, null, 3, 6]`，返回 `false`。4 虽然是 5 的右孩子，但 3 位于 5 的右子树中却小于 5。

关键约束：节点数在 `[1, 10^4]` 之间，节点值为 32 位有符号整数（`[-2^31, 2^31 - 1]`）。空树在本题约定下视为合法的二叉搜索树，本地测试也覆盖了这一边界。

## 算法知识

- 二叉搜索树的两种等价刻画：① 每个节点的值都落在祖先传下来的开区间内；② 中序遍历序列严格递增。
- 自顶向下的递归：把值域信息作为参数传递下去。
- 中序遍历的迭代实现：用栈模拟递归，用前驱值检查递增性。

## 解题思路

**为什么不能只比较父子节点？** 如果把条件误读成“左孩子小于父、右孩子大于父”，就会放过反例 `[5, 1, 4, null, null, 3, 6]`：每对父子都满足局部大小关系，但 3 在 5 的右子树中，不满足“右子树所有节点都大于 5”。必须把祖先的限制一路传下去。

**刻画①：上下界。** 根节点的合法区间是全体整数；进入 `node` 的左子树时，上界收紧为 `node.Val`；进入右子树时，下界收紧为 `node.Val`；另一侧边界保持祖先传来的值。用两个 `*int` 表示边界，`nil` 表示无界，这样不必担心整数哨兵和溢出。

**刻画②：中序有序。** 中序遍历按“左、根、右”访问，如果树是 BST，这个序列必然严格递增；反过来，如果中序序列严格递增，那么任意节点的左子树节点都在它之前（更小），右子树节点都在它之后（更大），所以它就是 BST。因此一遍中序遍历配合前驱值即可判定。

正确性依据：刻画①对节点做归纳——每个子树的所有节点都必须落在传下来的区间里；刻画②由中序访问顺序直接得到。

## 解法一：上下界递归 isValidBST

```go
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
```

- 时间复杂度：O(n)，每个节点检查一次。
- 空间复杂度：O(h)，递归栈深度，最坏 O(n)。
- 正确性：函数语义是“以 `node` 为根的子树中所有值都在开区间 `(low, high)` 内”。空树满足；当前值满足后，左子树继承 `(low, node.Val)`，右子树继承 `(node.Val, high)`，归纳即可。

## 解法二：中序迭代 isValidBSTInorder

```go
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
```

- 时间复杂度：O(n)，每个节点访问一次，发现逆序可以提前返回。
- 空间复杂度：O(h)，显式栈大小，最坏 O(n)。
- 正确性：中序访问顺序是左、根、右。BST 中左子树全部小于根、右子树全部大于根，因此序列严格递增；反之严格递增的序列保证每个节点大于其左子树所有节点、小于其右子树所有节点，满足定义。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 上下界递归 | O(n) | O(h)，最坏 O(n) | 低 | 首选；自顶向下传递约束的思路可迁移到其他区间判定 |
| 中序迭代 | O(n) | O(h)，最坏 O(n) | 中 | 练习栈与遍历；在 BST 上做其他有序操作时可复用 |

## 易错点与边界

- 只比较父子节点：反例 `[5, 1, 4, null, null, 3, 6]` 的每对父子都合法，但整体不是 BST。必须携带祖先的上下界，或者利用中序严格递增。
- 忽略相等值：BST 要求严格小于/大于，`node.Val <= low` 或 `cur.Val <= prev` 都要立即判为非法；`[2, 2, 3]`、`[2, 1, 2]` 都应返回 false。
- 哨兵选取不当：若用 `math.MinInt`/`math.MaxInt` 作为初始边界，节点值恰好等于哨兵时会被误判。用 `nil` 指针、`hasLow/hasHigh` 标记，或更宽的类型都可以避免。
- 更新边界时只改当前使用的那一侧：左子树是 `(low, node.Val)`，右子树是 `(node.Val, high)`；漏继承祖先边界会把远处的非法节点放过。
- 中序迭代忘记“是否存在前驱”的标记：直接把 `prev` 初始化为 0，会让以负数开头的合法树被误判。
- 把空节点当作非法：空树/空孩子应返回 true；叶子节点只需要通过自身区间的检查。

## 同型变体

- [94. 二叉树的中序遍历](../0094-binary-tree-inorder-traversal/README.md)：条件改为输出完整中序序列。本题解法二是它的“边遍历边判定”变体：去掉结果数组、加上前驱比较即可迁移。
- [105. 从前序与中序遍历序列构造二叉树](../0105-construct-binary-tree-from-preorder-and-inorder-traversal/README.md)：条件改为用遍历序列还原树。两题都依赖“中序把树分成左右两段”的结构；本题只检查有序性，105 还要用下标计算左右区间。
- [230. 二叉搜索树中第 K 小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-bst/)：条件改为在 BST 上找第 k 小的元素。复用本题的中序迭代框架，用计数器数到第 k 个就返回，不必遍历整棵树。

## 自测清单

- [ ] 能举出“父子局部合法但整体非法”的反例，并说明是哪条约束被违反。
- [ ] 能手写上下界递归，说明 `low`、`high` 在左右子树中如何更新。
- [ ] 能解释为什么“中序严格递增”与 BST 的定义互相等价。
- [ ] 能处理重复值、int32 边界值、空树与单节点。
- [ ] 能说出两种解法的时间与空间复杂度，并解释为什么空间是 O(h) 而不是 O(1)。

## 参考资料

- [力扣 98. 验证二叉搜索树](https://leetcode.cn/problems/validate-binary-search-tree/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
