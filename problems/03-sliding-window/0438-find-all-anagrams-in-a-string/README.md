# 438. 找到字符串中所有字母异位词

> 难度：中等 ｜ 模块：滑动窗口与单调队列 ｜ 标签：哈希表、字符串、滑动窗口 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/find-all-anagrams-in-a-string/)

## 题目描述（意译）

给定字符串 `s` 和字符串 `p`，找出 `s` 中所有是 `p` 的**字母异位词**的连续子串，返回这些子串的起始下标（下标从 0 开始），顺序按起始下标升序。所谓字母异位词，就是字符种类与每个字符的出现次数完全相同、只是排列顺序不同的字符串。

**示例 1**：`s = "cbaebabacd"`，`p = "abc"`，输出 `[0, 6]`。下标 0 起的 `"cba"` 和下标 6 起的 `"bac"` 都是 `"abc"` 的异位词。

**示例 2**：`s = "abab"`，`p = "ab"`，输出 `[0, 1, 2]`。三个长度为 2 的窗口 `"ab"`、`"ba"`、`"ab"` 都符合。

关键约束：`1 <= |s|, |p| <= 3 × 10^4`；两个字符串只含小写英文字母。所有异位词的**长度都等于 `|p|`**，所以这是一个定长窗口问题。

## 算法知识

**定长滑动窗口 + 字符频次比较**。窗口长度固定为 `m = |p|`，每次向右移动一格：加入右侧新字符，同时移除左侧离开窗口的字符。两个长度为 `m` 的字符串互为异位词，当且仅当它们的 26 个字母计数数组完全相同。

比较计数有两种常见做法：

- 每次移动后比较 26 个计数，时间 `O(26n)`，可以视为 `O(n)`；
- 维护一个 `matched` 计数器，表示“当前计数等于目标计数的字母有多少个”。每次只改动两个字母的计数，同时 `O(1)` 更新 `matched`，当 `matched == 26` 时窗口就是异位词，整体严格 `O(n)`。

也可以把目标计数放进哈希表，每次与窗口表逐项比较；写法通用，但常数更大。

## 解题思路

**暴力**：枚举每个长度为 `m` 的窗口，对其字符排序后与排序后的 `p` 比较，`O((n-m+1) · m log m)`；或者对每个窗口重新统计 26 个字母，`O(26n)`。后者其实已经接近最优，只是可以省去重复统计。

**定长窗口**：先统计 `p` 的计数数组 `target`。遍历 `s` 的每个位置 `i`：

1. 把 `s[i]` 的计数加一；
2. 如果 `i >= m`，把离开窗口的 `s[i-m]` 的计数减一；
3. 当 `i >= m-1` 时，窗口正好覆盖 `s[i-m+1 .. i]`。若窗口计数与 `target` 相同，就把 `i-m+1` 加入答案。

两种实现只差在“如何判断计数相同”：

- `matched` 计数版：维护“计数恰好相等的字母数”。修改某个字母的计数前，若它原本相等则 `matched--`；修改后若相等则 `matched++`。初始时窗口为空，所有 `target[c] == 0` 的字母都算相等。
- 哈希表比较版：维护 `window` 哈希表，每步移除计数为 0 的键，然后与 `need` 比较键值对。

正确性依据：当 `i >= m-1` 时，窗口长度恰为 `m`，它包含的字符计数与 `p` 完全相同当且仅当它是 `p` 的排列。滑动过程完整枚举了所有长度为 `m` 的窗口，因此答案不重不漏。

## 解法一：计数数组 + matched 计数

```go
// findAnagrams 定长窗口 + 计数数组：matched 记录计数与目标完全一致的字母个数。
func findAnagrams(s, p string) []int {
	result := []int{}
	if len(p) == 0 || len(p) > len(s) {
		return result
	}
	var target, window [26]int
	for i := range p {
		target[p[i]-'a']++
	}
	matched := 0
	for c := 0; c < 26; c++ {
		if target[c] == 0 {
			matched++
		}
	}
	for i := range s {
		in := s[i] - 'a'
		if window[in] == target[in] {
			matched--
		}
		window[in]++
		if window[in] == target[in] {
			matched++
		}
		if i >= len(p) {
			out := s[i-len(p)] - 'a'
			if window[out] == target[out] {
				matched--
			}
			window[out]--
			if window[out] == target[out] {
				matched++
			}
		}
		if i >= len(p)-1 && matched == 26 {
			result = append(result, i-len(p)+1)
		}
	}
	return result
}
```

