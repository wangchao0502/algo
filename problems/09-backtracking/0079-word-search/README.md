# 79. 单词搜索

> 难度：中等 ｜ 模块：[09 · 回溯与搜索剪枝](../README.md) ｜ 标签：数组、矩阵、回溯 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/word-search/)

## 题目描述（意译）

给定一个 `m × n` 的字符网格 `board` 和一个字符串 `word`。如果 `word` 可以由网格中**上下左右相邻**的格子依次拼出，且同一个格子在同一条路径中不能被重复使用，就返回 `true`，否则返回 `false`。相邻只包括水平或垂直方向，斜向不算。

示例 1：`board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]]`，`word = "ABCCED"`。路径为 `(0,0) A → (0,1) B → (0,2) C → (1,2) C → (2,2) E → (2,1) D`，返回 `true`。

示例 2：同一个网格，`word = "SEE"`，路径为 `(1,3) S → (2,3) E → (2,2) E`，返回 `true`；而 `word = "ABCB"` 返回 `false`，因为拼出 `ABC` 后无法在不重复使用格子的前提下继续到 `B`。

示例 3：`board = [["A","B"],["C","D"]]`，`word = "ABDC"` 返回 `true`，路径为 `A → B → D → C`。

关键约束：`1 <= m, n <= 6`，`1 <= word.length <= 15`；字符来自大小写英文字母，**可能重复**。本仓库实现额外约定：空单词或空网格返回 `false`（力扣保证 `word` 非空）。

## 算法知识

这是网格上的**路径搜索 + 回溯**。把每个格子看成图的顶点，上下左右相邻格子之间连边；问题等价于：是否存在一条路径，使路径上的字符依次等于 `word`，且路径不重复经过顶点。与“岛屿数量”那类连通性 DFS 不同，这里**访问状态必须支持撤销**：从某个格子出发走错方向后，需要把该格子重新标记为“未使用”，否则其他分支会误以为它已被占用而漏解。

两类状态标记方式：

- **原地标记**：把当前格子的字符临时改成网格中不存在的占位符（如 `'#'`），递归返回时恢复原字符。额外空间只有递归栈 O(L)。
- **独立 `visited` 矩阵**：用 `[][]bool` 记录哪些格子在当前路径上，不改动 `board`。额外空间 O(m·n)，语义更清晰，也适合网格字符不确定、没有安全占位符的场景。

本题还有一个容易忽略的点：**起始格不一定是唯一的**。`word[0]` 可能在网格中出现多次，必须依次尝试每个能匹配首字母的格子，只要有一条路径成功就返回 `true`。

## 解题思路

1. 如果 `word` 为空或网格为空，按本仓库约定返回 `false`。
2. 外层遍历每个格子 `(r, c)`：如果 `board[r][c] == word[0]`，从它开始做 DFS。
3. `dfs(r, c, index)` 表示当前要从 `(r, c)` 匹配 `word[index]`：
   - 若越界、当前格字符不匹配，或当前格已在路径中（原地版本中为 `'#'`，`visited` 版本中 `visited[r][c]` 为真），返回 `false`；
   - 若 `index == len(word)-1`，已经匹配完整个单词，返回 `true`；
   - 否则标记当前格，依次尝试上下左右四个邻居匹配 `word[index+1]`，只要有一个返回 `true` 就成功；四个方向都失败则撤销标记并返回 `false`。
4. 所有起点都尝试失败后返回 `false`。

**正确性依据**：DFS 的每个递归状态对应一条从起点出发、字符依次匹配前缀、且无重复格子的路径。若 `index` 到达末尾并匹配成功，就找到了一条合法路径，所以返回 `true` 不会误报。反过来，若存在一条合法路径，从它的起点开始，每一步的相邻格子都未被本路径使用且字符匹配；DFS 会穷举四个方向并只在失败时撤销，因此一定能沿这条路径走到末尾，返回 `true`，不会漏解。撤销保证不同起点、不同分支之间的状态互不干扰。

## 解法一：DFS 回溯 + 原地标记

```go
func exist(board [][]byte, word string) bool {
	if len(word) == 0 || len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])
	var dfs func(r, c, index int) bool
	dfs = func(r, c, index int) bool {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[index] {
			return false
		}
		if index == len(word)-1 {
			return true
		}
		original := board[r][c]
		board[r][c] = '#'
		found := dfs(r+1, c, index+1) || dfs(r-1, c, index+1) || dfs(r, c+1, index+1) || dfs(r, c-1, index+1)
		board[r][c] = original
		return found
	}
	for r := range board {
		for c := range board[r] {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
```

- 时间复杂度：O(m·n·4^L)，其中 L 是单词长度。每个格子最多作为起点尝试一次，每次 DFS 深度为 L、每层至多 4 个分支；字符比较与边界判断是 O(1)。由于剪枝（字符不匹配、越界、已被使用），实际访问数通常远小于上界。
- 空间复杂度：O(L) 递归栈，不计输入；原地修改棋盘，不额外分配 `visited`。
- 正确性依据：见上文；`'#'` 在递归返回后恢复为原字符，因此不同起点/分支之间状态隔离。题目保证字符只有英文字母，所以 `'#'` 是安全的占位符。

