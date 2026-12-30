package practice

import (
	"math/rand"
	"testing"
)

func TestLengthOfLongestSubstring(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want int
	}{
		{"empty", "", 0},
		{"single", "a", 1},
		{"example1", "abcabcbb", 3},
		{"example2", "bbbbb", 1},
		{"example3", "pwwkew", 3},
		{"space", " ", 1},
		{"duplicate causes rollback", "abba", 2},
		{"all unique", "abcdef", 6},
		{"digits and symbols", "a1!a2!", 4},
		{"two unique", "au", 2},
		{"repeat after prefix", "dvdf", 3},
		{"alternating", "abababab", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := lengthOfLongestSubstring(tc.s); got != tc.want {
				t.Fatalf("lengthOfLongestSubstring(%q) = %d, want %d", tc.s, got, tc.want)
			}
		})
	}
}

// TestLengthOfLongestSubstringDifferential 用固定种子随机串与暴力枚举对拍。
func TestLengthOfLongestSubstringDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("abcd")
	for range 600 {
		n := r.Intn(25)
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = alphabet[r.Intn(len(alphabet))]
		}
		s := string(buf)

		got := lengthOfLongestSubstring(s)
		want := bruteLongestNoRepeat(s)
		if got != want {
			t.Fatalf("lengthOfLongestSubstring(%q) = %d, want %d", s, got, want)
		}
	}
}

func bruteLongestNoRepeat(s string) int {
	best := 0
	for i := range s {
		var seen [256]bool
		for j := i; j < len(s); j++ {
			if seen[s[j]] {
				break
			}
			seen[s[j]] = true
			if j-i+1 > best {
				best = j - i + 1
			}
		}
	}
	return best
}
