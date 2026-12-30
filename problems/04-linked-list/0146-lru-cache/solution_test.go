package lc0146

import (
	"math/rand"
	"reflect"
	"testing"
)

// lruAPI 抽象出两种实现的公共接口，便于同一组操作分别跑在每个实现上。
type lruAPI interface {
	Get(key int) int
	Put(key, value int)
}

type lruImplementation struct {
	name string
	new  func(capacity int) lruAPI
}

var lruImplementations = []lruImplementation{
	{
		name: "双向链表+map",
		new: func(capacity int) lruAPI {
			c := Constructor(capacity)
			return &c
		},
	},
	{
		name: "container/list+map",
		new: func(capacity int) lruAPI {
			c := ConstructorList(capacity)
			return &c
		},
	},
}

type lruOp struct {
	isPut      bool
	key, value int
}

func lruPut(key, value int) lruOp {
	return lruOp{isPut: true, key: key, value: value}
}

func lruGet(key int) lruOp {
	return lruOp{key: key}
}

// runLRUOps 依次执行操作，并返回所有 Get 的返回值（按调用顺序）。
func runLRUOps(c lruAPI, ops []lruOp) []int {
	got := []int{}
	for _, op := range ops {
		if op.isPut {
			c.Put(op.key, op.value)
			continue
		}
		got = append(got, c.Get(op.key))
	}
	return got
}

func TestLRUCache(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		ops      []lruOp
		want     []int
	}{
		{
			name:     "示例：Put 触发淘汰",
			capacity: 2,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruGet(1),
				lruPut(3, 3), lruGet(2), lruPut(4, 4),
				lruGet(1), lruGet(3), lruGet(4),
			},
			want: []int{1, -1, -1, 3, 4},
		},
		{
			name:     "更新已有 key 并刷新顺序",
			capacity: 2,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruPut(1, 10), lruGet(1), lruPut(3, 3),
				lruGet(2), lruGet(1), lruGet(3),
			},
			want: []int{10, -1, 10, 3},
		},
		{
			name:     "更新已有 key 不会触发淘汰",
			capacity: 2,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruPut(2, 20), lruGet(1), lruPut(3, 3),
				lruGet(2), lruGet(1), lruGet(3),
			},
			want: []int{1, -1, 1, 3},
		},
		{
			name:     "Get 命中会刷新最近使用顺序",
			capacity: 2,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruGet(1), lruGet(2), lruPut(3, 3),
				lruGet(1), lruGet(2), lruGet(3),
			},
			want: []int{1, 2, -1, 2, 3},
		},
		{
			name:     "容量为 1 时每次 Put 新 key 都淘汰",
			capacity: 1,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruGet(1), lruGet(2), lruGet(2),
				lruPut(3, 3), lruGet(2), lruGet(3),
			},
			want: []int{-1, 2, 2, -1, 3},
		},
		{
			name:     "容量为 1 时更新已有 key",
			capacity: 1,
			ops: []lruOp{
				lruPut(1, 1), lruPut(1, 2), lruGet(1), lruPut(2, 3), lruGet(1), lruGet(2),
			},
			want: []int{2, -1, 3},
		},
		{
			name:     "空缓存 Get 未命中",
			capacity: 3,
			ops:      []lruOp{lruGet(7), lruGet(0)},
			want:     []int{-1, -1},
		},
		{
			name:     "容量为 0 时拒绝写入",
			capacity: 0,
			ops:      []lruOp{lruPut(1, 1), lruGet(1)},
			want:     []int{-1},
		},
		{
			name:     "容量为 3 时淘汰最久未使用的 key",
			capacity: 3,
			ops: []lruOp{
				lruPut(1, 1), lruPut(2, 2), lruPut(3, 3), lruGet(1),
				lruPut(4, 4), lruGet(1), lruGet(2), lruGet(3), lruGet(4),
			},
			want: []int{1, 1, -1, 3, 4},
		},
	}
	for _, impl := range lruImplementations {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := runLRUOps(impl.new(tt.capacity), tt.ops)
				if !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("capacity=%d，操作=%+v：实际 %v，期望 %v", tt.capacity, tt.ops, got, tt.want)
				}
			})
		}
	}
}

func TestLRUCacheRandomAgainstModel(t *testing.T) {
	rng := rand.New(rand.NewSource(146))
	for round := 0; round < 30; round++ {
		capacity := rng.Intn(5) + 1
		ops := make([]lruOp, 0, 300)
		for i := 0; i < 300; i++ {
			if rng.Intn(2) == 0 {
				ops = append(ops, lruPut(rng.Intn(7), rng.Intn(100)))
			} else {
				ops = append(ops, lruGet(rng.Intn(7)))
			}
		}
		want := lruModel(capacity, ops)
		for _, impl := range lruImplementations {
			got := runLRUOps(impl.new(capacity), ops)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round=%d capacity=%d，实现 %s：实际 %v，期望 %v", round, capacity, impl.name, got, want)
			}
		}
	}
}

// lruModel 是直接用切片维护顺序的参照实现：下标 0 表示最近使用，末尾表示最久未使用。
func lruModel(capacity int, ops []lruOp) []int {
	type entry struct{ key, value int }
	var order []entry
	got := []int{}
	find := func(key int) int {
		for i, e := range order {
			if e.key == key {
				return i
			}
		}
		return -1
	}
	removeAt := func(i int) {
		order = append(order[:i], order[i+1:]...)
	}
	for _, op := range ops {
		i := find(op.key)
		if op.isPut {
			if capacity <= 0 {
				continue
			}
			if i >= 0 {
				removeAt(i)
			} else if len(order) >= capacity {
				order = order[:len(order)-1]
			}
			order = append([]entry{{key: op.key, value: op.value}}, order...)
			continue
		}
		if i < 0 {
			got = append(got, -1)
			continue
		}
		e := order[i]
		got = append(got, e.value)
		removeAt(i)
		order = append([]entry{e}, order...)
	}
	return got
}
