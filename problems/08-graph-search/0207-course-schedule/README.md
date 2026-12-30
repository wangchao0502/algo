# 207. 课程表

> 难度：中等 ｜ 模块：[08 · 图论基础：搜索、拓扑与连通性](../README.md) ｜ 标签：图、拓扑排序、广度优先搜索 ｜ 建议用时：25 分钟 ｜ [力扣原题](https://leetcode.cn/problems/course-schedule/)

## 题目描述（意译）

你要学习 `numCourses` 门课程，编号为 `0` 到 `numCourses - 1`。先修关系用数组 `prerequisites` 给出，其中 `prerequisites[i] = [a, b]` 表示“学习课程 `a` 之前必须先完成课程 `b`”。请判断是否有可能学完全部课程；能则返回 `true`，否则返回 `false`。

示例 1：`numCourses = 2`，`prerequisites = [[1,0]]`。学课程 1 之前要先学课程 0，顺序为 `0 → 1`，可以完成，返回 `true`。

示例 2：`numCourses = 2`，`prerequisites = [[1,0],[0,1]]`。课程 0 和 1 互为先修，形成循环依赖，无法完成，返回 `false`。

关键约束：`1 <= numCourses <= 2000`，`0 <= prerequisites.length <= 5000`，每对先修关系形如 `[a, b]` 且 `a != b`，所有数对互不相同。题目允许有多个互不相关的课程组，也允许某些课程没有任何先修要求。

## 算法知识

把课程看成顶点。对于先修关系 `[a, b]`，从 `b` 向 `a` 连一条有向边，表示“`b` 完成后才轮到 `a`”。于是问题变成：这张有向图能否排出一个拓扑序？**有向图存在拓扑序，当且仅当它是有向无环图（DAG）**。所以“能否学完”等价于“图中是否有环”。

两种经典判环方法：

- **Kahn 算法（BFS 拓扑排序）**：反复取出入度为 0 的顶点并删去它的出边。若最终所有顶点都被取出，说明无环；否则剩下的顶点在环上或依赖环，说明有环。
- **DFS 三色标记**：`0` 表示未访问，`1` 表示正在当前递归路径上，`2` 表示已彻底访问完。DFS 过程中遇到状态 `1` 的顶点，说明找到了一条回边，即存在环。

两者都是 O(V+E)，其中 V 是课程数、E 是先修关系数。本题数据规模下都绰绰有余。

## 解题思路

**Kahn 版本**：

1. 按 `[a, b]` 建边 `b → a`，同时统计每门课的入度（有多少门课是它的直接先修）。
2. 把所有入度为 0 的课程入队——它们现在就可以学。
3. 不断出队：每出队一门课，把它所有后继课程的入度减 1；当某门后继的入度降为 0，说明它的先修都已完成，入队。
4. 统计出队课程数。若等于 `numCourses`，所有课程都能被安排，返回 `true`；否则有环，返回 `false`。

**DFS 版本**：

1. 同样建立邻接表，准备 `state` 数组。
2. 从每个尚未访问的课程出发做 DFS：进入时标 `1`，递归所有后继；如果后继状态为 `1`，说明有一条边指向当前递归路径上的祖先，形成环。
3. 一个顶点的所有后继都访问完后，把它标为 `2`，表示从这个顶点出发不可能再遇到新环。
4. 对所有课程都启动一次 DFS，才能覆盖多个不连通的分量。

**为什么只检查“当前递归路径”**：有向图中的环一定要在某个 DFS 栈内被闭合。状态 `2` 的顶点已经证明从它出发无环，之后从别的顶点再遇到它可以放心跳过，不需要重新搜索。Kahn 的计数判断则等价于“环上的顶点入度永远无法降到 0”。

## 解法一：Kahn 拓扑排序

```go
func canFinish(numCourses int, prerequisites [][]int) bool {
	adjacency := make([][]int, numCourses)
	indegree := make([]int, numCourses)
	for _, prerequisite := range prerequisites {
		course, required := prerequisite[0], prerequisite[1]
		adjacency[required] = append(adjacency[required], course)
		indegree[course]++
	}
	queue := make([]int, 0, numCourses)
	for course := range indegree {
		if indegree[course] == 0 {
			queue = append(queue, course)
		}
	}
	finished := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		finished++
		for _, next := range adjacency[current] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return finished == numCourses
}
```

- 时间复杂度：O(V+E)，每条边只会被处理一次，每个顶点入队至多一次。
- 空间复杂度：O(V+E)，邻接表占 O(V+E)，入度数组与队列占 O(V)。
- 正确性依据：一个顶点入度降为 0，当且仅当它的全部先修已完成。若图无环，拓扑排序算法一定能输出全部顶点；若图有环，环上的顶点互相等待，入度不可能归零，出队数小于 V。因此 `finished == numCourses` 恰好等价于无环。

## 解法二：DFS 三色判环

```go
func canFinishDFS(numCourses int, prerequisites [][]int) bool {
	adjacency := make([][]int, numCourses)
	for _, prerequisite := range prerequisites {
		course, required := prerequisite[0], prerequisite[1]
		adjacency[required] = append(adjacency[required], course)
	}
	// state: 0 未访问，1 在当前递归栈中，2 已完成。
	state := make([]int, numCourses)
	var hasCycle func(course int) bool
	hasCycle = func(course int) bool {
		if state[course] == 1 {
			return true
		}
		if state[course] == 2 {
			return false
		}
		state[course] = 1
		for _, next := range adjacency[course] {
			if hasCycle(next) {
				return true
			}
		}
		state[course] = 2
		return false
	}
	for course := range state {
		if state[course] == 0 && hasCycle(course) {
			return false
		}
	}
	return true
}
```

- 时间复杂度：O(V+E)，每个顶点只会被完整展开一次（状态变为 2 后不再进入），每条边检查一次。
- 空间复杂度：O(V+E)，邻接表 O(V+E)、状态数组 O(V)、递归栈最坏 O(V)。
- 正确性依据：进入顶点时标 `1`，若在它完成前又遇到它，说明存在从它出发回到它的有向路径，即环。若没有环，任何顶点的所有后继最终都会变成 `2`，不会误报。状态 `2` 的顶点从它出发已确认无环，复用时直接返回 `false`（无环）是正确的。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| Kahn 拓扑排序 | O(V+E) | O(V+E) | 低 | 需要输出拓扑序、或判断“能否排完”时最直观 |
| DFS 三色判环 | O(V+E) | O(V+E) | 中 | 只判环、图以邻接表给出；也便于顺带记录拓扑序（逆后序） |

## 易错点与边界

- **边的方向**：`[a, b]` 表示先学 `b` 再学 `a`，建边为 `b → a`。如果只判断“有没有环”，把所有边反向建图仍然是同一张无向意义下的环结构，结果碰巧不变；但一旦扩展成输出拓扑序（课程表 II），方向写反就会得到反序，必须一开始就约定清楚。
- **多个连通分量**：Kahn 的初始队列必须包含**所有**入度为 0 的课程；DFS 必须在外层遍历全部课程，不能只从 0 号课程开始，否则会漏掉其他分量里的环。
- **DFS 状态不复位**：一个顶点探索完标记为 `2` 后不要重置成 `0`，否则同一个子图会被反复搜索，复杂度退化，还可能重复检测。状态 `1` 只在递归返回后改为 `2`，不能提前改。
- **自环与重复边**：`[a, a]` 会形成自环，两种方法都应判为有环；题目保证先修关系不重复，但 Kahn 即使遇到重复边也能正确处理（入度按边数累加、按边数递减）。
- **空课程表或空先修列表**：`numCourses == 0`、`prerequisites` 为空时应返回 `true`；初始化队列和数组时不要假设至少有一门课或至少有一条边。
- **用“队列为空时还有顶点没出队”代替计数**：两者等价，但直接比较 `finished == numCourses` 更不容易漏写分支。

## 同型变体

- [547. 省份数量](../0547-number-of-provinces/README.md)：从有向图的判环变成无向图的连通分量计数，不再关心方向，DFS 或并查集都可行；相同点是都要从每个未访问顶点启动遍历以覆盖所有分量。
- [127. 单词接龙](../0127-word-ladder/README.md)：同样把问题建模为图，但要求无权图上的最短路径，使用 BFS 按层扩展；本题只判断是否存在拓扑序，不需要距离信息。
- [200. 岛屿数量](../0200-number-of-islands/README.md)：网格上的隐式无向图连通分量计数；遍历模板与本题的 DFS 类似，但不需要保存邻接表，也没有“方向”和“环”的概念。

## 自测清单

- [ ] 能把先修关系转成有向边，并解释“可完成全部课程 ⇔ 有向图无环”
- [ ] 能独立写出 Kahn 算法：入度数组、所有零入度顶点入队、按出队数判断
- [ ] 能独立写出 DFS 三色判环，并说清状态 `1`、`2` 的含义及不回退的理由
- [ ] 能覆盖多连通分量、自环、空图和无先修关系等边界
- [ ] 能在此基础上扩展出课程表 II：记录出队顺序或逆后序，并验证它满足所有先修约束

## 参考资料

- [力扣原题：课程表](https://leetcode.cn/problems/course-schedule/)
- [本仓库内容规范](../../../docs/content-guide.md)
