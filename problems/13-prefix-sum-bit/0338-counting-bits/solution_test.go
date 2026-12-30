package lc0338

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

	impls := []struct {
		name string
		fn   func(int) []int
	}{
		{name: "countBits(dp[i>>1]+(i&1))", fn: countBits},
		{name: "countBitsLowbit(dp[i&(i-1)]+1)", fn: countBitsLowbit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, impl := range impls {
				got := impl.fn(tt.n)
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("%s: n=%d, 期望 %v, 实际 %v", impl.name, tt.n, tt.want, got)
				}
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
			t.Errorf("countBits: n=%d, 与 bits.OnesCount 结果不一致, 期望 %v, 实际 %v", n, want, got)
		}
		if got := countBitsLowbit(n); !reflect.DeepEqual(got, want) {
			t.Errorf("countBitsLowbit: n=%d, 与 bits.OnesCount 结果不一致, 期望 %v, 实际 %v", n, want, got)
		}
	}
}
