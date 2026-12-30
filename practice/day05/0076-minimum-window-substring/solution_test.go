package practice

import (
	"math/rand"
	"strings"
	"testing"
)

func TestMinWindow(t *testing.T) {
	cases := []struct {
		name string
		s, t string
		want string
	}{
		{"example1", "ADOBECODEBANC", "ABC", "BANC"},
		{"example2", "a", "a", "a"},
		{"example3", "a", "aa", ""},
		{"empty s", "", "a", ""},
		{"empty t", "abc", "", ""},
		{"both empty", "", "", ""},
		{"whole string needed", "aa", "aa", "aa"},
		{"target at end", "ab", "b", "b"},
		{"no coverage", "abc", "abd", ""},
		{"duplicate target", "bba", "ba", "ba"},
		{"target equals substring", "abcde", "cde", "cde"},
		{"spaces and letters", "a b c", " b", " b"},
		{"repeated overlapping", "cabwefgewcwaefgcf", "cae", "cwae"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := minWindow(tc.s, tc.t); got != tc.want {
				t.Fatalf("minWindow(%q, %q) = %q, want %q", tc.s, tc.t, got, tc.want)
			}
		})
	}
}

// TestMinWindowDifferential 用固定种子生成小规模输入，校验最短长度与覆盖性；
// 最短子串可能不唯一，因此不比较具体的字符串内容。
func TestMinWindowDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("abc")
	for range 500 {
		s := randomString(r, alphabet, r.Intn(12))
		target := randomString(r, alphabet, r.Intn(3)+1)

		got := minWindow(s, target)
		wantLen := bruteMinWindowLen(s, target)
		if wantLen == 0 {
			if got != "" {
				t.Fatalf("minWindow(%q, %q) = %q, want no window", s, target, got)
			}
			continue
		}
		if len(got) != wantLen {
			t.Fatalf("minWindow(%q, %q) = %q (len %d), want len %d", s, target, got, len(got), wantLen)
		}
		if !covers(got, target) {
			t.Fatalf("minWindow(%q, %q) = %q, does not cover target", s, target, got)
		}
		if !strings.Contains(s, got) {
			t.Fatalf("minWindow(%q, %q) = %q, not a substring of s", s, target, got)
		}
	}
}

func randomString(r *rand.Rand, alphabet []byte, n int) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(buf)
}

func covers(window, t string) bool {
	var have, want [128]int
	for i := range window {
		have[window[i]]++
	}
	for i := range t {
		want[t[i]]++
	}
	for c := range 128 {
		if have[c] < want[c] {
			return false
		}
	}
	return true
}

func bruteMinWindowLen(s, t string) int {
	best := len(s) + 1
	for i := range s {
		for j := i; j < len(s); j++ {
			if covers(s[i:j+1], t) && j-i+1 < best {
				best = j - i + 1
			}
		}
	}
	if best == len(s)+1 {
		return 0
	}
	return best
}
