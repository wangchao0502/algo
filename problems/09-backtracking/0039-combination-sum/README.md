# 39. 组合总和

> 难度：中等 ｜ 模块：[09 · 回溯与搜索剪枝](../README.md) ｜ 标签：数组、回溯 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/combination-sum/)

## 题目描述（意译）

给定一个**互不相同**的正整数数组 `candidates` 和一个目标整数 `target`，请找出所有和为 `target` 的组合。每个 `candidates` 中的数字可以在同一个组合里被选用任意多次；组合之间不区分顺序，例如 `[2,2,3]` 和 `[2,3,2]` 视为同一个组合。返回所有不重复的组合，顺序不限。

示例 1：`candidates = [2,3,6,7]`，`target = 7`。答案为 `[[2,2,3],[7]]`。

示例 2：`candidates = [2,3,5]`，`target = 8`。答案为 `[[2,2,2,2],[2,3,3],[3,5]]`。

关键约束：`1 <= candidates.length <= 30`，`2 <= candidates[i] <= 40`，候选互不相同，`1 <= target <= 40`。本仓库实现额外约定：`target = 0` 时返回一个空组合 `[[]]`；`target < 0` 视为无解，返回空列表。

## 算法知识

本题是**组合型回溯**：每个元素可以被选多次，但组合内部不计顺序。为了让 `[2,2,3]` 只出现一次，搜索时只允许按**非递减的下标（数值）顺序**选数，这就是回溯参数 `start` 的作用：进入下一层后，只能从当前及之后的候选里继续选。

另一条路径是把问题看成**完全背包计数**：把“组合”当作物品，`dp[s]` 保存所有和为 `s` 的组合；处理每个候选值时，从小到大更新 `sum`，把当前候选追加到 `dp[sum - candidate]` 的每个组合末尾。因为总和是从小到大更新的，同一候选可以被反复使用；因为候选在最外层循环，每个组合只会由它的最大值（最后一个加入的候选）生成一次，不会出现不同顺序的重复。

两种方法的搜索空间与“和为 target 的组合”规模相关，都是输出敏感的；回溯更直观，DP 则把“选/不选”的决策改成了状态表的逐格填充。

## 解题思路

**回溯版本**：

1. 先把 `candidates` 升序排序，方便剪枝。
2. 定义 `dfs(start, remain)`：`remain` 是还需要凑出的和，`path` 是当前已选数字。
3. 若 `remain == 0`，把 `path` 的副本加入结果并返回。
4. 从下标 `start` 开始枚举 `i`：如果 `candidates[i] > remain`，由于数组升序，后面的候选只会更大，直接 `break`；否则把 `candidates[i]` 加入 `path`，递归 `dfs(i, remain - candidates[i])`。
5. 递归返回后撤销选择（弹出末尾元素）。注意递归传的是 `i` 而不是 `i+1`，表示当前数字还可以继续使用。

**完全背包 DP 版本**：

1. 令 `dp[0] = [[]]`（和为 0 有一种空组合），其余 `dp[s]` 初始为空。
2. 依次处理每个候选 `c`：对 `sum` 从 `c` 递增到 `target`，对 `dp[sum-c]` 中的每个组合，在末尾追加 `c` 并放入 `dp[sum]`。
3. 处理完所有候选后，`dp[target]` 就是答案。

**正确性依据**：

- 回溯中，下一层的候选下标不小于当前下标，因此每条路径对应一个非递减的数值序列，也就是一个不计顺序的组合；任一合法组合按非递减顺序排列后，都能沿着 `start` 规则被唯一地生成。
- DP 中，处理完候选 `c` 后，`dp[s]` 恰好包含所有“只使用已处理的候选、和为 s”的组合。对 `c` 的更新允许使用任意多次 `c`，且每个新组合由其去掉一个 `c` 后的小组合唯一得到。由于候选按外层顺序处理，每个组合只会被它的最后一个（最大）候选生成一次。

## 解法一：回溯（排序 + 剪枝）

```go
func combinationSum(candidates []int, target int) [][]int {
	if target < 0 {
		return [][]int{}
	}
	nums := append([]int(nil), candidates...)
	sort.Ints(nums)
	result := make([][]int, 0)
	path := make([]int, 0)
	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			combination := make([]int, len(path))
			copy(combination, path)
			result = append(result, combination)
			return
		}
		for i := start; i < len(nums); i++ {
			if nums[i] > remain {
				break
			}
			path = append(path, nums[i])
			dfs(i, remain-nums[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return result
}
```

- 时间复杂度：设候选个数为 n、`L = target / min(candidates)`（单个组合的最大长度）。搜索树中的节点都是长度不超过 L 的可重组合，节点数上界约为 C(n+L, L)；每个节点至多枚举 n 个候选，收集答案时复制路径需要 O(L)。因此最坏时间 O(C(n+L, L)·n + C·L)，其中 C 是答案个数；剪枝后实际远小于该上界。
- 空间复杂度：O(L) 递归栈与 `path`，不计输出；答案本身需要 O(C·L)。
- 正确性依据：见上文回溯论证；排序保证“当前候选大于剩余目标时其后候选也一定不行”，所以 `break` 是安全的剪枝。

