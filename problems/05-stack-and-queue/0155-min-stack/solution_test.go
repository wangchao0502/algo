package lc0155

import (
	"math/rand"
	"testing"
)

type minStackAPI interface {
	Push(val int)
	Pop()
	Top() int
	GetMin() int
}

type stackBuilder struct {
	name  string
	build func() minStackAPI
}

func stackBuilders() []stackBuilder {
	return []stackBuilder{
		{"twoStacks", func() minStackAPI { s := Constructor(); return &s }},
		{"diff", func() minStackAPI { s := ConstructorDiff(); return &s }},
	}
}

type stackOp struct {
	op   string
	val  int
	want int
}

func TestMinStackScenario(t *testing.T) {
	scenarios := []struct {
		name string
		ops  []stackOp
	}{
		{
			name: "leetcode example",
			ops: []stackOp{
				{op: "push", val: -2},
				{op: "push", val: 0},
				{op: "push", val: -3},
				{op: "getMin", want: -3},
				{op: "pop"},
				{op: "top", want: 0},
				{op: "getMin", want: -2},
			},
		},
		{
			name: "duplicate minima",
			ops: []stackOp{
				{op: "push", val: 1},
				{op: "push", val: 1},
				{op: "push", val: 1},
				{op: "getMin", want: 1},
				{op: "pop"},
				{op: "top", want: 1},
				{op: "getMin", want: 1},
				{op: "pop"},
				{op: "getMin", want: 1},
			},
		},
		{
			name: "int32 boundary values",
			ops: []stackOp{
				{op: "push", val: -1 << 31},
				{op: "push", val: 1<<31 - 1},
				{op: "getMin", want: -1 << 31},
				{op: "top", want: 1<<31 - 1},
				{op: "pop"},
				{op: "top", want: -1 << 31},
				{op: "getMin", want: -1 << 31},
				{op: "push", val: -1},
				{op: "top", want: -1},
				{op: "getMin", want: -1 << 31},
				{op: "pop"},
				{op: "pop"},
			},
		},
		{
			name: "min then higher values",
			ops: []stackOp{
				{op: "push", val: 5},
				{op: "push", val: 3},
				{op: "getMin", want: 3},
				{op: "push", val: 4},
				{op: "getMin", want: 3},
				{op: "top", want: 4},
				{op: "pop"},
				{op: "top", want: 3},
				{op: "getMin", want: 3},
				{op: "pop"},
				{op: "top", want: 5},
				{op: "getMin", want: 5},
			},
		},
		{
			name: "descending pushes",
			ops: []stackOp{
				{op: "push", val: 7},
				{op: "push", val: 6},
				{op: "push", val: 5},
				{op: "push", val: 4},
				{op: "getMin", want: 4},
				{op: "pop"},
				{op: "getMin", want: 5},
				{op: "pop"},
				{op: "getMin", want: 6},
				{op: "pop"},
				{op: "getMin", want: 7},
			},
		},
	}
	for _, builder := range stackBuilders() {
		for _, sc := range scenarios {
			t.Run(builder.name+"/"+sc.name, func(t *testing.T) {
				st := builder.build()
				for i, op := range sc.ops {
					switch op.op {
					case "push":
						st.Push(op.val)
					case "pop":
						st.Pop()
					case "top":
						if got := st.Top(); got != op.want {
							t.Fatalf("step %d Top() = %d, want %d", i, got, op.want)
						}
					case "getMin":
						if got := st.GetMin(); got != op.want {
							t.Fatalf("step %d GetMin() = %d, want %d", i, got, op.want)
						}
					default:
						t.Fatalf("unknown op %q", op.op)
					}
				}
			})
		}
	}
}

// TestMinStackRandomModel 用固定种子的随机操作序列和“朴素模型”对拍两种实现。
// 模型用切片保存全部元素，GetMin 线性扫描；两种实现必须与模型完全一致。
func TestMinStackRandomModel(t *testing.T) {
	values := []int{-1 << 31, 1<<31 - 1, -7, 0, 7, 42}
	for _, builder := range stackBuilders() {
		t.Run(builder.name, func(t *testing.T) {
			r := rand.New(rand.NewSource(20241203))
			st := builder.build()
			model := []int{}
			modelMin := 0
			for step := 0; step < 2000; step++ {
				op := r.Intn(4)
				if len(model) == 0 && op != 0 {
					op = 0 // 栈空时只允许 Push
				}
				switch op {
				case 0:
					v := values[r.Intn(len(values))]
					st.Push(v)
					model = append(model, v)
					if len(model) == 1 || v < modelMin {
						modelMin = v
					}
				case 1:
					st.Pop()
					model = model[:len(model)-1]
					if len(model) > 0 {
						modelMin = model[0]
						for _, v := range model[1:] {
							if v < modelMin {
								modelMin = v
							}
						}
					}
				case 2:
					want := model[len(model)-1]
					if got := st.Top(); got != want {
						t.Fatalf("step %d Top() = %d, want %d (stack=%v)", step, got, want, model)
					}
				case 3:
					if got := st.GetMin(); got != modelMin {
						t.Fatalf("step %d GetMin() = %d, want %d (stack=%v)", step, got, modelMin, model)
					}
				}
			}
		})
	}
}
