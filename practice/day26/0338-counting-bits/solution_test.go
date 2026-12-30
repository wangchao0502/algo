package practice

import (
	"math/bits"
	"reflect"
	"testing"
)

func TestCountBits(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []int
	}{
		{name: "n=0", n: 0, want: []int{0}},
		{name: "n=1", n: 1, want: []int{0, 1}},
		{name: "n=2", n: 2, want: []int{0, 1, 1}},
		{name: "示例 n=5", n: 5, want: []int{0, 1, 1, 2, 1, 2}},
		{name: "n=8 2 的幂", n: 8, want: []int{0, 1, 1, 2, 1, 2, 2, 3, 1}},
		{name: "n=16", n: 16, want: []int{0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4, 1}},
		{name: "n=31", n: 31, want: []int{0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4, 1, 2, 2, 3, 2, 3, 3, 4, 2, 3, 3, 4, 3, 4, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countBits(tt.n); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("n=%d, 期望 %v, 实际 %v", tt.n, tt.want, got)
			}
		})
	}
}

func TestCountBitsAgainstOnesCount(t *testing.T) {
	for n := 0; n <= 2000; n++ {
		want := make([]int, n+1)
		for i := range want {
			want[i] = bits.OnesCount(uint(i))
		}
		if got := countBits(n); !reflect.DeepEqual(got, want) {
			t.Errorf("n=%d, 与 bits.OnesCount 结果不一致, 期望 %v, 实际 %v", n, want, got)
		}
	}
}
