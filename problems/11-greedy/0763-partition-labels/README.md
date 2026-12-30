# 763. 划分字母区间

> 难度：中等 ｜ 模块：[11 · 贪心算法](../README.md) ｜ 标签：字符串、贪心、哈希表 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/partition-labels/)

## 题目描述（意译）

给定一个字符串 `s`，把它划分成尽量多的连续片段，要求同一个字母只出现在其中一个片段里。返回每个片段的长度，按从左到右的顺序排列。

示例 1：`s = "ababcbacadefegdehijhklij"`，划分为 `"ababcbaca"`、`"defegde"`、`"hijhklij"`，返回 `[9, 7, 8]`。
示例 2：`s = "eccer"`，因为 `e` 同时出现在开头和中间，前四个字符必须同属一段，返回 `[4, 1]`。

关键约束：`1 <= s.length <= 500`，只含小写英文字母。本仓库约定空串返回空切片，并用 `[]rune` 支持任意 Unicode 字符。

## 算法知识

核心是**记录每个字符最后出现的位置**，再用一次扫描维护当前片段的右边界。这可以理解为把每个字符的所有出现位置「绑定」在一起：一旦某个字符出现在当前片段内，它的最后一次出现也必须被包含进当前片段。当扫描位置到达当前右边界时，说明片段内所有字符都已完整出现，可以切分。

等价地，把每个字符的范围视为区间 `[首次出现位置, 最后出现位置]`，问题就变成**合并相交区间**：合并后每个区间的长度就是一个片段长度。

## 解题思路

**贪心边界**：

1. 先遍历一次字符串，记录每个字符最后出现的下标 `last[c]`。
2. 设 `start = 0`、`end = 0`，再次从左到右扫描下标 `i`：
   - 更新 `end = max(end, last[s[i]])`，把当前字符的最后出现位置纳入当前片段；
   - 若 `i == end`，说明从 `start` 到 `end` 的字符都不会再出现在后面，可以切分，记录长度 `end - start + 1`，并把 `start` 设为 `i + 1`。

**为什么不能更早切分**：若在 `i < end` 处切分，那么 `s[i]` 之后的某个字符（它的最后出现位置是 `end`）还会出现在片段外，违反「同一字母只出现在一个片段」。而到达 `i == end` 时，当前片段里每个字符的最后出现位置都不超过 `end`，因此切分合法。所以这个划分既合法又最细，片段数最多，长度序列唯一。

**区间合并**：对每个不同字符生成区间 `[first[c], last[c]]`，按左端点排序，依次合并相交的区间（`next.start <= cur.end` 则合并，`cur.end = max(...)`），否则新开一段。合并后各区间长度即为答案。由于不同字符的首次出现位置互不相同，排序后顺序确定。

## 解法一：最后出现位置 + 贪心边界

```go
func partitionLabels(s string) []int {
	runes := []rune(s)
	last := make(map[rune]int, len(runes))
	for i, r := range runes {
		last[r] = i
	}
	parts := make([]int, 0)
	start, end := 0, 0
	for i, r := range runes {
		if last[r] > end {
			end = last[r]
		}
		if i == end {
			parts = append(parts, end-start+1)
			start = i + 1
		}
	}
	return parts
}
```

- 时间复杂度：O(n)，统计最后位置与扫描各一次。
- 空间复杂度：O(k)，`last` 映射保存不同字符的最后位置，k 为不同字符数（本题 k <= 26）。
- 正确性依据：见上文「不能更早切分」与「到达边界时合法」的两方面论证。

## 解法二：字符合并区间

```go
import "sort"

func partitionLabelsMerge(s string) []int {
	runes := []rune(s)
	if len(runes) == 0 {
		return []int{}
	}
	first := make(map[rune]int, len(runes))
	last := make(map[rune]int, len(runes))
	for i, r := range runes {
		if _, ok := first[r]; !ok {
			first[r] = i
		}
		last[r] = i
	}
	intervals := make([][2]int, 0, len(first))
	for r, l := range first {
		intervals = append(intervals, [2]int{l, last[r]})
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	merged := make([][2]int, 0, len(intervals))
	for _, iv := range intervals {
		if len(merged) == 0 || iv[0] > merged[len(merged)-1][1] {
			merged = append(merged, iv)
			continue
		}
		if iv[1] > merged[len(merged)-1][1] {
			merged[len(merged)-1][1] = iv[1]
		}
	}
	parts := make([]int, len(merged))
	for i, iv := range merged {
		parts[i] = iv[1] - iv[0] + 1
	}
	return parts
}
```

- 时间复杂度：O(n + k log k)，统计区间 O(n)，排序 k 个区间，其中 k 为不同字符数（本题 k <= 26，可视为 O(n)）。
- 空间复杂度：O(k)，`first`、`last`、`intervals` 与 `merged` 都与不同字符数成正比。
- 正确性依据：两个字符的区间相交意味着它们的出现位置交错，必须属于同一片段；反复合并相交区间得到的就是每个字符都完整包含在内的最小连续块，长度即片段长度。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 最后位置 + 贪心边界 | O(n) | O(k) | 简单 | 面试首选，代码短、空间小 |
| 合并区间 | O(n + k log k) | O(k) | 中等 | 与「合并区间」题型互相迁移 |

## 易错点与边界

1. 更新 `end` 必须在判断 `i == end` 之前：如果先判断再更新，`last[r]` 更大的字符会被漏掉，导致过早切分。
2. 切分后要把 `start` 更新为 `i + 1`，长度为 `end - start + 1`；用错 `start` 会让片段长度整体错位。
3. 空串应返回空切片；若用 `make([]int, 0)` 与 `nil` 比较，测试中统一用「长度和元素」比较，避免 nil 与非 nil 空切片的差异。
4. 用 `range string` 得到的是字节索引，而 `[]rune` 中下标是字符索引；处理 Unicode 时应像本实现一样先转成 `[]rune`，否则统计最后位置和切片长度都会出错。
5. 区间合并时，新段的条件是 `iv[0] > 当前右端点`；交集端点相接的情形在字符区间里实际不会发生（同一位置不可能有两个字符），但用 `>` 更符合「相交则合并」的语义。
6. 遍历 map 得到区间的顺序不稳定，必须先按左端点排序再合并；本题的贪心思路也依赖位置顺序。

## 同型变体

- [435. 无重叠区间](../0435-non-overlapping-intervals/README.md)：同为区间合并/选择的思路，435 求最多不重叠区间，本题求合并后区间长度。
- [135. 分发糖果](../0135-candy/README.md)：同为一次或多次扫描维护边界的贪心，且都需要从整体上确定相邻约束的影响。
- [55. 跳跃游戏](../0055-jump-game/README.md)：扫描维护可达范围；本题维护的是「当前片段必须延伸到的最远位置」，结构相似。

## 自测清单

- [ ] 能说出 `last` 数组的作用，并解释为什么扫描到 `i == end` 才能切分。
- [ ] 能证明该划分合法且片段数最多。
- [ ] 能处理空串、全相同、全不同、重复交错等边界。
- [ ] 能用区间合并的视角重新实现一遍。
- [ ] 能说明为什么必须用 `[]rune` 而不是字节下标处理 Unicode。

## 参考资料

- [力扣 763. 划分字母区间](https://leetcode.cn/problems/partition-labels/)
