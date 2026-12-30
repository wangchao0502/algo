# 105. 从前序与中序遍历序列构造二叉树

| 项目 | 内容 |
| --- | --- |
| 难度 | 中等 |
| 模块 | 07 · 二叉树与搜索树 |
| 标签 | 树、数组、哈希表、分治、二叉树 |
| 建议用时 | 30 分钟 |
| 力扣原题 | [105. Construct Binary Tree from Preorder and Inorder Traversal](https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/) |

## 题目描述（意译）

给出同一棵二叉树的前序遍历序列 `preorder` 和中序遍历序列 `inorder`，请还原这棵树并返回它的根节点。序列中不会出现重复值，且两个序列一定对应同一棵合法的二叉树。

示例 1：`preorder = [3, 9, 20, 15, 7]`，`inorder = [9, 3, 15, 20, 7]`，还原后返回 `[3, 9, 20, null, null, 15, 7]`。

示例 2：`preorder = [-1]`，`inorder = [-1]`，返回 `[-1]`。

关键约束：`1 <= n <= 3000`，两个数组长度相同，节点值在 `[-3000, 3000]` 内且互不相同；`inorder` 中的每个值都能在 `preorder` 中找到。空输入不属于原题数据范围，但本地实现仍然做了兼容处理。

## 算法知识

- 前序遍历：根 → 左子树 → 右子树；因此前序区间的第一个元素一定是该子树的根。
- 中序遍历：左子树 → 根 → 右子树；因此在 `inorder` 中找到根的位置，就能把序列切成“左子树节点”和“右子树节点”两段。
- 分治：用根的左子树大小，同时确定前序和中序中子树的边界，再递归构造左右子树。
- 哈希表：把“在中序中查找根的位置”从线性扫描降到 O(1)，是本题从 O(n^2) 到 O(n) 的关键。

## 解题思路

以前序 `[3, 9, 20, 15, 7]`、中序 `[9, 3, 15, 20, 7]` 为例：

1. 前序第一个元素 3 是整棵树的根；在中序中 3 的下标是 1，所以左子树有 1 个节点，右子树有 3 个节点。
2. 前序中根后面的 1 个元素 `[9]` 属于左子树，剩余 `[20, 15, 7]` 属于右子树；对应中序分别是 `[9]` 和 `[15, 20, 7]`。
3. 左子树只有一个节点 9；右子树以前序首元素 20 为根，在中序 `[15, 20, 7]` 中左侧是 15、右侧是 7，于是得到整棵树。

写成区间递归：维护前序区间 `[preL, preR]` 和中序区间 `[inL, inR]`。根是 `preorder[preL]`，设它在中序中的下标为 `mid`，则 `leftSize = mid - inL`。左子树的前序区间是 `[preL+1, preL+leftSize]`、中序区间是 `[inL, mid-1]`；右子树的前序区间是 `[preL+leftSize+1, preR]`、中序区间是 `[mid+1, inR]`。空区间返回 `nil`。

正确性依据：前序的“根在最前”确定了唯一的根；中序中根左侧恰好是左子树全部节点、右侧恰好是右子树全部节点；结合左子树节点数即可唯一划分前序中剩余的元素。对子树大小归纳，每一步都能还原出唯一的树。

## 解法一：哈希索引 + 区间递归

```go
func buildTree(preorder []int, inorder []int) *TreeNode {
	index := make(map[int]int, len(inorder))
	for i, v := range inorder {
		index[v] = i
	}
	var build func(preL, preR, inL, inR int) *TreeNode
	build = func(preL, preR, inL, inR int) *TreeNode {
		if preL > preR {
			return nil
		}
		rootVal := preorder[preL]
		root := &TreeNode{Val: rootVal}
		mid := index[rootVal]
		leftSize := mid - inL
		// 前序中根之后连续 leftSize 个元素属于左子树，其余属于右子树。
		root.Left = build(preL+1, preL+leftSize, inL, mid-1)
		root.Right = build(preL+leftSize+1, preR, mid+1, inR)
		return root
	}
	return build(0, len(preorder)-1, 0, len(inorder)-1)
}
```

- 时间复杂度：O(n)。预处理哈希表 O(n)，每个节点只构造一次，定位根 O(1)。
- 空间复杂度：O(n)。哈希表 O(n)，递归栈最坏 O(n)（退化树）。
- 正确性：区间递归严格按上面的划分进行；`preL > preR` 时空子树返回 `nil`，保证不会越界访问。

