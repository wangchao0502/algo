# 102. 二叉树的层序遍历

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、广度优先搜索、二叉树 |
| 建议用时 | 25 分钟 |
| 力扣原题 | [102. Binary Tree Level Order Traversal](https://leetcode.cn/problems/binary-tree-level-order-traversal/) |

## 题目描述（意译）

给出二叉树的根节点 `root`，按层序遍历返回节点值：从上到下逐层输出，每一层内部从左到右排列，外层数组的下标就是层号（根节点为第 0 层）。

示例 1：`root = [3, 9, 20, null, null, 15, 7]`，返回 `[[3], [9, 20], [15, 7]]`。

示例 2：`root = [1, 2, 3, 4, null, null, 5]`，其中 2 的左孩子是 4、3 的右孩子是 5，返回 `[[1], [2, 3], [4, 5]]`。

关键约束：节点数在 `[0, 2000]` 之间，节点值在 `[-1000, 1000]` 之间。空树返回空数组。题目要求的不是一维序列，而是按层分组的二维数组，这是与普通“逐层打印”最大的区别。

## 算法知识

- 广度优先搜索（BFS）：用先进先出的队列按“距离源点由近到远”的顺序访问节点。
- 层切分：在每一轮开始前记录队列中已有的节点数，这一批节点恰好属于同一层。
- 深度优先搜索 + 深度参数：先序遍历天然可以先左后右，只要把节点按深度放进对应层，同样能得到层序结果。
- 两种遍历都能做到 O(n)，区别在于 BFS 的额外空间由最大层宽决定，DFS 由树高决定。

## 解题思路

**BFS 版本。** 队列初始只有根节点。每轮先执行 `size := len(queue)`，它代表当前层的节点数；内层只出队 `size` 次，把出队节点的值追加到本层数组，并把它的非空左右孩子按“先左后右”的顺序入队。内层结束时，队列里恰好是下一层的所有节点，于是本层数组天然从左到右。外层循环直到队列为空。

**DFS 版本。** 以 `(node, depth)` 递归，先左后右。当 `depth == len(res)` 时说明第一次到达该层，追加一个空层；然后执行 `res[depth] = append(res[depth], node.Val)`。因为递归总是先访问完左子树再访问右子树，同一层节点的访问顺序也是从左到右，这与 BFS 的结果一致。

正确性依据：BFS 中每一轮内层处理的节点数等于入队时记录的当前层大小，且孩子只在处理当前层时入队，因此不会把下一层混入当前层；入队顺序保证层内从左到右。DFS 中每个节点被访问时，其深度恰好等于所在层号，且同层按左到右访问。

## 解法一：队列 BFS

```go
func levelOrder(root *TreeNode) [][]int {
	res := [][]int{}
	if root == nil {
		return res
	}
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		size := len(queue)
		level := make([]int, 0, size)
		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]
			level = append(level, node.Val)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		res = append(res, level)
	}
	return res
}
```

- 时间复杂度：O(n)，每个节点入队、出队各一次。
- 空间复杂度：O(w)，w 为树的最大宽度，最坏 O(n)（满二叉树的最后一层）。
- 正确性：每轮只处理当前层的 `size` 个节点，孩子入队后留到下一轮；层内按左后右入队，故输出从左到右。

## 解法二：DFS 按层记录

```go
func levelOrderDFS(root *TreeNode) [][]int {
	res := [][]int{}
	var dfs func(node *TreeNode, depth int)
	dfs = func(node *TreeNode, depth int) {
		if node == nil {
			return
		}
		if depth == len(res) {
			res = append(res, []int{})
		}
		res[depth] = append(res[depth], node.Val)
		dfs(node.Left, depth+1)
		dfs(node.Right, depth+1)
	}
	dfs(root, 0)
	return res
}
```

- 时间复杂度：O(n)，每个节点访问一次。
- 空间复杂度：O(h) 递归栈 + O(n) 输出数组；h 为树高，最坏 O(n)。
- 正确性：按深度把节点装入对应层；深度优先的先左后右顺序保证同一层节点按从左到右被追加。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 队列 BFS | O(n) | O(w)，最坏 O(n) | 低 | 标准解法；求最短层数、右视图、锯齿遍历时最自然 |
| DFS 层记录 | O(n) | O(h) 递归栈 + O(n) 输出 | 中 | 树比较深、层宽很大时可减少队列内存；也是理解“深度”的好练习 |

## 易错点与边界

- 每轮必须先取 `size := len(queue)`，内层只循环 `size` 次；如果在内层用 `len(queue)` 作为条件，下一层的节点会在同一轮被处理，结果会乱层。
- 空树返回 `[][]int{}`，不要返回 `[][]int{{}}`（多出一个空层），也不要返回 `nil` 与测试约定不一致。
- `null` 只是层序数组里的占位符，不是节点；入队前必须检查左右孩子非空，否则会把 nil 放进队列导致崩溃。
- 层内顺序依赖入队顺序：必须先左后右；如果先右后左，虽然能分层，但每层会变成从右到左。
- DFS 版本的递归深度在最坏情况下是 O(n)（例如左斜树），节点数很大时可能栈溢出；BFS 版本没有这个风险，但队列可能达到 O(n)。
- 输出数组本身占 O(n)，谈“空间 O(1)”是不成立的；分析空间时要把输出摊销或明确排除。

## 同型变体

- [103. 二叉树的锯齿形层序遍历](https://leetcode.cn/problems/binary-tree-zigzag-level-order-traversal/)：条件改为奇数层从右向左。BFS 分层框架不变，只需在追加时按层号决定是否反转本层；DFS 版本则按层号决定从前插还是后插。
- [107. 二叉树的层序遍历 II](https://leetcode.cn/problems/binary-tree-level-order-traversal-ii/)：条件改为从最后一层向根方向输出。先用本题 BFS 得到结果，再把外层数组反转即可（或每得到一层插到结果头部）。
- [199. 二叉树的右视图](https://leetcode.cn/problems/binary-tree-right-side-view/)：条件改为只保留每层最右侧节点的值。BFS 中每层处理到最后一个节点时记录；DFS 中改为先右后左、每层第一个访问到的节点即右视图。

## 自测清单

- [ ] 能说清为什么必须在内层循环前记录 `size`。
- [ ] 能独立写出 BFS 分层版本，并处理空树。
- [ ] 能用 DFS 加深度参数得到相同结果，并解释为什么层内顺序仍是左到右。
- [ ] 能手推左斜树、右斜树、不完全树的输出。
- [ ] 能比较 BFS 与 DFS 的空间复杂度分别由什么决定。

## 参考资料

- [力扣 102. 二叉树的层序遍历](https://leetcode.cn/problems/binary-tree-level-order-traversal/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
