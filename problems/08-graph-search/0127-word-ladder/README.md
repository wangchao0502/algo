# 127. 单词接龙

> 难度：困难 ｜ 模块：[08 · 图论基础：搜索、拓扑与连通性](../README.md) ｜ 标签：广度优先搜索、哈希表、字符串 ｜ 建议用时：30 分钟 ｜ [力扣原题](https://leetcode.cn/problems/word-ladder/)

## 题目描述（意译）

给定起点单词 `beginWord`、终点单词 `endWord` 和一个词表 `wordList`。一次“转换”指把当前单词的恰好一个字母改成另一个字母，且转换后的单词必须出现在 `wordList` 中。请找出从 `beginWord` 到 `endWord` 的最短转换序列，返回序列中的**单词个数**（起点和终点都计入）；如果终点不可达，返回 `0`。

示例 1：`beginWord = "hit"`，`endWord = "cog"`，`wordList = ["hot","dot","dog","lot","log","cog"]`。最短序列为 `hit → hot → dot → dog → cog`，共 5 个单词，所以返回 `5`。

示例 2：`beginWord = "hit"`，`endWord = "cog"`，`wordList = ["hot","dot","dog","lot","log"]`。`cog` 不在词表中，无法到达，返回 `0`。

关键约束：所有单词长度相同（1 到 10），只含小写字母；`wordList` 中单词互不相同；`beginWord != endWord`；终点必须出现在词表中才可能到达。题目保证每次只改一个字母、且中间单词必须来自词表。本仓库额外约定：若调用方传入 `beginWord == endWord`，直接返回 `1`（不依赖该词是否在词表中），这属于力扣约束之外的防御性约定。

## 算法知识

把每个单词看成图中的一个顶点：如果两个单词恰好相差一个字母，就在它们之间连一条无向边。每次转换的代价都是 1，于是“最少转换次数”就是无权图上的最短路径，天然适合用**广度优先搜索（BFS）**。

难点不在 BFS 本身，而在“如何快速找到邻居”。如果每次拿当前单词与其他所有单词逐一比较，单次扩展就是 O(N·L)，整体会退化为 O(N²·L)。更高效的做法是**枚举替换**：对当前单词的每个位置尝试替换成 26 个字母，得到的新单词拿去哈希表中查询，单次扩展只需 O(26·L²)（构造字符串与哈希本身是 O(L)）。BFS 的层序保证：第一次遇到 `endWord` 时的层数就是最短长度。

**双向 BFS** 是本题的常见优化：同时从起点和终点向外扩展，每次只扩展当前规模较小的一侧，当两侧在某层“相遇”时，就得到一条最短路径。它不改变最坏复杂度，但通常能显著减少访问的状态数。

## 解题思路

1. **建模**：单词是点，相差一个字母是边，转换序列长度就是路径上的点数。
2. **准备哈希表**：把 `wordList` 放入集合，先判断 `endWord` 是否存在，不存在直接返回 0。
3. **BFS**：队列初始放入 `beginWord`，步数从 1 开始（起点算一个单词）。每处理完一整层，步数加 1；扩展某个单词时，枚举它所有“改一个字母”的候选，命中词表就视为新状态。
4. **去重**：一个单词第一次被发现时就从词表中删除（或标记为已访问），之后不再入队。BFS 按层推进，先发现的路径一定不比后发现的更长，所以重复访问没有意义。
5. **结束条件**：生成的候选恰好是 `endWord` 时，返回当前步数；队列耗尽仍未相遇则返回 0。
6. **双向优化**：维护 `front` 和 `back` 两个集合，每次把较小的集合当作“前沿”扩展；候选出现在另一侧集合中时立即返回 `steps + 1`。由于每次都完整扩展一整层，第一次相遇时两侧走过的边数之和最小。

**正确性依据**：BFS 的队列按到起点的距离非降序处理顶点，第一次到达某顶点的路径必为最短。每发现 `endWord` 时立刻返回的步数，正是该最短路径包含的单词数。双向 BFS 中，`steps` 始终等于“已从两侧完整扩展的层数之和 + 1”；当前沿生成的新候选落在另一侧前沿时，两侧路径可以拼接，因而总长度恰为 `steps + 1`，且任何更短的路径都会在此前更早相遇。

## 解法一：单向 BFS（按层扩展）

```go
func ladderLength(beginWord string, endWord string, wordList []string) int {
	if beginWord == endWord {
		return 1
	}
	dict := make(map[string]struct{}, len(wordList))
	for _, word := range wordList {
		dict[word] = struct{}{}
	}
	if _, ok := dict[endWord]; !ok {
		return 0
	}
	delete(dict, beginWord)
	queue := []string{beginWord}
	steps := 1
	for len(queue) > 0 {
		steps++
		for size := len(queue); size > 0; size-- {
			word := queue[0]
			queue = queue[1:]
			for i := range word {
				for c := byte('a'); c <= 'z'; c++ {
					if c == word[i] {
						continue
					}
					next := word[:i] + string(c) + word[i+1:]
					if _, ok := dict[next]; !ok {
						continue
					}
					if next == endWord {
						return steps
					}
					delete(dict, next)
					queue = append(queue, next)
				}
			}
		}
	}
	return 0
}
```

- 时间复杂度：设词表长度 N、单词长度 L，则 O(N · 26 · L²)。每个单词至多出队一次；每次出队枚举 `L × 26` 个候选，拼接字符串与哈希查找各需 O(L)。26 是常数，可简写为 O(N·L²)。
- 空间复杂度：O(N·L)，哈希表与队列保存单词。
- 正确性依据：按层 BFS 第一次到达 `endWord` 时，层数即最短序列的单词数；已访问单词从 `dict` 删除后不再入队，不会影响最短路，因为 BFS 先到者距离不更长。

## 解法二：双向 BFS

```go
func ladderLengthBidirectional(beginWord string, endWord string, wordList []string) int {
	if beginWord == endWord {
		return 1
	}
	dict := make(map[string]struct{}, len(wordList))
	for _, word := range wordList {
		dict[word] = struct{}{}
	}
	if _, ok := dict[endWord]; !ok {
		return 0
	}
	delete(dict, beginWord)
	front := map[string]struct{}{beginWord: {}}
	back := map[string]struct{}{endWord: {}}
	steps := 1
	for len(front) > 0 && len(back) > 0 {
		if len(front) > len(back) {
			front, back = back, front
		}
		nextFront := make(map[string]struct{})
		for word := range front {
			for i := range word {
				for c := byte('a'); c <= 'z'; c++ {
					if c == word[i] {
						continue
					}
					next := word[:i] + string(c) + word[i+1:]
					if _, ok := back[next]; ok {
						return steps + 1
					}
					if _, ok := dict[next]; ok {
						nextFront[next] = struct{}{}
						delete(dict, next)
					}
				}
			}
		}
		front = nextFront
		steps++
	}
	return 0
}
```

- 时间复杂度：最坏仍是 O(N · 26 · L²)，因为每个单词仍可能被一侧访问一次；但两侧同时推进、且每次扩展较小前沿，通常只需展开靠近两端的若干层，访问的状态数远少于单向 BFS。
- 空间复杂度：O(N·L)，两个前沿集合与哈希表。
- 正确性依据：两侧都按层推进，`steps` 记录“两侧完整扩展的层数之和 + 1”。候选与另一侧前沿相交时，两侧已走过的边数加上这条新边就是一条可行路径，长度为 `steps + 1`；任何更短的路径都会在更早的层相遇。交换 `front` 与 `back` 只是改变扩展方向，不改变层深之和。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 单向 BFS | O(N·26·L²) | O(N·L) | 低 | 通用；状态总数不大或只需求最短路 |
| 双向 BFS | 最坏 O(N·26·L²)，通常更少 | O(N·L) | 中 | 词表大、分支多、两端较远；面试加分项 |

## 易错点与边界

- **忘记先检查终点在不在词表**：`endWord` 不在 `wordList` 时，BFS 永远不可能生成它，必须提前返回 0，否则会做无用功（双向前沿里不能凭空放入终点）。
- **层数差一**：起点本身算一个单词，直接相邻应返回 2；把 `steps` 初始化成 0 或把起点层算成 0，会得到 1 或把答案少算 1。
- **忘记删除已访问单词**：同一个单词可能从多个邻居被再次发现并重复入队，复杂度和层数都会出问题；单向 BFS 中要在“入队前”删除。
- **双向 BFS 的相遇判定顺序**：必须先检查候选是否在另一侧 `frontier` 中，再检查是否在词表中。另一侧的单词通常已从词表删除，若顺序写反会漏掉相遇。
- **双向 BFS 不做小侧优先**：正确性仍然成立，但每次都可能扩展较大的前沿，失去优化意义；交换后请注意后续仍按同样的 `steps + 1` 公式计数。
- **输入约束之外的相等起点终点**：`beginWord == endWord` 时不能靠“改一个字母”发现终点，应直接返回 1；若误返回 0，会与“零次转换”的直观不符。

## 同型变体

- [79. 单词搜索](../../09-backtracking/0079-word-search/README.md)：搜索对象从“单词集合构成的隐式图”换成“网格中的相邻格”，且路径不能重复使用格子。它不需求长度最短，而是判断是否存在一条精确匹配的路径，因此从 BFS 最短层数换成 DFS 回溯 + 状态撤销。
- [994. 腐烂的橘子](../0994-rotting-oranges/README.md)：从单源最短路径变为**多源** BFS：所有腐烂橘子同时入队，按层扩散，层数就是最近源点的最短距离。若把本题的 `front` 换成多个起点，思路完全一致。
- [200. 岛屿数量](../0200-number-of-islands/README.md)：同样是隐式图上的 BFS/DFS，但只关心连通分量个数，不需要记录距离，因此可以原地把访问过的格子改成水，省去单独的 visited 数组。

## 自测清单

- [ ] 能把单词转换关系抽象成无权图，并说明为什么 BFS 第一次到达即为最短
- [ ] 能独立写出按层 BFS，并正确计算“转换序列的单词数”（起点计 1）
- [ ] 能解释为什么把已访问单词从哈希表中删除不会漏掉更短路径
- [ ] 能实现双向 BFS，并说清每次扩展较小前沿、以及 `steps + 1` 的由来
- [ ] 能覆盖终点不在词表、不可达、直接相邻、多步最短路和起点终点相同等边界

## 参考资料

- [力扣原题：单词接龙](https://leetcode.cn/problems/word-ladder/)
- [本仓库内容规范](../../../docs/content-guide.md)
