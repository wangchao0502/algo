package lc0072

import (
	"math/rand"
	"testing"
)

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
			if got := minDistanceRolling(tc.word1, tc.word2); got != tc.want {
				t.Errorf("minDistanceRolling(%q, %q) = %d, want %d", tc.word1, tc.word2, got, tc.want)
			}
		})
	}
}

func TestMinDistanceDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024072))
	alphabet := []rune("abcd")
	for iter := 0; iter < 500; iter++ {
		a := randomString(rng, rng.Intn(9), alphabet)
		b := randomString(rng, rng.Intn(9), alphabet)
		want := minDistance(a, b)
		if got := minDistanceRolling(a, b); got != want {
			t.Fatalf("iter %d: minDistanceRolling(%q, %q) = %d, want %d", iter, a, b, got, want)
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
