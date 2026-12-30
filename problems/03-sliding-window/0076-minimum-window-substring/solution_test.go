package lc0076

import (
	"math/rand"
	"testing"
)

func TestMinWindow(t *testing.T) {
	solvers := []struct {
		name string
		fn   func(string, string) string
	}{
		{"array", minWindow},
		{"hashMap", minWindowHashMap},
	}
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
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				if got := solver.fn(tc.s, tc.t); got != tc.want {
					t.Fatalf("minWindow(%q, %q) = %q, want %q", tc.s, tc.t, got, tc.want)
				}
			})
		}
	}
}

// TestMinWindowDifferential 用固定种子生成小规模输入，比较两种实现，
// 并用暴力枚举的最短长度验证最优性。
func TestMinWindowDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("abc")
	for iter := 0; iter < 500; iter++ {
		s := randomString(r, alphabet, r.Intn(12))
		tStr := randomString(r, alphabet, r.Intn(3)+1)

		got1 := minWindow(s, tStr)
		got2 := minWindowHashMap(s, tStr)
		if got1 != got2 {
			t.Fatalf("s=%q t=%q: array=%q, hashMap=%q", s, tStr, got1, got2)
		}
		if got1 != "" && !covers(got1, tStr) {
			t.Fatalf("s=%q t=%q: result %q does not cover t", s, tStr, got1)
		}
		wantLen := bruteMinWindowLen(s, tStr)
		if wantLen == 0 {
			if got1 != "" {
				t.Fatalf("s=%q t=%q: want no window, got %q", s, tStr, got1)
			}
			continue
		}
		if len(got1) != wantLen {
			t.Fatalf("s=%q t=%q: result %q has length %d, want %d", s, tStr, got1, len(got1), wantLen)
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
	for c := 0; c < 128; c++ {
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
