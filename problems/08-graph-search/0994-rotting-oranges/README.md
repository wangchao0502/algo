# 994. 腐烂的橘子

> 难度：中等 ｜ 模块：[08 · 图论基础：搜索、拓扑与连通性](../README.md) ｜ 标签：广度优先搜索、矩阵 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/rotting-oranges/)

## 题目描述（意译）

给定一个 `m × n` 的网格，每个格子有三种取值：`0` 表示空格，`1` 表示新鲜橘子，`2` 表示腐烂的橘子。每一分钟，所有腐烂的橘子会同时让它上下左右四个方向上的新鲜橘子腐烂。请返回到所有新鲜橘子都腐烂所需的最少分钟数；如果存在永远无法腐烂的新鲜橘子，返回 `-1`；如果一开始就没有新鲜橘子，返回 `0`。

示例 1：`grid = [[2,1,1],[1,1,0],[0,1,1]]`。第 1 分钟左上角扩散出两个腐烂橘子，之后逐层扩散，第 4 分钟最后一个新鲜橘子腐烂，返回 `4`。

示例 2：`grid = [[2,1,1],[0,1,1],[1,0,1]]`。空格把部分新鲜橘子隔开，它们永远无法被感染，返回 `-1`。

示例 3：`grid = [[0,2]]`。没有新鲜橘子，返回 `0`。

关键约束：`m`、`n` 在 1 到 10 之间；格子取值只可能是 0、1、2；腐烂橘子可能有多个。题目没有新鲜橘子时答案为 0，而不是 `-1`。

## 算法知识

这是**多源 BFS** 的典型题。把每个格子看成图的顶点，上下左右相邻格子之间连边。每个腐烂橘子都是一个“源”，感染时间就是某个新鲜橘子到**最近源点**的最短距离（边数）。

如果对每个源点分别做一次 BFS，再取最小值，时间是 O(源点数 × m·n)，而且实现麻烦。多源 BFS 的写法是：**把所有源点同时放入队列**，然后像普通 BFS 一样逐层扩展。队列第一次到达某个新鲜橘子时，必然是离它最近的源点，距离也最短；层数就是分钟数。这样每个格子只访问一次，总时间 O(m·n)。

也可以先用 BFS 求出每个格子的距离矩阵，再取“所有新鲜橘子距离的最大值”；它和前一种方法是同一件事的两种状态表示：前者原地把橘子改成腐烂并记录层数，后者保留网格、单独保存距离。

## 解题思路

1. 遍历网格，统计新鲜橘子数 `fresh`，并把所有腐烂橘子的坐标入队。
2. 若 `fresh == 0`，直接返回 `0`（没有新鲜橘子，无需任何分钟）。
3. 每轮 BFS 处理当前队列中的一整层，代表经过 1 分钟；`minutes++`。
4. 对层内每个腐烂橘子检查四个邻居，若是新鲜橘子，就把它改成腐烂、`fresh--`，并在入队时标记，保证每个格子只处理一次。
5. 队列为空后，若 `fresh > 0`，说明有新鲜橘子被空格隔离，返回 `-1`；否则返回 `minutes`。

**正确性依据**：多源 BFS 的第 k 层恰好包含“到最近腐烂橘子的最短距离为 k”的格子，因为每个源点到它的路径长度在 BFS 中是逐层递增的。每个新鲜橘子在第一次被访问时翻转并计数，因此所有新鲜橘子被翻转的轮数就是它们各自最短感染时间的最大值，即答案。若 BFS 结束后仍有新鲜橘子未访问，它们与所有源点都不连通，感染永远无法到达。

## 解法一：多源 BFS 按层计数（原地修改）

```go
func orangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	type cell struct{ row, col int }
	queue := make([]cell, 0)
	fresh := 0
	for r := range grid {
		for c := range grid[r] {
			switch grid[r][c] {
			case 2:
				queue = append(queue, cell{r, c})
			case 1:
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	minutes := 0
	for len(queue) > 0 && fresh > 0 {
		minutes++
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			for _, d := range directions {
				nr, nc := current.row+d[0], current.col+d[1]
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] != 1 {
					continue
				}
				grid[nr][nc] = 2
				fresh--
				queue = append(queue, cell{nr, nc})
			}
		}
	}
	if fresh > 0 {
		return -1
	}
	return minutes
}
```

- 时间复杂度：O(m·n)，每个格子入队至多一次，四个方向为常数。
- 空间复杂度：O(m·n)，队列最坏存放所有格子；网格被就地修改，不需要额外 `visited`。
- 正确性依据：每轮恰好扩展一层，`minutes` 即当前距离；新橘子一入队就改为 `2` 并减少 `fresh`，同一 freshness 不会被重复计算。`fresh` 归零时所有橘子都在当前或更早的层被感染。