## 解法二：DFS 回溯 + `visited` 矩阵

```go
func existVisited(board [][]byte, word string) bool {
	if len(word) == 0 || len(board) == 0 || len(board[0]) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])
	visited := make([][]bool, rows)
	for r := range visited {
		visited[r] = make([]bool, cols)
	}
	var dfs func(r, c, index int) bool
	dfs = func(r, c, index int) bool {
		if r < 0 || r >= rows || c < 0 || c >= cols || visited[r][c] || board[r][c] != word[index] {
			return false
		}
		if index == len(word)-1 {
			return true
		}
		visited[r][c] = true
		found := dfs(r+1, c, index+1) || dfs(r-1, c, index+1) || dfs(r, c+1, index+1) || dfs(r, c-1, index+1)
		visited[r][c] = false
		return found
	}
	for r := range board {
		for c := range board[r] {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
```

- 时间复杂度：O(m·n·4^L)，与解法一相同。
- 空间复杂度：O(m·n + L)，`visited` 矩阵 O(m·n) 加上递归栈 O(L)；输入棋盘保持不变。
- 正确性依据：`visited[r][c]` 记录当前递归路径是否经过该格；进入下一层前标记、失败后取消，保证同一条路径不会重复用格，同时不同分支可独立复用格子。逻辑与解法一完全等价。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| DFS + 原地标记 | O(m·n·4^L) | O(L) 递归栈 | 低 | 字符集已知、追求更少额外空间；需要记得恢复字符 |
| DFS + `visited` 矩阵 | O(m·n·4^L) | O(m·n + L) | 低 | 不想改动输入、字符集不确定、或想表达“路径占用”更直观时 |
| BFS 按前缀搜索 | 最坏 O(m·n·4^L) | 指数级 | 中 | 不推荐；本题需要记录“路径用过的格子集合”，BFS 状态会随路径膨胀 |

## 易错点与边界

- **忘记撤销标记**：原地版本返回失败前必须把 `board[r][c]` 恢复成原字符；`visited` 版本必须把 `visited[r][c]` 设回 `false`。否则其他起点或同一层的其他方向会错误地认为该格仍不可用，导致漏解。
- **起始格只试一个**：`word[0]` 可能在网格中出现多次。必须遍历所有格子，对每个匹配的起点做 DFS；只从第一个匹配位置出发，遇到 `["AA","AB"]`、`"AAA"` 这类需要“换个起点才成功”的情况就会误判为 `false`。
- **用 `visited` 判断却只检查字符**：原地版本把格子改成 `'#'` 后，字符不匹配自然挡住了重复访问；若字符集可能包含 `'#'`，占位符就会冲突，此时应改用 `visited` 矩阵。
- **终止条件顺序**：先做越界、字符、占用检查，再判断 `index == len(word)-1`。如果先判断“已匹配完”再检查字符，会在最后一个字符不匹配时错误返回 `true`。另外 `word` 为空时不能在访问 `word[index]` 前没有保护，本实现提前返回 `false`。
- **空棋盘/空行**：`len(board) == 0` 与 `len(board[0]) == 0` 都要判断，避免访问 `board[0][0]` 越界。
- **输入被修改**：原地版本在成功找到后也会沿途恢复已标记的字符（因为每个递归帧在返回前恢复），返回后棋盘应与原输入一致；测试应断言这一点，避免把“成功路径上仍残留 `'#'`”的 bug 带入。
- **单词长于格子数**：若 `len(word) > m·n`，无论如何都不可能，算法会在搜索中失败；可以提前返回 `false` 作为优化，但本题约束下不必要。

## 同型变体

- [200. 岛屿数量](../../08-graph-search/0200-number-of-islands/README.md)：同样在网格上做 DFS，但只求连通性，访问过的陆地无需恢复；本题要求路径不能重复用格，且失败分支必须**撤销**标记，这是两题的关键区别。
- [51. N 皇后](../0051-n-queens/README.md)：同样在进入下一层前检查约束并在回溯时恢复状态；本题是“字符匹配 + 四邻接路径”，N 皇后是“列与对角线冲突”，骨架都是“标记—递归—撤销”。
- [46. 全排列](../0046-permutations/README.md)：用 `used` 数组记录路径中已使用的元素，和本题的 `visited` 矩阵是同一思想；区别是排列每层从所有未使用元素中选，本题每层只能从当前格的四个邻居中选。

## 自测清单

- [ ] 能说明为什么本题的 DFS 必须撤销访问标记，而岛屿数量的 DFS 不需要
- [ ] 能独立写出原地标记版本，并保证失败时恢复原字符
- [ ] 能独立写出 `visited` 矩阵版本，并说明它与原地版本的取舍
- [ ] 能分析最坏时间复杂度 O(m·n·4^L)，并解释剪枝为何能显著降低实际访问量
- [ ] 能覆盖空单词、空网格、单格、重复字符、多起点与长度不足等边界

## 参考资料

- [力扣原题：单词搜索](https://leetcode.cn/problems/word-search/)
- [本仓库内容规范](../../../docs/content-guide.md)
