# 76. 最小覆盖子串

> 难度：困难 ｜ 模块：滑动窗口与单调队列 ｜ 标签：哈希表、字符串、滑动窗口 ｜ 建议用时：35 分钟 ｜ [力扣原题](https://leetcode.cn/problems/minimum-window-substring/)

## 题目描述（意译）

给定字符串 `s` 和字符串 `t`，找出 `s` 中最短的连续子串，使该子串包含 `t` 中的所有字符，并且每个字符的出现次数不少于它在 `t` 中的次数。如果这样的子串不存在，返回空串 `""`。题目保证测试数据中答案唯一。

**示例 1**：`s = "ADOBECODEBANC"`，`t = "ABC"`，输出 `"BANC"`。`"BANC"` 覆盖了 `A`、`B`、`C` 各一次，长度 4，且不存在更短的覆盖子串。

**示例 2**：`s = "a"`，`t = "a"`，输出 `"a"`。

**示例 3**：`s = "a"`，`t = "aa"`，输出 `""`，因为 `s` 中只有一个 `a`，次数不够。

关键约束：`1 <= |s|, |t| <= 10^5`；`s` 和 `t` 只含大写、小写英文字母；要求的是**次数**覆盖，而不仅是字符种类覆盖。

## 算法知识

这道题是**变长滑动窗口 + 频次统计**的代表。窗口 `[left, right]` 向右扩张，直到它覆盖了 `t`；覆盖之后尽量向右收缩左边界，记录更短的合法窗口。与“无重复最长子串”相比，合法条件从“不能重复”变成“必须覆盖”，但骨架一致：右指针只扩张、左指针只收缩。

统计时有两个关键量：

- `need[c]`：`t` 中字符 `c` 需要的次数。
- `formed`：当前窗口中有多少种字符**已经达到** `need[c]` 次。`required` 是 `t` 中不同字符的种类数。当 `formed == required` 时，窗口覆盖了 `t` 的所有字符且次数足够。

这里必须区分“种类满足”和“次数满足”。例如 `t = "aa"`，窗口里有一个 `a` 时种类已经出现，但次数并未满足，`formed` 不应增加。

## 解题思路

暴力思路：枚举所有起点和终点，检查子串是否覆盖 `t`，时间至少 `O(n²)`，在 `10^5` 的规模下不可行。

滑动窗口的推导：

1. 右指针 `right` 向右移动，把 `s[right]` 加入窗口计数。若该字符的需求次数刚刚被满足（`window[c] == need[c]`），就让 `formed++`。
2. 只要 `formed == required`，当前窗口就是合法的。此时先尝试更新最短答案，再把 `s[left]` 移出窗口、`left++`，看能否得到更短的合法窗口。
3. 移除 `s[left]` 时，如果它在移除前恰好满足需求（`window[lc] == need[lc]`），移除后就不再满足，所以先 `formed--`，再减少计数。
4. 当窗口不再合法时，继续扩展右指针。

为什么不会漏解？任何合法的候选窗口，在其右端点被处理时都会因为“覆盖”而被纳入收缩循环；收缩循环会一直进行到最小合法位置，因此以该右端点结尾的最短合法窗口一定被记录。任何最优解都是某个右端点对应的最短合法窗口，所以最终答案最优。右指针和左指针都只前进，每个字符进出窗口各一次，总时间 `O(n)`。

两种实现的结构完全相同：一种用字符集大小的数组（ASCII 共 128 个），另一种用 `map[byte]int`，后者不限制字符集，但常数更大。

## 解法一：频次数组 + formed 计数

```go
// minWindow 用数组计数 + 窗口内“已满足所需次数的字符种类数”（formed）维护可变窗口。
func minWindow(s, t string) string {
	if len(t) == 0 || len(t) > len(s) {
		return ""
	}
	var need [128]int
	required := 0
	for i := range t {
		if need[t[i]] == 0 {
			required++
		}
		need[t[i]]++
	}
	var window [128]int
	formed, left := 0, 0
	bestStart, bestLen := 0, len(s)+1
	for right := range s {
		c := s[right]
		window[c]++
		if need[c] > 0 && window[c] == need[c] {
			formed++
		}
		for formed == required {
			if right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			lc := s[left]
			if need[lc] > 0 && window[lc] == need[lc] {
				formed--
			}
			window[lc]--
			left++
		}
	}
	if bestLen == len(s)+1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
```

- 时间复杂度：`O(n + |t|)`，每个字符最多进入、离开窗口各一次。
- 空间复杂度：`O(1)`，`need` 与 `window` 都是固定大小 128 的数组，与输入长度无关。
- 正确性依据：`formed` 始终等于“窗口中次数不少于 `need` 的字符种类数”；`formed == required` 当且仅当窗口覆盖 `t`。收缩循环枚举了每个右端点下所有合法的左端点，只在其中取最短者，故覆盖了全部候选窗口。
- 适用场景：字符集为 ASCII 的输入，常数小、速度快。

## 解法二：哈希表 + matched 计数

```go
// minWindowHashMap 用哈希表记录需求与窗口计数，是同一窗口骨架的另一种写法。
func minWindowHashMap(s, t string) string {
	if len(t) == 0 || len(t) > len(s) {
		return ""
	}
	need := make(map[byte]int, len(t))
	for i := range t {
		need[t[i]]++
	}
	window := make(map[byte]int, len(need))
	matched, required := 0, len(need)
	left := 0
	bestStart, bestLen := 0, len(s)+1
	for right := range s {
		c := s[right]
		if need[c] > 0 {
			window[c]++
			if window[c] == need[c] {
				matched++
			}
		}
		for matched == required {
			if right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			lc := s[left]
			if need[lc] > 0 {
				if window[lc] == need[lc] {
					matched--
				}
				window[lc]--
			}
			left++
		}
	}
	if bestLen == len(s)+1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
```

- 时间复杂度：期望 `O(n + |t|)`，哈希表单次读写为均摊 `O(1)`；最坏情况下取决于哈希实现。
- 空间复杂度：`O(|t|)`，只保存 `t` 中出现的字符及它们在窗口中的计数。
- 正确性依据：与解法一相同，`matched` 记录达到需求次数的字符种类数；只对 `need` 中存在的字符维护计数，`matched == required` 等价于覆盖 `t`。
- 适用场景：字符集较大或不固定（例如任意 Unicode 字节）时更通用。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 频次数组 + formed | `O(n + |t|)` | `O(1)`（固定 128 数组） | 中 | ASCII 字符集，追求性能 |
| 哈希表 + matched | 期望 `O(n + |t|)` | `O(|t|)` | 中 | 字符集不固定或未知 |

## 易错点与边界

- **formed 的增减条件写成 `>=`**：一个字符在窗口里可能超出需求次数，只有从 `need[c]-1` 变为 `need[c]` 的那一刻才新增一个满足的种类；用 `>=` 会重复计数。
- **移除字符时先减计数再判断**：判断 `window[lc] == need[lc]` 必须在递减之前做，否则永远不相等，`formed` 不会下降，窗口无法收缩。
- **在收缩之后才记录答案**：应先判断当前窗口合法并更新答案，再移出左字符；否则最短窗口可能被漏掉。
- **忽略次数要求**：`t = "aa"` 时窗口只有一个 `a` 不算覆盖；`required` 统计的是不同字符种类，而 `need` 必须保存次数。
- **无解时的返回值**：用 `bestLen = len(s)+1` 作为哨兵，无解时返回 `""`，不要用 `bestStart` 直接切片导致越界或返回错误子串。
- **空串防御**：`t` 为空时本题约束不会出现，但防御性返回 `""`，避免 `required == 0` 造成死循环或错误答案。

## 同型变体

- [3. 无重复字符的最长子串](../0003-longest-substring-without-repeating-characters/README.md)：合法条件从“覆盖 `t`”改成“窗口内无重复字符”，目标从最短变成最长；同样是右扩左缩的变长窗口。
- [438. 找到字符串中所有字母异位词](../0438-find-all-anagrams-in-a-string/README.md)：窗口长度固定为 `|p|`，要求窗口计数与模式计数完全相等，输出所有起点而不是最短窗口。
- [209. 长度最小的子数组](../0209-minimum-size-subarray-sum/README.md)：把“字符次数覆盖”换成“窗口元素和 ≥ target”，元素均为正整数，求最短长度；收缩条件改为 `sum >= target`。

## 自测清单

- [ ] 能解释 `formed` 与 `required` 各表示什么，以及为什么 `formed == required` 等价于覆盖。
- [ ] 能独立写出数组版本，并正确安排“更新答案—判断形成—移出字符”的顺序。
- [ ] 能说出为什么右端点固定时收缩到不能收缩才停，仍能覆盖最优解。
- [ ] 能用 `t = "aa"`、`s` 中字符次数不足、答案在两端等边界验证代码。
- [ ] 能把哈希表版本改写成数组版本，并比较常数与内存。

## 参考资料

- [LeetCode 76. 最小覆盖子串](https://leetcode.cn/problems/minimum-window-substring/)
