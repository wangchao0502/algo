# 155. 最小栈

> 难度：中等 ｜ 模块：栈与单调栈 ｜ 标签：设计、栈 ｜ 建议用时：20 分钟 ｜ [力扣原题](https://leetcode.cn/problems/min-stack/)

## 题目描述（意译）

设计一个支持 `push`、`pop`、`top` 和 `getMin` 操作的栈，并要求**每个操作都在常数时间内完成**，其中 `getMin` 返回当前栈中的最小元素。

需要实现力扣常用的最小栈类型：

- `MinStack()`：初始化栈对象；
- `void push(int val)`：把元素 `val` 压入栈；
- `void pop()`：弹出栈顶元素；
- `int top()`：返回栈顶元素；
- `int getMin()`：返回栈中的最小元素。

**示例**：依次执行 `push(-2)`、`push(0)`、`push(-3)`、`getMin()`、`pop()`、`top()`、`getMin()`，对应的返回值为 `-3`、`0`、`-2`。

关键约束：`-2^31 <= val <= 2^31 - 1`；`pop`、`top`、`getMin` 只在栈非空时调用；最多进行 `3 × 10^4` 次调用。

## 算法知识

这是一道**设计题**，考察如何在基础数据结构上扩展出 `O(1)` 的聚合查询。朴素栈可以在 `O(1)` 时间完成 `push/pop/top`，但 `getMin` 需要扫描所有元素，是 `O(n)`。由于题目要求 `getMin` 也是 `O(1)`，需要在压栈时就把“当前最小值”的历史记下来。

两种常见结构：

1. **辅助栈**：数据栈保存元素，辅助栈同步保存每个位置对应的前缀最小值。`getMin` 就是辅助栈栈顶。
2. **差值法**：只用一个栈保存 `x - 压栈前的最小值`；差值为负表示 `x` 刷新了最小值。用当前最小值配合差值，就能还原栈顶元素并恢复旧最小值。

两者都是“空间换时间”的 `O(1)` 操作，差值法的空间常数更小，但需要小心整数溢出与边界。

## 解题思路

**为什么不能在 `getMin` 时临时扫描？** 因为最坏情况下每次 `getMin` 都要遍历整个栈，`3 × 10^4` 次调用可能达到 `O(n²)`，无法保证每步 `O(1)`。

**辅助栈思路**：维护 `values` 和 `mins` 两个栈。`Push(val)` 时，把 `val` 压入 `values`，同时把 `min(val, 当前最小值)` 压入 `mins`；`Pop()` 时两个栈同步弹出；`Top()` 返回 `values` 栈顶，`GetMin()` 返回 `mins` 栈顶。因为每个位置的 `mins` 记录的是从栈底到该位置的最小值，弹出后新的栈顶对应的最小值自然也恢复了。

**差值法思路**：只用一个栈和一个 `min` 变量。压栈时记录 `diff = x - 当前min`：

- 若 `diff < 0`，说明 `x` 比当前最小值还小，`x` 成为新的 `min`，同时栈顶保存这个负差值；
- 若 `diff >= 0`，最小值不变。

还原栈顶元素时：如果栈顶 `diff < 0`，说明它就是当前最小值，返回 `min`；否则返回 `min + diff`。弹栈时：如果弹出的 `diff < 0`，说明被弹出的是当前最小值，旧最小值等于 `min - diff`，据此恢复；否则最小值不变。

为什么 `Top` 用“当前 `min`”而不是“压栈时的 `min`”也能算对？因为对于栈顶元素，如果它不是降低最小值的那一个（`diff >= 0`），那么在它之后没有任何元素能再降低最小值——否则那个元素会压在它上面，它就不是栈顶了；所以当前 `min` 就等于它压栈时的 `min`。

## 解法一：同步辅助栈

```go
// MinStack 用两个切片分别保存元素与“到当前位置为止的最小值”，全部操作 O(1)。
type MinStack struct {
	values []int
	mins   []int
}

func Constructor() MinStack {
	return MinStack{}
}

func (st *MinStack) Push(val int) {
	st.values = append(st.values, val)
	if len(st.mins) == 0 || val < st.mins[len(st.mins)-1] {
		st.mins = append(st.mins, val)
	} else {
		st.mins = append(st.mins, st.mins[len(st.mins)-1])
	}
}

func (st *MinStack) Pop() {
	st.values = st.values[:len(st.values)-1]
	st.mins = st.mins[:len(st.mins)-1]
}

func (st *MinStack) Top() int {
	return st.values[len(st.values)-1]
}

func (st *MinStack) GetMin() int {
	return st.mins[len(st.mins)-1]
}
```

- 时间复杂度：`Push`、`Pop`、`Top`、`GetMin` 均为 `O(1)`。
- 空间复杂度：`O(n)`，两个栈各保存 `n` 个元素（`mins` 也可以看成每个位置的前缀最小值）。
- 正确性依据：不变量是 `mins[k] = min(values[0..k])`。`Push` 把新的前缀最小值压栈，`Pop` 同步弹出并恢复上一层的前缀最小值，因此 `GetMin` 返回的始终是当前全部元素的最小值。

## 解法二：单栈差值法

```go
// MinStackDiff 只用一个栈：保存“压入值 - 当时最小值”的差值。
// 差值为负说明压入值成为新的最小值；用 int64 避免 int32 边界值相减溢出。
type MinStackDiff struct {
	diffs []int64
	min   int64
}

func ConstructorDiff() MinStackDiff {
	return MinStackDiff{}
}

func (st *MinStackDiff) Push(val int) {
	x := int64(val)
	if len(st.diffs) == 0 {
		st.diffs = append(st.diffs, 0)
		st.min = x
		return
	}
	diff := x - st.min
	st.diffs = append(st.diffs, diff)
	if diff < 0 {
		st.min = x
	}
}

func (st *MinStackDiff) Pop() {
	diff := st.diffs[len(st.diffs)-1]
	st.diffs = st.diffs[:len(st.diffs)-1]
	if diff < 0 {
		st.min -= diff // 恢复压入该元素之前的最小值
	}
}

func (st *MinStackDiff) Top() int {
	diff := st.diffs[len(st.diffs)-1]
	if diff < 0 {
		return int(st.min)
	}
	return int(st.min + diff)
}

func (st *MinStackDiff) GetMin() int {
	return int(st.min)
}
```

- 时间复杂度：四个操作均为 `O(1)`。
- 空间复杂度：`O(n)`，只用一个 `int64` 栈，比双栈节省一半左右的元素存储。
- 正确性依据：第一个元素压栈时直接存差值 0 并把它设为最小值；之后第 `k` 个差值定义为 `x_k - min_{k-1}`（压栈前的最小值）。若差值为负，`x_k` 就是新的最小值，`GetMin` 返回 `min`；`Pop` 时由 `min - diff` 还原压栈前的最小值。对栈顶元素，若差值非负，则其压栈后没有更小的值压在它上面，当前 `min` 等于它压栈时的最小值，因此 `Top = min + diff` 成立。
- 注意：第二个结构使用构造函数 `ConstructorDiff()`，以避免与题目要求的 `Constructor()` 重名；题目 API 的 `MinStack` 仍使用标准的 `Constructor()`。

## 解法对比

| 解法 | 单次操作时间 | 空间复杂度 | 实现难度 | 适用场景 |
| --- | --- | --- | --- | --- |
| 同步辅助栈 | `O(1)` | `O(n)`（两个栈） | 低 | 面试首选，思路直观、不容易出错 |
| 单栈差值法 | `O(1)` | `O(n)`（一个 `int64` 栈） | 中 | 追求空间常数、考察对边界与溢出的处理 |

## 易错点与边界

- **`Pop` 忘记同步弹出辅助栈**：只弹出 `values` 而不同步弹出 `mins`，`GetMin` 会读到已经失效的最小值，后续压栈也会基于错误栈顶。
- **差值法用 `int` 存差值导致溢出**：题目允许 `int32` 边界值，两次极值相减可能超出 32 位；实现中统一用 `int64` 保存差值与最小值。
- **`Top` 还原公式不完整**：差值为负时，栈顶元素本身就是当前最小值 `min`，不能用 `min + diff`（会得到错误结果）；只有差值非负时才返回 `min + diff`。
- **`Pop` 时先截断再取差值**：要先取出栈顶差值再缩短切片，否则越界或取错元素；恢复 `min` 的时机要在差值保存之后。
- **空栈调用**：`Pop`、`Top`、`GetMin` 在题目约束下不会在空栈上调用，实现中没有做额外防御；如果自行扩展，应明确约定（例如 panic 或返回哨兵值）。
- **最小值重复出现**：辅助栈每次压栈都追加一份当前最小值（包括相等的情况），弹出时才能逐层恢复；不要只在“更小”时才追加。

## 同型变体

- [20. 有效的括号](../0020-valid-parentheses/README.md)：最基础的栈应用，重点在“后进先出”与配对，不涉及聚合查询。
- [394. 字符串解码](../0394-decode-string/README.md)：栈中保存嵌套结构的多层状态，遇到 `]` 时恢复上一层上下文；与本题“弹出后恢复旧状态”的思想一致。
- [232. 用栈实现队列](https://leetcode.cn/problems/implement-queue-using-stacks/)（仓库外）：同样是设计题，用两个栈模拟队列，弹出时通过“倒栈”获得均摊 `O(1)` 的操作。

## 自测清单

- [ ] 能说清为什么 `getMin` 不能每次扫描栈，以及辅助栈保存了什么。
- [ ] 能不看书写出辅助栈版本，并保证 `Pop` 时两个栈同步弹出。
- [ ] 能推导差值法的 `Push`、`Top`、`Pop`、`GetMin` 四个公式并说明当前最小值为什么够用。
- [ ] 能解释差值法为什么要用 `int64`，并构造 `int32` 边界溢出用例。
- [ ] 能列出至少 3 个边界：重复最小值、极值、连续弹出到只剩一个元素。

## 参考资料

- [LeetCode 155. 最小栈](https://leetcode.cn/problems/min-stack/)
