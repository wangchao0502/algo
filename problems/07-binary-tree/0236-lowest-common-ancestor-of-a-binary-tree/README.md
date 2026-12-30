# 236. 二叉树的最近公共祖先

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、深度优先搜索、二叉树 |
| 建议用时 | 30 分钟 |
| 力扣原题 | [236. Lowest Common Ancestor of a Binary Tree](https://leetcode.cn/problems/lowest-common-ancestor-of-a-binary-tree/) |

## 题目描述（意译）

给出一棵二叉树的根节点 `root`，以及树中两个节点 `p` 和 `q`（参数是节点引用，不是数值）。返回 `p` 和 `q` 的最近公共祖先：在树中同时是 `p`、`q` 祖先的节点里，深度最大的那个。按定义，一个节点也可以是其自身的祖先。

示例 1：`root = [3, 5, 1, 6, 2, 0, 8, null, null, 7, 4]`，`p = 5`，`q = 1`，返回值为 `3` 的节点。

示例 2：`root = [3, 5, 1, 6, 2, 0, 8, null, null, 7, 4]`，`p = 5`，`q = 4`，返回值为 `5` 的节点；因为 4 在 5 的左子树中，5 自身就是最近公共祖先。

关键约束：节点数在 `[2, 10^5]` 之间，节点值在 `[-10^9, 10^9]` 之间且互不相同；`p` 和 `q` 都存在且 `p != q`。数据规模意味着倾斜树上的递归深度可能达到 O(n)。

## 算法知识

- 后序遍历：先递归左右子树，再处理当前节点，适合“自底向上汇报信息”。
- 递归返回值语义：返回“子树中找到的候选节点”——可能是 p、q 或它们的 LCA；没找到则为空。
- 父节点映射：记录每个节点的父指针后，最近公共祖先问题就转化为“两条祖先链的第一个交点”。
- 路径法：分别记录根到 p、根到 q 的路径，最后一个相同的节点就是 LCA；父节点映射保存的正是同样的路径信息。

## 解题思路

**后序递归。** 定义函数 `f(node)` 的语义：在以 `node` 为根的子树中，如果同时找到了 p 和 q，就返回它们的 LCA；如果只找到其中一个，就返回那个节点；如果都没找到，返回空。

1. 若 `node` 为空，或者 `node` 本身就是 p 或 q，直接返回 `node`。这是递归的终止条件，也让“父节点自身是 LCA”的情况自然成立。
2. 递归求 `left = f(node.Left)`、`right = f(node.Right)`。
3. 如果 `left` 和 `right` 都非空，说明 p、q 分处当前节点的左右两侧（或其中一个是当前节点的另一侧），当前节点就是 LCA。
4. 否则返回非空的那一侧；若都为空则返回空，把“没找到”传给父节点。

正确性依据：p、q 都在当前子树中且当前节点不是 p 或 q 时，只有两种可能——它们位于同一个孩子子树（该孩子的返回值就是答案），或者分处两个不同的孩子子树（当前节点是它们最浅的公共祖先，也就是最近的）。终止条件覆盖了当前节点本身是目标节点的情况。对子树大小归纳即可。

**父节点映射。** 从根做一次遍历，记录每个节点的父节点；然后从 p 出发一路沿父指针到根，把经过的节点全部标记；最后从 q 出发同样向上走，第一次遇到被标记的节点就是 LCA。等价于把两条祖先链当成两条路径找交点，标记 p 的祖先链后查询 q 的祖先链即可。

## 解法一：后序递归

```go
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
```

- 时间复杂度：O(n)，每个节点最多访问一次；找到答案后仍可能继续遍历未探索的部分，但上界不变。
- 空间复杂度：O(h)，递归栈深度；最坏 O(n)。
- 正确性：如上面的分类讨论；`root == nil` 处理空子树，`root == p || root == q` 覆盖“父节点自身是 LCA”和“目标节点提前返回”。

## 解法二：父节点哈希 + 祖先标记

```go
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
```

- 时间复杂度：O(n)。建父指针 O(n)，沿祖先链上行的总长度不超过树高，最坏 O(n)。
- 空间复杂度：O(n)，父节点哈希表与祖先集合。
- 正确性：从 p 到根和从 q 到根的两条链，其公共部分正是 p、q 公共祖先的集合。从 q 向上遇到的第一个被标记节点，就是离 q 最近、深度最大的公共祖先，即 LCA；标记包含 p 自身，所以 p 是 q 的祖先时能返回 p。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 后序递归 | O(n) | O(h)，最坏 O(n) | 中 | 面试首选；空间只与树高有关，代码短 |
| 父节点哈希 + 回溯 | O(n) | O(n) | 中 | 需要多次查询 LCA、或树很深想避免递归栈溢出时；也便于扩展到“路径”类问题 |

## 易错点与边界

- 终止条件漏写 `root == p || root == q`，只在 `root == nil` 时返回：这会漏掉“p 是 q 的祖先”的情况，导致返回 q 而不是 p。
- 左右子树的返回值都非空时忘记返回当前节点，而直接返回其中一个：此时当前节点才是最近公共祖先。两个都非空恰恰是“分处两棵子树”的信号。
- 用节点值比较代替节点指针比较：题目传入的是节点引用，虽然值唯一，但用 `root == p` 这样的指针身份判断语义更直接，也不依赖“值唯一”这一条件。
- 父节点法只标记 `p` 的父节点、不标记 `p` 自身：当 p 是 q 的祖先时会错过 p，错误地返回更上层的节点。循环必须从 `cur := p` 开始并包含 p。
- 父节点法里根节点的父节点为零值 nil，沿链走到根后要能正常结束；用 `cur != nil` 作为循环条件即可。
- 倾斜树递归深度可能达到 O(n)，在 10^5 级别有栈溢出风险；迭代的父节点法用 O(n) 空间换掉了递归风险。
- 题目保证 p、q 都在树中；如果调用方传入不在树中的节点，后序递归会返回另一个找到的节点，父节点法则返回 nil，两种实现的“非法输入行为”并不一致，使用时要明确这一前提。

## 同型变体

- [235. 二叉搜索树的最近公共祖先](https://leetcode.cn/problems/lowest-common-ancestor-of-a-binary-search-tree/)：增加“树是二叉搜索树”的条件。利用 BST 的有序性，从根向下比较 `p.Val`、`q.Val` 与当前节点：都更小就往左，都更大就往右，否则当前节点就是 LCA，时间 O(h)，不必遍历整棵树。
- [257. 二叉树的所有路径](https://leetcode.cn/problems/binary-tree-paths/)：条件改为收集所有根到叶子的路径。使用 DFS + 路径回溯；与本题父节点法同源——都在维护“从根到当前节点的路径”，只是 257 需要在叶子处输出整个路径。
- [124. 二叉树中的最大路径和](../0124-binary-tree-maximum-path-sum/README.md)：同样用后序递归把子树信息汇总给父节点。236 汇总的是“找到了哪个目标节点”，124 汇总的是“最大向下贡献值”，都是“先孩子、后合并”的树形递归。

## 自测清单

- [ ] 能说清 `lowestCommonAncestor` 的返回值在“找到两个 / 找到一个 / 一个都没找到”三种情况下的含义。
- [ ] 能解释为什么 `root == p || root == q` 必须放在终止条件里。
- [ ] 能手工推演 p、q 分处左右子树、位于同一子树、一个节点是另一个的祖先这三种情况。
- [ ] 能独立写出父节点哈希解法，并说明为什么祖先链要从 p 自身开始标记。
- [ ] 能比较两种解法的空间复杂度，并说明各自适合的场景。

## 参考资料

- [力扣 236. 二叉树的最近公共祖先](https://leetcode.cn/problems/lowest-common-ancestor-of-a-binary-tree/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
