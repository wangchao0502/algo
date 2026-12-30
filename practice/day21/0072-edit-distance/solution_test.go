package practice

import (
	"math/rand"
	"testing"
)

// minDistanceBrute 用最直接的递归定义独立求解，仅用于小规模差分校验。
func minDistanceBrute(word1, word2 string) int {
	a, b := []rune(word1), []rune(word2)
	var solve func(i, j int) int
	solve = func(i, j int) int {
		if i == 0 {
			return j
		}
		if j == 0 {
			return i
		}
		if a[i-1] == b[j-1] {
			return solve(i-1, j-1)
		}
		return 1 + min(solve(i-1, j), solve(i, j-1), solve(i-1, j-1))
	}
	return solve(len(a), len(b))
}

func TestMinDistance(t *testing.T) {
	cases := []struct {
		name  string
		word1 string
		word2 string
		want  int
	}{
		{"classic-horse-ros", "horse", "ros", 3},
		{"classic-intention", "intention", "execution", 5},
		{"both-empty", "", "", 0},
		{"insert-all", "", "abc", 3},
		{"delete-all", "abc", "", 3},
		{"equal", "abc", "abc", 0},
		{"replace-one", "a", "b", 1},
		{"single-empty-left", "", "a", 1},
		{"same-prefix", "abcdef", "abc", 3},
		{"unicode", "你好", "你", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := minDistance(tc.word1, tc.word2); got != tc.want {
				t.Errorf("minDistance(%q, %q) = %d, want %d", tc.word1, tc.word2, got, tc.want)
			}
		})
	}
}

func TestMinDistanceDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024072))
	alphabet := []rune("abcd")
	for iter := range 300 {
		a := randomString(rng, rng.Intn(7), alphabet)
		b := randomString(rng, rng.Intn(7), alphabet)
		want := minDistanceBrute(a, b)
		if got := minDistance(a, b); got != want {
			t.Fatalf("iter %d: minDistance(%q, %q) = %d, want %d", iter, a, b, got, want)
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