- 时间复杂度：`O(n + 26 + |p|)`，即 `O(n)`；每次移动只改动两个字母的计数与 `matched`。
- 空间复杂度：`O(1)`，两个固定 26 大小的数组。
- 正确性依据：性质“`matched` 等于计数相等的字母种类数”在每次增删计数前后都被正确维护（修改前相等则减、修改后相等则加）。窗口长为 `m` 时 `matched == 26` 等价于整个计数数组与 `target` 相同。

## 解法二：哈希表逐窗口比较

```go
// findAnagramsHash 定长窗口 + 哈希表，每一步直接把窗口表与目标表逐项比较。
func findAnagramsHash(s, p string) []int {
	result := []int{}
	if len(p) == 0 || len(p) > len(s) {
		return result
	}
	need := make(map[byte]int, len(p))
	for i := range p {
		need[p[i]]++
	}
	window := make(map[byte]int, len(need))
	for i := range s {
		window[s[i]]++
		if i >= len(p) {
			out := s[i-len(p)]
			window[out]--
			if window[out] == 0 {
				delete(window, out)
			}
		}
		if i >= len(p)-1 && sameCounts(window, need) {
			result = append(result, i-len(p)+1)
		}
	}
	return result
}

func sameCounts(a, b map[byte]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}
```

- 时间复杂度：`O(n · k)`，其中 `k` 是 `p` 中不同字符数，最多 26；每个窗口比较一次哈希表。
- 空间复杂度：`O(k)`，即 `O(1)`（字符集固定为 26，但写法对任意字符集都适用）。
- 正确性依据：窗口长度固定为 `m`，`window` 恰好保存窗口内每个字符的次数，且计数归零的键被删除；`sameCounts` 判断两张表是否完全一致，这正等价于两个字符串互为异位词。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 计数数组 + matched | `O(n)` | `O(1)` | 中 | 字符集小且固定，追求最坏情况性能 |
| 哈希表逐窗口比较 | `O(n · k)`，`k` 为不同字符数 | `O(k)` | 低 | 字符集不固定、写法更直观 |

## 易错点与边界

- **`matched` 初值写成 0**：空窗口时，`p` 中没有出现的字母计数也是 0，与目标相等，必须把这些字母计入 `matched`，否则永远不会等于 26。
- **修改计数时只做 `matched++`**：修改前若计数已经相等，要先 `matched--`，改完若再次相等再 `matched++`；否则一个字母进出窗口会破坏不变量。
- **先移除再添加的时机错乱**：正确顺序是“加入 `s[i]`，若 `i >= m` 再移除 `s[i-m]`”，窗口长度保持为 `m`；下标与结果 `i-m+1` 要一起核对。
- **窗口未满就记录**：只有 `i >= m-1` 时窗口长度才等于 `m`，提前判断会误报。
- **`p` 比 `s` 长或为空**：直接返回空切片 `[]int{}`；`p` 为空时“所有起点都是空串的异位词”没有意义，按空结果约定处理。
- **依赖 `map` 遍历顺序**：哈希表比较只判断键值对是否相等，结果切片按扫描顺序生成，顺序天生升序，不需要额外排序。

## 同型变体

- [3. 无重复字符的最长子串](../0003-longest-substring-without-repeating-characters/README.md)：从定长窗口变成变长窗口，合法条件从“计数相等”变成“无重复字符”，目标从输出位置变成最长长度。
- [76. 最小覆盖子串](../0076-minimum-window-substring/README.md)：窗口不再定长，要求“覆盖 `t` 的字符及次数”并求最短子串；`matched`/`formed` 的思想与本题完全一致。
- [567. 字符串的排列](https://leetcode.cn/problems/permutation-in-string/)（仓库外）：同样判断定长窗口计数是否等于模式串计数，但只要求返回是否存在，可在找到第一个匹配窗口时提前返回。

## 自测清单

- [ ] 能说清为什么异位词窗口长度一定是 `|p|`。
- [ ] 能独立写出 `matched` 版并解释它在每次增删时的更新顺序。
- [ ] 能在 `"abab"`、`"baa"`、`"aaaaaaaa"` 等用例上手工推演窗口移动。
- [ ] 能比较计数数组与哈希表两种实现的时间、空间和适用场景。
- [ ] 能列出空串、`p` 过长、无匹配、窗口在末尾匹配等边界。

## 参考资料

- [LeetCode 438. 找到字符串中所有字母异位词](https://leetcode.cn/problems/find-all-anagrams-in-a-string/)
