# 124. 二叉树中的最大路径和

| 项目 | 内容 |
| --- | --- |
| 难度 | 困难 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、深度优先搜索、动态规划、二叉树 |
| 建议用时 | 35 分钟 |
| 力扣原题 | [124. Binary Tree Maximum Path Sum](https://leetcode.cn/problems/binary-tree-maximum-path-sum/) |

## 题目描述（意译）

给出一棵二叉树的根节点 `root`，在树中找一条路径，使路径上所有节点值之和最大，返回这个最大和。路径由若干节点组成，相邻节点之间都有边；同一个节点在路径中最多出现一次。路径至少包含一个节点，**不要求经过根节点，也不要求从根走到叶子**。

示例 1：`root = [1, 2, 3]`，最大路径是 `2 → 1 → 3`，和为 `6`。

示例 2：`root = [-10, 9, 20, null, null, 15, 7]`，最大路径是 `15 → 20 → 7`，和为 `42`。

关键约束：节点数在 `[1, 3 * 10^4]` 之间，节点值在 `[-1000, 1000]` 之间。路径和可能是负数，例如整棵树只有一个值为 `-3` 的节点时答案就是 `-3`。空树不属于原题范围，本地实现约定返回 0。

## 算法知识

- 后序遍历 + 树形动态规划：先得到左右子树的答案，再合并到当前节点。
- “最大贡献值”：从某个节点出发、只向下延伸的路径能贡献的最大和；它决定父节点是否愿意接上这棵子树。
- 全局最优与局部返回值的分离：递归返回值只给父节点使用，最终答案要用一个额外的变量在任意节点处更新。
- 路径的“最高点”概念：一条路径中离根最近的节点，路径在该点最多分成向两个孩子的两条下行链。

## 解题思路

**关键观察。** 任意一条合法路径都有一个唯一的“最高点”：路径上离根最近的节点。以这个最高点为界，路径要么只在它的一侧向下延伸，要么分别向左、右两个孩子各延伸一条下行链，要么只有它自己。因此，如果我们能知道“从某个孩子出发向下走的最大贡献”，就能在最高点处把左右贡献拼起来。

定义 `gain(node)` 为从 `node` 出发、只向下走（不能回头经过父节点）所能得到的最大路径和。它可以只包含 `node`，也可以接着走左孩子或右孩子中的**至多一个**，所以：

`gain(node) = node.Val + max(0, gain(node.Left), gain(node.Right))`

负数贡献没有意义，直接舍弃（与 0 取较大值）。在算出左右孩子的贡献后，以 `node` 为最高点的最优路径为：

`candidate = node.Val + max(0, gain(node.Left)) + max(0, gain(node.Right))`

这里可以同时接左右两个孩子，因为最高点不需要再向上延伸。对所有节点的 `candidate` 取最大值，就是答案。因为 `gain` 依赖左右孩子的结果，所以用后序遍历：先递归左右子树，再计算当前节点。

**为什么全局答案不能直接用 `gain(root)`？** `gain` 只允许在一个方向上延伸，而最优路径可能在某个子树内部“拐弯”连接两个孩子，甚至完全不经过根。因此必须对每个节点都计算一次 `candidate` 并取全局最大值。

**正确性依据。** 后序遍历保证计算 `gain(node)` 时左右孩子的贡献已经求出。对节点数归纳：任何候选 `node.Val + left + right` 都是合法路径（左链、`node`、右链），所以答案不会超过真实最大值；反过来，任意合法路径在其最高点处至多包含两条沿孩子向下的链，这两条链的贡献分别不超过 `gain(left)`、`gain(right)`，非负截断后正是 `candidate` 的一部分，所以真实最大值会被某个 `candidate` 覆盖。两者结合即最优。

## 解法一：后序递归 + 全局最大值

```go
func maxPathSum(root *TreeNode) int {
	if root == nil {
		return 0
	}
	// 路径至少要包含一个节点，答案可能是负数，不能把初值设为 0。
	best := root.Val
	var walk func(node *TreeNode) int
	walk = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		left := walk(node.Left)
		right := walk(node.Right)
		if left < 0 {
			left = 0
		}
		if right < 0 {
			right = 0
		}
		// 当前节点作为路径最高点，可以同时连接左右两个孩子。
		if candidate := node.Val + left + right; candidate > best {
			best = candidate
		}
		// 向上返回时只能选一侧，否则路径会在父节点处分叉。
		gain := node.Val + left
		if right > left {
			gain = node.Val + right
		}
		if gain < 0 {
			return 0
		}
		return gain
	}
	walk(root)
	return best
}
```

- 时间复杂度：O(n)，每个节点访问一次。
- 空间复杂度：O(h)，递归栈深度；最坏 O(n)（左斜或右斜树）。
- 正确性：如上面的归纳证明；`best` 初值为根节点值，保证全负数树也能得到正确的单节点答案。

## 解法二：显式栈后序遍历

```go
func maxPathSumIterative(root *TreeNode) int {
	if root == nil {
		return 0
	}
	// 先收集一种“根-右-左”的遍历顺序，再倒序处理，保证孩子先于父亲。
	order := []*TreeNode{}
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		order = append(order, node)
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
	}
	gain := make(map[*TreeNode]int, len(order))
	best := root.Val
	for i := len(order) - 1; i >= 0; i-- {
		node := order[i]
		// 未计算的空节点取 map 的零值 0，恰好符合“负贡献舍弃”的语义。
		left := gain[node.Left]
		right := gain[node.Right]
		if candidate := node.Val + left + right; candidate > best {
			best = candidate
		}
		g := node.Val + left
		if right > left {
			g = node.Val + right
		}
		if g < 0 {
			g = 0
		}
		gain[node] = g
	}
	return best
}
```

- 时间复杂度：O(n)，收集顺序和处理顺序各遍历一次。
- 空间复杂度：O(n)，需要 `order` 数组和 `gain` 哈希表；这是为了消除递归栈而付出的代价。
- 正确性：收集顺序中父节点一定排在孩子之前，倒序处理后每个节点被处理时，其左右孩子的贡献已经写入 `gain`；合并公式与递归版完全相同。空孩子的贡献取 map 零值 0，正好对应“负贡献舍弃”。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 后序递归 | O(n) | O(h)，最坏 O(n) | 中 | 面试首选；代码短，递归语义与树形 DP 直观对应 |
| 显式栈后序 | O(n) | O(n) | 中高 | 树极深、担心递归栈溢出时；也适合练习非递归后序 |

## 易错点与边界

- `best` 初值设为 0：当所有节点值都为负时会错误地返回 0。路径至少包含一个节点，初值应为 `root.Val` 或 `math.MinInt`（本题约束下 `root.Val` 更直观）。
- 子树贡献为负时不截断：例如 `[2, -1]`，若把 -1 接上会得到更小的和；必须用 `max(0, left)`、`max(0, right)` 舍弃负贡献。
- 把“向上返回”和“在当前节点拼接”混为一谈：向上只能选左右孩子中较大的一个，否则路径会在父节点处出现三叉，不是一条简单路径；当前节点作为最高点时才可以同时取左右两侧。
- 以为答案一定经过根：反例 `[-100, 2, 3, 1, 1, null, null, 100]`，最优路径可以在根以下的子树中拐弯（答案 104），根节点反而贡献负数。
- 显式栈版本忘记倒序，或者只用一个变量记录“上一个节点”而没有按节点保存贡献；必须保证处理当前节点时两个孩子都已计算。
- 空树约定：原题保证至少一个节点；本地把空树约定为 0，递归中空孩子返回 0，从而与“舍弃负贡献”的语义统一。

## 同型变体

- [543. 二叉树的直径](https://leetcode.cn/problems/diameter-of-binary-tree/)：条件改为求路径经过的最大边数，节点值不再参与计算。同一套后序框架里，`gain` 换成子树高度，最高点处的候选换成 `leftHeight + rightHeight + 1`（节点数）或 `leftHeight + rightHeight`（边数），取全局最大值即可。
- [437. 路径总和 III](https://leetcode.cn/problems/path-sum-iii/)：条件改为统计“从任意节点向下”的路径和等于目标值的路径条数。不需要在最高点拼接左右子树，而是维护根到当前节点的前缀和并用哈希表计数，属于“下行路径 + 前缀和”的另一个分支。
- [236. 二叉树的最近公共祖先](../0236-lowest-common-ancestor-of-a-binary-tree/README.md)：同样是后序递归向上汇报信息。区别在于 236 汇报的是“子树中找到了哪个目标节点”，本题汇报的是“最大贡献值”；两者都要求先处理孩子、再合并当前节点。

## 自测清单

- [ ] 能写出 `gain(node)` 的定义，并解释为什么它可以丢弃负数贡献。
- [ ] 能说明答案为什么可能在子树内部，而不一定经过根。
- [ ] 能区分“向上返回的最大贡献”和“当前节点作为最高点的候选值”。
- [ ] 能手工推演 `[1, 2, 3]`、`[-10, 9, 20, null, null, 15, 7]`、全负数树三个例子。
- [ ] 能独立写出显式栈后序版本，并保证孩子先于父亲被计算。

## 参考资料

- [力扣 124. 二叉树中的最大路径和](https://leetcode.cn/problems/binary-tree-maximum-path-sum/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