## 解法二：完全背包 DP

```go
func combinationSumDP(candidates []int, target int) [][]int {
	if target < 0 {
		return [][]int{}
	}
	nums := append([]int(nil), candidates...)
	sort.Ints(nums)
	dp := make([][][]int, target+1)
	dp[0] = [][]int{{}}
	for _, candidate := range nums {
		for sum := candidate; sum <= target; sum++ {
			for _, previous := range dp[sum-candidate] {
				combination := make([]int, len(previous)+1)
				copy(combination, previous)
				combination[len(previous)] = candidate
				dp[sum] = append(dp[sum], combination)
			}
		}
	}
	if dp[target] == nil {
		return [][]int{}
	}
	return dp[target]
}
```

- 时间复杂度：设 T 为所有 `dp[s]`（0 ≤ s ≤ target）中保存的组合总数。外层候选循环与内层 `sum` 循环本身耗时 O(n·target)，每生成一个组合需要复制长度为 O(L) 的切片，因此总时间 O(n·target + T·L)。T 可能大于最终答案数 C，因为中间和也会保存组合。
- 空间复杂度：O(target + T·L)，即所有 `dp[s]` 保存的组合；不计输出时至少为 O(target)。
- 正确性依据：按候选逐个处理，`sum` 递增保证当前候选可以被重复选用；每个组合通过“去掉最后一个候选”递归地由更小的和构造而来，且候选外层顺序保证同一组合不会被不同顺序重复生成。

## 解法对比

| 解法 | 时间复杂度 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 回溯 + 排序剪枝 | 最坏 O(C(n+L, L)·n + C·L) | O(L) 递归栈（不计输出） | 低 | 通用；target 较小、需要直接枚举所有组合 |
| 完全背包 DP | O(n·target + T·L) | O(target + T·L) | 中 | 想练习完全背包状态定义、或需要保存中间和的组合时 |
| 朴素枚举所有子集 | O(2^n) 级 | O(n) | 最低 | 不允许重复选数的错误对照，不适用于本题 |

## 易错点与边界

- **递归参数写成 `i + 1`**：这会让每个候选最多用一次，得到的是“每个数只能用一次”的组合，不符合本题“可重复选用”的要求。可重复选时必须递归到同一个 `i`。
- **不排序就使用 `break`**：`candidates[i] > remain` 时直接 `break` 依赖数组升序；若没有排序，后面可能还有更小的候选被漏掉，应该用 `continue` 或先排序。
- **收集答案时不拷贝 `path`**：`path` 是共享切片，后续递归会继续 append / 截断；直接存 `path` 会让所有结果都变成最后一次的状态。必须 `make + copy`，或 `append([]int(nil), path...)`。
- **以为 `start` 能自动去重重复候选**：本题约束候选互不相同，所以 `start` 足够。如果输入有重复数字，仅靠 `start` 仍会生成重复组合，需要额外做“同层跳过相同值”的去重；不要把这个结论误用到组合总和 II。
- **DP 的内层 `sum` 写成从大到小**：那会变成 0/1 背包，每个候选只允许用一次。完全背包必须从小到大更新，才能让同一候选在同一轮中被多次使用。
- **DP 把 `sum` 放外层、候选放内层**：这样会按排列顺序重复生成组合（例如 `[2,5]` 与 `[5,2]` 都被保留）。组合题应把候选放在外层，保证每个组合只由最后一个候选生成一次。
- **边界**：`target = 0` 时本实现返回 `[[]]`；`target < 0` 返回空列表；`[2]`、`target = 1` 应返回空列表而不是死循环。

## 同型变体

- [78. 子集](../0078-subsets/README.md)：同样用 `start` 控制组合顺序，但不再有目标和，每个元素最多选一次，且要在决策树的每个节点（而不只是叶子）收集结果。
- [46. 全排列](../0046-permutations/README.md)：顺序变得重要，不再能用 `start` 限制候选，而是每层从所有未使用元素中选，用 `used` 数组或原地交换。
- [22. 括号生成](../0022-generate-parentheses/README.md)：同样在决策树上枚举序列并剪枝，但约束是括号数量与前缀合法性，而不是剩余目标；两者都利用“进入下一层前剪掉不可能合法的分支”。

## 自测清单

- [ ] 能解释为什么组合题要用 `start`、排列题却不用
- [ ] 能独立写出“排序 + 剪枝 + 撤销选择”的回溯，并正确拷贝结果
- [ ] 能说清可重复选数时为什么递归到 `i` 而不是 `i + 1`
- [ ] 能写出完全背包 DP，并解释候选外层、`sum` 升序各自的作用
- [ ] 能覆盖无解、`target = 0`、负目标、单候选和多组解等边界

## 参考资料

- [力扣原题：组合总和](https://leetcode.cn/problems/combination-sum/)
- [本仓库内容规范](../../../docs/content-guide.md)
