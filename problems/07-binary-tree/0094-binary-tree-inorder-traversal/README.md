# 94. 二叉树的中序遍历

| 项目 | 内容 |
| --- | --- |
| 难度 | 简单 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、深度优先搜索、栈、二叉树 |
| 建议用时 | 20 分钟 |
| 力扣原题 | [94. Binary Tree Inorder Traversal](https://leetcode.cn/problems/binary-tree-inorder-traversal/) |

## 题目描述（意译）

给出一棵二叉树的根节点 `root`，按中序遍历的顺序输出所有节点的值：对每个节点，先完整访问左子树，再访问节点本身，最后完整访问右子树。

示例 1：`root = [1, null, 2, 3]`，其中 2 是 1 的右孩子、3 是 2 的左孩子，输出 `[1, 3, 2]`。

示例 2：`root = [1, 2, 3, 4, 5, null, 6]`，输出 `[4, 2, 5, 1, 3, 6]`。

关键约束：节点数在 `[0, 100]` 之间，节点值在 `[-100, 100]` 之间；进阶要求用迭代方式完成。层序表示中的 `null` 只表示缺失的孩子，不会出现在遍历结果里。

## 算法知识

- 二叉树深度优先遍历的三种顺序：前序（根-左-右）、中序（左-根-右）、后序（左-右-根）。
- 递归的本质是使用语言调用栈；把递归改写成迭代，就是自己维护这个栈。
- Morris 线索化：利用叶子节点空闲的右指针，临时指向中序后继；访问完后恢复，从而把额外空间降到 O(1)。
- 中序遍历有一条重要性质：如果树是二叉搜索树，它的中序序列严格递增（见 98 题）。

## 解题思路

中序遍历的递归定义最直接：`inorder(node) = inorder(node.Left) + [node.Val] + inorder(node.Right)`，空树返回空序列。这个定义同时给出了正确性依据。

迭代版本要模拟“递归进行到一半”时调用栈里保存的内容。从当前节点出发一路向左压栈；没有左孩子可走时弹出栈顶并访问，然后转向它的右子树；右子树处理完后继续弹出更早的祖先。循环条件必须是 `cur != nil || len(stack) > 0`，两者缺一都会漏掉节点。

Morris 版本不需要栈：若当前节点有左子树，就找左子树的最右节点，把它的右指针临时指向当前节点（线索），然后进入左子树。第二次回到当前节点时线索已经存在，说明左子树访问完，此时恢复指针、输出当前节点、进入右子树。每个节点至多被访问有限次，因此仍是线性时间。

## 解法一：递归中序遍历

```go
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
```

- 时间复杂度：O(n)，每个节点恰好访问一次。
- 空间复杂度：O(h)，h 为树高；最坏 O(n)（退化成链），平衡树为 O(log n)。
- 正确性：递归严格按照“左子树 → 根 → 右子树”的次序拼接结果，对节点数归纳即可证明。

## 解法二：显式栈迭代中序遍历

```go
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
```

- 时间复杂度：O(n)，每个节点入栈、出栈各一次。
- 空间复杂度：O(h)，最坏 O(n)。
- 正确性：栈中保存的是“左子树还没访问完”的祖先链。每次弹栈的节点，其左子树已经访问完且自身尚未访问，这正是中序顺序。

## 解法三：Morris 线索化

```go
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
```

- 时间复杂度：O(n)。每条树边最多被走两遍，寻找前驱的总开销是线性的。
- 空间复杂度：O(1)（不计输出数组）。只使用了若干指针，并在结束时恢复树结构。
- 正确性：线索指向当前节点，等价于告诉遍历器“左子树结束后回到谁”；恢复指针保证不改变原树，所以每个节点恰好输出一次。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 递归 | O(n) | O(h)，最坏 O(n) | 低 | 面试优先写，代码短、意图清楚 |
| 显式栈 | O(n) | O(h)，最坏 O(n) | 中 | 面试官要求迭代；可扩展为前序/后序迭代 |
| Morris | O(n) | O(1) | 高 | 追求常数空间、理解线索化；会临时改写指针 |

## 易错点与边界

- 空树必须返回空切片。本实现统一返回 `[]int{}` 而不是 `nil`，本地测试用 `reflect.DeepEqual` 比较时两者不同，所以要在实现和测试中固定这个约定。
- 递归时访问语句的位置决定遍历顺序：放在两次递归之间才是中序，放在前面会变成前序，放在后面会变成后序。
- 迭代版内层要“一路向左”压栈；外层条件漏写 `cur != nil` 或 `len(stack) > 0`，会在空树或只有右子树的场景提前结束。
- Morris 版第二次到达节点时，必须先把 `predecessor.Right` 恢复为 `nil`，再输出并右移；忘记恢复会让遍历陷入死循环或破坏树。
- 节点值重复不影响中序遍历结果；但若把本函数的结果拿去做 BST 判定，必须检查严格递增，不能只检查非递减。

## 同型变体

- [98. 验证二叉搜索树](../0098-validate-binary-search-tree/README.md)：条件改为判断树是否为二叉搜索树。把本题的中序遍历改成“边遍历边比较当前值是否严格大于前驱”，无需保存整个序列，空间从 O(n) 输出降到 O(h)。
- [105. 从前序与中序遍历序列构造二叉树](../0105-construct-binary-tree-from-preorder-and-inorder-traversal/README.md)：条件改为给出前序与中序序列并还原树。中序序列在这里用于划分左右子树；先能写出中序序列，才容易理解“根在中序中的位置决定左右子树大小”。
- [230. 二叉搜索树中第 K 小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-bst/)：条件改为在二叉搜索树上找第 k 小的值。BST 的中序序列有序，复用这里的中序迭代框架，数到第 k 个节点即可提前返回。

## 自测清单

- [ ] 能默写递归版，并解释为什么访问语句要放在两次递归之间。
- [ ] 能独立写出显式栈版本，说清 `cur` 与 `stack` 各自保存什么。
- [ ] 能画出 Morris 遍历中 `predecessor.Right` 从 `nil` 变成线索再恢复的过程。
- [ ] 能手工推演空树、单节点、左斜树、右斜树、不完全树的输出。
- [ ] 能说出三种写法的时间与空间复杂度，并解释 Morris 的 O(1) 为什么不计输出数组。

## 参考资料

- [力扣 94. 二叉树的中序遍历](https://leetcode.cn/problems/binary-tree-inorder-traversal/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
