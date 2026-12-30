package practice

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestDecodeString(t *testing.T) {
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := decodeString(tc.s); got != tc.want {
				t.Fatalf("decodeString(%q) = %q, want %q", tc.s, got, tc.want)
			}
		})
	}
}

// TestDecodeStringDifferential 用固定种子生成编码串，同时在生成过程中独立构造明文作为期望。
func TestDecodeStringDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	for range 200 {
		encoded, want := randomEncoded(r, 3)
		if got := decodeString(encoded); got != want {
			t.Fatalf("decodeString(%q) = %q, want %q", encoded, got, want)
		}
	}
}

// randomEncoded 生成合法编码串，并同步构造其解码结果：字母只来自 a、b、c，重复次数 1..4，最多嵌套 depth 层。
func randomEncoded(r *rand.Rand, depth int) (string, string) {
	var encoded, decoded strings.Builder
	parts := r.Intn(3) + 1
	for range parts {
		if depth > 0 && r.Intn(2) == 0 {
			innerEncoded, innerDecoded := randomEncoded(r, depth-1)
			k := r.Intn(4) + 1
			fmt.Fprintf(&encoded, "%d[%s]", k, innerEncoded)
			for range k {
				decoded.WriteString(innerDecoded)
			}
			continue
		}
		n := r.Intn(3) + 1
		for range n {
			c := byte('a' + r.Intn(3))
			encoded.WriteByte(c)
			decoded.WriteByte(c)
		}
	}
	return encoded.String(), decoded.String()
}
