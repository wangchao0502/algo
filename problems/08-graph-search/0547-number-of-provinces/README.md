# 547. 省份数量

> 难度：中等 ｜ 模块：[08 · 图论基础：搜索、拓扑与连通性](../README.md) ｜ 标签：图、深度优先搜索、并查集 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/number-of-provinces/)

## 题目描述（意译）

有 `n` 座城市，其中一些城市之间有直接道路相连。连接关系用一个 `n × n` 的对称矩阵 `isConnected` 表示：`isConnected[i][j] = 1` 表示城市 `i` 与城市 `j` 直接相连，`0` 表示不直接相连。如果若干城市能通过直接或间接的道路互相到达，它们就组成一个“省份”，城市自身也算与自己连通。请返回省份的总数。

示例 1：`isConnected = [[1,1,0],[1,1,0],[0,0,1]]`。城市 0 和 1 相连，城市 2 独立，共 2 个省份，返回 `2`。

示例 2：`isConnected = [[1,0,0],[0,1,0],[0,0,1]]`。三座城市互不相连，返回 `3`。

关键约束：`1 <= n <= 200`；`isConnected[i][i] = 1`；矩阵是对称的，即 `isConnected[i][j] == isConnected[j][i]`。本仓库实现额外约定：输入为空（`n = 0`）时返回 `0`。

## 算法知识

城市是顶点，直接道路是无向边，省份就是无向图的**连通分量**。这道题给出的是邻接矩阵，因此：

- 用 **DFS 或 BFS** 遍历图：从每个未访问城市出发，沿矩阵中的 `1` 扩散，能标记多少城市就说明这个分量有多大；启动遍历的次数就是省份数。
- 用 **并查集（Union-Find）**：初始每个城市自成一个集合，遍历所有相连的城市对并合并；每成功合并一次，集合数减 1。所有边处理完后，集合数就是省份数。并查集支持路径压缩和按秩合并，均摊近乎 O(1)。

邻接矩阵有 n² 个元素，即使图很稀疏，读入也需要 O(n²)，所以两种方法的总时间都至少是 O(n²)。

## 解题思路

**DFS 版本**：维护 `visited` 数组。外层从 0 到 n-1 扫描，遇到未访问城市就把它所在省份计数加 1，并从它出发做 DFS：标记当前城市，扫描矩阵的这一行，对所有值为 1 且未访问的城市递归。每个城市只在第一次被发现时标记一次。

**并查集版本**：初始化 `parent[i] = i`、`rank[i] = 0`，当前省份数 `provinces = n`。只需扫描矩阵的上三角（`j > i`），因为矩阵对称，`(i, j)` 和 `(j, i)` 表示同一条无向边，重复处理不会改变结果但会浪费时间。若两城已属于同一集合则跳过；否则按秩合并，并把 `provinces` 减 1。

**正确性依据**：DFS 从一个城市出发恰好访问它的整个连通分量；外层只在遇到尚未访问的城市时启动新遍历，因此每个分量被计数恰好一次。并查集则以“每个连通分量最终恰好合并成一个集合”为不变量：每条边都尝试合并，合并次数 = 顶点数 − 分量数，所以最终的集合数等于分量数。

## 解法一：DFS 遍历连通分量

```go
func findCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	visited := make([]bool, n)
	var dfs func(city int)
	dfs = func(city int) {
		visited[city] = true
		for next := range isConnected[city] {
			if isConnected[city][next] == 1 && !visited[next] {
				dfs(next)
			}
		}
	}
	provinces := 0
	for city := range isConnected {
		if !visited[city] {
			provinces++
			dfs(city)
		}
	}
	return provinces
}
```

- 时间复杂度：O(n²)。每个城市进入 DFS 一次，每次扫描矩阵的一整行。
- 空间复杂度：O(n)，`visited` 数组与递归栈最坏 O(n)。
- 正确性依据：`dfs(city)` 只沿着值为 1 的边扩散，且遇到已访问城市就停止，因此访问集合恰好是 `city` 所在连通分量；外层每次发现一个未访问城市，就开启一个此前从未计数过的分量。