## 解法二：多源 BFS + 距离矩阵

```go
func orangesRottingDist(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	dist := make([][]int, rows)
	queue := make([][2]int, 0)
	fresh := 0
	for r := range grid {
		dist[r] = make([]int, cols)
		for c := range grid[r] {
			dist[r][c] = -1
			switch grid[r][c] {
			case 2:
				dist[r][c] = 0
				queue = append(queue, [2]int{r, c})
			case 1:
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, d := range directions {
			nr, nc := current[0]+d[0], current[1]+d[1]
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] != 1 || dist[nr][nc] != -1 {
				continue
			}
			dist[nr][nc] = dist[current[0]][current[1]] + 1
			queue = append(queue, [2]int{nr, nc})
		}
	}
	minutes := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != 1 {
				continue
			}
			if dist[r][c] == -1 {
				return -1
			}
			if dist[r][c] > minutes {
				minutes = dist[r][c]
			}
		}
	}
	return minutes
}
```

- 时间复杂度：O(m·n)，每个格子至多入队一次，最后再扫描一遍网格。
- 空间复杂度：O(m·n)，`dist` 矩阵与队列；原网格保持不变。
- 正确性依据：`dist[r][c]` 是格子 `(r, c)` 到最近源的 BFS 最短距离；新鲜橘子的感染时间就是该距离。取所有可达新鲜橘子的最大值即全部腐烂的时间；若有新鲜橘子的距离仍为 `-1`，说明不可达。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 多源 BFS + 按层计数（原地） | O(m·n) | O(m·n) 队列 | 低 | 只需答案、允许修改网格时首选 |
| 多源 BFS + 距离矩阵 | O(m·n) | O(m·n) 距离矩阵 | 低 | 需要保留原网格、或后续还要查询每个格子的感染时间 |
| 逐源 BFS 取最小 | O(源点数·m·n) | O(m·n) | 中 | 不推荐；源点很多时会超时，仅用于理解多源合并的意义 |

## 易错点与边界

- **没有新鲜橘子时要返回 0**：即使没有任何腐烂橘子（例如 `[[0,0]]`），答案也是 0，不能因为 BFS 没扩散就返回 `-1`。先检查 `fresh == 0` 可以避免这个问题。
- **有新鲜橘子但没有腐烂橘子**：初始队列为空，`fresh > 0`，直接返回 `-1`；不要把空队列误判成“已完成”。
- **入队时就要标记**：如果等出队时才把 `grid` 改成 `2`，同一个新鲜橘子会被多个腐烂邻居重复入队，`fresh` 多次递减，答案出错。
- **按层计数而不是按出队次数计数**：`minutes` 每处理完一层加 1。若每出队一个橘子就加 1，会把同一层内并行的感染误算成额外分钟。
- **所有源点必须一开始全部入队**：逐个源点 BFS 会把复杂度乘上源点数；只把第一个源点入队则会漏掉其他源点附近的感染。
- **被隔离的橘子**：BFS 结束后要检查 `fresh > 0` 才能返回 `-1`；不能只看队列是否为空。
- **输入是否被修改**：解法一会在原地把 `1` 改成 `2`；多组测试必须传入网格副本。解法二只读网格，不修改输入。

## 同型变体

- [200. 岛屿数量](../0200-number-of-islands/README.md)：同样在网格上 BFS，但目标是连通分量计数，不需要层数；本题的多源入队和入队即标记可以直接复用，再增加“每层分钟数”的记录。
- [127. 单词接龙](../0127-word-ladder/README.md)：单源无权最短路，按层 BFS，层数就是路径长度；本题只是把单源扩展成多源，当把所有初始源点看作虚拟源点的邻居时，两者的层数逻辑完全一致。
- [79. 单词搜索](../../09-backtracking/0079-word-search/README.md)：同样在网格上搜索，但要求路径匹配且格子不能复用，因此用 DFS 回溯并恢复状态，而不是 BFS；它没有“最短时间”和“多源”概念。

## 自测清单

- [ ] 能说明为什么把所有腐烂橘子同时入队比逐源 BFS 更优
- [ ] 能独立写出按层计数的多源 BFS，并正确维护 `fresh` 与 `minutes`
- [ ] 能覆盖“没有新鲜橘子”“有新鲜橘子但没有源”“被空格隔离”等边界
- [ ] 能解释为什么必须在入队时标记/修改，而不能在出队时才标记
- [ ] 能写出距离矩阵版本，并说明它与原地版本在空间和输入修改上的差异

## 参考资料

- [力扣原题：腐烂的橘子](https://leetcode.cn/problems/rotting-oranges/)
- [本仓库内容规范](../../../docs/content-guide.md)
