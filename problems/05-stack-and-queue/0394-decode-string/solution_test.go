package lc0394

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestDecodeString(t *testing.T) {
	solvers := []struct {
		name string
		fn   func(string) string
	}{
		{"bufferStack", decodeString},
		{"recursive", decodeStringRecursive},
	}
	cases := []struct {
		name string
		s    string
		want string
	}{
		{"example1", "3[a]2[bc]", "aaabcbc"},
		{"example2", "3[a2[c]]", "accaccacc"},
		{"example3", "2[abc]3[cd]ef", "abcabccdcdcdef"},
		{"plain letters", "abc", "abc"},
		{"empty", "", ""},
		{"single repeat", "1[a]", "a"},
		{"multi digit count", "10[a]", strings.Repeat("a", 10)},
		{"nested same letter", "2[2[b]]", "bbbb"},
		{"letters around group", "a2[b]c", "abbc"},
		{"nested with suffix", "2[a3[b]]", "abbbabbb"},
		{"two digit and nested", "12[ab]", strings.Repeat("ab", 12)},
		{"adjacent groups", "2[a]2[b]2[c]", "aabbcc"},
		{"deep nesting", "2[2[2[a]]]", strings.Repeat("a", 8)},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				if got := solver.fn(tc.s); got != tc.want {
					t.Fatalf("decodeString(%q) = %q, want %q", tc.s, got, tc.want)
				}
			})
		}
	}
}

// TestDecodeStringDifferential 用固定种子生成合法的嵌套编码串，比较栈与递归两种实现。
func TestDecodeStringDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for iter := 0; iter < 200; iter++ {
		s := randomEncoded(r, 3)
		got1 := decodeString(s)
		got2 := decodeStringRecursive(s)
		if got1 != got2 {
			t.Fatalf("decodeString(%q): stack=%q, recursive=%q", s, got1, got2)
		}
	}
}

// randomEncoded 生成保证合法的编码串：字母只来自 a、b、c，重复次数 1..4，最多嵌套 depth 层。
func randomEncoded(r *rand.Rand, depth int) string {
	var b strings.Builder
	parts := r.Intn(3) + 1
	for i := 0; i < parts; i++ {
		if depth > 0 && r.Intn(2) == 0 {
			fmt.Fprintf(&b, "%d[%s]", r.Intn(4)+1, randomEncoded(r, depth-1))
			continue
		}
		n := r.Intn(3) + 1
		for j := 0; j < n; j++ {
			b.WriteByte(byte('a' + r.Intn(3)))
		}
	}
	return b.String()
}