## 解法二：并查集

```go
func findCircleNumUnionFind(isConnected [][]int) int {
	n := len(isConnected)
	parent := make([]int, n)
	rank := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	provinces := n
	for i := range isConnected {
		for j := i + 1; j < n; j++ {
			if isConnected[i][j] != 1 {
				continue
			}
			rootI, rootJ := find(i), find(j)
			if rootI == rootJ {
				continue
			}
			if rank[rootI] < rank[rootJ] {
				rootI, rootJ = rootJ, rootI
			}
			parent[rootJ] = rootI
			if rank[rootI] == rank[rootJ] {
				rank[rootI]++
			}
			provinces--
		}
	}
	return provinces
}
```

- 时间复杂度：O(n²·α(n))，其中 α 是反阿克曼函数，实际可视为常数。扫描矩阵是 O(n²)，每个相连城市对至多执行两次 `find`。
- 空间复杂度：O(n)，`parent` 与 `rank` 数组；`find` 使用迭代路径压缩（路径减半），没有递归栈。
- 正确性依据：初始有 n 个独立集合。每次只在两个不同根之间合并，集合数精确减 1，直到所有边都被处理；最终每个连通分量恰好对应一个集合，因此 `provinces` 就是分量数。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| DFS 遍历 | O(n²) | O(n) | 低 | 给定完整邻接矩阵、只求连通分量数 |
| 并查集 | O(n²·α(n)) | O(n) | 中 | 边会动态增加、需要在线查询连通性时更合适 |
| BFS 遍历 | O(n²) | O(n) | 低 | 与 DFS 等价；担心递归深度时使用 |

## 易错点与边界

- **只扫描上三角或保证对称**：矩阵对称，`(i, j)` 与 `(j, i)` 是同一条边。并查集重复处理虽不影响结果，但会多做无效的 `find`；扫描 `j = i + 1` 开始即可。
- **每成功合并一次才减一**：`provinces--` 必须放在“两个根不同、真正合并”之后。若对每个值为 1 的位置都减一，会把已连通的城市对重复扣减。
- **DFS 忘记 `visited` 判断**：只判断 `isConnected[city][next] == 1` 就直接递归，会在两个相连城市之间无限往返，导致栈溢出。
- **并查集 `find` 不做路径压缩**：链式合并时可能退化成 O(n) 一次查找；配合按秩合并与路径压缩，才接近常数均摊。
- **空输入和单城市**：`n = 0` 应返回 0，`n = 1` 应返回 1；并查集初始化与 `provinces = n` 天然覆盖，但 DFS 要确保外层循环不越界。
- **不要修改输入矩阵**：两种实现都只读取 `isConnected`；测试可以复用同一矩阵多次调用，无需复制。

## 同型变体

- [200. 岛屿数量](../0200-number-of-islands/README.md)：同样求连通分量数，但图是隐式的网格，边由四邻接决定。可以把每个陆地格看成城市，DFS 模板完全相同；并查集版本则对每个陆地格与右、下邻居合并。
- [207. 课程表](../0207-course-schedule/README.md)：图变成有向的先修关系，问题从“数分量”变成“判环”。连通分量的 DFS 模板可以复用，但需要三色状态来检测回边，不能只靠 `visited`。
- [127. 单词接龙](../0127-word-ladder/README.md)：同样是图的遍历，但目标是单源最短路径，需要用 BFS 按层扩展；本题不关心路径长度，只关心连通分量个数。

## 自测清单

- [ ] 能把邻接矩阵看成无向图，并说明省份数就是连通分量数
- [ ] 能独立写出 DFS 版本，并正确使用 `visited` 防止无限递归
- [ ] 能独立写出并查集版本，正确实现 `find` 的路径压缩与按秩合并
- [ ] 能解释为什么只有在“两个根不同”时才能把省份数减 1
- [ ] 能覆盖空图、单城市、全连通、全独立和长链等边界

## 参考资料

- [力扣原题：省份数量](https://leetcode.cn/problems/number-of-provinces/)
- [本仓库内容规范](../../../docs/content-guide.md)