## 解法二：切片 + 线性扫描定位根

```go
func buildTreeBySlices(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}
	rootVal := preorder[0]
	mid := 0
	for mid < len(inorder) && inorder[mid] != rootVal {
		mid++
	}
	if mid == len(inorder) {
		// 两个序列不匹配时返回 nil；合法输入不会走到这里。
		return nil
	}
	root := &TreeNode{Val: rootVal}
	root.Left = buildTreeBySlices(preorder[1:1+mid], inorder[:mid])
	root.Right = buildTreeBySlices(preorder[1+mid:], inorder[mid+1:])
	return root
}
```

- 时间复杂度：最坏 O(n^2)。例如左斜树时根总在中序末尾，每层扫描的长度为 n、n-1、……；平衡树每层扫描总量 O(n)，共 O(log n) 层，为 O(n log n)。
- 空间复杂度：O(h) 递归栈。传入的是原数组的子切片，不复制元素，因此切片本身不额外占 O(n) 份数据；但每层栈帧会保存切片头。
- 正确性：逻辑与区间版完全相同，只是用切片的长度和首元素来表达区间；`mid` 是根在中序中的位置，左子树含 `mid` 个节点，所以 `preorder[1:1+mid]` 对应左子树，`preorder[1+mid:]` 对应右子树。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 哈希索引 + 区间递归 | O(n) | O(n) | 中 | 面试标准解；数据规模较大时优先 |
| 切片 + 线性扫描 | 最坏 O(n^2)，平衡时 O(n log n) | O(h) 递归栈 | 低 | 理解分治划分过程；数据量小或不想手写区间边界时 |

## 易错点与边界

- 左子树大小算错：`leftSize = mid - inL` 才是区间内的节点数，不能用 `mid` 本身（除非 `inL == 0`）；右子树前序起点是 `preL + leftSize + 1`，不是 `preL + mid + 1`。
- 区间边界写反或漏传：前序的右子树终点仍是 `preR`，中序的右子树终点仍是 `inR`；不要把前序和中序的左右端点搞混。
- 递归终止条件：区间版是 `preL > preR`（空区间），切片版是切片长度为 0；只判断 `preL == preR` 会漏掉空树并继续递归。
- 哈希表以值为键，依赖“节点值互不相同”的题目保证。若以后遇到允许重复值的序列，需要改用其他约束或额外检查，不能直接照搬。
- 切片版每次线性查找根，最坏 O(n^2)，不要误以为这也是线性；测试用中等规模数据时可能看不出差别，倾斜树才能暴露。
- 哈希版默认输入合法。如果想防御非法输入，取到 `mid` 后应检查它是否落在 `[inL, inR]` 内；本题保证输入合法，所以代码省略了这个检查。

## 同型变体

- [94. 二叉树的中序遍历](../0094-binary-tree-inorder-traversal/README.md)：条件改为输出中序序列。本题的“中序分左右”建立在对中序遍历顺序的理解之上，先做 94 能帮助你把中序序列与树结构一一对应。
- [106. 从中序与后序遍历序列构造二叉树](https://leetcode.cn/problems/construct-binary-tree-from-inorder-and-postorder-traversal/)：条件把前序换成后序。后序的根在区间末尾，因此划分时左子树区间要相应调整，其余分治结构完全相同，哈希表下标同样适用。
- [889. 从前序与后序遍历序列构造二叉树](https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-postorder-traversal/)：条件改为给出前序和后序、不再提供中序。此时结果不唯一；常见做法是约定前序的第二个元素为左子树根，先在后序中定位它求出左子树大小，再递归划分。思路与本题相似，但缺少中序这个“天然分割点”。

## 自测清单

- [ ] 能手推官方示例，画出每一步在中序中的划分。
- [ ] 能写出四个区间参数，并正确更新左右子树。
- [ ] 能解释为什么哈希表能把定位根的开销降为 O(1)，以及它的前提。
- [ ] 能量化哈希版与切片版的时间复杂度差异，并构造退化的反例。
- [ ] 能处理单节点、左斜、右斜、含负值等边界，并保证空区间返回 `nil`。

## 参考资料

- [力扣 105. 从前序与中序遍历序列构造二叉树](https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/)
- [模块首页：07 · 二叉树与搜索树](../README.md)
