package lc1143

import (
	"math/rand"
	"testing"
)

func TestLongestCommonSubsequence(t *testing.T) {
	cases := []struct {
		name  string
		text1 string
		text2 string
		want  int
	}{
		{"classic", "abcde", "ace", 3},
		{"classic-two", "abc", "abc", 3},
		{"no-common", "abc", "def", 0},
		{"left-empty", "", "abc", 0},
		{"right-empty", "abc", "", 0},
		{"both-empty", "", "", 0},
		{"single-match", "a", "a", 1},
		{"single-mismatch", "a", "b", 0},
		{"repeated", "aaaa", "aa", 2},
		{"interleaved", "bsbininm", "jmjkbkjkv", 1},
		{"unicode", "你好世界", "你世界", 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := longestCommonSubsequence(tc.text1, tc.text2); got != tc.want {
				t.Errorf("longestCommonSubsequence(%q, %q) = %d, want %d", tc.text1, tc.text2, got, tc.want)
			}
			if got := longestCommonSubsequenceRolling(tc.text1, tc.text2); got != tc.want {
				t.Errorf("longestCommonSubsequenceRolling(%q, %q) = %d, want %d", tc.text1, tc.text2, got, tc.want)
			}
		})
	}
}

func TestLongestCommonSubsequenceDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024143))
	alphabet := []rune("abcd")
	for iter := 0; iter < 500; iter++ {
		a := randomString(rng, rng.Intn(10), alphabet)
		b := randomString(rng, rng.Intn(10), alphabet)
		want := longestCommonSubsequence(a, b)
		if got := longestCommonSubsequenceRolling(a, b); got != want {
			t.Fatalf("iter %d: longestCommonSubsequenceRolling(%q, %q) = %d, want %d", iter, a, b, got, want)
		}
	}
}

func randomString(rng *rand.Rand, length int, alphabet []rune) string {
	out := make([]rune, length)
	for i := range out {
		out[i] = alphabet[rng.Intn(len(alphabet))]
	}
	return string(out)
}
