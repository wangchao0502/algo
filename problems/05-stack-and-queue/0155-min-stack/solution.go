// LeetCode 155. 最小栈
package lc0155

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
